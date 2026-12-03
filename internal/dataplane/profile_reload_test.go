package dataplane

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestProfileReloadPreservesSearchDeadlineAndWireQuota(t *testing.T) {
	f := newCandidateFixture(t)
	g := &transportSupervisor{snapshot: f.snapshot}
	p := &supervisedRelay{scope: packetBinding{peerID: "peer"}}
	g.refreshProfileSet(p)
	original := append([]coordinator.TransportProfileOffer{}, g.offers(p)...)
	id := original[0].Profile.ID
	parent, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "reload")
	if err != nil {
		t.Fatal(err)
	}
	defer parent.cancel()
	wire := &probeWireBudget{used: 65000}
	s := &directSearch{parent: parent, order: []string{id}, tried: map[string]bool{id: true}, seen: map[string]bool{"old-candidate": true}, traffic: map[string]*probeWireBudget{id: wire}}
	p.search = s
	f.clock.advance(29*time.Second, 29*time.Second)
	changed := original[0]
	changed.Digest = "changed-digest"
	g.snapshot.Peers[0].Transport.Profiles = []coordinator.TransportProfileOffer{changed}
	g.refreshProfileSet(p)
	if s.tried[id] || s.parent != parent || s.traffic[id] != wire || wire.consumed() != 65000 || !s.seen["old-candidate"] {
		t.Fatal("reload renewed search authority or quota, or skipped changed profile")
	}
	// Removing and restoring A must retain its original ledger and nonce fence.
	g.snapshot.Peers[0].Transport.Profiles = []coordinator.TransportProfileOffer{}
	g.refreshProfileSet(p)
	if len(s.order) != 0 {
		t.Fatal("removed profile retained in search order")
	}
	g.snapshot.Peers[0].Transport.Profiles = original
	g.refreshProfileSet(p)
	if len(s.order) != 1 || s.order[0] != id || s.traffic[id] != wire || !s.seen["old-candidate"] {
		t.Fatal("returning profile lost original accounting")
	}
	f.clock.advance(time.Second, time.Second)
	if err := parent.check(); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("reload extended original deadline: %v", err)
	}
}

func TestProfileReloadResetsCooldownOnlyForChangedProfileSet(t *testing.T) {
	f := newCandidateFixture(t)
	g := &transportSupervisor{snapshot: f.snapshot}
	p := &supervisedRelay{scope: packetBinding{peerID: "peer"}}
	g.refreshProfileSet(p)
	sample, err := f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	delay, err := connectivity.NewRetryDelay(f.clock, f.profile.ID, 1, sample, 300*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	p.cooldown, p.failures, p.resumeProfile = delay, 6, "resume"
	g.snapshot.Revision.Network++
	// Replaying the same signed addresses only renews their authority.
	g.refreshProfileSet(p)
	if p.cooldown != delay || p.failures != 6 || p.resumeProfile != "resume" {
		t.Fatal("unrelated map renewal or endpoint ACK reset backoff")
	}
	offer := &g.snapshot.Peers[0].Transport.Profiles[0]
	offer.PeerEndpoints = []string{"192.0.2.99:51820", "192.0.2.99:51821"}
	g.refreshProfileSet(p)
	if p.cooldown != nil || p.failures != 0 {
		t.Fatal("new remote mapping did not wake discovery")
	}
	p.cooldown, p.failures = delay, 6
	slices.Reverse(offer.PeerEndpoints)
	g.refreshProfileSet(p)
	if p.cooldown != delay || p.failures != 6 {
		t.Fatal("reordered candidates woke discovery")
	}
	offer.LocalEndpoints = []string{"192.0.2.89:51820"}
	g.refreshProfileSet(p)
	if p.cooldown != nil || p.failures != 0 {
		t.Fatal("new local address did not wake discovery")
	}
	p.cooldown, p.failures = delay, 6
	g.snapshot.Peers[0].Transport.Profiles[0].Digest = "changed-digest"
	g.refreshProfileSet(p)
	if p.cooldown != nil || p.failures != 0 || p.resumeProfile != "" {
		t.Fatal("new profile configuration did not resume discovery")
	}
}

func TestWatchStreamRotationPreservesPeerCooldown(t *testing.T) {
	delay := new(connectivity.RetryDelay)
	p := &supervisedRelay{cooldown: delay, failures: 3}
	g := transportSupervisor{peers: map[string]*supervisedRelay{"peer": p}}
	for range 6 {
		inbox := make(chan transport.Control, 1)
		inbox <- transport.Control{Kind: transport.Prepare}
		g.config.signals = testSignalPath{incoming: inbox}
		pending := g.pendingSignals(nil)
		if len(pending) != 1 || pending[0].Kind != transport.Prepare || p.cooldown != delay || p.failures != 3 {
			t.Fatal("rotated stream lost signal or retry state")
		}
	}
}

func TestRelayRecoveryPreservesDirectRetryAfterFreshEcho(t *testing.T) {
	n, f := qualifiedNegotiation(t)
	route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	delay := new(connectivity.RetryDelay)
	p := &supervisedRelay{channel: n.relay, route: route, cooldown: delay, failures: 6}
	unrelated := &supervisedRelay{cooldown: delay, failures: 6}
	packets, _ := switchFixture(t, f)
	g := transportSupervisor{peers: map[string]*supervisedRelay{"peer": p, "other": unrelated}, packets: packets, current: f.verified, lease: f.lease}
	collect := func() {
		now, err := f.clock.Sample()
		if err != nil {
			t.Fatal(err)
		}
		g.collectHealth(now, map[string]bool{"peer": true})
	}
	prepare := func() {
		p.health = routeRelayProof(t, n, f)
		p.cycle = p.health.attempt.cycle
	}
	prepare()
	collect()
	if p.cooldown != delay {
		t.Fatal("first relay proof reset delay")
	}
	prepare()
	n.relay.lossGeneration.Add(1)
	collect()
	if p.cooldown != delay {
		t.Fatal("stale relay proof reset delay")
	}
	prepare()
	collect()
	if p.cooldown != delay || p.failures != 6 || unrelated.cooldown != delay || route.Current() != peerRouteRelay {
		t.Fatal("relay recovery changed Direct retry state or failed to restore Relay")
	}
	prepare()
	collect()
	if p.cooldown != delay {
		t.Fatal("periodic health check reset delay twice")
	}
}

func TestDirectSearchAdmissionAfterRecovery(t *testing.T) {
	for _, scenario := range []string{"remote port", "unchanged", "quiet UDP", "process restart", "clock unsafe", "revoked"} {
		t.Run(scenario, func(t *testing.T) {
			f := newCandidateFixture(t)
			budget, err := newTransportBudget(1)
			if err != nil {
				t.Fatal(err)
			}
			packets, _ := switchFixture(t, f)
			scope := packets.pairs["peer"]
			p := &supervisedRelay{scope: scope, route: &peerRoute{lease: f.lease, peerID: scope.peerID, peerKey: scope.peerKey}}
			g := transportSupervisor{ctx: t.Context(), clock: f.clock, current: f.verified, desired: f.verified, lease: f.lease, profile: f.profile.ID, generation: 1, budget: budget, packets: packets, peers: map[string]*supervisedRelay{"peer": p}, config: supervisorConfig{signals: testSignalPath{}}}
			g.applyDesired()
			now, _ := f.clock.Sample()
			pause := 30 * time.Minute
			if scenario == "quiet UDP" {
				pause = 15 * time.Second
			}
			p.cooldown, err = connectivity.NewRetryDelay(f.clock, g.profile, 1, now, pause)
			if err != nil {
				t.Fatal(err)
			}
			if g.startSearch(p) == nil {
				t.Fatal("discovery ignored the unexpired delay")
			}
			switch scenario {
			case "remote port", "unchanged", "revoked", "clock unsafe":
				cursor := f.verified.Cursor()
				f.clock.advance(time.Millisecond, time.Millisecond)
				f.snapshot.Revision.Network++
				f.snapshot.Network.Revision++
				if scenario != "unchanged" {
					plan := f.snapshot.Peers[0].Transport
					plan.PeerAdvertisement.Endpoints[0].Endpoint = "192.0.2.20:51822"
					plan.Profiles[0].PeerEndpoints[0] = "192.0.2.20:51822"
				}
				f.refresh(t, &cursor)
				if err := packets.Update(f.verified); err != nil {
					t.Fatal(err)
				}
				g.desired = f.verified
				if scenario == "clock unsafe" {
					p.retryBlocked = true
				}
				g.applyDesired()
				if scenario == "revoked" {
					f.lease.Revoke()
				}
			case "quiet UDP":
				f.clock.advance(pause-time.Nanosecond, pause-time.Nanosecond)
				if g.startSearch(p) == nil {
					t.Fatal("quiet network retried before deadline")
				}
				f.clock.advance(time.Nanosecond, time.Nanosecond)
			case "process restart":
				// The local actor is rebuilt from the same signed intent. A retry or
				// proof from a previous process has no authority in the new actor.
				p = &supervisedRelay{scope: scope, route: &peerRoute{lease: f.lease, peerID: scope.peerID, peerKey: scope.peerKey}}
			}
			err = g.startSearch(p)
			want := scenario != "unchanged" && scenario != "revoked" && scenario != "clock unsafe"
			if (err == nil) != want || (p.search != nil) != want {
				t.Fatalf("search=%t err=%v want=%t", p.search != nil, err, want)
			}
			if p.search != nil {
				defer g.finishSearch(p, false, "")
				if p.search.candidate != nil || p.route.Current() == peerRouteDirect {
					t.Fatal("wake promoted an unproven path")
				}
			}
		})
	}
}
