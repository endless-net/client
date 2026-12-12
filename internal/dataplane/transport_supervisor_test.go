package dataplane

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestSupervisorLateHealthCollectionPreservesConfirmedRelay(t *testing.T) {
	channel, f, probe := relayHealthFixture(t)
	route, err := newPeerRoute(channel, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	packets, _ := switchFixture(t, f)
	p := &supervisedRelay{channel: channel, route: route}
	g := &transportSupervisor{current: f.verified, lease: f.lease, packets: packets, peers: map[string]*supervisedRelay{"peer": p}}
	g.snapshot, err = f.verified.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	g.primary = &Engine{direct: newDirectTracker()}
	for i := 0; i < 2; i++ {
		if i == 1 {
			cycle, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "112233445566778899aabbccddeeff01")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(cycle.cancel)
			probe, err = channel.BeginHealth(cycle)
			if err != nil {
				t.Fatal(err)
			}
		}
		p.cycle, p.health = probe.attempt.cycle, probe
		if err := probe.Send(); err != nil {
			t.Fatal(err)
		}
		if err := probe.receive(replyControl(probe.request, transport.Echo)); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			f.clock.advance(4*time.Second, 4*time.Second)
		}
		now, _ := f.clock.Sample()
		g.collectHealth(now, nil)
		if view := p.probeWindow.snapshot(); view == nil || view.Completed != 1 || view.TimedOut != 0 {
			t.Fatal("Relay proof counted incorrectly or late collection changed counters", view)
		}
		g.publishTransportStatus(now)
		if selected := g.status[0].SelectedCandidate; selected == nil || selected.ProbeStatistics == nil || selected.ProbeStatistics.Completed != 1 || selected.Rtt.AsDuration() != p.relayRTT {
			t.Fatal("Relay RTT and counters not published atomically", selected)
		}
		if packets.outputChoices()["peer"] != peerRouteRelay || p.checkedRelay.Wall.IsZero() || (i == 1 && p.checkedRelay == now) {
			t.Fatal("late collection cleared the route or renewed its proof")
		}
	}
}

func TestSupervisorRetainsCompletedRelayDialDuringMapHandoff(t *testing.T) {
	connection, f, _, _ := relayPipeFixture(t)
	completed := make(chan supervisorDialResult, 1)
	completed <- supervisorDialResult{transport: connection}
	g := &transportSupervisor{ctx: t.Context(), lease: f.lease, current: f.verified, config: supervisorConfig{maxPeers: 1}, dial: &supervisorDial{cancel: func() {}, done: completed}}
	now, _ := f.clock.Sample()
	f.lease.PausePackets(true)
	g.ensureMux(now)
	if g.dial == nil || g.dial.result == nil || g.mux != nil || !connection.connected() {
		t.Fatal("temporary source fence discarded a completed dial or admitted it as ready")
	}
	g.ensureMux(now)
	if g.dial == nil || !connection.connected() {
		t.Fatal("consumed result was reread or closed on the next actor step")
	}
	cursor := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Revision.Network++
	f.snapshot.Network.Revision = f.snapshot.Revision.Network
	f.refresh(t, &cursor)
	g.current = f.verified
	f.lease.PausePackets(false)
	g.ensureMux(now)
	if g.dial != nil || g.mux == nil || g.mux.transport != connection || g.selectedRelay != connection.edge.ID || !connection.connected() {
		t.Fatal("completed dial was not revalidated against the current map")
	}
	t.Cleanup(g.mux.Close)
}

func TestSupervisorShutdownClosesConsumedPendingDial(t *testing.T) {
	connection, _, _, _ := relayPipeFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	g := &transportSupervisor{ctx: ctx, cancel: cancel, done: make(chan struct{}), config: supervisorConfig{probeInterval: time.Second}, dial: &supervisorDial{cancel: func() {}, done: make(chan supervisorDialResult), result: &supervisorDialResult{transport: connection}}}
	go g.run()
	select {
	case <-g.done:
	case <-time.After(time.Second):
		t.Fatal("shutdown waited again on an already consumed dial result")
	}
	if connection.connected() {
		t.Fatal("shutdown leaked the pending Relay socket")
	}
}

func TestRelayAdmissionDoesNotStarveBehindUnconfirmedPassivePeers(t *testing.T) {
	f := newCandidateFixture(t)
	base, err := json.Marshal(f.snapshot.Peers[0])
	if err != nil {
		t.Fatal(err)
	}
	f.snapshot.Peers = nil
	for i, id := range []string{"aaa-first", "aaa-second", "peer-third"} {
		var peer coordinator.Peer
		if err := json.Unmarshal(base, &peer); err != nil {
			t.Fatal(err)
		}
		private, err := ecdh.X25519().NewPrivateKey(bytes.Repeat([]byte{byte(84 + i)}, 32))
		if err != nil {
			t.Fatal(err)
		}
		peer.ID, peer.PublicKey = id, base64.StdEncoding.EncodeToString(private.PublicKey().Bytes())
		peer.AllowedIPs = []string{fmt.Sprintf("100.70.0.%d/32", i+2)}
		peer.ACLGrants[0].DestinationCIDRs = append([]string(nil), peer.AllowedIPs...)
		peer.Transport.PeerNodeID, peer.Transport.PeerPublicKey = peer.ID, peer.PublicKey
		f.snapshot.Peers = append(f.snapshot.Peers, peer)
	}
	cursor := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Revision.Network++
	f.snapshot.Network.Revision = f.snapshot.Revision.Network
	f.refresh(t, &cursor)
	f.withRelay(t)
	connection, _, _, _ := relayPipeFixtureFor(t, f)
	mux, err := newRelayMux(t.Context(), connection, 3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mux.Close)
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(3)
	if err != nil {
		t.Fatal(err)
	}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, private: f.profile.Keys.WireGuardPrivate, budget: budget, packets: packets, mux: mux, peers: make(map[string]*supervisedRelay), config: supervisorConfig{mtu: 576}}
	t.Cleanup(func() {
		for id := range g.peers {
			g.dropPeer(id)
		}
	})
	g.ensurePeers()
	if len(g.peers) != 2 || g.peers["peer-third"] != nil {
		t.Fatal("single actor step exceeded constructor admission bound")
	}
	g.ensurePeers()
	if g.peers["peer-third"] == nil || g.peers["peer-third"].channel == nil || len(budget.engines) != 3 {
		t.Fatal("passive unconfirmed peers starved the next peer")
	}
	if len(budget.probes) != 0 {
		t.Fatal("construction created own probes or inferred readiness")
	}
	g.retire("aaa-first")
	g.retire("aaa-second")
	g.ensurePeers()
	if g.peers["peer-third"].channel == nil || g.peers["aaa-first"].channel == nil || g.peers["aaa-second"].channel == nil {
		t.Fatal("rotating reconstruction lost unrelated peer channel")
	}
}

func TestLazyPeerAdmissionUsesAuthorizedPacketsAndReleasesIdleCipher(t *testing.T) {
	f := candidateAccountFixture(t, transport.AmneziaWG, time.Now().UTC(), "account", nil)
	f.withRelay(t)
	store, _ := hintStoreFixture(t, f)
	var err error
	f.lease, err = connectivity.NewProfileLease(t.Context(), f.clock, f.profile.ID, f.verified.IntentGeneration(), store)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.lease.Confirm(f.verified); err != nil {
		t.Fatal(err)
	}
	connection, _, _, _ := relayPipeFixtureFor(t, f)
	mux, err := newRelayMux(t.Context(), connection, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mux.Close)
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(2)
	if err != nil {
		t.Fatal(err)
	}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, private: f.profile.Keys.WireGuardPrivate, budget: budget, packets: packets, mux: mux, peers: make(map[string]*supervisedRelay), config: supervisorConfig{mtu: 576}}
	t.Cleanup(func() {
		for id := range g.peers {
			g.dropPeer(id)
		}
	})
	g.ensurePeers()
	if len(g.peers) != 0 {
		t.Fatal("idle map opened relay channel")
	}
	g.setPublicationPeers(func() map[string]string { return map[string]string{"peer": "wrong key"} })
	g.ensurePeers()
	if len(g.peers) != 0 {
		t.Fatal("forwarding target with wrong public key opened relay channel")
	}
	g.setPublicationPeers(func() map[string]string { return map[string]string{"peer": f.snapshot.Peers[0].PublicKey} })
	g.ensurePeers()
	if g.peers["peer"] == nil {
		t.Fatal("authorized forwarding backend remained idle")
	}
	g.setPublicationPeers(nil)
	g.ensurePeers()
	if len(g.peers) != 0 {
		t.Fatal("withdrawn forwarding target remained active")
	}
	raw := switchPacket(t, packets, false, 1)
	foreign := slices.Clone(raw)
	foreign[19] ^= 0xff
	if !errors.Is(packets.send(foreign), ErrNoAuthority) {
		t.Fatal("foreign destination admitted")
	}
	g.ensurePeers()
	if len(g.peers) != 0 {
		t.Fatal("denied traffic opened relay channel")
	}
	if err := packets.send(raw); err != nil {
		t.Fatal(err)
	}
	g.ensurePeers()
	if p := g.peers["peer"]; p == nil || p.channel == nil {
		t.Fatal("authorized traffic did not open relay")
	}
	packets.mu.Lock()
	packets.activity["peer"] = time.Now().Add(-peerIdleInterval)
	packets.mu.Unlock()
	g.ensurePeers()
	if len(g.peers) != 0 {
		t.Fatal("idle cipher retained")
	}
	setLocal := func(values managedsettings.Values) {
		t.Helper()
		if err := store.UpdateCurrent(t.Context(), func(saved *state.State) error {
			profile := saved.Profiles[f.profile.ID]
			profile.Preferences = values
			saved.Profiles[profile.ID] = profile
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		g.ensurePeers()
	}
	setLocal(managedsettings.Values{managedsettings.LazyConnections: false})
	if g.peers["peer"] == nil {
		t.Fatal("local opt-out did not open an idle peer on the existing map")
	}
	setLocal(nil)
	if g.peers["peer"] != nil {
		t.Fatal("reset did not restore on-demand admission on the existing map")
	}
	packets.remoteDemand("foreign")
	g.ensurePeers()
	if len(g.peers) != 0 {
		t.Fatal("foreign peer signaled demand")
	}
	packets.remoteDemand("peer")
	g.ensurePeers()
	if g.peers["peer"] == nil {
		t.Fatal("current peer did not wake channel")
	}
}

func TestSupervisorSelectsActualEncryptedRelayAfterOwnProofAndRoutesNativePackets(t *testing.T) {
	testSupervisorEncryptedRelay(t, false)
}

func TestLazySupervisorDeliversTriggerPacketThroughEncryptedRelay(t *testing.T) {
	testSupervisorEncryptedRelay(t, true)
}

func testSupervisorEncryptedRelay(t *testing.T, lazy bool) {
	t.Helper()
	f := newCandidateFixture(t)
	a := f.assignment(t)
	// This peer tests Relay health without negotiating a concurrent Direct path.
	plan := f.snapshot.Peers[0].Transport
	plan.Availability = coordinator.TransportUnconfigured
	plan.Profiles = []coordinator.TransportProfileOffer{}
	plan.PeerAdvertisement.Endpoints = []coordinator.TransportEndpoint{}
	f.snapshot.Network.ClientSettings = &coordinator.MapClientSettings{SourceRevision: 2, LazyConnectionsEnabled: lazy}
	f.withRelay(t)
	connection, _, sent, inject := relayPipeFixtureFor(t, f)
	packets, native := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := budget.reserve(f.lease, "", enginePrimary)
	if err != nil {
		t.Fatal(err)
	}
	primary, err := NewEngine(wireGuardPort{packets.primary}, &inertBind{}, 1, 51820, f.lease)
	if err != nil {
		slot.release()
		t.Fatal(err)
	}
	primary.reservation = slot
	t.Cleanup(primary.Close)
	if err := primary.Apply(t.Context(), f.verified, f.profile.Keys.WireGuardPrivate); err != nil {
		t.Fatal(err)
	}
	local, peer, err := a.addresses()
	if err != nil {
		t.Fatal(err)
	}
	seen, gate := make(chan struct{}, 1), make(chan struct{})
	dropped := make(chan string, 1)
	var dropEcho atomic.Bool
	var release sync.Once
	unblock := func() { release.Do(func() { close(gate) }) }
	defer unblock()
	wire := &memoryWireBind{address: a.peer.Endpoint}
	remoteBind := &relayCryptoFixtureBind{cipherFixtureBind: &cipherFixtureBind{memoryWireBind: wire}, emit: func(raw []byte) { inject("peer", raw) }}
	var remote *peerCipher
	applications := make(chan []byte, 1)
	port, err := newPacketPort(t.Context(), 576, f.lease.Permissions, func(raw []byte) error {
		value, claimed, err := decodeControlPacket(raw, local, peer)
		if err != nil {
			return err
		}
		if claimed {
			if dropEcho.Load() {
				if value.Kind == transport.Challenge {
					select {
					case dropped <- value.CandidateID:
					default:
					}
				}
				return nil
			}
			select {
			case seen <- struct{}{}:
			default:
			}
			select {
			case <-gate:
			case <-t.Context().Done():
				return t.Context().Err()
			}
			reply, err := controlPacket(peer, local, replyControl(value, transport.Echo))
			if err != nil {
				return err
			}
			return remote.Queue(reply, true)
		}
		select {
		case applications <- bytes.Clone(raw):
		default:
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	remote, err = newPeerCipher(t.Context(), coordinator.Node{ID: a.peer.ID, PublicKey: a.peer.PublicKey, AssignedIP: peer.String()}, coordinator.Peer{ID: a.local.ID, PublicKey: a.local.PublicKey, AllowedIPs: []string{local.String() + "/32"}, ACLRestricted: true, Endpoint: a.localEndpoint}, bytes.Repeat([]byte{84}, 32), relayBaseline(), port, remoteBind)
	if err != nil {
		_ = port.Close()
		t.Fatal(err)
	}
	t.Cleanup(remote.Close)
	go func() {
		for {
			select {
			case <-connection.done:
				return
			case <-t.Context().Done():
				return
			case frame := <-sent:
				socket := wire.socket.Load()
				if socket != nil {
					select {
					case <-socket.done:
						return
					case socket.packets <- memoryWirePacket{data: bytes.Clone(frame.Payload), source: a.localEndpoint}:
					}
				}
			}
		}
	}()
	g, err := newTransportSupervisor(t.Context(), f.verified, f.lease, f.clock, f.profile.ID, 1, f.profile.Keys.WireGuardPrivate, budget, packets, primary, supervisorConfig{relay: connection.config, probeInterval: 10 * time.Second, retry: time.Second, mtu: 576, maxPeers: 1, listenCandidate: func(string, string, uint16) (candidateSocket, error) { return newCandidateSocketFixture(), nil }}, func(context.Context, connectivity.Map, string) (*RelayTransport, error) { return connection, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	defer unblock() // release a blocked peer writer before closing its engine
	raw := cipherIPv4(local.String(), peer.String(), 7)
	if lazy {
		native.input <- raw
	}
	select {
	case <-seen:
	case <-time.After(time.Second):
		t.Fatal("supervisor did not send an own challenge through actual WG")
	}
	if len(g.outputChoices()) != 0 {
		t.Fatal("TLS Ready/handshake selected a peer route before own echo")
	}
	for _, printed := range []string{fmt.Sprint(g), fmt.Sprintf("%#v", g)} {
		if printed != "[private peer transport supervisor]" {
			t.Fatal("unsafe supervisor formatting")
		}
	}
	unblock()
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for g.outputChoices()["peer"] != peerRouteRelay {
		select {
		case <-deadline.C:
			t.Fatal("own encrypted echo did not select Relay")
		case <-tick.C:
		}
	}
	if !lazy {
		native.input <- raw
	}
	select {
	case got := <-applications:
		if !bytes.Equal(got, raw) || len(packets.primary.queue) != 0 {
			t.Fatal("native Relay packet changed or was duplicated through primary")
		}
	case <-time.After(time.Second):
		t.Fatal("native packet did not traverse selected encrypted Relay")
	}
	reverse := cipherIPv4(peer.String(), local.String(), 8)
	if err := remote.Queue(reverse, false); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-native.output:
		if !bytes.Equal(got, reverse) {
			t.Fatal("native ingress changed")
		}
	case <-time.After(time.Second):
		t.Fatal("authenticated peer frame did not reach current native sink")
	}
	f.lease.PausePackets(true)
	g.notify()
	if connection.authorityGone() || !connection.connected() || g.outputChoices()["peer"] != peerRouteNone {
		t.Fatal("temporary pause destroyed socket or retained app availability")
	}
	f.lease.PausePackets(false)
	if g.outputChoices()["peer"] != peerRouteRelay {
		t.Fatal("unchanged Relay failed to resume")
	}
	// A known cryptographic session may retain existing flows when the remote
	// peer cannot answer a new health probe (for example its offline gate).
	dropEcho.Store(true)
	f.clock.advance(10*time.Second, 10*time.Second)
	g.notify()
	var cycleID string
	select {
	case cycleID = <-dropped:
	case <-time.After(time.Second):
		t.Fatal("next health probe was not scheduled")
	}
	// Other transport probes share the budget. Observe the permit for the
	// challenge the fixture actually dropped, before advancing its clock.
	var healthPermit *probePermit
	budget.mu.Lock()
	for permit := range budget.probes {
		if permit.attempt.cycle.id == cycleID {
			healthPermit = permit
			break
		}
	}
	budget.mu.Unlock()
	if healthPermit == nil {
		t.Fatal("dropped health probe has no active permit")
	}
	f.clock.advance(4*time.Second, 4*time.Second)
	g.notify()
	expired := time.NewTimer(time.Second)
	defer expired.Stop()
	for {
		budget.mu.Lock()
		pending := budget.probes[healthPermit]
		budget.mu.Unlock()
		if !pending {
			break
		}
		select {
		case <-expired.C:
			t.Fatal("expired health permit was retained")
		case <-tick.C:
		}
	}
	if !connection.connected() || g.outputChoices()["peer"] != peerRouteRelay {
		t.Fatal("missed health reply destroyed an established Relay")
	}
	packets.mu.Lock()
	route := packets.routes["peer"]
	packets.mu.Unlock()
	route.mu.Lock()
	channel := route.relay
	route.mu.Unlock()
	channel.sessionLost.Store(true) // synthetic upstream expiry signal, not timer evidence
	if g.outputChoices()["peer"] != peerRouteNone {
		t.Fatal("expired crypto session remained selected")
	}
	channel.sessionLost.Store(false)
	if g.outputChoices()["peer"] != peerRouteNone {
		t.Fatal("new session without fresh own echo resurrected path proof")
	}
	g.Close()
	budget.mu.Lock()
	engines, probes := len(budget.engines), len(budget.probes)
	budget.mu.Unlock()
	if engines != 1 || probes != 0 || !bytes.Equal(g.private, make([]byte, 32)) {
		t.Fatal("completed supervisor close leaked workers/probes/private key")
	}
}

func TestCompiledAdvertisementReturnsIndependentProducerValidatedMetadata(t *testing.T) {
	ad := transportAdvertisement(7)
	if err := coordinator.ValidateTransportAdvertisement(ad); err != nil {
		t.Fatal(err)
	}
	if len(ad.ProposedProfiles) != len(ad.Capabilities.Engines) {
		t.Fatal("each compiled transport must offer an executable profile")
	}
	renewed := transportAdvertisement(7)
	for i, p := range ad.ProposedProfiles {
		digest, err := transport.ProfileDigest(p)
		next, nextErr := transport.ProfileDigest(renewed.ProposedProfiles[i])
		if err != nil || nextErr != nil || digest != next {
			t.Fatal("an endpoint renewal changed the proposal")
		}
		if p.AWG != nil {
			p.AWG.HeaderProtectionKey[0] ^= 1
			if p.AWG.HeaderProtectionKey[0] == renewed.ProposedProfiles[i].AWG.HeaderProtectionKey[0] {
				t.Fatal("announcements share mutable header protection material")
			}
		}
	}
	ad.Capabilities.Engines[0].ProtocolVersion = "changed"
	if fresh := transportAdvertisement(7); coordinator.ValidateTransportAdvertisement(fresh) != nil || len(fresh.Endpoints) != 0 {
		t.Fatal("caller changed compiled capabilities or a fictitious listener was advertised")
	}
}

func TestUnderlayChangeDiscardsCompletedDialFromPreviousNetwork(t *testing.T) {
	connection, f, _, _ := relayPipeFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	g := &transportSupervisor{ctx: t.Context(), lease: f.lease, current: f.verified, selectedRelay: "old", dial: &supervisorDial{cancel: cancel, result: &supervisorDialResult{transport: connection}}}
	g.resetUnderlay()
	now, _ := f.clock.Sample()
	g.ensureMux(now)
	if ctx.Err() == nil || g.mux != nil || g.dial != nil || connection.connected() || g.selectedRelay != "" {
		t.Fatal("stale dial survived network switch")
	}
}
