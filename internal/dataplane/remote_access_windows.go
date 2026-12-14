package dataplane

import (
	"maps"
	"net/netip"
	"slices"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/tailscale/wf"
)

// The native ALE gate matches the installed service executable and LocalSystem
// in addition to the signed application addresses and direction. The same
// conditions are copied to WireGuardNT when Direct becomes the selected route.
func (p FilterPlan) withRemoteTransport(app string, m coordinator.NetworkMapSnapshot, offline, blockInbound bool) (FilterPlan, error) {
	if offline || len(m.Peers) == 0 {
		return p, nil
	}
	if !validExitApp(app) {
		return FilterPlan{}, ErrConfiguration
	}
	local, err := netip.ParseAddr(m.Node.AssignedIP)
	if err != nil {
		return FilterPlan{}, ErrConfiguration
	}
	p.rules = slices.Clone(p.rules)
	p.grantEnds = maps.Clone(p.grantEnds)
	for _, peer := range m.Peers {
		if len(peer.AllowedIPs) != 1 {
			return FilterPlan{}, ErrConfiguration
		}
		prefix, err := netip.ParsePrefix(peer.AllowedIPs[0])
		if err != nil || prefix.Bits() != 32 {
			return FilterPlan{}, ErrConfiguration
		}
		for _, dir := range []struct {
			owner  *time.Time
			grants []coordinator.ACLGrant
			layer  wf.LayerID
			port   wf.FieldID
		}{
			{peer.RemoteAccessEgressUntil, peer.ACLGrants, wf.LayerALEAuthConnectV4, wf.FieldIPRemotePort},
			{peer.RemoteAccessIngressUntil, peer.IngressACLGrants, wf.LayerALEAuthRecvAcceptV4, wf.FieldIPLocalPort},
		} {
			end, ok := extraCarrierGrant(dir.grants, dir.owner)
			if !ok || (blockInbound && dir.layer == wf.LayerALEAuthRecvAcceptV4) {
				continue
			}
			rule := &wf.Rule{Layer: dir.layer, Action: wf.ActionPermit, Weight: 2, Conditions: []*wf.Match{
				{Field: wf.FieldIPLocalInterface, Op: wf.MatchTypeEqual, Value: p.luid},
				{Field: wf.FieldIPLocalAddress, Op: wf.MatchTypeEqual, Value: local},
				{Field: wf.FieldIPRemoteAddress, Op: wf.MatchTypeEqual, Value: prefix.Addr()},
				{Field: wf.FieldIPProtocol, Op: wf.MatchTypeEqual, Value: wf.IPProto(6)},
				{Field: dir.port, Op: wf.MatchTypeEqual, Value: connectivity.RemoteCarrierPort},
				{Field: wf.FieldALEAppID, Op: wf.MatchTypeEqual, Value: app},
				{Field: wf.FieldALEUserID, Op: wf.MatchTypeEqual, Value: exitServiceAccess},
			}}
			p.addRule(rule)
			if !end.IsZero() {
				p.grantEnds[rule.ID] = end
			}
		}
	}
	p.canonicalize()
	return p, nil
}

func remoteCarrierRule(r *wf.Rule) bool {
	if r.Persistent || r.HardAction || r.Action != wf.ActionPermit || r.Weight != 2 || len(r.Conditions) != 7 {
		return false
	}
	port := wf.FieldIPRemotePort
	if r.Layer == wf.LayerALEAuthRecvAcceptV4 {
		port = wf.FieldIPLocalPort
	} else if r.Layer != wf.LayerALEAuthConnectV4 {
		return false
	}
	fields := []wf.FieldID{wf.FieldIPLocalInterface, wf.FieldIPLocalAddress, wf.FieldIPRemoteAddress, wf.FieldIPProtocol, port, wf.FieldALEAppID, wf.FieldALEUserID}
	for i, m := range r.Conditions {
		if m == nil || m.Field != fields[i] || m.Op != wf.MatchTypeEqual {
			return false
		}
	}
	c := r.Conditions
	luid, _ := c[0].Value.(uint64)
	local, _ := c[1].Value.(netip.Addr)
	peer, _ := c[2].Value.(netip.Addr)
	app, _ := c[5].Value.(string)
	return luid != 0 && local.Is4() && peer.Is4() && local != peer && local.IsGlobalUnicast() && peer.IsGlobalUnicast() &&
		c[3].Value == wf.IPProto(6) && c[4].Value == connectivity.RemoteCarrierPort && validExitApp(app) && c[6].Value == exitServiceAccess
}
