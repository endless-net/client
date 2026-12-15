package localapi

import (
	"context"
	"sync"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const eventCapacity = 64
const eventByteCapacity = 8 << 20

// eventQueue counts the event currently blocked in Send as outstanding too.
// Its limits are the published contract limits, not an unbounded subscriber log.
type eventQueue struct {
	mu           sync.Mutex
	count, bytes int
	values       chan *clientv0.WatchEventsResponse
}

func newEventQueue() *eventQueue {
	return &eventQueue{values: make(chan *clientv0.WatchEventsResponse, eventCapacity)}
}

func eventLimit() error {
	return userFailure(codes.ResourceExhausted, clientv0.ErrorCode_ERROR_CODE_LIMIT_EXCEEDED, "client.events.limit")
}

func (q *eventQueue) push(event *clientv0.WatchEventsResponse) error {
	size := proto.Size(event)
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.count >= eventCapacity || size > eventByteCapacity-q.bytes {
		return eventLimit()
	}
	q.count++
	q.bytes += size
	q.values <- event // Single producer; count includes in-flight sends.
	return nil
}

func (q *eventQueue) sent(event *clientv0.WatchEventsResponse) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.count--
	q.bytes -= proto.Size(event)
}

func (c *Controller) WatchEvents(_ *clientv0.WatchEventsRequest, stream grpc.ServerStreamingServer[clientv0.WatchEventsResponse]) error {
	caller, err := localipc.Caller(stream.Context())
	if err != nil {
		return err
	}
	return c.watch(stream.Context(), caller, func(_ context.Context, event *clientv0.WatchEventsResponse) error { return stream.Send(event) })
}

// Worker transitions and periodic samples use the same caller-filtered projection.
// Each stream owns a finite queue and sequence; cancellation never changes intent.
func (c *Controller) watch(parent context.Context, caller localipc.Principal, send func(context.Context, *clientv0.WatchEventsResponse) error) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	queue := newEventQueue()
	sendErrors := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case event := <-queue.values:
				if err := send(ctx, event); err != nil {
					sendErrors <- err
					cancel()
					return
				}
				queue.sent(event)
			}
		}
	}()
	var sequence uint64
	push := func(event *clientv0.WatchEventsResponse, status *clientv0.Status) error {
		if sequence == ^uint64(0) {
			return eventLimit()
		}
		sequence++
		event.Sequence, event.Metadata = sequence, proto.Clone(status.Metadata).(*clientv0.SnapshotMetadata)
		return queue.push(event)
	}
	var cache watchCache
	var previousStatus *clientv0.Status
	var previousRuntime *clientv0.RuntimeInfo
	tick := time.NewTicker(c.config.WatchInterval)
	defer tick.Stop()
	var transitions <-chan connectivity.Observation
	var sample func()
	if subscribe := c.config.SubscribeConnection; subscribe != nil {
		var unsubscribe func()
		transitions, sample, unsubscribe = subscribe(eventCapacity)
		defer unsubscribe()
	}
	for {
		var transition *connectivity.Observation
		if transitions != nil {
			select {
			case err := <-sendErrors:
				return err
			case <-ctx.Done():
				return ctx.Err()
			case <-tick.C:
				sample()
				continue
			case observation, ok := <-transitions:
				if !ok {
					return eventLimit()
				}
				transition = &observation
			}
		}
		value, runtime, err := c.watchSnapshot(ctx, caller, transition, &cache)
		if err != nil {
			return err
		}
		if previousRuntime == nil || !proto.Equal(previousRuntime, runtime) {
			err = push(&clientv0.WatchEventsResponse{Event: &clientv0.WatchEventsResponse_Snapshot{Snapshot: &clientv0.SnapshotEvent{Runtime: runtime, Status: value}}}, value)
		} else if !sameEventStatus(previousStatus, value) {
			err = push(&clientv0.WatchEventsResponse{Event: &clientv0.WatchEventsResponse_StatusChanged{StatusChanged: value}}, value)
		}
		if err != nil {
			return err
		}
		if previousStatus != nil && (previousStatus.MapRevision != value.MapRevision || previousStatus.PeerCount != value.PeerCount) {
			if err := push(&clientv0.WatchEventsResponse{Event: &clientv0.WatchEventsResponse_Invalidated{Invalidated: &clientv0.DomainInvalidated{Domain: clientv0.Domain_DOMAIN_PEERS, ProfileId: value.ActiveProfileId}}}, value); err != nil {
				return err
			}
		}
		if previousStatus != nil && previousStatus.ActiveProfileId != value.ActiveProfileId {
			// A profile switch invalidates all profile-scoped cached domains.
			for _, domain := range []clientv0.Domain{clientv0.Domain_DOMAIN_PROFILES, clientv0.Domain_DOMAIN_NETWORKS, clientv0.Domain_DOMAIN_PEERS, clientv0.Domain_DOMAIN_EXIT_NODE, clientv0.Domain_DOMAIN_PREFERENCES, clientv0.Domain_DOMAIN_MANAGED_SETTINGS, clientv0.Domain_DOMAIN_RESOURCES, clientv0.Domain_DOMAIN_SERVER_IDENTITY, clientv0.Domain_DOMAIN_SESSION} {
				if err := push(&clientv0.WatchEventsResponse{Event: &clientv0.WatchEventsResponse_Invalidated{Invalidated: &clientv0.DomainInvalidated{Domain: domain, ProfileId: value.ActiveProfileId}}}, value); err != nil {
					return err
				}
			}
		}
		previousStatus, previousRuntime = value, runtime
		if transitions != nil {
			continue
		}
		select {
		case err := <-sendErrors:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func sameEventStatus(a, b *clientv0.Status) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	left, right := proto.Clone(a).(*clientv0.Status), proto.Clone(b).(*clientv0.Status)
	// CAS revision remains the protected Store revision. Sequence orders volatile
	// observations between durable writes; wall time alone is not a state change.
	left.Metadata.GeneratedAt, right.Metadata.GeneratedAt = nil, nil
	return proto.Equal(left, right)
}

// Private to one stream. Only filtered API data and non-secret comparison
// fields survive a sample. Reproject at session expiry and after clock rollback.
type watchCache struct {
	caller           localipc.Principal
	version          *state.ObservationVersion
	base             *clientv0.Status
	runtime          *clientv0.RuntimeInfo
	connection       connectionProjection
	sampled, expires time.Time
}

func (cache *watchCache) timeChanged(now time.Time) bool {
	return now.Before(cache.sampled) || (!cache.expires.IsZero() && !now.Before(cache.expires))
}

func (c *Controller) watchSnapshot(ctx context.Context, caller localipc.Principal, transition *connectivity.Observation, cache *watchCache) (*clientv0.Status, *clientv0.RuntimeInfo, error) {
	if caller.SID == "" {
		return nil, nil, status.Error(codes.Unauthenticated, "local OS caller required")
	}
	now := c.config.Now()
	prior := cache.version
	if caller != cache.caller || cache.timeChanged(now) {
		prior = nil
	}
	s, version, err := c.store.LoadObservation(ctx, prior)
	if err != nil {
		return nil, nil, rpcError(err)
	}
	// Waiting for the file lock can straddle the expiry boundary.
	if s == nil && cache.timeChanged(c.config.Now()) {
		s, version, err = c.store.LoadObservation(ctx, nil)
		if err != nil {
			return nil, nil, rpcError(err)
		}
	}
	if s != nil {
		defer clearProfileKeys(*s)
		base, connection := c.statusBase(*s, caller)
		*cache = watchCache{caller: caller, version: version, base: base, connection: connection, runtime: c.projectRuntime(*s, caller)}
		if base.Session != nil && base.Session.State == clientv0.SessionState_SESSION_STATE_ACTIVE {
			cache.expires = base.Session.ExpiresAt.AsTime()
		}
		if p := s.Profiles[s.ActiveProfileID]; p.Attempt != nil && p.Attempt.Uncertain {
			cache.version = nil
		}
	}
	cache.sampled = now
	value := proto.CloneOf(cache.base)
	value.Metadata.GeneratedAt = timestamppb.New(c.config.Now())
	value, _ = c.applyObservation(value, cache.connection, transition)
	return value, cache.runtime, nil
}
