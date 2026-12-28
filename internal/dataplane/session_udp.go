package dataplane

import (
	"errors"
	"log/slog"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/tunnel-go/wireguard/conn"
)

// sessionUDP shares the primary bind with discovery. Only WireGuard owns its
// receive functions; a second reader would race the engine for its datagrams.
type sessionUDP struct {
	conn.Bind
	logger        *slog.Logger
	reportBinding func(string)
	sweeps        map[string]*pairSweep
	channels      []*sessionChannel
	mu            sync.Mutex
	port          uint16
	preferredPort uint16
	discoveries   map[netip.AddrPort]*stunObservation
	stunDNS       stunResolver
}

type stunObservation struct {
	expiryReported      bool
	outcome             string
	mappedSource        netip.Addr
	transaction         stunTransaction
	requested, observed time.Time
	public              netip.AddrPort
}

const (
	stunMappingTTL = 30 * time.Second
	stunRefresh    = stunMappingTTL / 2
)

var errUDPPortUnavailable = errors.New("UDP listen port unavailable")

func preferredSessionPort(profile state.Profile, random bool) uint16 {
	if random {
		return 0
	}
	return profile.LastDirectUDPBind.Port
}

func (o *stunObservation) fresh(now time.Time) bool {
	return o.public.IsValid() && now.Sub(o.observed) < stunMappingTTL
}

func (s *sessionUDP) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	requested := port
	if requested == 0 {
		requested = s.preferredPort
	}
	receivers, actual, err := s.Bind.Open(requested)
	if port == 0 && requested != 0 && errors.Is(err, errUDPPortUnavailable) {
		receivers, actual, err = s.Bind.Open(0)
		requested = 0
	}
	if err != nil {
		return nil, 0, err
	}
	if requested != 0 && actual != requested {
		return nil, 0, errors.Join(ErrEngine, s.Bind.Close())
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
	for _, sweep := range s.sweeps {
		sweep.cycle.cancel()
	}
	clear(s.sweeps)
	s.clearMappings("session_closed")
	s.port = 0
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
			source := endpoint.SrcIP()
			if s.logger != nil && (o.public != mapped || source != o.mappedSource || !o.fresh(time.Now()) || o.expiryReported) {
				s.logger.Info("client.transport.stun_mapping_observed", "stun_server", from.String(),
					"socket_port", s.port, "local_source", source.String(), "mapped_endpoint", mapped.String(),
					"previous_mapping", o.public.String(), "previous_fresh", o.fresh(time.Now()))
			}
			o.expiryReported = false
			o.mappedSource = source
			o.public, o.observed, o.transaction = mapped, time.Now(), stunTransaction{}
			s.bindingOutcome(o, "measured")
		}
	}
	return true
}

func (s *sessionUDP) discover(servers ...netip.AddrPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.discoverLocked(servers)
}

func (s *sessionUDP) discoverLocked(servers []netip.AddrPort) {
	for addr := range s.discoveries {
		if !slices.Contains(servers, addr) {
			s.logMappingRemoved(addr, s.discoveries[addr], "server_removed")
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
		if time.Since(o.requested) < stunRefresh {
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
	for server, o := range s.discoveries {
		if o.fresh(now) {
			mapped = append(mapped, o.public)
		} else if o.public.IsValid() && !o.expiryReported {
			s.logMappingRemoved(server, o, "expired")
			o.expiryReported = true
		}
	}
	slices.SortFunc(mapped, netip.AddrPort.Compare)
	return slices.Compact(mapped)
}

// Inventories contain only local underlay addresses (and their indices on Windows).
func (s *sessionUDP) networkChanged(previous, current any) {
	s.mu.Lock()
	if s.logger != nil {
		s.logger.Info("client.transport.local_interfaces_changed", "previous_interfaces", previous, "current_interfaces", current, "socket_port", s.port)
	}
	s.clearMappings("network_changed")
	s.mu.Unlock()
}

// Called with s.mu held. One server losing its observation need not remove a
// candidate still observed by another STUN server.
func (s *sessionUDP) clearMappings(reason string) {
	s.stunDNS.clear()
	for server, o := range s.discoveries {
		s.logMappingRemoved(server, o, reason)
	}
	clear(s.discoveries)
}

func (s *sessionUDP) logMappingRemoved(server netip.AddrPort, o *stunObservation, reason string) {
	if s.logger != nil && o.public.IsValid() && !o.expiryReported {
		s.logger.Info("client.transport.stun_mapping_removed", "reason", reason,
			"stun_server", server.String(), "mapped_endpoint", o.public.String(),
			"local_source", o.mappedSource.String(), "socket_port", s.port, "last_observed_at", o.observed)
	}
}
