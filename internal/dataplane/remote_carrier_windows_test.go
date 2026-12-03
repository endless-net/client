package dataplane

import (
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/tailscale/wf"
)

func TestRemoteCarrierWindowsServiceScope(t *testing.T) {
	m, _ := engineMap(t)
	until := time.Unix(1900000000, 0)
	m.Peers[0].ACLGrants = []coordinator.ACLGrant{{AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 2222}}, ValidUntil: &until}}
	m.Peers[0].IngressACLGrants = []coordinator.ACLGrant{{AllowedPorts: []coordinator.ACLPort{{Protocol: "udp", Port: 3390}}}}
	const app = `\device\harddiskvolume1\endlessnet.exe`
	plan, err := policyFixture(t, false).withRemoteTransport(app, m, false, false)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, r := range plan.rules {
		if !remoteCarrierRule(r) {
			continue
		}
		count++
		if !supportedNativeRule(r) || r.Layer != wf.LayerALEAuthConnectV4 || r.Conditions[4].Value != connectivity.RemoteCarrierPort || !plan.grantEnds[r.ID].Equal(until) {
			t.Fatal("invalid carrier scope")
		}
		for _, i := range []int{0, 1, 2, 3, 4, 5, 6} {
			changed := *r
			changed.Conditions = slices.Clone(r.Conditions)
			part := *changed.Conditions[i]
			part.Value = "foreign"
			changed.Conditions[i] = &part
			if supportedNativeRule(&changed) {
				t.Fatal("invalid service rule accepted", i)
			}
		}
	}
	if count != 1 {
		t.Fatal("wrong number of carrier directions", count)
	}
	direct, err := plan.withDirectPeer(netip.MustParseAddr("100.64.0.1"), netip.MustParseAddr("100.64.0.2"), 22222, 22)
	if err != nil {
		t.Fatal(err)
	}
	copied := false
	for _, r := range direct.rules {
		if remoteCarrierRule(r) && r.Conditions[0].Value == uint64(22222) {
			copied = supportedNativeRule(r) && direct.grantEnds[r.ID].Equal(until)
		}
	}
	if !copied {
		t.Fatal("Direct lost the service identity or grant expiry")
	}
	current := plan.currentGrants(until)
	if slices.ContainsFunc(current.rules, remoteCarrierRule) {
		t.Fatal("expired carrier grant survived")
	}
	m.Peers[0].IngressACLGrants = m.Peers[0].ACLGrants
	for _, offline := range []bool{false, true} {
		filtered, err := policyFixture(t, false).withRemoteTransport(app, m, offline, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range filtered.rules {
			if remoteCarrierRule(r) && (offline || r.Layer == wf.LayerALEAuthRecvAcceptV4) {
				t.Fatal("offline or blocked ingress opened")
			}
		}
	}
}
