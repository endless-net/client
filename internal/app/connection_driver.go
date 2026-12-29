package app

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type connectionConfig struct {
	ClientVersion                                                           string
	Verifier                                                                connectivity.VerifierConfig
	Endpoint                                                                netip.AddrPort
	EndpointTTL, RenewalInterval, RetryInterval, ProbeInterval, WriteBudget time.Duration
	MaxQueuedMaps                                                           int
	ApplyTimeout                                                            time.Duration
	ListenPort                                                              uint16
	PrepareCredentials                                                      func(context.Context, string, uint64) error

	ReportFailure   func(uint64, string, error)
	ClassifyCleanup func(error) error
}

type nativeConnectionSession interface {
	Start(context.Context, connectivity.Map) error
	Restore(context.Context, connectivity.Map) error
	Refresh(context.Context, connectivity.Map) error
	Offline(context.Context) error
	Stop(context.Context) error
	CheckReady(context.Context) error
	ProbePaths(context.Context) error
	CheckNetwork(context.Context) error
	BoundPort() (uint16, error)
	TransportAdvertisement(netip.Addr, *state.EndpointSources) (coordinator.TransportAdvertisement, error)
	AdvertisementSignal() <-chan struct{}
	MapEpoch(connectivity.Map) uint64
	BlockSource() uint64
	RevokeSource()
	ConnectionLocal() connectivity.LocalObservation
}

type connectionFactory struct {
	network     networkSource
	diagnostics *diagnostics.Reporter
	store       *state.Store
	transport   *connectivity.Transport
	config      connectionConfig
	makeNative  func(context.Context, string, uint64) (nativeConnectionSession, error)
	cleanup     func(context.Context, string) error
	stream      func(context.Context, *connectivity.Verifier, *state.MapCursor, func(context.Context, connectivity.Map) error) error
	endpoint    func() (netip.AddrPort, error)
}

func clearConnectionKeys(value state.State) {
	for _, p := range value.Profiles {
		p.ClearPrivate()
	}
}

type connectionFrame struct {
	owner    nativeConnectionSession
	sequence uint64
	ctx      context.Context
	value    connectivity.Map
	epoch    uint64
	err      error
}

type connectionDriver struct {
	factory    *connectionFactory
	dnsReports *connectivity.DNSReportQueue
	verifier   connectivity.VerifierConfig
	profile    string
	generation uint64
	lifetime   context.Context
	cancel     context.CancelFunc
	mu         sync.Mutex

	native             nativeConnectionSession
	mapSequence        uint64
	routeEpoch         uint64
	underlay           netip.AddrPort
	sourceFailed       bool
	apiLastReply       time.Time
	apiReplyWindow     time.Duration
	apiStreamConfirmed bool
	redial             chan struct{}
	interrupt          context.CancelCauseFunc
	retryNow           chan struct{}

	streamStart         connectivity.ClockSample
	recovering          atomic.Bool
	used                bool
	done                chan struct{}
	loopErr             error
	frames              chan connectionFrame
	fatal               chan error
	applied             chan struct{}
	revokedMap          atomic.Bool
	mapOffline          atomic.Bool
	endpointUnconfirmed atomic.Bool
}

func (*connectionDriver) String() string   { return "[private connection]" }
func (*connectionDriver) GoString() string { return "[private connection]" }

func (d *connectionDriver) observeAPIReply(at time.Time, window time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.apiLastReply, d.apiReplyWindow, d.apiStreamConfirmed = at, window, true
}

func (d *connectionDriver) apiObservationLocked() *clientv0.LinkObservation {
	result := &clientv0.LinkObservation{State: clientv0.LinkState_LINK_STATE_CONNECTING}
	if !d.apiLastReply.IsZero() {
		result.LastConfirmedAt = timestamppb.New(d.apiLastReply)
		result.State = clientv0.LinkState_LINK_STATE_CHECKING
		age := d.verifier.Now().UTC().Sub(d.apiLastReply.UTC())
		if d.apiStreamConfirmed && age >= 0 && age < d.apiReplyWindow {
			result.State = clientv0.LinkState_LINK_STATE_CONNECTED
		} else {
			result.ReasonKey = "client.api.awaiting_heartbeat"
		}
	}
	if d.mapOffline.Load() && !d.apiStreamConfirmed {
		result.State, result.ReasonKey = clientv0.LinkState_LINK_STATE_RECONNECTING, "client.connection.control_unavailable"
	}
	return result
}

func (d *connectionDriver) ConnectionLocal() connectivity.LocalObservation {
	d.mu.Lock()
	native := d.native
	sourceFailed := d.sourceFailed
	apiLink := d.apiObservationLocked()
	d.mu.Unlock()
	if native == nil {
		return connectivity.LocalObservation{APILink: apiLink}
	}
	local := native.ConnectionLocal()
	if d.recovering.Load() && !sourceFailed {
		// Local cleanup revokes this native lease. It is not a remote access revocation.
		local = connectivity.LocalObservation{MapApplyPending: true, DNS: local.DNS}
	}
	local.APILink = apiLink
	local.ControlUnavailable = d.mapOffline.Load()
	local.EndpointRefreshUnconfirmed = d.endpointUnconfirmed.Load()
	return local
}

func (d *connectionDriver) RemotePeer(p state.Profile, ref connectivity.RemotePeerSelector) (connectivity.RemotePeerPath, bool) {
	d.mu.Lock()
	native, ok := d.native.(connectivity.RemotePaths)
	available := ok && !d.sourceFailed && !d.recovering.Load() && !d.mapOffline.Load() && !d.revokedMap.Load()
	d.mu.Unlock()
	if !available {
		return connectivity.RemotePeerPath{}, false
	}
	return native.RemotePeer(p, ref)
}

func (f *connectionFactory) newOwner(lifetime context.Context, profile string, generation uint64) (ConnectionSession, error) {
	if lifetime == nil || lifetime.Err() != nil || !validConfigID(profile) || generation == 0 {
		return nil, ErrConnectionWorker
	}
	ctx, cancel := context.WithCancel(f.diagnostics.Context(lifetime))
	return &connectionDriver{redial: make(chan struct{}, 1), retryNow: make(chan struct{}, 1), factory: f, dnsReports: connectivity.NewDNSReportQueue(f.config.MaxQueuedMaps, f.config.Verifier.Now, f.diagnostics), verifier: f.config.Verifier, profile: profile, generation: generation, lifetime: ctx, cancel: cancel, frames: make(chan connectionFrame, f.config.MaxQueuedMaps), fatal: make(chan error, 1), applied: make(chan struct{}, 1)}, nil
}

func (d *connectionDriver) profileAt(ctx context.Context) (state.State, state.Profile, error) {
	value, err := d.factory.store.Load(ctx)
	if err != nil {
		return state.State{}, state.Profile{}, err
	}
	p, ok := value.Profiles[d.profile]
	if !ok || value.ActiveProfileID != d.profile || p.Connection == nil || p.Connection.Generation != d.generation {
		clearConnectionKeys(value)
		return state.State{}, state.Profile{}, state.ErrStale
	}
	return value, p, nil
}

func (d *connectionDriver) Connect(operation context.Context, restore bool) (retErr error) {
	if err := connectivity.CheckOperation(operation); err != nil {
		return err
	}
	operation = d.factory.diagnostics.Context(operation)
	steps := diagnostics.Start(operation, "connection.connect", "preflight", "generation", d.generation, "restore", restore)
	defer func() { steps.End(retErr) }()
	d.mu.Lock()
	if d.used {
		d.mu.Unlock()
		return ErrConnectionWorker
	}
	d.used = true
	d.mu.Unlock()
	steps.Next("profile")
	value, p, err := d.profileAt(operation)
	if err != nil {
		return err
	}
	connected := p.Connection.Intent == state.IntentConnected
	clearConnectionKeys(value)
	if !connected {
		return state.ErrStale
	}
	steps.Next("cleanup")
	if err := d.factory.cleanup(operation, d.profile); err != nil {
		return nativeConnectionFailure(err, connectivity.FailureCleanup)
	}
	if prepare := d.factory.config.PrepareCredentials; prepare != nil {
		steps.Next("credentials")
		if err := prepare(operation, d.profile, d.generation); err != nil {
			return nativeConnectionFailure(err, connectivity.FailureControl)
		}
	}
	steps.Next("clock")
	d.streamStart, err = d.verifier.Clock.Sample()
	if err != nil {
		return err
	}
	steps.Next("create_session")
	native, err := d.factory.makeNative(d.lifetime, d.profile, d.generation)
	if err != nil {
		d.reportNativeFailure("apply_session_create", err)
		return nativeConnectionFailure(err, connectivity.FailureApply)
	}
	d.attachDNSReports(native)
	if bootstrap, ok := d.verifier.Announcements.(*control.Bootstrap); ok {
		initial, finish := context.WithCancel(operation)
		defer finish()
		d.verifier.Announcements = bootstrap.ForConnection(initial, p.ControlOrigin)
	}
	d.mu.Lock()
	d.native = native
	d.done = make(chan struct{})
	done := d.done
	d.mu.Unlock()
	steps.Next("wait_for_map")
	readerDone := make(chan struct{})
	go func() { defer close(readerDone); d.readMaps(native) }()
	go func() {
		err := d.applyMaps(operation, restore, native)
		d.cancel()
		<-readerDone
		d.mu.Lock()
		d.loopErr = err
		d.mu.Unlock()
		close(done)
	}()
	select {
	case <-operation.Done():
		return operation.Err()
	case <-d.applied:
		return connectivity.CheckOperation(operation)
	case <-done:
		return d.result()
	}
}

func (d *connectionDriver) attachDNSReports(native nativeConnectionSession) {
	if owner, ok := native.(interface {
		SetDNSReports(*connectivity.DNSReportQueue)
	}); ok {
		owner.SetDNSReports(d.dnsReports)
	}
}

func (d *connectionDriver) observeDNS(native nativeConnectionSession, m connectivity.Map, err error) {
	if d.dnsReports == nil || errors.Is(err, connectivity.ErrReplay) || errors.Is(err, connectivity.ErrSourceChanged) {
		return
	}
	source := m.DNSFilterSource()
	local := native.ConnectionLocal()
	var active bool
	if filter, ok := native.(interface {
		DNSFilterCurrent(connectivity.Map, time.Time) bool
	}); ok && !source.Until.IsZero() {
		active = local.Permission.NewFlows && filter.DNSFilterCurrent(m, source.Until)
	}
	d.dnsReports.Application(source, local.DNS, active, err)
}

func (d *connectionDriver) result() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.loopErr == nil {
		return ErrConnectionOperation
	}
	return d.loopErr
}

func (d *connectionDriver) Serve(ctx context.Context) error {
	d.mu.Lock()
	done := d.done
	d.mu.Unlock()
	if done == nil {
		return ErrConnectionWorker
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return d.result()
	}
}

func transientMapError(err error) bool {
	var stream *connectivity.MapStreamFailure
	if errors.As(err, &stream) && stream.RPCCode == "aborted" && errors.Is(err, connectivity.ErrControlConflict) {
		return true
	}
	return errors.Is(err, connectivity.ErrUnavailable) || errors.Is(err, connectivity.ErrResync) || errors.Is(err, context.DeadlineExceeded)
}

func (d *connectionDriver) event(operation, outcome string, err error, fields ...any) {
	if d.factory == nil || d.factory.diagnostics == nil {
		return
	}
	d.factory.diagnostics.Event(d.lifetime, operation, outcome, err, append([]any{"generation", d.generation}, fields...)...)
}

func (d *connectionDriver) failSource(native nativeConnectionSession, err error) {
	d.mu.Lock()
	d.sourceFailed = true
	if d.native != nil {
		native = d.native
	}
	native.RevokeSource()
	d.mu.Unlock()
	d.event("map.source", "revoked", err)
	select {
	case d.fatal <- err:
	default:
	}
}

// Terminal source failure revokes traffic before this bounded metadata write.
// A later intent cannot lose its hints to this old generation's callback.
func (d *connectionDriver) invalidateTransportHints() {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(d.lifetime), d.factory.config.WriteBudget)
	defer cancel()
	for ctx.Err() == nil {
		value, _, err := d.profileAt(ctx)
		if err != nil {
			d.event("transport.invalidate_hints", "read_failed", err)
			return
		}
		err = d.factory.store.Update(ctx, value.Revision, func(next *state.State) error {
			p := next.Profiles[d.profile]
			if next.ActiveProfileID != d.profile || p.Connection == nil || p.Connection.Generation != d.generation {
				return state.ErrStale
			}
			kept := next.TransportHints[:0]
			for _, hint := range next.TransportHints {
				if hint.Key.LocalProfileID != d.profile {
					kept = append(kept, hint)
				}
			}
			next.TransportHints = kept
			return nil
		})
		clearConnectionKeys(value)
		if !errors.Is(err, state.ErrStale) && !errors.Is(err, state.ErrUncertain) {
			if err != nil {
				d.event("transport.invalidate_hints", "failed", err)
			} else {
				d.event("transport.invalidate_hints", "success", nil)
			}
			return
		}
		d.event("transport.invalidate_hints", "retry", err)
	}
	d.event("transport.invalidate_hints", "interrupted", ctx.Err())
}

func (d *connectionDriver) enqueue(native nativeConnectionSession, frame connectionFrame) error {
	select {
	case d.frames <- frame:
		return nil
	default:
	}
	// The stream is the only producer. At capacity, a newer complete
	// snapshot may replace a queued renewal within the same source epoch.
	// Never discard an offline transition or cross an authority change.
	select {
	case pending := <-d.frames:
		if pending.value.CandidateSerial() == 0 && (frame.ctx == nil || pending.ctx == nil || pending.epoch != frame.epoch) {
			d.failSource(native, connectivity.FailureMapQueue)
			return connectivity.FailureMapQueue
		}
		d.event("map.queue", "superseded", nil, "sequence", pending.sequence, "candidate", pending.value.CandidateSerial() != 0)
	default: // The applier already drained the queue.
	}
	d.frames <- frame
	return nil
}

// Only the apply loop touches native state. Wakeups coalesce while a map
// or a previous underlay transition is being applied.
func (d *connectionDriver) requestRedial() bool {
	if d.redial == nil || d.lifetime.Err() != nil {
		return false
	}
	select {
	case d.redial <- struct{}{}:
	default:
	}
	return true
}

func (d *connectionDriver) redialControl() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.apiStreamConfirmed = false
	if d.interrupt != nil {
		d.interrupt(connectivity.ErrStreamInterrupted)
	} else {
		select {
		case d.retryNow <- struct{}{}:
		default:
		}
	}
}

func (d *connectionDriver) readMaps(native nativeConnectionSession) {
	var retryBase time.Duration
	var flows *connectivity.FlowMonitor
	var resumeCursor bool
	defer d.dnsReports.Close()
	defer func() {
		if flows != nil {
			flows.Reset()
		}
	}()
	for {
		if d.lifetime.Err() != nil {
			return
		}
		streamContext, streamCancel := context.WithCancelCause(d.lifetime)
		d.mu.Lock()
		select {
		case <-d.retryNow:
		default:
		}
		d.interrupt = streamCancel
		d.mu.Unlock()
		read, cancel := context.WithTimeout(streamContext, d.factory.config.WriteBudget)
		value, p, err := d.profileAt(read)
		var verifier *connectivity.Verifier
		var cursor *state.MapCursor
		if err == nil {
			if p.Connection.Intent != state.IntentConnected {
				err = state.ErrStale
			} else {
				config := d.verifier
				config.OnStreamResponse = d.observeAPIReply
				verifier, err = connectivity.NewVerifier(p, config)
				cursor = p.Connection.MapCursor
			}
			clearConnectionKeys(value)
		}
		cancel()
		var flowDone chan struct{}
		var cancelFlows context.CancelFunc
		var discoveryDone chan struct{}
		discoveryMaps := make(chan connectivity.Map, 1)
		var dnsDone chan struct{}
		if err == nil {
			if d.dnsReports != nil && d.factory.transport != nil {
				dnsDone = make(chan struct{})
				go func() {
					defer close(dnsDone)
					d.dnsReports.Run(streamContext, d.factory.transport, verifier, d.factory.config.RetryInterval)
				}()
			}
			stream := d.factory.stream
			if resumeCursor && cursor != nil && d.factory.transport != nil {
				stream = d.factory.transport.Stream
			}
			d.event("map.stream", "opening", nil, "resume", resumeCursor && cursor != nil && d.factory.transport != nil)
			err = stream(streamContext, verifier, cursor, func(ctx context.Context, m connectivity.Map) error {
				if m.CandidateSerial() != 0 {
					select {
					case d.frames <- connectionFrame{ctx: ctx, value: m}:
						return nil
					case <-ctx.Done():
						return ctx.Err()
					}
				}
				if d.mapOffline.Swap(false) {
					d.event("map.stream", "resumed", nil, "network_revision", m.Cursor().Revision.Network)
				}
				if m.Denied() {
					d.revokedMap.Store(true)
					d.failSource(native, connectivity.ErrRevoked)
					return connectivity.ErrRevoked
				}
				retryBase = 0
				d.mu.Lock()
				native = d.native
				epoch := native.MapEpoch(m)
				d.mapSequence++
				sequence := d.mapSequence
				d.mu.Unlock()
				var monitor *connectivity.FlowMonitor
				if owner, ok := native.(interface {
					FlowMonitor() *connectivity.FlowMonitor
				}); ok {
					monitor = owner.FlowMonitor()
				}
				if monitor != flows {
					if flowDone != nil {
						cancelFlows()
						<-flowDone
						flowDone = nil
					}
					if flows != nil {
						flows.Reset()
					}
					flows = monitor
				}
				if flows != nil && flowDone == nil {
					flowDone = make(chan struct{})
					flowCtx, stopFlows := context.WithCancel(streamContext)
					cancelFlows = stopFlows
					go func() {
						defer close(flowDone)
						flows.Run(flowCtx, d.factory.transport, verifier, m, d.factory.config.RenewalInterval)
					}()
				}
				if d.factory.transport != nil {
					if discoveryDone == nil {
						discoveryDone = make(chan struct{})
						go func() {
							defer close(discoveryDone)
							d.factory.transport.RunDomainDiscovery(streamContext, verifier, discoveryMaps, d.factory.config.RenewalInterval)
						}()
					}
					select {
					case <-discoveryMaps:
					default:
					}
					discoveryMaps <- m
				}
				return d.enqueue(native, connectionFrame{ctx: ctx, value: m, epoch: epoch, owner: native, sequence: sequence})
			})
		}
		// Fence native traffic before waiting for auxiliary stream readers to stop.
		if errors.Is(err, connectivity.ErrRevoked) && !d.revokedMap.Swap(true) {
			d.failSource(native, connectivity.ErrRevoked)
		}

		d.mu.Lock()
		d.interrupt = nil
		moved := errors.Is(context.Cause(streamContext), connectivity.ErrStreamInterrupted)
		d.mu.Unlock()
		rotating := errors.Is(err, connectivity.ErrMapStreamRotation)
		if moved && (errors.Is(err, context.Canceled) || errors.Is(err, connectivity.ErrStreamInterrupted) || transientMapError(err)) {
			rotating = true
		}
		if !rotating {
			d.mu.Lock()
			d.apiStreamConfirmed = false
			d.mu.Unlock()
		}
		streamCancel(nil)
		if dnsDone != nil {
			<-dnsDone
		}
		if discoveryDone != nil {
			<-discoveryDone
		}
		if flowDone != nil {
			cancelFlows()
			<-flowDone
		}
		if moved && d.factory.transport != nil {
			d.factory.transport.CloseIdleConnections()
		}
		if rotating {
			// Ask for a complete signed snapshot after a move. A queued frame from
			// the old stream may have been cancelled before application.
			d.event("map.stream", "rotating", nil, "underlay_changed", moved)
			resumeCursor = !moved
			continue
		}
		resumeCursor = false
		retryStream := transientMapError(err) || d.recovering.Load() && errors.Is(err, connectivity.ErrExpired)
		if flows != nil && !retryStream {
			flows.Reset()
		}
		if d.lifetime.Err() != nil {
			return
		}
		d.mapOffline.Store(true)
		d.reportNativeFailure("map_stream_ended", err)
		d.mu.Lock()
		native = d.native
		if !retryStream {
			native.BlockSource()
		}
		d.mu.Unlock()
		if !retryStream {
			d.failSource(native, err)
			return
		}
		if err := d.enqueue(native, connectionFrame{err: connectivity.ErrUnavailable}); err != nil {
			return
		}
		var delay time.Duration
		retryBase, delay = retryBackoff(retryBase, d.factory.config.RetryInterval)
		d.event("map.stream", "retry", err, "retry_ms", delay.Milliseconds())
		timer := time.NewTimer(delay)
		select {
		case <-d.lifetime.Done():
			timer.Stop()
			return
		case <-d.retryNow:
			d.event("map.stream", "retry_now", nil)
			timer.Stop()
		case <-timer.C:
		}
	}
}

// Only the local data plane changes owner. The map subscription, verifier
// and credential maintenance retain their connection lifetime.
func (d *connectionDriver) replaceMapSession(old nativeConnectionSession) (nativeConnectionSession, error) {
	ctx, cancel := context.WithTimeout(d.lifetime, 30*time.Second)
	defer cancel()
	if err := old.Stop(ctx); err != nil {
		return nil, d.classifyCleanup(err)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sourceFailed || d.lifetime.Err() != nil {
		return nil, context.Canceled
	}
	next, err := d.factory.makeNative(d.lifetime, d.profile, d.generation)
	if err == nil {
		d.attachDNSReports(next)
		d.native = next
	}
	return next, err
}

func (d *connectionDriver) restoreStreamMap(ctx context.Context, native nativeConnectionSession, m connectivity.Map) error {
	if restorer, ok := native.(interface {
		RestoreFromStream(context.Context, connectivity.Map, connectivity.ClockSample) error
	}); ok {
		return restorer.RestoreFromStream(ctx, m, d.streamStart)
	}
	return native.Restore(ctx, m)
}

func recoverMapApplication(err error) bool {
	if errors.Is(err, connectivity.ErrExpired) {
		return true
	}
	switch nativeFailureKind(err, connectivity.FailureApply) {
	case connectivity.FailureApply, connectivity.FailureMap, connectivity.FailureConflict, connectivity.FailurePermission, connectivity.FailureDNSAssignment, connectivity.FailureDNSUnsupported, context.DeadlineExceeded:
		return true
	}
	return false
}

func (d *connectionDriver) rebuildMap(ctx context.Context, native nativeConnectionSession, m connectivity.Map) error {
	receipt, err := d.verifier.Clock.Sample()
	if err != nil {
		return err
	}
	budget, err := connectivity.NewOperationBudget(d.verifier.Clock, d.profile, d.generation, receipt, d.factory.config.ApplyTimeout)
	if err != nil {
		return err
	}
	ctx = connectivity.WithOperationBudget(ctx, budget)
	err = d.restoreStreamMap(ctx, native, m)
	if err != nil {
		return err
	}
	// The replacement may bind a different socket. Confirm the endpoint
	// under the same map-apply and credential handoff fence before readiness.
	if err = d.announce(ctx, renewEndpoint, native); err != nil {
		d.endpointUnconfirmed.Store(true)
		d.reportNativeFailure("endpoint_refresh", err)
		if errors.Is(err, connectivity.ErrUnavailable) || errors.Is(err, connectivity.ErrEndpointUncertain) {
			return connectivity.FailureApply
		}
		return err
	}
	d.endpointUnconfirmed.Store(false)
	if err = native.CheckReady(ctx); err != nil {
		return err
	}
	return budget.Complete()
}

func (d *connectionDriver) applyMaps(initial context.Context, restore bool, native nativeConnectionSession) error {
	network, err := d.monitorNetwork()
	if err != nil {
		native.RevokeSource()
		return nativeConnectionFailure(err, connectivity.FailurePath)
	}
	defer network.stop(d)
	renew := time.NewTicker(d.factory.config.RenewalInterval)
	defer renew.Stop()
	probe := time.NewTicker(d.factory.config.ProbeInterval)
	defer probe.Stop()
	// Only one announcement owns the frozen request at a time. While it is
	// in flight the ticker and advertisement signal retain pending work.
	var refreshAgain bool
	var refreshDone chan error
	var cancelRefresh context.CancelFunc
	startRefresh := func(mode endpointAnnouncementMode) {
		ctx, cancel := context.WithCancel(d.lifetime)
		cancelRefresh = cancel
		refreshDone = make(chan error, 1)
		go func(owner nativeConnectionSession, done chan<- error) {
			done <- d.refreshEndpoint(ctx, owner, mode)
		}(native, refreshDone)
	}
	stopRefresh := func() {
		if refreshDone != nil {
			cancelRefresh()
			<-refreshDone
			refreshDone = nil
		}
	}
	defer stopRefresh()
	started := false
	var appliedDNSMap connectivity.Map
	dnsPathLost := false
	needsReplacement := false
	replaceNative := func() bool {
		steps := diagnostics.Start(d.lifetime, "map.replace_session", "replace", "generation", d.generation)
		next, err := d.replaceMapSession(native)
		steps.End(err)
		needsReplacement = err != nil
		if err != nil {
			d.reportNativeFailure("cleanup_map_session", err)
			return false
		}
		native = next
		return true
	}
	waitingForReady := initial.Done()
	for {
		var changes <-chan struct{}
		var retryNetwork <-chan time.Time
		if started && waitingForReady == nil {
			changes = network.wake
			if network.retry != nil {
				retryNetwork = network.retry.C
			}
		}
		var renewal <-chan time.Time
		var advertisements <-chan struct{}
		if started && waitingForReady == nil && refreshDone == nil {
			renewal = renew.C
			advertisements = native.AdvertisementSignal()
		}
		select {
		case <-waitingForReady:
			return initial.Err()
		case failure := <-network.failed:
			native.RevokeSource()
			d.event("network.watch", "failed", failure)
			return nativeConnectionFailure(failure, connectivity.FailurePath)
		case <-retryNetwork:
			network.signal(false)
		case <-changes:
			if err := network.reconcile(d, native); err != nil {
				return err
			}
		case <-d.lifetime.Done():
			return d.lifetime.Err()
		case err := <-d.fatal:
			d.invalidateTransportHints()
			return err
		case frame := <-d.frames:
			if frame.ctx != nil && frame.ctx.Err() != nil {
				d.event("map.queue", "expired", frame.ctx.Err(), "sequence", frame.sequence)
				continue
			}
			if frame.value.CandidateSerial() != 0 {
				if started {
					err := native.Refresh(d.factory.diagnostics.Context(frame.ctx), frame.value)
					if err != nil {
						d.reportNativeFailure("apply_pair_candidates", err)
						return err
					}
				}
				continue
			}
			if frame.err == nil && needsReplacement && !replaceNative() {
				continue
			}
			if frame.err == nil && frame.owner != nil && frame.owner != native {
				// An already queued map can cross a local rebuild. Only the
				// latest admitted snapshot may open the replacement's gate.
				d.mu.Lock()
				current := frame.sequence == d.mapSequence && !d.sourceFailed
				if current {
					frame.epoch = native.MapEpoch(frame.value)
				}
				d.mu.Unlock()
				if !current {
					d.event("map.queue", "stale_owner", nil, "sequence", frame.sequence)
					continue
				}
			}
			parent := d.lifetime
			if waitingForReady != nil {
				parent = initial
			}
			var ctx context.Context
			var cancel context.CancelFunc
			if !started && frame.err == nil && waitingForReady != nil {
				ctx, cancel = context.WithCancel(parent)
			} else {
				ctx, cancel = context.WithTimeout(parent, d.factory.config.ApplyTimeout)
			}
			ctx = dataplane.WithSourceEpoch(d.factory.diagnostics.Context(ctx), frame.epoch)
			if frame.err != nil {
				var err error
				if started {
					steps := diagnostics.Start(ctx, "map.offline", "apply", "generation", d.generation)
					err = native.Offline(ctx)
					steps.End(err)
				}
				cancel()
				if err != nil {
					d.reportNativeFailure("apply_offline", err)
					return nativeConnectionFailure(err, connectivity.FailureApply)
				}
				continue
			}
			var err error
			// An authenticated refresh already admitted under this epoch may
			// finish during a recoverable read interruption. Its apply deadline,
			// owner cancellation and source fences still apply.
			stop := context.AfterFunc(frame.ctx, func() {
				cause := context.Cause(frame.ctx)
				if !errors.Is(cause, connectivity.ErrStreamInterrupted) && !transientMapError(cause) {
					cancel()
				}
			})
			if !started && waitingForReady == nil {
				err = d.rebuildMap(ctx, native, frame.value)
			} else if !started {
				if restore && d.recovering.Load() {
					err = d.restoreStreamMap(ctx, native, frame.value)
				} else if restore {
					err = native.Restore(ctx, frame.value)
				} else {
					err = native.Start(ctx, frame.value)
				}
			} else {
				err = native.Refresh(ctx, frame.value)
			}
			stop()
			cancel()
			if err != nil && (!started || !errors.Is(err, connectivity.ErrReplay)) {
				d.observeDNS(native, frame.value, err)
				if recoverMapApplication(err) && (waitingForReady == nil || initial.Err() == nil) && d.lifetime.Err() == nil {
					d.reportNativeFailure("apply_refresh", err)
					d.recovering.Store(true)
					native.RevokeSource()
					stopRefresh()
					started = false
					replaceNative()
					continue
				}
				d.reportNativeFailure("apply_map", err)
				return nativeConnectionFailure(err, connectivity.FailureApply)
			}
			if !started {
				started = true
				if network.closeSource != nil {
					network.signal(false)
				}
				d.recovering.Store(false)
				if waitingForReady != nil {
					if err := d.announce(initial, renewEndpoint, native); err != nil {
						return atConnectionStage(err, connectivity.FailureEndpointAnnouncement)
					}
				}
			}
			if waitingForReady != nil {
				readyCtx := dataplane.WithSourceEpoch(d.factory.diagnostics.Context(initial), frame.epoch)
				steps := diagnostics.Start(readyCtx, "map.ready", "verify", "generation", d.generation)
				err := native.CheckReady(readyCtx)
				steps.End(err)
				if errors.Is(err, connectivity.ErrSourceChanged) {
					continue
				}
				if err != nil {
					d.observeDNS(native, frame.value, err)
					d.reportNativeFailure("check_map_ready", err)
					return nativeConnectionFailure(err, connectivity.FailureApply)
				}
				waitingForReady = nil
				select {
				case d.applied <- struct{}{}:
				default:
				}
			}
			if err == nil {
				d.observeDNS(native, frame.value, nil)
				appliedDNSMap = frame.value
				dnsPathLost = false
			}
		case <-d.redial:
			if started && waitingForReady == nil {
				d.invalidateUnderlay()
				if mover, ok := native.(interface{ UnderlayChanged() }); ok {
					mover.UnderlayChanged()
				}
				d.event("connection.underlay", "redial", nil)
				d.redialControl()
				// Do not interrupt an in-flight signed announcement. Its frozen
				// request must resolve before publishing the latest endpoint.
				renew.Reset(d.factory.config.RenewalInterval)
				if refreshDone == nil {
					startRefresh(renewEndpoint)
				} else {
					refreshAgain = true
				}
			}
		case <-renewal:
			startRefresh(renewEndpoint)
		case <-advertisements:
			startRefresh(publishChangedEndpoint)
		case err := <-refreshDone:
			cancelRefresh()
			refreshDone = nil
			if err != nil {
				return err
			}
			if refreshAgain {
				refreshAgain = false
				startRefresh(renewEndpoint)
			}
		case <-probe.C:
			if started && waitingForReady == nil {
				ctx, cancel := context.WithTimeout(d.lifetime, d.factory.config.WriteBudget)
				err := native.ProbePaths(ctx)
				cancel()
				if probe, ok := native.(interface {
					CheckDNSFilterPath(context.Context, connectivity.Map) error
				}); ok && err == nil && !appliedDNSMap.DNSFilterSource().Until.IsZero() {
					check, finish := context.WithTimeout(d.lifetime, d.factory.config.WriteBudget)
					steps := diagnostics.Start(check, "dns.filter_path", "verify", "generation", d.generation)
					pathErr := probe.CheckDNSFilterPath(check, appliedDNSMap)
					steps.End(pathErr)
					finish()
					lost := pathErr != nil
					if !errors.Is(pathErr, connectivity.ErrSourceChanged) && dnsPathLost != lost {
						if lost {
							d.event("dns.filter_path", "lost", pathErr)
							pathErr = errors.Join(connectivity.ErrDNSUnsupported, pathErr)
						} else {
							d.event("dns.filter_path", "recovered", nil)
						}
						d.observeDNS(native, appliedDNSMap, pathErr)
						dnsPathLost = lost
					}
				}
				if errors.Is(err, context.DeadlineExceeded) && d.lifetime.Err() == nil {
					d.event("connection.probe", "deferred", err)
					// Unknown on this tick; signed lease/packet guards remain strict.
					continue
				}
				if err != nil && !errors.Is(err, dataplane.ErrNoAuthority) {
					return nativeConnectionFailure(err, connectivity.FailurePath)
				}
			}
		}
	}
}

// Endpoint requests never race a credential-head transition. A parked renewal
// must not stall native map apply/probe; the next timer uses the latest state.
func (d *connectionDriver) refreshEndpoint(ctx context.Context, native nativeConnectionSession, mode endpointAnnouncementMode) error {
	err := d.announce(ctx, mode, native)
	switch {
	case err == nil:
		d.endpointUnconfirmed.Store(false)
	case errors.Is(err, errUnderlayPending), errors.Is(err, dataplane.ErrTransportCapacity), errors.Is(err, context.DeadlineExceeded), errors.Is(err, connectivity.ErrEndpointUncertain), errors.Is(err, connectivity.ErrUnavailable):
		d.endpointUnconfirmed.Store(true)
		d.reportNativeFailure("endpoint_refresh", err)
	default:
		return atConnectionStage(err, connectivity.FailureEndpointAnnouncement)
	}
	return nil
}

// Between the old route disappearing and DHCP completing, there may be
// no local address. Retain protection and retry only the announcement.
var errUnderlayPending = errors.New("underlay address unavailable")

type endpointAnnouncementMode uint8

const (
	renewEndpoint endpointAnnouncementMode = iota
	publishChangedEndpoint
	withdrawEndpoint
)

func (d *connectionDriver) announce(ctx context.Context, mode endpointAnnouncementMode, native nativeConnectionSession) (retErr error) {
	stage := "renew"
	switch mode {
	case publishChangedEndpoint:
		stage = "publish_change"
	case withdrawEndpoint:
		stage = "withdraw"
	}
	steps := diagnostics.Start(d.factory.diagnostics.Context(ctx), "endpoint.announce", stage, "generation", d.generation)
	defer func() { steps.End(retErr) }()
	online := mode != withdrawEndpoint
	want := state.IntentDisconnected
	status := "offline"
	if online {
		want = state.IntentConnected
		status = "online"
	}
	endpoint := d.factory.config.Endpoint
	if online && d.factory.endpoint != nil {
		var err error
		endpoint, err = d.underlayEndpoint()
		if err != nil {
			return errors.Join(connectivity.FailurePath, errUnderlayPending)
		}
	}
	var sources state.EndpointSources
	var desired *coordinator.TransportAdvertisement
	if online {
		steps.Next("advertisement")
		ad, err := native.TransportAdvertisement(endpoint.Addr(), &sources)
		if errors.Is(err, dataplane.ErrTransportCapacity) {
			return err
		}
		if err != nil {
			return nativeConnectionFailure(err, connectivity.FailurePath)
		}
		desired = &ad
	}
	// At most one frozen recovery and one explicit current announcement. An
	// uncertain response is never retried here, nor does recovery renew a lease.
	for range 2 {
		if err := announcementContext(ctx); err != nil {
			return err
		}
		if online {
			port, err := native.BoundPort()
			if err != nil {
				d.reportNativeFailure("apply_listen_port", err)
				return nativeConnectionFailure(err, connectivity.FailureApply)
			}
			if port == 0 || d.factory.config.ListenPort != 0 && port != d.factory.config.ListenPort {
				d.reportNativeFailure("apply_listen_port", connectivity.FailureApply)
				return connectivity.FailureApply
			}
			endpoint = netip.AddrPortFrom(endpoint.Addr(), port)
		}
		read, cancelRead := context.WithTimeout(ctx, d.factory.config.WriteBudget)
		value, p, err := d.profileAt(read)
		cancelRead()
		if err != nil {
			return err
		}
		clearConnectionKeys(value)
		if p.Connection.Intent != want || p.Attempt == nil {
			return state.ErrStale
		}
		request := p.Connection.EndpointRequest
		var prefixes []string
		if online {
			prefixes, err = advertisedPrefixes(p.Attempt.AttemptID)
			if err != nil {
				return err
			}
		}
		matchesPrefixes := true
		if request != nil && request.IntentGeneration == d.generation {
			frozen, err := coordinator.DecodeUpdateNodeEndpointRequest(request.Request, len(request.Request))
			if err != nil {
				return state.ErrStale
			}
			matchesPrefixes = slices.Equal(frozen.AdvertisedCIDRs, prefixes)
		}
		endpointGeneration := p.Connection.EndpointGeneration
		current := coordinator.UpdateNodeEndpointRequest{Endpoint: endpoint.String(), Generation: endpointGeneration, TTL: d.factory.config.EndpointTTL.String(), Status: status, Transport: desired, AdvertisedCIDRs: prefixes}
		if mode == publishChangedEndpoint && matchesPrefixes && request != nil && request.IntentGeneration == d.generation && request.Receipt != nil &&
			request.Receipt.ExpiresAt.After(d.factory.config.Verifier.Now()) && coordinator.ValidateEndpointReceipt(current, *request.Receipt, p.Attempt.NodeID, p.Attempt.NetworkID) == nil {
			return nil
		}
		if request == nil || request.IntentGeneration != d.generation || request.Receipt != nil {
			if endpointGeneration == ^uint64(0) {
				return state.ErrStale
			}
			endpointGeneration++
			matchesPrefixes = true
			current.Generation = endpointGeneration
			if online {
				current.ClientVersion = d.factory.config.ClientVersion
				current.Posture = collectNodePosture(d.factory.config.Verifier.Now().UTC())
				if current.Posture != nil && request != nil && request.Receipt != nil && request.Receipt.NodeID == p.Attempt.NodeID && request.Receipt.NetworkID == p.Attempt.NetworkID {
					current.Posture.Processes = measureProcesses(request.Receipt.ProcessProbes, scanProcesses)
					attachCertificateProof(&current, request.Receipt, p.Attempt.AttemptID)
				}
			}
			write, cancelWrite := context.WithTimeout(ctx, d.factory.config.WriteBudget)
			steps.Next("prepare_endpoint")
			err := connectivity.PrepareEndpoint(write, d.factory.store, d.profile, d.generation, current, sources)
			cancelWrite()
			if err != nil {
				return err
			}
		}
		if err := announcementContext(ctx); err != nil {
			return err
		}
		verifier := d.factory.config.Verifier
		if online {
			verifier = d.verifier
		}
		steps.Next("publish_endpoint")
		receipt, err := connectivity.SendEndpoint(ctx, d.factory.config.WriteBudget, d.factory.store, d.factory.transport, verifier, d.profile, d.generation, endpointGeneration)
		if err != nil {
			return err
		}
		if err := announcementContext(ctx); err != nil {
			return err
		}
		if !online || matchesPrefixes && receipt.Online && receipt.Endpoint == endpoint.String() && receipt.ExpiresAt.After(d.factory.config.Verifier.Now()) && coordinator.ValidateEndpointReceipt(current, receipt, p.Attempt.NodeID, p.Attempt.NetworkID) == nil {
			return nil
		}
	}
	return errEndpointReceiptNotCurrent
}

// Declarations belong to one enrollment and expire with its endpoint lease.
// Switching profiles or re-enrolling must not transfer a subnet declaration.
func advertisedPrefixes(attempt string) ([]string, error) {
	if attempt == "" {
		return nil, nil
	}
	raw := os.Getenv("ENDLESSNET_CLIENT_ADVERTISED_CIDRS_" + strings.ToUpper(strings.ReplaceAll(attempt, "-", "")))
	if raw == "" {
		return nil, nil
	}
	prefixes := strings.Split(raw, ",")
	if coordinator.ValidateAdvertisedCIDRs(prefixes, true) != nil {
		return nil, connectivity.ErrConfig
	}
	slices.Sort(prefixes)
	return prefixes, nil
}

func announcementContext(ctx context.Context) error {
	if ctx == nil {
		return ErrConnectionWorker
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Initial Connect/Restore carries the accepted suspend-inclusive budget.
	// Individual state accesses and the endpoint RPC have separate limits.
	if budget, err := connectivity.OperationFromContext(ctx); err == nil {
		return budget.Check()
	}
	return nil
}

func (d *connectionDriver) Disconnect(ctx context.Context) (retErr error) {
	if ctx == nil {
		return ErrConnectionWorker
	}
	if _, bounded := ctx.Deadline(); !bounded {
		return ErrConnectionWorker
	}
	ctx = d.factory.diagnostics.Context(ctx)
	steps := diagnostics.Start(ctx, "connection.disconnect", "cancel", "generation", d.generation)
	defer func() { steps.End(retErr) }()
	d.cancel()
	d.mu.Lock()
	native, done := d.native, d.done
	d.mu.Unlock()
	if native != nil {
		steps.Next("stop_session")
		if err := native.Stop(ctx); err != nil {
			return d.classifyCleanup(err)
		}
	}
	if done != nil {
		steps.Next("wait_for_workers")
		select {
		case <-done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	steps.Next("cleanup")
	if err := d.factory.cleanup(ctx, d.profile); err != nil {
		return d.classifyCleanup(err)
	}
	// Cleanup of an old generation never publishes against the newer intent.
	value, p, err := d.profileAt(ctx)
	if err != nil {
		if errors.Is(err, state.ErrStale) {
			return nil
		}
		return err
	}
	if d.revokedMap.Load() && d.factory.transport != nil {
		if reader, ok := native.(connectivity.DirectStopReader); ok {
			// Journal the native readback before the delivery worker contacts
			// the control plane. An unreachable server cannot delay teardown.
			deadline, _ := ctx.Deadline()
			budget := min(d.factory.config.WriteBudget, time.Until(deadline)/2)
			reportCtx, cancel := context.WithTimeout(ctx, budget)
			var journalErr error
			if observation, err := connectivity.CaptureDirectStop(reportCtx, p, d.verifier, reader); err == nil {
				journalErr = changeDirectStop(reportCtx, d.factory.store, p.ID, p.Connection.DirectStop, observation)
				diagnostics.Report(ctx, "direct_stop.persist", journalErr)
			} else {
				diagnostics.Report(ctx, "direct_stop.capture", err)
			}
			cancel()
			if journalErr != nil && !errors.Is(journalErr, state.ErrStale) {
				clearConnectionKeys(value)
				return d.classifyCleanup(journalErr)
			}
		}
	}
	disconnected := p.Connection.Intent == state.IntentDisconnected
	clearConnectionKeys(value)
	if disconnected {
		// This ACK is discovery only. Local teardown success does not depend on
		// control-plane availability; the frozen pending request remains visible.
		steps.Next("withdraw_endpoint")
		withdrawErr := d.announce(ctx, withdrawEndpoint, native)
		steps.End(withdrawErr)
		diagnostics.Report(ctx, "endpoint.withdraw", withdrawErr)
	}
	return ctx.Err()
}

func (d *connectionDriver) classifyCleanup(err error) error {
	if classify := d.factory.config.ClassifyCleanup; classify != nil {
		return classify(err)
	}
	return nativeConnectionFailure(err, connectivity.FailureCleanup)
}

func (d *connectionDriver) reportNativeFailure(stage string, err error) {
	if report := d.factory.config.ReportFailure; report != nil {
		report(d.generation, stage, err)
	}
}
