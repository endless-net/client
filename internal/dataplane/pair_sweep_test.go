package dataplane

import (
	"bytes"
	"net/netip"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/tunnel-go/wireguard/conn"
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

func TestPairSweepChangedPortToIndividualBinding(t *testing.T) {
	f := newCandidateFixture(t)
	a := f.assignment(t)
	b, err := newCandidateBind(t.Context(), a, f.clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.shutdown)
	local := netip.MustParseAddrPort(a.localEndpoint)
	signed := netip.MustParseAddrPort(a.peerEndpoint)
	observed := netip.AddrPortFrom(signed.Addr(), 64012)
	var dest netip.AddrPort
	var writes int
	var challenged [][stun.TransactionIDSize]byte
	var sent *stun.Message
	socket := &sessionUDP{port: local.Port(), Bind: &translatedBind{send: func(raw []byte, to netip.AddrPort, _ netip.Addr) {
		writes++
		dest, sent = to, parsePeerBinding(bytes.Clone(raw))
		if to == observed && sent.Type == stun.BindingRequest {
			challenged = append(challenged, sent.TransactionID)
		}
	}}}
	b.listen = socket.openChannel
	if _, _, err = b.Open(local.Port()); err != nil {
		t.Fatal(err)
	}
	parent, err := newTimedProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "round", true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parent.cancel)
	r, err := newPairSweep(socket, a, f.profile.Keys.WireGuardPrivate, parent, nil)
	if err != nil {
		t.Fatal(err)
	}
	request := func(key stun.MessageIntegrity) *stun.Message {
		return stun.MustBuild(stun.BindingRequest, stun.TransactionID, stun.NewUsername(r.remoteName), key)
	}
	deliver := func(msg *stun.Message, from netip.AddrPort, dst netip.Addr) {
		ep := &networkEndpoint{StdNetEndpoint: conn.StdNetEndpoint{AddrPort: from}, source: dst}
		if !socket.deliverPeer(ep, msg.Raw) {
			t.Fatal("binding packet escaped dispatcher")
		}
	}
	bad := request(stun.MessageIntegrity("wrong key"))
	deliver(bad, observed, local.Addr())
	good := request(r.key)
	deliver(good, netip.MustParseAddrPort("203.0.113.89:64012"), local.Addr())
	if writes != 0 {
		t.Fatal("unexpected reply to unauthorized source")
	}
	deliver(good, observed, local.Addr())
	search := &directSearch{sweeps: []*pairSweep{r}}
	sample, err := f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if search.observation(a.peer.ID, sample.Wall) != nil {
		t.Fatal("an incoming sweep request alone cannot identify its round")
	}
	if writes != 2 || dest != observed || sent.Type != stun.BindingRequest || len(r.ready) != 0 {
		t.Fatal("missing return-path challenge")
	}
	reply := func(tx [stun.TransactionIDSize]byte, user string, key stun.MessageIntegrity) *stun.Message {
		return stun.MustBuild(stun.BindingSuccess, stun.NewTransactionIDSetter(tx), stun.NewUsername(user), stun.XORMappedAddress{IP: local.Addr().AsSlice(), Port: int(local.Port())}, key)
	}
	proof := reply(sent.TransactionID, r.remoteName, r.key)
	r.pass()
	if len(challenged) != 2 || challenged[1] != proof.TransactionID {
		t.Fatal("lost challenge was not retried")
	}
	deliver(reply(stun.NewTransactionID(), r.remoteName, r.key), observed, local.Addr())
	deliver(proof, netip.AddrPortFrom(observed.Addr(), 64013), local.Addr())
	deliver(proof, observed, netip.MustParseAddr("203.0.113.90"))
	if len(r.ready) != 0 || socket.observedSweepPort(a).IsValid() {
		t.Fatal("unmatched response accepted")
	}
	deliver(proof, observed, local.Addr())
	deliver(proof, observed, local.Addr())
	if len(r.ready) != 1 || socket.observedSweepPort(a) != observed {
		t.Fatal("missing verified nomination")
	}
	view := search.observation(a.peer.ID, sample.Wall)
	if view.GetReceivedProbePort() != 64012 || view.GetConfirmedReplyPort() != 64012 || view.GetEncryptedExchange() != 0 || search.observation("foreign", sample.Wall) != nil {
		t.Fatalf("unexpected sweep observation: %v", view)
	}
	other := a
	other.plan.LocalIntentGeneration++
	if socket.observedSweepPort(other).IsValid() {
		t.Fatal("new peer generation inherited an observed port")
	}
	// PREPARE uses its own key and needs a second proof of the observed port.
	attempt, err := parent.attempt("wire")
	if err != nil {
		t.Fatal(err)
	}
	if err = b.beginProbe(attempt); err != nil {
		t.Fatal(err)
	}
	key := bytes.Repeat([]byte{7}, 32)
	if err = b.startPeerBinding(attempt, "candidate", key, true); err != nil {
		t.Fatal(err)
	}
	if dest != observed || sent.Type != stun.BindingRequest || b.reflexive.wire.IsValid() {
		t.Fatal("individual check did not challenge the hint")
	}
	search.negotiation = &candidateNegotiation{probe: &pathChallenge{
		channel: &assignedCipher{bind: b}, assignment: a, attempt: attempt, waitForPeer: true,
	}}
	if simultaneous := search.observation(a.peer.ID, sample.Wall); simultaneous.GetAttemptId() != view.AttemptId || simultaneous.GetEncryptedExchange() != 0 {
		t.Fatal("sweep inherited the individual trial's pending cipher check", simultaneous)
	}
	deliver(reply(sent.TransactionID, "candidate/r", key), observed, local.Addr())
	individual := search.observation(a.peer.ID, sample.Wall)
	if individual.GetAttemptId() == view.AttemptId || individual.GetConfirmedReplyPort() != 64012 || individual.GetReceivedProbePort() != 0 || individual.GetEncryptedExchange() != clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_AWAITING_REPLY {
		t.Fatal("individual trial inherited a request received by the sweep", individual)
	}
	if b.reflexive.wire != observed || b.receiveConfirmed || b.transmitConfirmed {
		t.Fatal("individual return-path proof bypassed negotiation or was lost")
	}
	parent.cancel()
	if search.observation(a.peer.ID, sample.Wall) != nil {
		t.Fatal("canceled round retained its observation")
	}
	if socket.observedSweepPort(a).IsValid() {
		t.Fatal("expired sweep still provides hint")
	}
}
