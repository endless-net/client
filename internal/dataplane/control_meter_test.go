package dataplane

import (
	"bytes"
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
)

func confirmedMeterFixture(t *testing.T) (*assignedCipher, *candidateFixture, *pathChallenge) {
	t.Helper()
	n, f, _ := activatedNegotiation(t)
	n.cycle.cancel()
	cycle, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "33445566778899001122334455667788")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cycle.cancel)
	p, err := n.direct.BeginProbe(cycle, cycle.id)
	if err != nil {
		t.Fatal(err)
	}
	return n.direct, f, p
}

func meterRaw(t *testing.T, c *assignedCipher, value transport.Control, incoming bool) []byte {
	t.Helper()
	a, _, _ := c.controlSnapshot()
	local, peer, err := a.addresses()
	if err != nil {
		t.Fatal(err)
	}
	if incoming {
		local, peer = peer, local
	}
	raw, err := controlPacket(local, peer, value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func peerMeterChallenge(p *pathChallenge) transport.Control {
	value := replyControl(p.request, transport.Challenge)
	value.Nonce = bytes.Repeat([]byte{41}, 32)
	return value
}

func TestConfirmedControlMetersActualWireBothWaysWithoutAppOrRekeyQuota(t *testing.T) {
	c, _, p := confirmedMeterFixture(t)
	guard := c.controlSendGuard(meterRaw(t, c, p.request, false))
	if guard == nil {
		t.Fatal("own control lost its annotation")
	}
	if err := guard(1801); err != nil {
		t.Fatal(err)
	}
	if got := p.attempt.cycle.wire.consumed(); got != 1801+28 {
		t.Fatal("outbound actual ciphertext length not charged", got)
	}
	if err := c.controlReceived(meterRaw(t, c, replyControl(p.request, transport.Echo), true), 1993); err != nil {
		t.Fatal(err)
	}
	want := 1801 + 28 + 1993 + 28
	if got := p.attempt.cycle.wire.consumed(); got != want {
		t.Fatal("inbound actual ciphertext length not charged", got)
	}
	if got := c.serviceWindow.wire.consumed(); got != want {
		t.Fatal("retained-channel window lost wire charge", got)
	}
	if _, err := p.Evidence(); err == nil {
		t.Fatal("wire metering created path evidence")
	}
	if err := p.attempt.cycle.charge(maxProbeTrafficBytes - want); err != nil {
		t.Fatal(err)
	}
	if err := guard(73); !errors.Is(err, ErrProbeBudget) {
		t.Fatal("confirmed own proof bypassed exhausted shared search ledger", err)
	}
	if used := c.serviceWindow.wire.consumed(); used != want {
		t.Fatalf("rejected output consumed maintenance bytes: got %d want %d", used, want)
	}
	a, _, _ := c.controlSnapshot()
	local, peer, _ := a.addresses()
	app := cipherIPv4(local.String(), peer.String(), 8)
	if c.controlSendGuard(app) != nil || c.controlReceived(cipherIPv4(peer.String(), local.String(), 9), 91) != nil {
		t.Fatal("application inherited service quota")
	}
	endpoint, _ := c.bind.ParseEndpoint(a.peerEndpoint)
	// Crypto maintenance bypasses service hooks and still needs current channel
	// admission. It must not inherit an exhausted search or service window.
	if err := c.bind.Send([][]byte{{1, 2, 3}}, endpoint); err != nil {
		t.Fatal("unannotated authorized ciphertext stopped with probe quota", err)
	}
	if err := c.QueueApplication(app); err != nil {
		t.Fatal("authorized application queue stopped with probe quota", err)
	}
}

func TestConfirmedServiceGuardRetainsOriginalNonceDeadlineAndCancellation(t *testing.T) {
	for _, mode := range []string{"timeout", "cancel", "replace"} {
		t.Run(mode, func(t *testing.T) {
			c, f, p := confirmedMeterFixture(t)
			guard := c.controlSendGuard(meterRaw(t, c, p.request, false))
			switch mode {
			case "timeout":
				f.clock.advance(3100*time.Millisecond, 3100*time.Millisecond)
			case "cancel":
				p.attempt.cancel()
			case "replace":
				if _, err := c.BeginProbe(p.attempt.cycle, p.request.CandidateID); err != nil {
					t.Fatal(err)
				}
			}
			if err := guard(400); err == nil {
				t.Fatal("late encrypted control inherited a new probe's authority")
			}
			if got := p.attempt.cycle.wire.consumed(); got != 0 {
				t.Fatal("rejected queued control consumed another probe's wire allowance", got)
			}
		})
	}
}

func TestIncomingChallengeCannotAuthorizeEchoBeforeAccounting(t *testing.T) {
	c, _, p := confirmedMeterFixture(t)
	challenge := peerMeterChallenge(p)
	incoming := meterRaw(t, c, challenge, true)
	reply := meterRaw(t, c, replyControl(challenge, transport.Echo), false)
	canEcho := func() error { return c.controlSendGuard(reply)(300) }
	err := c.receiveControl(incoming, func(*probeCycle) error {
		if err := canEcho(); !errors.Is(err, ErrNoAuthority) {
			t.Fatalf("pending input authorized an echo: %v", err)
		}
		return ErrProbeBudget
	})
	if !errors.Is(err, ErrProbeBudget) || !errors.Is(canEcho(), ErrNoAuthority) {
		t.Fatal("rejected input published an echo receipt", err)
	}
	if err := c.controlReceived(incoming, 361); err != nil {
		t.Fatal(err)
	}
	// A rejected duplicate cannot remove the original paid receipt.
	if err := c.receiveControl(incoming, func(*probeCycle) error { return ErrNoAuthority }); !errors.Is(err, ErrNoAuthority) {
		t.Fatal(err)
	}
	if err := canEcho(); err != nil {
		t.Fatal("paid input lost its echo receipt", err)
	}
}

func TestPeerEchoReceiptDuplicatesKeepThreeSecondsAndCannotConfirmOwnProbe(t *testing.T) {
	c, f, p := confirmedMeterFixture(t)
	challenge := peerMeterChallenge(p)
	incoming := meterRaw(t, c, challenge, true)
	if err := c.controlReceived(incoming, 2000); err != nil {
		t.Fatal(err)
	}
	guard := c.controlSendGuard(meterRaw(t, c, replyControl(challenge, transport.Echo), false))
	if guard == nil || guard(3000) != nil {
		t.Fatal("fresh authenticated peer challenge could not echo")
	}
	window := c.serviceWindow
	if got := window.wire.consumed(); got != 2000+28+3000+28 {
		t.Fatal("peer challenge/echo escaped actual wire budget", got)
	}
	f.clock.advance(2900*time.Millisecond, 2900*time.Millisecond)
	if err := c.controlReceived(incoming, 2100); err != nil {
		t.Fatal("in-window duplicate rejected before original receipt expiry", err)
	}
	f.clock.advance(200*time.Millisecond, 200*time.Millisecond)
	if err := c.controlReceived(incoming, 2200); err == nil {
		t.Fatal("duplicate peer challenge renewed its three-second receipt")
	}
	if err := guard(3100); err == nil {
		t.Fatal("queued Echo outlived its first authenticated receipt")
	}
	if _, err := p.Evidence(); err == nil {
		t.Fatal("peer challenge/echo created own Direct proof")
	}
	if c.serviceWindow != window {
		t.Fatal("duplicate renewed the maintenance window")
	}
}

func TestConfirmedServiceWindowSurvivesNewCandidateAndExhaustion(t *testing.T) {
	c, f, p := confirmedMeterFixture(t)
	challenge := peerMeterChallenge(p)
	if err := c.controlReceived(meterRaw(t, c, challenge, true), 1500); err != nil {
		t.Fatal(err)
	}
	window := c.serviceWindow
	if err := window.charge(maxProbeTrafficBytes - window.wire.consumed()); err != nil {
		t.Fatal(err)
	}
	p.attempt.cycle.cancel()
	challenge.CandidateID = "44556677889900112233445566778899"
	challenge.Nonce = bytes.Repeat([]byte{42}, 32)
	if err := c.controlReceived(meterRaw(t, c, challenge, true), 1501); !errors.Is(err, ErrProbeBudget) {
		t.Fatal("new peer CID bypassed exhausted retained-channel quota", err)
	}
	if c.serviceWindow != window {
		t.Fatal("new peer CID renewed maintenance bytes/deadline")
	}
	// Ordinary data keeps working even after the search is over and both probe
	// quotas are exhausted; only original map/profile/lease still authorize it.
	a, _, _ := c.controlSnapshot()
	endpoint, _ := c.bind.ParseEndpoint(a.peerEndpoint)
	if err := c.bind.Send([][]byte{{4}}, endpoint); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(30*time.Second, 30*time.Second)
	challenge.Nonce = bytes.Repeat([]byte{43}, 32)
	if err := c.controlReceived(meterRaw(t, c, challenge, true), 1502); err != nil {
		t.Fatal("original thirty-second window never allowed later maintenance", err)
	}
	if c.serviceWindow == window || c.serviceWindow.wire.consumed() != 1502+28 {
		t.Fatal("new maintenance window did not start from its own receipt")
	}
	if !errors.Is(window.check(), context.DeadlineExceeded) {
		t.Fatal("old service window resurrected")
	}
}

func TestServiceMetadataCannotOutliveSemanticEndpointChange(t *testing.T) {
	c, f, p := confirmedMeterFixture(t)
	own := c.controlSendGuard(meterRaw(t, c, p.request, false))
	challenge := peerMeterChallenge(p)
	if err := c.controlReceived(meterRaw(t, c, challenge, true), 2000); err != nil {
		t.Fatal(err)
	}
	echo := c.controlSendGuard(meterRaw(t, c, replyControl(challenge, transport.Echo), false))
	window := c.serviceWindow
	cursor := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Revision.Network++
	f.snapshot.Network.Revision = f.snapshot.Revision.Network
	f.snapshot.Peers[0].Transport.Profiles[0].PeerEndpoints = []string{"192.0.2.21:51820"}
	f.snapshot.Peers[0].Transport.PeerAdvertisement.Endpoints[0].Endpoint = "192.0.2.21:51820"
	f.refresh(t, &cursor)
	if err := c.Update(t.Context(), f.verified); err != nil {
		t.Fatal(err)
	}
	if own(99) == nil || echo(99) == nil {
		t.Fatal("queued service metadata survived semantic endpoint change")
	}
	if c.serviceWindow != window {
		t.Fatal("map adoption replenished service bytes/deadline")
	}
}

func TestServiceGuardNarrowsPhysicalWriteDeadlineAndNeverWritesAfterQuota(t *testing.T) {
	c, f, p := confirmedMeterFixture(t)
	guard := c.controlSendGuard(meterRaw(t, c, p.request, false))
	f.clock.advance(2*time.Second, 2*time.Second)
	endpoint, err := c.bind.ParseEndpoint(p.assignment.peerEndpoint)
	if err != nil {
		t.Fatal(err)
	}
	socket := c.bind.socket.(*candidateSocketFixture)
	allowed := bytes.Repeat([]byte{8}, 317)
	if err := c.bind.SendGuarded([][]byte{allowed}, endpoint, []func(int) error{guard}); err != nil {
		t.Fatal(err)
	}
	sample, _ := f.clock.Sample()
	socket.mu.Lock()
	var deadline time.Time
	allowedWrites := 0
	for i, packet := range socket.writes {
		if bytes.Equal(packet.raw, allowed) {
			allowedWrites++
			deadline = socket.writeDeadlines[i]
		}
	}
	socket.mu.Unlock()
	if allowedWrites != 1 || deadline.IsZero() || deadline.After(sample.Wall.Add(time.Second)) {
		t.Fatal("specific original probe deadline replaced by fresh three seconds", deadline, sample.Wall)
	}
	window := c.serviceWindow
	if err := window.charge(maxProbeTrafficBytes - window.wire.consumed()); err != nil {
		t.Fatal(err)
	}
	// The fixture runs a live engine: authorized handshake/rekey writes may
	// interleave even after service quota exhaustion. Exercise that interleaving
	// deterministically, and identify the rejected physical frame itself rather
	// than mistaking every unrelated socket write for a service-quota bypass.
	independent := []byte("independent authorized ciphertext")
	if err := c.bind.Send([][]byte{independent}, endpoint); err != nil {
		t.Fatal("service quota stopped independent ciphertext", err)
	}
	rejected := []byte{3, 4}
	if err := c.bind.SendGuarded([][]byte{rejected}, endpoint, []func(int) error{guard}); !errors.Is(err, ErrProbeBudget) {
		t.Fatal("exhausted service budget reached physical sender", err)
	}
	socket.mu.Lock()
	rejectedWrites, independentWrites := 0, 0
	for _, packet := range socket.writes {
		if bytes.Equal(packet.raw, rejected) {
			rejectedWrites++
		}
		if bytes.Equal(packet.raw, independent) {
			independentWrites++
		}
	}
	socket.mu.Unlock()
	if rejectedWrites != 0 || independentWrites != 1 {
		t.Fatal("quota-rejected frame reached socket or independent ciphertext was lost", rejectedWrites, independentWrites)
	}
	if err := c.bind.Send([][]byte{{5}}, endpoint); err != nil {
		t.Fatal("probe quota stopped ordinary ciphertext", err)
	}
}

func TestServiceWindowClockFailureCannotBeRenewed(t *testing.T) {
	c, f, p := confirmedMeterFixture(t)
	challenge := peerMeterChallenge(p)
	if err := c.controlReceived(meterRaw(t, c, challenge, true), 1000); err != nil {
		t.Fatal(err)
	}
	window := c.serviceWindow
	f.clock.advance(-time.Millisecond, time.Millisecond)
	if err := c.chargeService(999, nil); err == nil {
		t.Fatal("clock rollback authorized service bytes")
	}
	f.clock.advance(31*time.Second, 31*time.Second)
	if err := c.chargeService(999, nil); err == nil || c.serviceWindow != window {
		t.Fatal("unsafe clock revived service receipt/window", err)
	}
}

func TestSupervisorLocalServiceQuotaKeepsSelectedDirectAndOldProofTime(t *testing.T) {
	route, n, f, _ := routedDirectFixture(t)
	n.cycle.cancel()
	cycle, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "55667788990011223344556677889900")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cycle.cancel)
	probe, err := n.direct.BeginProbe(cycle, cycle.id)
	if err != nil {
		t.Fatal(err)
	}
	guard := n.direct.controlSendGuard(meterRaw(t, n.direct, probe.request, false))
	if err := guard(1000); err != nil {
		t.Fatal(err)
	}
	window := n.direct.serviceWindow
	if err := window.charge(maxProbeTrafficBytes - window.wire.consumed()); err != nil {
		t.Fatal(err)
	}
	if err := guard(1001); !errors.Is(err, ErrProbeBudget) {
		t.Fatal(err)
	}
	if !errors.Is(probe.attempt.check(), ErrProbeBudget) {
		t.Fatal("asynchronous packet guard failure did not reach the actor")
	}
	oldProof, _ := f.clock.Sample()
	f.clock.advance(time.Millisecond, time.Millisecond)
	now, _ := f.clock.Sample()
	p := &supervisedRelay{direct: n.direct, route: route, directHealth: probe, directCycle: cycle, checkedDirect: oldProof}
	g := &transportSupervisor{config: supervisorConfig{probeInterval: time.Second}}
	g.healthDirect(p, now)
	if p.directHealth != nil || route.Current() != peerRouteDirect || p.checkedDirect != oldProof {
		t.Fatal("local quota evicted working Direct or refreshed its proof time")
	}
	f.clock.advance(2*time.Second, 2*time.Second)
	now, _ = f.clock.Sample()
	g.healthDirect(p, now) // Empty budget must not construct another own probe.
	if p.directHealth != nil || route.Current() != peerRouteDirect || n.direct.serviceWindow != window {
		t.Fatal("quota cooldown resumed probes early or reset the window")
	}
}

// This test isolates retained-channel metering with real pinned crypto. Receive/
// transmit eligibility is a deliberate unit seam after the cold own Echo; full
// three-proof bilateral activation is covered by the two-supervisor tests.
func TestRetainedControlMeterWithActualPinnedCryptoAndApplicationTraffic(t *testing.T) {
	testRetainedControlMeter(t, nil)
}

func testRetainedControlMeter(t *testing.T, kernel kernelPreparer) {
	t.Helper()
	for _, engine := range []string{transport.WireGuard, transport.AmneziaWG} {
		t.Run(engine, func(t *testing.T) {
			a := newCandidateFixture(t)
			profile := cipherProfile(engine)
			if profile.AWG != nil {
				profile.AWG.ContentPadding = transport.Range{} // Dynamic random trailers, S4 retained.
			}
			digest, err := transport.ProfileDigest(profile)
			if err != nil {
				t.Fatal(err)
			}
			plan := a.snapshot.Peers[0].Transport
			plan.Profiles[0].Profile, plan.Profiles[0].Digest = profile, digest
			caps := transport.Capabilities{Version: transport.Version, Engines: []transport.Capability{{Engine: engine, ProtocolVersion: profile.ProtocolVersion, ProfileVersion: transport.Version, CryptoSuite: transport.HybridSuite}}}
			a.snapshot.Node.Transport.Capabilities, plan.PeerAdvertisement.Capabilities = caps, caps
			a.snapshot.Node.Transport.Endpoints[0].ProfileDigest = digest
			plan.PeerAdvertisement.Endpoints[0].ProfileDigest = digest
			cursor := a.verified.Cursor()
			a.clock.advance(time.Millisecond, time.Millisecond)
			a.snapshot.Revision.Network++
			a.snapshot.Network.Revision++
			a.refresh(t, &cursor)
			b := reverseSearchFixture(t, a)
			fixtures := []*candidateFixture{a, b}
			sockets := []*searchSocket{{newCandidateSocketFixture(), netip.MustParseAddrPort("192.0.2.10:51821")}, {newCandidateSocketFixture(), netip.MustParseAddrPort("192.0.2.20:51820")}}
			for i, socket := range sockets {
				target := sockets[1-i]
				socket.forward = func(packet candidateDatagram) error {
					select {
					case target.reads <- candidateDatagram{packet.raw, socket.address}:
					case <-target.done:
					default:
					}
					return nil
				}
			}
			channels := make([]*assignedCipher, 2)
			cycles := make([]*probeCycle, 2)
			proofs := make([]*pathChallenge, 2)
			output := make(chan []byte, 4)
			const cid = "66778899001122334455667788990011"
			for i, f := range fixtures {
				socket := sockets[i]
				peer := f.snapshot.Peers[0].ID
				channels[i], err = prepareAssignedCipher(t.Context(), f.verified, f.lease, peer, profile.ID, f.profile.Keys.WireGuardPrivate, 1420, f.clock, func(raw []byte) error { output <- bytes.Clone(raw); return nil }, func(uint16) (candidateSocket, error) { return socket, nil }, kernel, 0, 0)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(channels[i].Close)
				cycles[i], err = newProbeCycle(t.Context(), f.clock, f.profile.ID, f.profile.Connection.Generation, cid)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(cycles[i].cancel)
				proofs[i], err = channels[i].BeginProbe(cycles[i], cid)
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := proofs[0].Send(); err != nil {
				t.Fatal(err)
			}
			select {
			case <-proofs[0].done:
			case <-time.After(2 * time.Second):
				t.Fatal("actual cold crypto did not return own Echo")
			}
			for i, c := range channels {
				cycles[i].cancel()
				c.bind.mu.Lock()
				c.bind.receiveConfirmed, c.bind.transmitConfirmed = true, true
				c.bind.mu.Unlock()
			}
			fresh, err := newProbeCycle(t.Context(), a.clock, a.profile.ID, 1, "77889900112233445566778899001122")
			if err != nil {
				t.Fatal(err)
			}
			defer fresh.cancel()
			proof, err := channels[0].BeginProbe(fresh, fresh.id)
			if err != nil {
				t.Fatal(err)
			}
			wireTotals := func() [2]int {
				var totals [2]int
				for i, s := range sockets {
					s.mu.Lock()
					for _, packet := range s.writes {
						totals[i] += len(packet.raw) + 28
					}
					s.mu.Unlock()
				}
				return totals
			}
			before := wireTotals()
			// Hold one encrypted application datagram in the simulated network
			// until the maintenance challenge has also reached the same socket.
			app := cipherIPv4("100.70.0.1", "100.70.0.2", 18)
			sender := sockets[0]
			holdNext := func(socket *searchSocket) (<-chan candidateDatagram, func(candidateDatagram) error) {
				held := make(chan candidateDatagram, 1)
				socket.mu.Lock()
				deliver := socket.forward
				socket.forward = func(packet candidateDatagram) error {
					socket.mu.Lock()
					socket.forward = deliver
					socket.mu.Unlock()
					held <- packet
					return nil
				}
				socket.mu.Unlock()
				return held, deliver
			}
			held, deliver := holdNext(sender)
			if err := channels[0].QueueApplication(app); err != nil {
				t.Fatal(err)
			}
			var inFlight candidateDatagram
			select {
			case inFlight = <-held:
			case <-time.After(time.Second):
				t.Fatal("application packet did not reach the public socket")
			}
			echoes, deliverEcho := holdNext(sockets[1])
			if err := proof.Send(); err != nil {
				t.Fatal(err)
			}
			select {
			case echo := <-echoes:
				challengeBytes := wireTotals()[0] - before[0] - len(inFlight.raw) - 28
				if challengeBytes <= 28 || fresh.wire.consumed() != challengeBytes || channels[1].serviceWindow.wire.consumed() != challengeBytes+len(echo.raw)+28 {
					t.Fatal("challenge and echo debits differ from individual socket writes")
				}
				if err := deliverEcho(echo); err != nil {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("maintenance echo did not reach the public socket")
			}
			select {
			case <-proof.done:
			case <-time.After(time.Second):
				t.Fatal("retained actual crypto did not return own Echo")
			}
			if _, err := proof.Evidence(); err != nil {
				t.Fatal(err)
			}
			if err := deliver(inFlight); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-output:
				if !bytes.Equal(got, app) {
					t.Fatal("reordered application payload changed")
				}
			case <-time.After(time.Second):
				t.Fatal("application datagram lost during maintenance exchange")
			}
			consumed := fresh.wire.consumed()
			after := wireTotals()
			sent, received := after[0]-before[0]-len(inFlight.raw)-28, after[1]-before[1]
			if sent == 0 || received == 0 || consumed != sent+received {
				t.Fatalf("service ledger %d, challenge wire %d, echo wire %d", consumed, sent, received)
			}
			plain := len(meterRaw(t, channels[0], proof.request, false))
			if consumed <= 2*(plain+28) || consumed != channels[0].serviceWindow.wire.consumed() || consumed != channels[1].serviceWindow.wire.consumed() {
				t.Fatal("actual bidirectional ciphertext size lost between supplier hooks and service ledger", consumed, plain, channels[0].serviceWindow.wire.consumed(), channels[1].serviceWindow.wire.consumed())
			}
			app = cipherIPv4("100.70.0.1", "100.70.0.2", 19)
			if err := channels[0].QueueApplication(app); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-output:
				if !bytes.Equal(got, app) {
					t.Fatal("control leaked into application output")
				}
			case <-time.After(time.Second):
				t.Fatal("actual app ciphertext did not cross retained channel")
			}
			if fresh.wire.consumed() != consumed || channels[0].serviceWindow.wire.consumed() != consumed || channels[1].serviceWindow.wire.consumed() != consumed {
				t.Fatal("application wire consumed probe/service allowance")
			}
			expiring, err := channels[0].BeginProbe(fresh, fresh.id)
			if err != nil {
				t.Fatal(err)
			}
			// Queue maintenance and app traffic behind the same closed wire
			// gate. The first packet's nonce expires before either can leave.
			gate := channels[0].bind.sendGate
			<-gate
			beforeExpiry := wireTotals()
			sender.mu.Lock()
			writeCount := len(sender.writes)
			sender.mu.Unlock()
			err = expiring.Send()
			if err == nil {
				err = channels[0].QueueApplication(app)
			}
			a.clock.advance(4*time.Second, 4*time.Second)
			gate <- struct{}{}
			if err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-output:
				if !bytes.Equal(got, app) {
					t.Fatal("application packet changed while maintenance expired")
				}
			case <-time.After(time.Second):
				t.Fatal("application queue stopped behind expired maintenance")
			}
			afterExpiry := wireTotals()
			sender.mu.Lock()
			outgoing := len(sender.writes) - writeCount
			sender.mu.Unlock()
			if !errors.Is(expiring.attempt.check(), context.DeadlineExceeded) || outgoing != 1 || afterExpiry[0] <= beforeExpiry[0] || afterExpiry[1] != beforeExpiry[1] || fresh.wire.consumed() != consumed {
				t.Fatal("expired maintenance emitted an echo or charged the wire ledger")
			}
			if err := channels[0].serviceWindow.charge(maxProbeTrafficBytes - consumed); err != nil {
				t.Fatal(err)
			}
			limited, err := channels[0].BeginProbe(fresh, fresh.id)
			if err != nil {
				t.Fatal(err)
			}
			if err := limited.Send(); err != nil && !errors.Is(err, ErrProbeBudget) {
				t.Fatal(err)
			}
			select {
			case <-limited.attempt.ctx.Done():
			case <-time.After(time.Second):
				t.Fatal("actual encrypted send did not report local quota exhaustion")
			}
			if !errors.Is(limited.attempt.check(), ErrProbeBudget) {
				t.Fatal("quota rejection looked like a remote path timeout")
			}
			app = cipherIPv4("100.70.0.1", "100.70.0.2", 20)
			if err := channels[0].QueueApplication(app); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-output:
				if !bytes.Equal(got, app) {
					t.Fatal("quota-rejected control leaked to app or duplicated a packet")
				}
			case <-time.After(time.Second):
				t.Fatal("probe quota interrupted actual retained application ciphertext")
			}
		})
	}
}
