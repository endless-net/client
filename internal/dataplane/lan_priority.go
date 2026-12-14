package dataplane

import (
	"net/netip"
	"slices"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

const lanPriorityWindow = 500 * time.Millisecond

func lanEndpoint(raw string) bool {
	ep, err := netip.ParseAddrPort(raw)
	return err == nil && ep.Addr().Is4() && ep.Addr().IsPrivate() && ep.Port() != 0
}

func mixedLANOffers(offers []coordinator.TransportProfileOffer) bool {
	var lan, other bool
	for _, o := range offers {
		if !hasEndpointPair(o) {
			continue
		}
		lan = lan || slices.ContainsFunc(o.LocalEndpoints, lanEndpoint) && slices.ContainsFunc(o.PeerEndpoints, lanEndpoint)
		external := func(raw string) bool { return !lanEndpoint(raw) }
		other = other || slices.ContainsFunc(o.LocalEndpoints, external) || slices.ContainsFunc(o.PeerEndpoints, external)
		if lan && other {
			return true
		}
	}
	return false
}

// Use the original search clock. Neither a new sweep nor a map refresh buys time.
func (s *directSearch) waitForLAN() bool {
	if !s.mixedLAN {
		return false
	}
	remaining, err := s.parent.remaining()
	return err != nil || remaining > directSearchTimeout-lanPriorityWindow
}

// Keep signed ordinals and retain the other responses for fallback.
func (r *pairSweep) takeReady(lanOnly bool) (uint32, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, index := range r.ready {
		if lanOnly {
			a := r.a
			a.selectPair(index)
			if !lanEndpoint(a.localEndpoint) || !lanEndpoint(a.peerEndpoint) {
				continue
			}
		}
		r.ready = slices.Delete(r.ready, i, i+1)
		return index, true
	}
	return 0, false
}

func (g *transportSupervisor) canSeekLAN(p *supervisedRelay) bool {
	if p.direct == nil || g.config.sessionUDP == nil {
		return false
	}
	p.direct.bind.mu.Lock()
	peer := p.direct.bind.assignment.peerEndpoint
	if wire := p.direct.bind.reflexive.wire; wire.IsValid() {
		peer = wire.String()
	}
	p.direct.bind.mu.Unlock()
	return !lanEndpoint(peer) && mixedLANOffers(g.offers(p))
}

func (g *transportSupervisor) stopLANImprovement(p *supervisedRelay) {
	if p.search != nil && p.search.improving && !p.search.finished {
		g.finishSearch(p, false, "selected path lost")
	}
	if p.lanBackoff {
		p.cooldown, p.failures, p.lanBackoff = nil, 0, false
	}
}
