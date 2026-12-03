package app

import (
	"net/netip"
	"time"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
)

func fileAddresses(p state.Profile, view connectivity.Observation, node string, now time.Time) (local, remote netip.Addr, ok bool) {
	c := p.Connection
	v := view.Local
	if c == nil || c.Intent != state.IntentConnected || view.Profile != p.ID || view.Generation != c.Generation || view.Intent != c.Intent || view.Phase != connectivity.PhaseConnected ||
		!v.Known || !v.Applied || v.ControlUnavailable || v.Permission.Revoked || v.Permission.ClockUnsafe || !v.Permission.NewFlows || !now.Before(v.Permission.ExpiresAt) || v.MapRevision == 0 ||
		c.MapCursor != nil && (v.MapRevision != c.MapCursor.Revision.Network || v.MapPayloadHash != c.MapCursor.PayloadHash) {
		return
	}
	local, err := netip.ParseAddr(v.Address)
	if err != nil || !local.Is4() || !local.IsGlobalUnicast() {
		return netip.Addr{}, netip.Addr{}, false
	}
	if node == "" {
		return local, netip.Addr{}, true
	}
	for _, peer := range v.Peers {
		if peer.GetId() != node {
			continue
		}
		if len(peer.OverlayAddresses) != 1 {
			return netip.Addr{}, netip.Addr{}, false
		}
		path := peer.GetSelectedPath()
		for _, t := range v.PeerTransports {
			if t.GetPeerId() == node {
				path = t.SelectedPath
				break
			}
		}
		if path != ipc.PathKind_PATH_KIND_DIRECT && path != ipc.PathKind_PATH_KIND_RELAY {
			return netip.Addr{}, netip.Addr{}, false
		}
		remote, err = netip.ParseAddr(peer.OverlayAddresses[0])
		return local, remote, err == nil && remote.Is4() && remote.IsGlobalUnicast() && remote != local
	}
	return netip.Addr{}, netip.Addr{}, false
}
