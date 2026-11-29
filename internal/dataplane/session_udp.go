package dataplane

import (
	"net/netip"
	"sync"
	"time"

	"github.com/tailscale/wireguard-go/conn"
)

// sessionUDP shares the primary bind with discovery. Only WireGuard owns its
// receive functions; a second reader would race the engine for its datagrams.
type sessionUDP struct {
	conn.Bind
	reportBinding       func(string)
	outcome             string
	channels            []*sessionChannel
	mappedSource        netip.Addr
	mu                  sync.Mutex
	port                uint16
	server              netip.AddrPort
	transaction         stunTransaction
	requested, observed time.Time
	public              netip.AddrPort
}

func (s *sessionUDP) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	receivers, actual, err := s.Bind.Open(port)
	if err != nil {
		return nil, 0, err
	}
	s.mu.Lock()
	s.port = actual
	s.mu.Unlock()
	for i, receive := range receivers {
		if receive == nil {
			continue
		}
		receivers[i] = func(slab []byte, packets []conn.ReceivedPacket) (int, error) {
			for {
				n, err := receive(slab, packets)
				if n < 0 || n > len(packets) {
					return 0, ErrPacketIO
				}
				kept := 0
				for _, p := range packets[:n] {
					if p.Endpoint == nil || p.Offset < 0 || p.Offset > len(slab) || p.Size < 0 || p.Size > len(slab)-p.Offset {
						return 0, ErrPacketIO
					}
					if s.acceptSTUN(p.Endpoint, p.Bytes(slab)) || s.deliverPeer(p.Endpoint, p.Bytes(slab)) {
						continue
					}
					packets[kept] = p
					kept++
				}
				if kept != 0 || n == 0 || err != nil {
					return kept, err
				}
			}
		}
	}
	return receivers, actual, nil
}

func (s *sessionUDP) Close() error {
	s.mu.Lock()
	for _, c := range s.channels {
		c.once.Do(func() { close(c.done) })
	}
	s.channels = nil
	s.port = 0
	s.resetDiscovery(netip.AddrPort{})
	s.mu.Unlock()
	return s.Bind.Close()
}

func (s *sessionUDP) resetDiscovery(server netip.AddrPort) {
	s.outcome = ""
	s.server = server
	s.mappedSource = netip.Addr{}
	s.public = netip.AddrPort{}
	s.transaction = stunTransaction{}
	s.requested, s.observed = time.Time{}, time.Time{}
}

func (s *sessionUDP) acceptSTUN(endpoint conn.Endpoint, packet []byte) bool {
	if len(packet) < 20 || packet[0] != 1 || packet[1] != 1 {
		return false
	}
	from, err := netip.ParseAddrPort(endpoint.DstToString())
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || from != s.server {
		return false
	}
	if s.port != 0 && s.transaction.server.IsValid() && time.Since(s.requested) < 3*time.Second {
		if mapped, ok := s.transaction.mapped(from, packet); ok {
			s.mappedSource = endpoint.SrcIP()
			s.public, s.observed, s.transaction = mapped, time.Now(), stunTransaction{}
			s.bindingOutcome("measured")
		}
	}
	return true
}

func (s *sessionUDP) discover(server netip.AddrPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if server != s.server {
		s.resetDiscovery(server)
	}
	if s.transaction.server.IsValid() && time.Since(s.requested) >= 3*time.Second {
		s.transaction = stunTransaction{}
		s.bindingOutcome("timeout")
	}
	if !server.IsValid() || s.port == 0 || time.Since(s.requested) < 15*time.Second {
		return
	}
	s.requested = time.Now()
	ep, err := s.ParseEndpoint(server.String())
	if err != nil {
		s.bindingOutcome("prepare_failed")
		return
	}
	tx, request, err := newSTUNTransaction(server)
	if err != nil {
		s.bindingOutcome("prepare_failed")
		return
	}
	s.transaction, s.requested = tx, time.Now()
	if err := s.Send([][]byte{request[:]}, ep, 0); err != nil {
		s.transaction = stunTransaction{}
		s.bindingOutcome("send_failed")
	}
}

func (s *sessionUDP) bindingOutcome(outcome string) {
	if s.outcome != outcome {
		s.outcome = outcome
		if s.reportBinding != nil {
			s.reportBinding(outcome)
		}
	}
}

func (s *sessionUDP) mapping() netip.AddrPort {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.observed) >= 30*time.Second {
		return netip.AddrPort{}
	}
	return s.public
}

// Interface changes invalidate outstanding replies even when the STUN server
// address and the session port stay the same.
func (s *sessionUDP) networkChanged() {
	s.mu.Lock()
	s.resetDiscovery(s.server)
	s.mu.Unlock()
}
