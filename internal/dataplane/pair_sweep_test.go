package dataplane

import (
	"bytes"
	"net/netip"
	"testing"
	"time"

	"github.com/pion/stun/v3"
)

// Withhold every response until the entire Cartesian product has been sent.
func TestPairSweepDoesNotWaitForSilentPair(t *testing.T) {
	a := newCandidateFixture(t)
	b := reverseSearchFixture(t, a)
	type packet struct {
		raw         []byte
		local, peer netip.AddrPort
	}
	makeSweep := func(f *candidateFixture, local, peer []string, out *[]packet) *pairSweep {
		assignment, err := newCandidateAssignment(f.verified, f.lease, f.snapshot.Peers[0].ID, f.snapshot.Peers[0].Transport.Profiles[0].Profile.ID, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		assignment.offer.LocalEndpoints, assignment.offer.PeerEndpoints = local, peer
		port := netip.MustParseAddrPort(local[0]).Port()
		socket := &sessionUDP{port: port, Bind: &translatedBind{send: func(raw []byte, peer netip.AddrPort, src netip.Addr) {
			*out = append(*out, packet{bytes.Clone(raw), netip.AddrPortFrom(src, port), peer})
		}}}
		cycle, err := newTimedProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "round", true)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cycle.cancel)
		r, err := newPairSweep(socket, assignment, f.profile.Keys.WireGuardPrivate, cycle, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	left := []string{"192.0.2.10:51821", "192.0.2.11:51821"}
	right := []string{"192.0.2.20:51820", "192.0.2.21:51820"}
	var forward, back []packet
	initiator := makeSweep(a, left, right, &forward)
	responder := makeSweep(b, right, left, &back)
	initiator.pass()
	unique := make(map[[2]netip.AddrPort]bool)
	for _, p := range forward {
		unique[[2]netip.AddrPort{p.local, p.peer}] = true
	}
	if len(unique) != 4 || len(forward) != 4 {
		t.Fatalf("expected four different sends before the first reply, got %v", unique)
	}
	good := forward[3]
	request := parsePeerBinding(good.raw)
	if request == nil || request.Type != stun.BindingRequest || initiator.localName != responder.remoteName {
		t.Fatal("mismatched discovery session")
	}
	responder.receive(request, good.local, good.peer.Addr())
	if len(back) != 1 {
		t.Fatal("missing response")
	}
	reply := parsePeerBinding(back[0].raw)
	badMAC := parsePeerBinding(bytes.Clone(back[0].raw))
	badMAC.Raw[len(badMAC.Raw)-1] ^= 1
	initiator.receive(badMAC, good.peer, good.local.Addr())
	initiator.receive(reply, forward[0].peer, forward[0].local.Addr())
	if len(initiator.ready) != 0 {
		t.Fatal("response on wrong tuple accepted")
	}
	initiator.receive(reply, good.peer, good.local.Addr())
	initiator.receive(reply, good.peer, good.local.Addr())
	if len(initiator.ready) != 1 || initiator.ready[0] != 3 {
		t.Fatalf("unexpected nominations: %v", initiator.ready)
	}
	initiator.cycle.cancel()
	initiator.pass()
	if len(forward) != 4 {
		t.Fatal("expired sweep sent probes")
	}
}

func TestDirectDiscoveryDeadlines(t *testing.T) {
	_, clock := probeBudgetFixture(t)
	c, err := newTimedProbeCycle(t.Context(), clock, "profile", 1, "search", true)
	if err != nil {
		t.Fatal(err)
	}
	defer c.cancel()
	child, err := c.child("pair")
	if err != nil {
		t.Fatal(err)
	}
	p, err := child.attempt("probe")
	if err != nil {
		t.Fatal(err)
	}
	clock.advance(14*time.Second, 14*time.Second)
	if err = p.check(); err != nil {
		t.Fatalf("early probe expiry: %v", err)
	}
	clock.advance(time.Second, time.Second)
	if p.check() == nil || c.check() != nil {
		t.Fatal("expected expired attempt in live cycle")
	}
	clock.advance(104*time.Second, 104*time.Second)
	last, err := child.attempt("last")
	if err != nil {
		t.Fatal(err)
	}
	clock.advance(time.Second, time.Second)
	if last.check() == nil || c.check() == nil {
		t.Fatal("attempt overran 120 second cycle")
	}
}
