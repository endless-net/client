package dataplane

import (
	"net/netip"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestRemoteAccessAppliedTCPGrant(t *testing.T) {
	f := newCandidateFixture(t)
	f.independentGrantExpiry = true
	// Only the signed policy and the packet switch are under test. No device,
	// packet reader, network listener or peer is started.
	s := &packetSwitch{ctx: t.Context(), lease: f.lease, maxPeers: 8, routes: make(map[string]*peerRoute)}
	view := &appliedView{packets: s}
	apply := func() {
		t.Helper()
		previous := f.verified.Cursor()
		f.clock.advance(time.Millisecond, time.Millisecond)
		f.snapshot.Revision.Network++
		f.snapshot.Network.Revision = f.snapshot.Revision.Network
		f.refresh(t, &previous)
		if err := s.Update(f.verified); err != nil {
			t.Fatal(err)
		}
	}
	p := &f.snapshot.Peers[0]
	ssh := coordinator.ACLPort{Protocol: "tcp", Port: 22}
	rdp := coordinator.ACLPort{Protocol: "tcp", Port: 3389}
	p.ACLGrants[0].AllowedPorts = []coordinator.ACLPort{ssh, rdp}
	until := f.clock.sample.Wall.Add(20 * time.Second)
	p.IngressACLGrants = []coordinator.ACLGrant{{DestinationCIDRs: []string{"100.70.0.1/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 2222}}, ValidUntil: &until}}
	apply()
	source, ok := view.remotePeer(f.profile, connectivity.RemotePeerSelector{TargetNode: p.ID})
	if !ok || source.Node != p.ID || source.Local.String() != "100.70.0.1" || source.Remote.String() != "100.70.0.2" {
		t.Fatal("failed to resolve outbound peer")
	}
	destination, ok := view.remotePeer(f.profile, connectivity.RemotePeerSelector{SourceIP: source.Remote})
	if !ok || destination.Node != p.ID {
		t.Fatal("failed to resolve inbound peer")
	}
	for _, ref := range []connectivity.RemotePeerSelector{
		{}, {SourceIP: netip.MustParseAddr("192.0.2.20")}, {SourceIP: source.Local}, {TargetNode: "unknown"}, {SourceIP: source.Remote, TargetNode: p.ID},
	} {
		if _, ok := view.remotePeer(f.profile, ref); ok {
			t.Fatal("accepted unbound peer", ref)
		}
	}
	other := f.profile
	other.ID = "another-profile"
	if _, ok := view.remotePeer(other, connectivity.RemotePeerSelector{TargetNode: p.ID}); ok {
		t.Fatal("foreign profile reached signed pair")
	}
	bind := func(path connectivity.RemotePeerPath, port uint16) connectivity.RemoteTCPPermit {
		t.Helper()
		permit, ok := path.BindTCP(port)
		if !ok || permit.Remaining() <= 0 {
			t.Fatalf("failed to bind port %d", port)
		}
		return permit
	}
	a, b, c := bind(source, 22), bind(source, 3389), bind(destination, 2222)
	for _, tc := range []struct {
		path connectivity.RemotePeerPath
		port uint16
	}{{source, 2222}, {destination, 3389}, {source, 0}} {
		if _, ok := tc.path.BindTCP(tc.port); ok {
			t.Fatal("admitted a different TCP direction or port", tc.port)
		}
	}
	for _, path := range []peerRouteKind{peerRouteDirect, peerRouteRelay, peerRouteDirect} {
		s.routes[p.ID] = &peerRoute{kind: path}
		s.routeEpoch[p.ID]++
		if a.Remaining() <= 0 || b.Remaining() <= 0 || c.Remaining() <= 0 {
			t.Fatal("path selection closed an authorized service", path)
		}
	}
	// Revoke and regrant SSH with no call by the old handler between maps.
	p.ACLGrants[0].AllowedPorts = []coordinator.ACLPort{rdp}
	apply()
	p.ACLGrants[0].AllowedPorts = []coordinator.ACLPort{ssh, rdp}
	apply()
	if a.Remaining() > 0 || b.Remaining() <= 0 || c.Remaining() <= 0 {
		t.Fatal("revived old SSH flow or closed an independent service")
	}
	b.Close()
	if b.Remaining() > 0 {
		t.Fatal("explicitly closed route became usable")
	}
	f.clock.advance(until.Sub(f.clock.sample.Wall)-time.Nanosecond, until.Sub(f.clock.sample.Wall)-time.Nanosecond)
	if left := c.Remaining(); left != time.Nanosecond {
		t.Fatal("closed ingress grant before expiry")
	}
	f.clock.advance(time.Nanosecond, time.Nanosecond)
	if c.Remaining() > 0 {
		t.Fatal("accepted ingress at the signed deadline")
	}
}

func TestRemoteOwnerCarrierIsolation(t *testing.T) {
	f := newCandidateFixture(t)
	f.independentGrantExpiry = true
	s := &packetSwitch{ctx: t.Context(), lease: f.lease, maxPeers: 8, routes: make(map[string]*peerRoute)}
	view := &appliedView{packets: s}
	p := &f.snapshot.Peers[0]
	p.ACLGrants = nil
	p.IngressACLGrants = nil
	end := f.clock.sample.Wall.Add(20 * time.Second)
	p.RemoteAccessEgressUntil = &end
	previous := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Revision.Network++
	f.snapshot.Network.Revision = f.snapshot.Revision.Network
	f.refresh(t, &previous)
	if err := s.Update(f.verified); err != nil {
		t.Fatal(err)
	}
	source, ok := view.remotePeer(f.profile, connectivity.RemotePeerSelector{TargetNode: p.ID})
	if !ok {
		t.Fatal("missing owner peer")
	}
	if _, ok := source.BindTCP(3389); ok {
		t.Fatal("granted application ACL")
	}
	if _, ok := source.BindOwner(3390); ok {
		t.Fatal("unexpected port")
	}
	dst, ok := view.remotePeer(f.profile, connectivity.RemotePeerSelector{SourceIP: source.Remote})
	if !ok {
		t.Fatal("missing peer")
	}
	if _, ok := dst.BindOwner(3389); ok {
		t.Fatal("incorrect direction")
	}
	if _, ok := source.BindTCP(connectivity.RemoteCarrierPort); ok {
		t.Fatal("owner path leaked into ordinary ACL")
	}
	if _, ok := dst.BindOwner(connectivity.RemoteCarrierPort); ok {
		t.Fatal("reverse assistance path")
	}
	assistance, ok := source.BindOwner(connectivity.RemoteCarrierPort)
	if !ok || assistance.Remaining() <= 0 {
		t.Fatal("missing owner assistance path")
	}
	defer assistance.Close()
	permit, ok := source.BindOwner(3389)
	if !ok || permit.Remaining() <= 0 {
		t.Fatal("no owner carrier")
	}
	defer permit.Close()
	f.clock.advance(20*time.Second, 20*time.Second)
	if permit.Remaining() != 0 || assistance.Remaining() != 0 {
		t.Fatal("expired owner carrier")
	}
}
