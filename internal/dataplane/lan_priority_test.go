package dataplane

import (
	"testing"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func mixedLANOffer() coordinator.TransportProfileOffer {
	return coordinator.TransportProfileOffer{
		LocalEndpoints: []string{"192.0.2.1:2051", "192.168.1.10:56851"},
		PeerEndpoints:  []string{"192.0.2.1:2067", "192.168.1.20:54635"},
	}
}

func TestLANPriorityWindow(t *testing.T) {
	f := newCandidateFixture(t)
	cycle, err := newTimedProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "mixed", true)
	if err != nil {
		t.Fatal(err)
	}
	defer cycle.cancel()
	s := directSearch{parent: cycle}
	offer := mixedLANOffer()
	for _, i := range []int{0, 1} {
		single := coordinator.TransportProfileOffer{LocalEndpoints: offer.LocalEndpoints[i : i+1], PeerEndpoints: offer.PeerEndpoints[i : i+1]}
		if mixedLANOffers([]coordinator.TransportProfileOffer{single}) {
			t.Fatal("delayed single pair", i)
		}
	}
	s.mixedLAN = mixedLANOffers([]coordinator.TransportProfileOffer{offer})
	f.clock.advance(499*time.Millisecond, 499*time.Millisecond)
	if !s.waitForLAN() {
		t.Fatal("external pair admitted early")
	}
	f.clock.advance(time.Millisecond, time.Millisecond)
	if s.waitForLAN() {
		t.Fatal("external fallback delayed")
	}
}

func TestLANPrioritySignedOrdinals(t *testing.T) {
	for _, order := range [][]uint32{{0, 1, 2, 3}, {3, 0, 1, 2}} {
		r := pairSweep{ready: order}
		r.a.offer = mixedLANOffer()
		r.a.plan.LocalNodeID, r.a.plan.PeerNodeID = "a", "b"
		if index, ok := r.takeReady(true); !ok || index != 3 {
			t.Fatal("did not prefer LAN", index)
		}
		if _, ok := r.takeReady(true); ok {
			t.Fatal("mixed source treated as LAN")
		}
		if index, ok := r.takeReady(false); !ok || index != 0 {
			t.Fatal("lost public fallback")
		}
	}
}

func TestLANPriorityHairpin(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	for name, scenario := range map[string]directTestScenario{"external_hint": directTestHairpin, "late_LAN": directTestLateLAN} {
		t.Run(name, func(t *testing.T) {
			exerciseDirectSelection(t, false, false, 0, backend, backend, false, nil, false, nil, scenario)
		})
	}
}

func TestLANImprovementPreservesHealthAndRecovery(t *testing.T) {
	route, n, f, _ := routedDirectFixture(t)
	n.cycle.cancel()
	p := &supervisedRelay{route: route, direct: n.direct}
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	g := &transportSupervisor{budget: budget, ctx: t.Context(), clock: f.clock, profile: f.profile.ID, generation: 1, wake: make(chan struct{}, 1)}
	begin := func() {
		cycle, err := newTimedProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "improve", true)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cycle.cancel)
		p.search = &directSearch{parent: cycle, improving: true}
	}
	begin()
	now, _ := f.clock.Sample()
	g.healthDirect(p, now)
	if p.directHealth == nil {
		t.Fatal("LAN search suspended health checks")
	}
	defer p.directCycle.cancel()
	g.finishSearch(p, true, "LAN unavailable")
	if p.cooldown == nil || route.Current() != peerRouteDirect || p.direct != n.direct {
		t.Fatal("failed upgrade disturbed Direct or lost backoff")
	}
	route.FailDirect(p.direct, "network lost")
	g.stopLANImprovement(p)
	if p.cooldown != nil || p.failures != 0 {
		t.Fatal("LAN backoff blocked recovery")
	}
	begin()
	active := p.search.parent
	g.stopLANImprovement(p)
	if p.search != nil || active.check() == nil {
		t.Fatal("obsolete search still active")
	}
}
