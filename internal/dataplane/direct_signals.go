package dataplane

import (
	"crypto/rand"
	"time"

	"github.com/endless-net/client/api/transport"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type negotiationSignals interface {
	Send(transport.Control) error
	Receive() <-chan transport.Control
}

func (g *transportSupervisor) signalPath() negotiationSignals {
	if g.config.signals != nil {
		return g.config.signals
	}
	if s := g.current.DirectSignals(); s != nil {
		return s
	}
	return nil
}

func signalMatchesPlan(plan coordinator.PeerTransportPlan, c transport.Control, incoming bool) bool {
	if transport.ValidateControl(c) != nil || c.AccountID != plan.AccountID || c.NetworkID != plan.NetworkID {
		return false
	}
	switch c.Kind {
	case transport.Prepare, transport.Prepared, transport.Commit, transport.Committed, transport.Wake:
	default:
		return false
	}
	from, to := plan.LocalNodeID, plan.PeerNodeID
	fk, tk := plan.LocalPublicKey, plan.PeerPublicKey
	fg, tg := plan.LocalIntentGeneration, plan.PeerAdvertisement.IntentGeneration
	if incoming {
		from, to = to, from
		fk, tk = tk, fk
		fg, tg = tg, fg
	}
	return c.SourceNodeID == from && c.DestinationNodeID == to && c.SourcePublicKey == fk && c.DestinationPublicKey == tk && c.SourceGeneration == fg && c.DestinationGeneration == tg
}

func (g *transportSupervisor) admitSignalDemand(c transport.Control) {
	if c.Kind != transport.Prepare && c.Kind != transport.Wake {
		return
	}
	plan := g.peerPlanByID(c.SourceNodeID)
	if plan == nil || !signalMatchesPlan(*plan, c, true) || c.NetworkRevision > plan.Revision.Network ||
		profileForDigest(plan.Profiles, c.ProfileDigest) == "" {
		return
	}
	if p := g.peers[c.SourceNodeID]; p != nil && p.route.Current() != peerRouteNone {
		return
	}
	g.packets.remoteDemand(c.SourceNodeID)
}

func (g *transportSupervisor) wakeDirectInitiator(p *supervisedRelay, now time.Time) {
	if p.scope.localID < p.scope.peerID || p.search != nil || now.Before(p.nextWake) ||
		!g.packets.hasRecentWakeDemand(p.scope.peerID, now) {
		return
	}
	signal, plan := g.signalPath(), g.peerPlan(p)
	if signal == nil || plan == nil || !g.lease.AllowsPeerPath(g.current, p.scope.peerID) {
		return
	}
	for _, offer := range plan.Profiles {
		if !hasEndpointPair(offer) {
			continue
		}
		p.nextWake = now.Add(time.Second)
		id, err := randomCandidateID()
		if err != nil {
			return
		}
		nonce := make([]byte, 32)
		if _, err := rand.Read(nonce); err != nil {
			return
		}
		a := candidateAssignment{plan: *plan, offer: offer}
		_ = signal.Send(a.control(transport.Wake, plan.Revision.Network, id, nonce))
		return
	}
}
