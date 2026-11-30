package publicationproxy

import (
	"context"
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
	backend := s.openBackend(ctx, "udp", r, source)
	if backend == nil {
		return
	}
	defer backend.close()
	interrupt := context.AfterFunc(backend.ctx, func() { _ = backend.conn.Close() })
	defer interrupt()
	target := backend.target
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer backend.cancel()
		buffer := make([]byte, 65535)
		for backend.current() {
			n, err := backend.conn.Read(buffer)
			if err != nil || !backend.current() {
				return
			}
			reply.Store(&target)
			if _, err = front.WriteTo(buffer[:n], remote); err != nil {
				return
			}
		}
	}()
	defer func() { backend.cancel(); _ = backend.conn.Close(); <-done }()
	for {
		select {
		case <-backend.ctx.Done():
			return
		case packet := <-queue:
			if !backend.current() {
				return
			}
			if _, err := backend.conn.Write(packet); err != nil {
				s.event(backend.ctx, backend.event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_TARGET_UNAVAILABLE, backend.target.Peer.NodeID)
				return
			}
			if backend.event != nil {
				s.event(backend.ctx, backend.event, api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_FORWARDED, backend.target.Peer.NodeID)
				backend.event = nil
			}
			_ = backend.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		}
	}
}
