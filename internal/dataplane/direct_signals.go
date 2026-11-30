package dataplane

import (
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
	case transport.Prepare, transport.Prepared, transport.Commit, transport.Committed:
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
