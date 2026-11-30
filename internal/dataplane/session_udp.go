package dataplane

import (
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/tailscale/wireguard-go/conn"
)

// sessionUDP shares the primary bind with discovery. Only WireGuard owns its
// receive functions; a second reader would race the engine for its datagrams.
type sessionUDP struct {
	conn.Bind
	reportBinding func(string)
	channels      []*sessionChannel
	mu            sync.Mutex
	port          uint16
	discoveries   map[netip.AddrPort]*stunObservation
}

type stunObservation struct {
	outcome             string
	mappedSource        netip.Addr
	transaction         stunTransaction
	requested, observed time.Time
	public              netip.AddrPort
}

const stunMappingTTL = 30 * time.Second

func (o *stunObservation) fresh(now time.Time) bool {
	return o.public.IsValid() && now.Sub(o.observed) < stunMappingTTL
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
	clear(s.discoveries)
	s.mu.Unlock()
	return s.Bind.Close()
}

func (s *sessionUDP) acceptSTUN(endpoint conn.Endpoint, packet []byte) bool {
	if len(packet) < 20 || packet[0] != 1 || packet[1] != 1 {
		return false
	}
	from, err := netip.ParseAddrPort(endpoint.DstToString())
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.discoveries[from]
	if err != nil || o == nil {
		return false
	}
	// A peer may share an endpoint with a discovery server. Authenticated
	// peer checks are dispatched to the per-candidate transaction instead.
	if parsePeerBinding(packet) != nil {
		return false
	}
	if s.port != 0 && o.transaction.server.IsValid() && time.Since(o.requested) < 3*time.Second {
		if mapped, ok := o.transaction.mapped(from, packet); ok {
			o.mappedSource = endpoint.SrcIP()
			o.public, o.observed, o.transaction = mapped, time.Now(), stunTransaction{}
			s.bindingOutcome(o, "measured")
		}
	}
	return true
}

func (s *sessionUDP) discover(servers ...netip.AddrPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for addr := range s.discoveries {
		if !slices.Contains(servers, addr) {
			delete(s.discoveries, addr)
		}
	}
	if s.port == 0 {
		return
	}
	if s.discoveries == nil {
		s.discoveries = make(map[netip.AddrPort]*stunObservation)
	}
	for _, server := range servers {
		if !server.IsValid() {
			continue
		}
		o := s.discoveries[server]
		if o == nil {
			o = &stunObservation{}
			s.discoveries[server] = o
		}
		if o.transaction.server.IsValid() && time.Since(o.requested) >= 3*time.Second {
			o.transaction = stunTransaction{}
			s.bindingOutcome(o, "timeout")
		}
		if time.Since(o.requested) < 15*time.Second {
			continue
		}
		o.requested = time.Now()
		ep, err := s.ParseEndpoint(server.String())
		if err != nil {
			s.bindingOutcome(o, "prepare_failed")
			continue
		}
		tx, request, err := newSTUNTransaction(server)
		if err != nil {
			s.bindingOutcome(o, "prepare_failed")
			continue
		}
		o.transaction, o.requested = tx, time.Now()
		if err := s.Send([][]byte{request[:]}, ep, 0); err != nil {
			o.transaction = stunTransaction{}
			s.bindingOutcome(o, "send_failed")
		}
	}
}

func (s *sessionUDP) bindingOutcome(o *stunObservation, outcome string) {
	if o.outcome != outcome {
		o.outcome = outcome
		if s.reportBinding != nil {
			s.reportBinding(outcome)
		}
	}
}

func (s *sessionUDP) mappings() []netip.AddrPort {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	var mapped []netip.AddrPort
	for _, o := range s.discoveries {
		if o.fresh(now) {
			mapped = append(mapped, o.public)
		}
	}
	slices.SortFunc(mapped, netip.AddrPort.Compare)
	return slices.Compact(mapped)
}

func (s *sessionUDP) networkChanged() {
	s.mu.Lock()
	clear(s.discoveries)
	s.mu.Unlock()
}
