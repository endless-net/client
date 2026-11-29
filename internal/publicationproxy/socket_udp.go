package publicationproxy

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	api "github.com/endless-net/management/api/v1"
)

// Each bound address has its own session table. Only the overlay address
// receives an identity resolver tied to its verified peer map.
type packetListener struct {
	net.PacketConn
	peer func(net.Addr) *api.PublicationPeer
}

func (s *socketListeners) serveUDP(parent context.Context, r *api.PublicationRoute, l packetListener, reply *atomic.Pointer[connectivity.PublicationTarget]) {
	run, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(run, func() { _ = l.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	defer func() { _ = l.Close() }()
	var mu sync.Mutex
	sessions := make(map[string]chan []byte)
	buffer := make([]byte, 65535)
	for {
		n, remote, err := l.ReadFrom(buffer)
		if err != nil {
			return
		}
		var source *api.PublicationPeer
		if l.peer != nil {
			source = l.peer(remote)
			if source == nil {
				continue
			}
		}
		key := remote.String()
		mu.Lock()
		queue := sessions[key]
		if queue == nil && len(sessions) < 128 {
			queue = make(chan []byte, 8)
			sessions[key] = queue
			wg.Go(func() {
				defer func() { mu.Lock(); delete(sessions, key); mu.Unlock() }()
				s.forwardUDP(run, r, l.PacketConn, remote, source, queue, reply)
			})
		}
		if queue != nil && len(queue) < cap(queue) {
			packet := make([]byte, n)
			copy(packet, buffer[:n])
			queue <- packet
		}
		mu.Unlock()
	}
}

func (s *socketListeners) forwardUDP(ctx context.Context, r *api.PublicationRoute, front net.PacketConn, remote net.Addr, source *api.PublicationPeer, queue <-chan []byte, reply *atomic.Pointer[connectivity.PublicationTarget]) {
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
	backend, err := s.dial(run, "udp", target.Address)
	if err != nil {
		s.event(run, event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_TARGET_UNAVAILABLE, target.Peer.NodeID)
		return
	}
	defer func() { _ = backend.Close() }()
	current := func() bool {
		if run.Err() != nil || target.Generation.Err() != nil {
			return false
		}
		next, err := s.routes.ResolveSocket(r.Hostname, r.Socket, source)
		return err == nil && next == target
	}
	interrupt := context.AfterFunc(run, func() { _ = backend.Close() })
	defer interrupt()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer cancel()
		buffer := make([]byte, 65535)
		for current() {
			n, err := backend.Read(buffer)
			if err != nil || !current() {
				return
			}
			reply.Store(&target)
			if _, err = front.WriteTo(buffer[:n], remote); err != nil {
				return
			}
		}
	}()
	defer func() { cancel(); _ = backend.Close(); <-done }()
	for {
		select {
		case <-run.Done():
			return
		case packet := <-queue:
			if !current() {
				return
			}
			if _, err := backend.Write(packet); err != nil {
				s.event(run, event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_TARGET_UNAVAILABLE, target.Peer.NodeID)
				return
			}
			if event != nil {
				s.event(run, event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_FORWARDED, target.Peer.NodeID)
				event = nil
			}
			_ = backend.SetReadDeadline(time.Now().Add(30 * time.Second))
		}
	}
}
