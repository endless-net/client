package dataplane

import (
	"bytes"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/tunnel-go/wireguard/device"
)

func TestDomainRefreshRetainsDirectAndRelay(t *testing.T) {
	f := newCandidateFixture(t)
	f.withRelayLifetime(t, "relay.example:443", 2*time.Minute)
	tr, _, _, _ := relayPipeFixtureFor(t, f)
	mux, err := newRelayMux(t.Context(), tr, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mux.Close)
	f.resourceRoutes, f.resolverDNS = true, true
	sink := func([]byte) error { return nil }
	socket := newCandidateSocketFixture()
	direct, err := buildAssignedCipher(t.Context(), f.verified, f.lease, "peer", "fixture-profile", f.profile.Keys.WireGuardPrivate, 1280, f.clock, sink, func(uint16) (candidateSocket, error) { return socket, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(direct.Close)
	relay, err := newRelayCipher(t.Context(), mux, f.verified, f.lease, "peer", f.profile.Keys.WireGuardPrivate, 576, sink)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(relay.Close)
	peer := f.snapshot.Peers[0]
	host := coordinator.ServiceHost{NodeID: peer.ID, PublicKey: peer.PublicKey}
	key := peerKey(t, peer.PublicKey)
	dev := relay.cipher.device.(*device.Device)
	before := dev.LookupPeer(key)
	_, signal := f.lease.SourceSignal()
	keep, drop := netip.MustParseAddr("10.72.0.1"), netip.MustParseAddr("10.72.0.2")
	sw, _ := switchFixture(t, f)
	engine, err := NewEngine(newInertTUN(), &inertBind{}, 8, 51820, f.lease)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(engine.Close)
	var primary *device.Peer
	var kept, removed portPacket
	old := f.verified
	for i, ips := range [][]string{{"10.72.0.1/32", "10.72.0.2/32"}, {"10.72.0.1/32", "10.72.0.2/32"}, {"10.72.0.1/32", "10.72.0.3/32"}, nil, {"10.72.0.1/32"}} {
		cursor := f.verified.Cursor()
		delay := time.Millisecond
		if i == 1 {
			delay = 30 * time.Second
			end := peer.EndpointExpiresAt.Add(delay)
			f.snapshot.Node.EndpointExpiresAt = &end
			f.snapshot.Peers[0].EndpointExpiresAt = &end
		}
		f.clock.advance(delay, delay)
		f.snapshot.Network.Revision++
		f.snapshot.Revision.Network++
		f.snapshot.Network.Applications = nil
		if len(ips) > 0 {
			end := peer.EndpointExpiresAt.Add(time.Duration(i-5) * time.Second)
			f.snapshot.Network.Applications = []coordinator.Application{{ID: "domain", TargetType: "domain", Target: "printer.corp.example", DNSEnabled: true, PolicyHash: strings.Repeat("ab", 32), AllowedPorts: []coordinator.ServicePort{{Protocol: "udp", Port: 443}}, Connectors: []coordinator.ServiceHost{host}, Routes: []coordinator.ApplicationRoute{{Connector: host, Metric: 1, ExpiresAt: end, CIDRs: ips}}}}
		}
		f.verify(t, &cursor)
		f.lease.MapEpoch(f.verified)
		f.lease.PauseForApply(f.verified)
		if !f.lease.Permissions().ExistingFlows {
			t.Fatalf("global pause on frame %d", i)
		}
		if i > 0 && (f.lease.ResourceAddressCurrent(old, keep) != (i < 3) || f.lease.ResourceAddressCurrent(old, drop) != (i < 2)) {
			t.Fatalf("wrong pending authority on frame %d", i)
		}
		if i > 0 && (kept.guard() != (i < 3) || removed.guard() != (i < 2)) {
			t.Fatal("wrong queued permission before apply", i)
		}
		if err := f.lease.Confirm(f.verified); err != nil {
			t.Fatal(err)
		}
		if err := engine.apply(t.Context(), f.snapshot, f.profile.Keys.WireGuardPrivate); err != nil {
			t.Fatal(err)
		}
		current := engine.device.(*device.Device).LookupPeer(key)
		if current == nil || i > 0 && primary != current {
			t.Fatal("primary session reset", i)
		}
		primary = current
		if err := sw.Update(f.verified); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			for _, ip := range []netip.Addr{keep, drop} {
				if err := sw.send(cipherIPv4(f.snapshot.Node.AssignedIP, ip.String(), 1)); err != nil {
					t.Fatal(err)
				}
			}
			kept, removed = nextSwitchPrimary(t, sw), nextSwitchPrimary(t, sw)
			old = f.verified
		}
		if kept.guard() != (i < 3) || removed.guard() != (i < 2) {
			t.Fatal("wrong queued permission after apply", i)
		}
		for range 2 {
			if err := direct.Update(t.Context(), f.verified); err != nil {
				t.Fatal(i, err)
			}
			if err := mux.Update(f.verified); err != nil {
				t.Fatal(i, err)
			}
		}
		select {
		case <-signal:
			t.Fatal("source reset")
		default:
		}
		if direct.bind.socket != socket || relay.bind.ctx.Err() != nil || dev.LookupPeer(key) != before {
			t.Fatal("channel reset", i)
		}
		if len(direct.bind.assignment.prefixes) != len(ips) || len(relay.bind.prefixes) != len(ips) {
			t.Fatal("stale policy", i)
		}
		for j, cidr := range ips {
			want := netip.MustParsePrefix(cidr)
			if direct.bind.assignment.prefixes[j] != want || relay.bind.prefixes[j] != want {
				t.Fatal("incorrect address", i, j)
			}
		}
		if i >= 2 {
			packet := cipherIPv4(f.snapshot.Node.AssignedIP, drop.String(), byte(i))
			if sw.send(packet) == nil || relay.QueueApplication(packet) == nil {
				t.Fatal("withdrawn address accepted", i)
			}
		}
	}
}

// The opposite memory device accepts the sender's overlay source. The
// recipient policy and revocation boundary are tested separately above.
func checkNumberedResourcePackets(t *testing.T, c *peerCipher, local coordinator.Node, received <-chan []byte) {
	t.Helper()
	kept := netip.MustParsePrefix("10.72.0.1/32")
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for i := byte(0); i < 32; i++ {
		sibling := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 72, 0, 2 + i%2}), 32)
		if err := c.replaceResources(local, []netip.Prefix{kept, sibling}); err != nil {
			t.Fatal(err)
		}
		if c.establishedCryptoSuite() != transport.HybridSuite {
			t.Fatal("lost established session", i)
		}
		packet := cipherIPv4(local.AssignedIP, kept.Addr().String(), i)
		if err := c.Queue(packet, false); err != nil {
			t.Fatal(err)
		}
		select {
		case raw := <-received:
			if !bytes.Equal(raw, packet) {
				t.Fatal("unexpected packet", i)
			}
		case <-timer.C:
			t.Fatal("lost packet", i)
		}
	}
}
