package dataplane

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/netip"
	"slices"

	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type hintedDirectPair struct {
	profile, digest string
	local, peer     string
	initiatorFirst  bool
}

func currentHintPair(offer coordinator.TransportProfileOffer, route state.TransportHintRoute) hintedDirectPair {
	local := currentHintEndpoint(offer.LocalEndpoints, route.Local)
	if local == "" && publicCandidate(route.Local) {
		// If the STUN mapping changed IP as well as port, use the public
		// replacement only when the current local offer is unambiguous.
		for _, raw := range offer.LocalEndpoints {
			ep, _ := netip.ParseAddrPort(raw)
			if publicCandidate(ep) {
				if local != "" {
					return hintedDirectPair{}
				}
				local = raw
			}
		}
	}
	peer := currentHintEndpoint(offer.PeerEndpoints, route.ConfirmedPeer)
	if peer == "" {
		// A reflexive address may never have been offered. The original
		// signed rendezvous can discover it again, with a fresh challenge.
		peer = currentHintEndpoint(offer.PeerEndpoints, route.Peer)
	}
	if local == "" || peer == "" {
		return hintedDirectPair{}
	}
	return hintedDirectPair{offer.Profile.ID, offer.Digest, local, peer, route.InitiatorOpensFirst}
}

func currentHintEndpoint(endpoints []string, previous netip.AddrPort) string {
	var match string
	count := 0
	for _, raw := range endpoints {
		ep, err := netip.ParseAddrPort(raw)
		if err != nil {
			continue
		}
		if ep == previous {
			return raw
		}
		if ep.Addr() == previous.Addr() {
			match, count = raw, count+1
		}
	}
	if count == 1 {
		return match
	}
	return ""
}

func (p hintedDirectPair) ordinal(offer coordinator.TransportProfileOffer) (uint32, bool) {
	if p.profile != offer.Profile.ID || p.digest != offer.Digest {
		return 0, false
	}
	local, peer := slices.Index(offer.LocalEndpoints, p.local), slices.Index(offer.PeerEndpoints, p.peer)
	if local < 0 || peer < 0 {
		return 0, false
	}
	index := local*len(offer.PeerEndpoints) + peer
	if p.initiatorFirst {
		index += len(offer.LocalEndpoints) * len(offer.PeerEndpoints)
	}
	return uint32(index), true
}

func (p hintedDirectPair) matches(offer coordinator.TransportProfileOffer, ordinal uint32) bool {
	index, ok := p.ordinal(offer)
	return ok && uint64(ordinal)%(2*uint64(len(offer.LocalEndpoints))*uint64(len(offer.PeerEndpoints))) == uint64(index)
}

func candidateIDWithOrdinal(id string, ordinal uint32) string {
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], ordinal)
	return hex.EncodeToString(prefix[:]) + id[8:]
}

// Wait only before the initiator's first trial. A late lookup can still
// supply the context for recording a success in this search.
func (g *transportSupervisor) waitForHintPriority(p *supervisedRelay) bool {
	s := p.search
	if s.mixedLAN || s.improving {
		// Keep the lookup for recording a success, but never block LAN discovery.
		s.hintPriorityDone = true
	}
	if g.hints != nil && s.hintEpoch != 0 && !s.hintReady {
		if result, ready := g.hints.lookup(s.hintEpoch, g.current); ready {
			if errors.Is(result.err, ErrNoAuthority) && g.mapAvailable(g.current) {
				s.hintEpoch = g.hints.request(g.current)
			} else {
				s.hintReady = true
			}
			if result.err == nil {
				s.hintContext = result.context
				if !s.hintPriorityDone && s.candidate == nil && p.scope.localID < p.scope.peerID {
					for _, hint := range result.preferred {
						if hint.Key.PeerNodeID != p.scope.peerID {
							continue
						}
						if hint.Route != (state.TransportHintRoute{}) {
							g.tryHintPair(p, hint)
						} else if p.spare == nil && !s.resumeFirst {
							s.order = preferProfile(s.order, hint.Key.TransportProfileID)
						}
						break
					}
				}
			}
		}
		if !s.hintPriorityDone && !s.hintReady && s.candidate == nil && p.scope.localID < p.scope.peerID && s.hintBudget != nil && s.hintBudget.check() == nil {
			return true
		}
	}
	s.hintPriorityDone = true
	return false
}

func (g *transportSupervisor) tryHintPair(p *supervisedRelay, hint state.TransportHint) {
	s := p.search
	if p.spare != nil && p.spare.profileID != hint.Key.TransportProfileID {
		return
	}
	for _, offer := range g.offers(p) {
		if offer.Profile.ID != hint.Key.TransportProfileID || offer.Digest != hint.Key.ProfileDigest {
			continue
		}
		pair := currentHintPair(offer, hint.Route)
		ordinal, ok := pair.ordinal(offer)
		if !ok {
			return
		}
		id, err := randomCandidateID()
		if err != nil {
			return
		}
		err = g.prepareCandidate(p, offer, candidateIDWithOrdinal(id, ordinal))
		switch {
		case err == nil:
			s.hintPair, s.hintActive = pair, true
		case errors.Is(err, ErrNoAuthority), errors.Is(err, ErrTransportCapacity), errors.Is(err, ErrProbeBudget):
			// A local fence or quota is inconclusive; leave the regular cursor intact.
		default:
			g.hints.change(hint.Key, nil)
		}
		return
	}
}
