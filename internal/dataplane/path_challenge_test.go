package dataplane

import (
	"bytes"
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/api/transport"
)

func pathChallengeFixture(t *testing.T) (*assignedCipher, *candidateFixture, *candidateSocketFixture, *pathChallenge, *atomic.Int32) {
	t.Helper()
	f := newCandidateFixture(t)
	socket := newCandidateSocketFixture()
	delivered := &atomic.Int32{}
	channel, err := buildAssignedCipher(t.Context(), f.verified, f.lease, "peer", "fixture-profile", f.profile.Keys.WireGuardPrivate, 576, f.clock, func([]byte) error { delivered.Add(1); return nil }, func(uint16) (candidateSocket, error) { return socket, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(channel.Close)
	const candidateID = "112233445566778899aabbccddeeff00"
	cycle, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cycle.cancel)
	proof, err := channel.BeginProbe(cycle, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	return channel, f, socket, proof, delivered
}

// Injecting post-crypto plaintext exercises binding/replay/clock state only;
// actual pinned crypto roundtrip is checked separately over memory datagrams.
func TestPathChallengeOwnNonceOneUseAndCurrentBinding(t *testing.T) {
	channel, f, _, probe, delivered := pathChallengeFixture(t)
	for _, rendered := range []string{fmt.Sprint(probe), fmt.Sprintf("%#v", probe)} {
		if rendered != "[private Direct challenge]" {
			t.Fatal("unsafe proof formatting")
		}
	}
	echo := replyControl(probe.request, transport.Echo)
	if err := probe.receive(echo); err == nil {
		t.Fatal("unsent nonce confirmed Direct")
	}
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	if probe.observation("other") != nil || probe.observation("peer").GetEncryptedExchange() != clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_AWAITING_REPLY {
		t.Fatal("a pending probe must belong only to its peer")
	}
	for _, change := range []struct {
		name   string
		mutate func(*transport.Control)
	}{
		{"nonce", func(c *transport.Control) { c.Nonce = bytes.Repeat([]byte{8}, 32) }},
		{"pair", func(c *transport.Control) { c.SourceNodeID = "another-peer" }},
		{"generation", func(c *transport.Control) { c.SourceGeneration++ }},
		{"revision", func(c *transport.Control) { c.NetworkRevision++ }},
		{"profile", func(c *transport.Control) { c.ProfileDigest = fmt.Sprintf("%064x", 1) }},
		{"candidate", func(c *transport.Control) { c.CandidateID = "2233445566778899aabbccddeeff0011" }},
	} {
		t.Run(change.name, func(t *testing.T) {
			value := echo
			change.mutate(&value)
			if err := probe.receive(value); err == nil {
				t.Fatal("foreign binding confirmed Direct")
			}
		})
	}
	f.clock.advance(time.Millisecond, time.Millisecond)
	local, peer, err := probe.assignment.addresses()
	if err != nil {
		t.Fatal(err)
	}
	packet, err := controlPacket(peer, local, echo)
	if err != nil {
		t.Fatal(err)
	}
	if err := channel.receivePlaintext(packet); err != nil {
		t.Fatal(err)
	}
	first, err := probe.Evidence()
	if probe.observation("peer").GetEncryptedExchange() != clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_CONFIRMED {
		t.Fatal("authenticated echo missing from attempt observation")
	}
	if err != nil || first.RTT != time.Millisecond {
		t.Fatal("current own-nonce echo did not confirm", first, err)
	}
	f.clock.advance(time.Millisecond, time.Millisecond)
	if err := channel.receivePlaintext(packet); err != nil {
		t.Fatal(err)
	}
	repeated, err := probe.Evidence()
	if err != nil || repeated != first {
		t.Fatal("duplicate echo changed proof receipt", err)
	}
	packet[len(packet)-1] ^= 1
	if err := channel.receivePlaintext(packet); err != nil {
		t.Fatal(err)
	}
	if delivered.Load() != 0 {
		t.Fatal("control or malformed control escaped to application")
	}
	f.clock.advance(3*time.Second, 3*time.Second)
	if probe.observation("peer") != nil {
		t.Fatal("expired trial retained a confirmed exchange")
	}
	if _, err := probe.Evidence(); err == nil {
		t.Fatal("late proof remained eligible")
	}
}

func TestPathChallengeDoesNotTreatPeerChallengeAsOwnProof(t *testing.T) {
	channel, _, _, probe, delivered := pathChallengeFixture(t)
	incoming := replyControl(probe.request, transport.Echo)
	incoming.Kind = transport.Challenge
	incoming.Nonce = bytes.Repeat([]byte{6}, 32)
	if err := probe.receive(incoming); err != nil {
		t.Fatal("valid peer challenge could not be echoed", err)
	}
	if _, err := probe.Evidence(); err == nil {
		t.Fatal("peer-selected nonce confirmed our Direct path")
	}
	next, err := channel.BeginProbe(probe.attempt.cycle, probe.request.CandidateID)
	if err != nil {
		t.Fatal(err)
	}
	if view := next.observation("peer"); probe.observation("peer") != nil || view.GetAttemptId() == "" || view.GetEncryptedExchange() != clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_UNSPECIFIED {
		t.Fatal("new trial inherited old evidence")
	}
	if bytes.Equal(next.request.Nonce, probe.request.Nonce) {
		t.Fatal("own nonce reused across attempts")
	}
	if err := probe.receive(replyControl(probe.request, transport.Echo)); err == nil {
		t.Fatal("old attempt accepted late echo")
	}
	select {
	case <-probe.attempt.ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("superseded attempt was not cancelled")
	}
	if delivered.Load() != 0 {
		t.Fatal("peer control reached application")
	}
}

func TestPathChallengeUnrelatedRevisionDoesNotCancelInFlightRoundtrip(t *testing.T) {
	channel, f, _, probe, _ := pathChallengeFixture(t)
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	original := probe.request
	for update := 0; update < 3; update++ {
		cursor := f.verified.Cursor()
		f.clock.advance(20*time.Millisecond, 20*time.Millisecond)
		f.snapshot.Revision.Network++
		f.snapshot.Network.Revision = f.snapshot.Revision.Network
		f.refresh(t, &cursor)
		if err := channel.Update(t.Context(), f.verified); err != nil {
			t.Fatal(err)
		}
	}
	wrong := replyControl(original, transport.Echo)
	wrong.NetworkRevision = f.snapshot.Revision.Network
	if err := probe.receive(wrong); err == nil {
		t.Fatal("reply rewrote the request revision")
	}
	challenge := replyControl(original, transport.Challenge)
	challenge.NetworkRevision = f.snapshot.Revision.Network + 1
	if err := probe.receive(challenge); err == nil {
		t.Fatal("future revision challenge accepted")
	}
	challenge.NetworkRevision--
	challenge.Nonce = bytes.Repeat([]byte{66}, 32)
	if err := probe.receive(challenge); err != nil {
		t.Fatal("current peer request could not be echoed under unchanged authority", err)
	}
	if err := probe.receive(replyControl(original, transport.Echo)); err != nil {
		t.Fatal("original in-flight echo lost to unrelated revision churn", err)
	}
	if evidence, err := probe.Evidence(); err != nil || evidence.RTT != 60*time.Millisecond {
		t.Fatal("roundtrip lost its original send time", evidence, err)
	}
	f.clock.advance(3*time.Second, 3*time.Second)
	if _, err := probe.Evidence(); err == nil {
		t.Fatal("revision churn renewed the original three-second deadline")
	}
}

func TestPathChallengeChangedAuthorityCannotBeReopenedByEcho(t *testing.T) {
	for _, action := range []string{"grant", "revoke", "cancel"} {
		t.Run(action, func(t *testing.T) {
			channel, f, _, probe, _ := pathChallengeFixture(t)
			if err := probe.Send(); err != nil {
				t.Fatal(err)
			}
			switch action {
			case "grant":
				cursor := f.verified.Cursor()
				f.clock.advance(time.Millisecond, time.Millisecond)
				f.snapshot.Revision.Network++
				f.snapshot.Network.Revision = f.snapshot.Revision.Network
				f.snapshot.Peers[0].ACLGrants[0].AllowedPorts[0].Port = 8443
				f.refresh(t, &cursor)
				if err := channel.Update(t.Context(), f.verified); err != nil {
					t.Fatal(err)
				}
			case "revoke":
				f.lease.Revoke()
			case "cancel":
				probe.attempt.cancel()
			}
			if err := probe.receive(replyControl(probe.request, transport.Echo)); err == nil {
				t.Fatal("late echo restored invalid authority")
			}
			if _, err := probe.Evidence(); err == nil {
				t.Fatal("invalidated proof still selected")
			}
			select {
			case <-probe.done:
				t.Fatal("invalid echo emitted success")
			default:
			}
		})
	}
	if _, err := newProbeCycle(context.Background(), nil, "profile", 1, "candidate"); err == nil {
		t.Fatal("missing counter clock accepted")
	}
}

func TestDirectServiceAddressesNeverDeliverApplicationPackets(t *testing.T) {
	f := newCandidateFixture(t)
	a := f.assignment(t)
	a.plan.LocalProbeIPv4 = "172.20.4.10"
	a.plan.PeerProbeIPv4 = "172.20.4.11"
	var delivered int
	c := assignedCipher{bind: &candidateBind{assignment: a}, sink: func([]byte) error { delivered++; return nil }}
	local, peer, err := a.addresses()
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{a.plan.PeerProbeIPv4, a.plan.LocalProbeIPv4},
		{peer.String(), a.plan.LocalProbeIPv4},
		{a.plan.PeerProbeIPv4, local.String()},
	} {
		if err := c.receivePlaintext(cipherIPv4(pair[0], pair[1], 7)); err != ErrNoAuthority {
			t.Fatalf("accepted application payload for %v: %v", pair, err)
		}
	}
	if err := c.receivePlaintext(cipherIPv4(peer.String(), local.String(), 7)); err != nil || delivered != 1 {
		t.Fatal("application sink received the wrong packets", delivered, err)
	}
}

type capturedHealthPackets struct {
	directPeerEngine
	packets [][]byte
}

func (c *capturedHealthPackets) Queue(packet []byte, priority bool) error {
	c.packets = append(c.packets, bytes.Clone(packet))
	return nil
}

func TestActiveDirectHealthRetriesLostChallengeWithinOriginalAttempt(t *testing.T) {
	channel, f, _, probe, _ := pathChallengeFixture(t)
	wire := &capturedHealthPackets{directPeerEngine: channel.cipher}
	channel.cipher = wire
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	now, err := f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	peer := &supervisedRelay{directHealth: probe, directCycle: probe.attempt.cycle, lastDirect: now}
	g := &transportSupervisor{}
	f.clock.advance(negotiationRetry, negotiationRetry)
	now, err = f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	g.healthDirect(peer, now)
	g.healthDirect(peer, now)
	if len(wire.packets) != 2 || !bytes.Equal(wire.packets[0], wire.packets[1]) || peer.directHealth != probe {
		t.Fatalf("lost Direct challenge: %d sends for the original attempt", len(wire.packets))
	}
	if err := probe.receive(replyControl(probe.request, transport.Echo)); err != nil {
		t.Fatal(err)
	}
	g.healthDirect(peer, now)
	if peer.directHealth != nil || peer.checkedDirect != now {
		t.Fatal("retry did not confirm the selected path")
	}
}

func TestDirectHealthRequiresTwoIndependentTimeouts(t *testing.T) {
	route, n, f, _ := routedDirectFixture(t)
	n.cycle.cancel()
	cycle, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "55667788990011223344556677889900")
	if err != nil {
		t.Fatal(err)
	}
	defer cycle.cancel()
	probe, err := n.direct.BeginProbe(cycle, cycle.id)
	if err != nil {
		t.Fatal(err)
	}
	p := &supervisedRelay{route: route, direct: n.direct, directHealth: probe, directCycle: cycle}
	g := &transportSupervisor{ctx: t.Context(), wake: make(chan struct{}, 1)}
	f.clock.advance(3*time.Second, 3*time.Second)
	now, _ := f.clock.Sample()
	g.healthDirect(p, now)
	if route.Current() != peerRouteDirect || p.directHealth == nil || p.directHealth == probe || p.directCycle != cycle || bytes.Equal(p.directHealth.request.Nonce, probe.request.Nonce) {
		t.Fatal("first missed exchange did not start an independent check within its cycle")
	}
	f.clock.advance(3*time.Second, 3*time.Second)
	now, _ = f.clock.Sample()
	g.healthDirect(p, now)
	if route.Current() == peerRouteDirect || p.directHealth != nil {
		t.Fatal("unreachable Direct survived the second failed check")
	}
}
