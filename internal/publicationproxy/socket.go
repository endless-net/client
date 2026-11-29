package publicationproxy

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	api "github.com/endless-net/management/api/v1"
	"github.com/google/uuid"
)

type socketRoutes interface {
	ResolveSocket(string, *api.PublicationSocket, *api.PublicationPeer) (connectivity.PublicationTarget, error)
	AdvanceProbe(string, connectivity.PublicationTarget) bool
	ProbeSocket(string, *api.PublicationSocket) (connectivity.PublicationTarget, error)
	SocketEventScope(string, *api.PublicationSocket) *api.IngestPublicationEventRequest
}

type socketListener struct {
	udpReply *atomic.Pointer[connectivity.PublicationTarget]
	done     chan struct{}
	cancel   context.CancelFunc
}

// The control loop owns the listener set and joins all workers before installing a new lease.
type socketListeners struct {
	routes   socketRoutes
	bindUDP  func(context.Context, uint16) ([]packetListener, error)
	bindTCP  func(context.Context, uint16) (net.Listener, error)
	dial     func(context.Context, string, netip.AddrPort) (net.Conn, error)
	identity func(net.Conn) *api.PublicationPeer
	report   func(context.Context, *api.IngestPublicationEventRequest) error
	active   map[string]socketListener
}

func (s *socketListeners) stop() {
	for _, l := range s.active {
		l.cancel()
	}
	for _, l := range s.active {
		<-l.done
	}
	clear(s.active)
}

func (s *socketListeners) listening(host string) bool {
	l, ok := s.active[host]
	if !ok {
		return false
	}
	select {
	case <-l.done:
		return false
	default:
		return true
	}
}

func (s *socketListeners) sync(ctx context.Context, lease *api.GetPublicationRoutesResponse) {
	if s.active == nil {
		s.active = make(map[string]socketListener)
	}
	for _, route := range lease.Routes {
		socket := route.Socket
		if socket == nil || s.listening(route.Hostname) {
			continue
		}
		until := lease.ValidUntil.AsTime()
		if domain := route.DomainValidUntil.AsTime(); domain.Before(until) {
			until = domain
		}
		if !time.Now().Before(until) {
			continue
		}
		run, cancel := context.WithDeadline(ctx, until)
		var serve func()
		l := socketListener{done: make(chan struct{}), cancel: cancel}
		if socket.Protocol == api.PublicationSocketProtocol_PUBLICATION_SOCKET_PROTOCOL_UDP {
			endpoints, err := s.bindUDP(run, uint16(socket.ListenPort))
			if err != nil {
				cancel()
				continue
			}
			l.udpReply = new(atomic.Pointer[connectivity.PublicationTarget])
			serve = func() {
				var group sync.WaitGroup
				for _, endpoint := range endpoints {
					group.Go(func() { defer cancel(); s.serveUDP(run, route, endpoint, l.udpReply) })
				}
				group.Wait()
			}
		} else {
			listener, err := s.bindTCP(run, uint16(socket.ListenPort))
			if err != nil {
				cancel()
				continue
			}
			serve = func() { s.acceptTCP(run, listener, route) }
		}
		s.active[route.Hostname] = l
		go func() { defer close(l.done); defer cancel(); serve() }()
	}
}

func (s *socketListeners) acceptTCP(ctx context.Context, l net.Listener, r *api.PublicationRoute) {
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	defer func() { _ = l.Close() }()
	var workers sync.WaitGroup
	run, cancel := context.WithCancel(ctx)
	defer workers.Wait()
	defer cancel()
	slots := make(chan struct{}, 128)
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		select {
		case slots <- struct{}{}:
			workers.Go(func() { defer func() { <-slots }(); s.forwardTCP(run, r, c) })
		default:
			_ = c.Close()
		}
	}
}

func (s *socketListeners) probe(ctx context.Context, r *api.PublicationRoute) bool {
	if !s.listening(r.Hostname) {
		return false
	}
	target, err := s.routes.ProbeSocket(r.Hostname, r.Socket)
	if err != nil {
		return false
	}
	if reply := s.active[r.Hostname].udpReply; reply != nil {
		last := reply.Load()
		return last != nil && *last == target
	}
	seen := map[netip.AddrPort]bool{}
	for !seen[target.Address] && ctx.Err() == nil {
		seen[target.Address] = true
		resolve := func(host string) (connectivity.PublicationTarget, error) { return s.routes.ProbeSocket(host, r.Socket) }
		dial := func(ctx context.Context, dst netip.AddrPort) (net.Conn, error) { return s.dial(ctx, "tcp", dst) }
		if probeBackend(ctx, r.Hostname, resolve, dial) {
			return true
		}
		if !s.routes.AdvanceProbe(r.Hostname, target) {
			return false
		}
		target, err = resolve(r.Hostname)
		if err != nil {
			return false
		}
	}
	return false
}

func (s *socketListeners) event(ctx context.Context, req *api.IngestPublicationEventRequest, outcome api.PublicationRequestOutcome, peer string) {
	if req == nil || s.report == nil {
		return
	}
	req.Event.EventId = uuid.NewString()
	req.Event.Outcome = outcome
	if peer != "" {
		req.Event.TargetNodeId = &peer
	}
	send, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if err := s.report(send, req); err != nil {
		slog.WarnContext(send, "publication event unacknowledged", "event_id", req.Event.EventId)
	}
}

func (s *socketListeners) forwardTCP(ctx context.Context, r *api.PublicationRoute, front net.Conn) {
	defer func() { _ = front.Close() }()
	source := s.identity(front)
	event := s.routes.SocketEventScope(r.Hostname, r.Socket)
	target, err := s.routes.ResolveSocket(r.Hostname, r.Socket, source)
	if err != nil {
		outcome := api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_ACCESS_DENIED
		if errors.Is(err, connectivity.ErrPublicationTarget) {
			outcome = api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_TARGET_UNAVAILABLE
		}
		s.event(ctx, event, outcome, "")
		return
	}
	run, cancel := context.WithDeadline(ctx, target.Until)
	defer cancel()
	stop := context.AfterFunc(target.Generation, cancel)
	defer stop()
	back, err := s.dial(run, "tcp", target.Address)
	if err != nil {
		s.event(run, event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_TARGET_UNAVAILABLE, target.Peer.NodeID)
		return
	}
	defer func() { _ = back.Close() }()
	current := func() bool {
		if run.Err() != nil || target.Generation.Err() != nil {
			return false
		}
		next, err := s.routes.ResolveSocket(r.Hostname, r.Socket, source)
		return err == nil && next == target
	}
	if !current() {
		return
	}
	interrupt := context.AfterFunc(run, func() { _ = back.Close(); _ = front.Close() })
	defer interrupt()
	s.event(run, event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_FORWARDED, target.Peer.NodeID)
	guarded := &publicationConn{Conn: back, current: current}
	upload := make(chan struct{})
	go func() {
		defer close(upload)
		_, err := io.Copy(guarded, front)
		if half, ok := back.(interface{ CloseWrite() error }); ok && err == nil {
			_ = half.CloseWrite()
		} else {
			cancel()
		}
	}()
	_, err = io.Copy(front, guarded)
	if half, ok := front.(interface{ CloseWrite() error }); ok && err == nil {
		_ = half.CloseWrite()
	} else {
		cancel()
		_ = front.Close()
	}
	<-upload
}
