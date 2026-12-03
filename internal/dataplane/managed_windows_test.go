package dataplane

import (
	"net/netip"
	"testing"
	"time"

	ms "github.com/endless-net/client/internal/managedsettings"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/tailscale/wf"
)

func TestManagedWindowsLocalChangeRetainsSignedCursor(t *testing.T) {
	s, store, _, first, _, _, _, _, clock := wiredSessionFixture(t)
	if err := startSessionFixture(t, s, first); err != nil {
		t.Fatal(err)
	}
	clock.advance(time.Second)
	sample, _ := clock.Sample()
	const target = "10.27.4.0/24"
	active := nextSessionMap(t, s, first, clock, func(m *coordinator.NetworkMapSnapshot) {
		p := &m.Peers[0]
		p.IngressACLGrants = []coordinator.ACLGrant{{DestinationCIDRs: []string{m.Node.AssignedIP + "/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 22}}}}
		host := coordinator.ServiceHost{NodeID: p.ID, PublicKey: p.PublicKey}
		m.Network.Applications = []coordinator.Application{{ID: "printer", TargetType: "cidr", Target: target, AllowedPorts: []coordinator.ServicePort{{Protocol: "tcp", Port: 443}}, Connectors: []coordinator.ServiceHost{host}, Routes: []coordinator.ApplicationRoute{{Connector: host, Metric: 1, CIDRs: []string{target}, ExpiresAt: sample.Wall.Add(time.Minute)}}}}
	})
	if err := s.Refresh(t.Context(), active); err != nil {
		t.Fatal(err)
	}
	info, _ := active.Snapshot()
	fields := map[wf.FieldID]any{wf.FieldIPLocalInterface: s.tunnel.Record().LUID, wf.FieldIPLocalAddress: netip.MustParseAddr(info.Node.AssignedIP), wf.FieldIPRemoteAddress: netip.MustParsePrefix(info.Peers[0].AllowedIPs[0]).Addr(), wf.FieldIPProtocol: wf.IPProto(6), wf.FieldIPLocalPort: uint16(22)}
	check := func(allowed bool) {
		t.Helper()
		saved, err := store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer clearSessionKeys(saved)
		conn := saved.Profiles[s.profileID].Connection
		if *conn.MapCursor != active.Cursor() || s.current.Cursor() != active.Cursor() {
			t.Fatal("local change advanced signed cursor")
		}
		found := false
		for _, r := range conn.Journal.Routes {
			if r.Destination == target {
				found = true
			}
		}
		physical := map[wf.FieldID]any{
			wf.FieldIPRemoteAddress:  netip.MustParsePrefix(target),
			wf.FieldIPLocalAddress:   netip.MustParseAddr("192.0.2.12"),
			wf.FieldIPLocalInterface: uint64(999), wf.FieldInterfaceIndex: uint32(999),
		}
		if got := policyVerdict(s.policy, wf.LayerOutboundIPPacketV4, physical); got != wf.ActionBlock {
			t.Fatal("managed resource lost its physical-interface block", got)
		}
		if found != allowed {
			t.Fatal("unexpected route presence", found)
		}
		if got := policyVerdict(s.policy, wf.LayerALEAuthRecvAcceptV4, fields); (got == wf.ActionPermit) != allowed {
			t.Fatal("unexpected inbound verdict", got)
		}
	}
	set := func(device *ms.Assignment) {
		t.Helper()
		err := s.WithManagedSettings(t.Context(), s.profileID, func(_ map[ms.Key]ms.AccountValue, apply func(ms.Values, *ms.Assignment) error) error {
			return apply(nil, device)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	check(true)
	set(&ms.Assignment{ID: "machine", Revision: 1, Fields: ms.Values{ms.AllowInbound: false, ms.AcceptRoutes: false}})
	check(false)
	set(nil)
	check(true)
}
