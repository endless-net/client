package dataplane

import (
	"context"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
)

func TestProbeWindowSeparatesTimeoutFromLocalFailuresAndPendingChecks(t *testing.T) {
	at := connectivity.ClockSample{Epoch: "boot", Wall: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}
	var w pathProbeWindow
	w.selectPath(probeWindowKey{kind: peerRouteRelay, epoch: 1}, at)
	if w.snapshot() != nil {
		t.Fatal("pending check became a measured zero")
	}
	for _, err := range []error{context.Canceled, ErrProbeBudget, ErrNoAuthority, connectivity.ErrClock} {
		w.record(at, err, true)
	}
	w.record(at, context.DeadlineExceeded, false)
	if w.snapshot() != nil {
		t.Fatal("local failure became a network loss")
	}
	w.record(at, nil, true)
	w.record(at, context.DeadlineExceeded, true)
	view := w.snapshot()
	if view.Completed != 2 || view.TimedOut != 1 {
		t.Fatal(view)
	}
	view.Completed = 999
	if w.snapshot().Completed != 2 {
		t.Fatal("reader changed actor counters")
	}
}

func TestProbeWindowResetsForRouteEndpointCipherAndClockChanges(t *testing.T) {
	at := connectivity.ClockSample{Epoch: "boot", Wall: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}
	var w pathProbeWindow
	key := probeWindowKey{kind: peerRouteRelay, epoch: 1, relay: &relayCipher{}}
	w.selectPath(key, at)
	w.record(at, context.DeadlineExceeded, true)
	w.selectPath(key, at)
	if w.snapshot().TimedOut != 1 {
		t.Fatal("ordinary publication reset counters")
	}
	for _, change := range []func(){
		func() { key.epoch++ },
		func() { key.relayLoss++ },
		func() { key.relay = &relayCipher{} },
		func() { key.kind, key.direct, key.relay = peerRouteDirect, &assignedCipher{}, nil },
		func() { key.endpoint = "198.51.100.2:30000" },
		func() { key.revision++ },
		func() { key.direct = &assignedCipher{} },
		func() { at.Epoch += "next" },
		func() { key.kind = peerRouteNone },
	} {
		change()
		w.selectPath(key, at)
		if w.snapshot() != nil {
			t.Fatal("new route inherited old loss counters", key.kind)
		}
		w.record(at, nil, true)
	}
}

func TestSelectedDirectHealthRecordsSuccessOnceAndSentTimeouts(t *testing.T) {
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
	p := &supervisedRelay{route: route, direct: n.direct, directHealth: probe, directCycle: cycle}
	g := &transportSupervisor{ctx: t.Context(), wake: make(chan struct{}, 1), config: supervisorConfig{probeInterval: time.Hour}}
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	if err := probe.receive(replyControl(probe.request, transport.Echo)); err != nil {
		t.Fatal(err)
	}
	now, _ := f.clock.Sample()
	g.healthDirect(p, now)
	g.healthDirect(p, now)
	if p.probeWindow.snapshot().Completed != 1 || p.probeWindow.snapshot().TimedOut != 0 {
		t.Fatal("duplicate health collection counted twice")
	}
	cycle, err = newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "55667788990011223344556677889901")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cycle.cancel)
	probe, err = n.direct.BeginProbe(cycle, cycle.id)
	if err != nil {
		t.Fatal(err)
	}
	p.directHealth, p.directCycle = probe, cycle
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(3*time.Second, 3*time.Second)
	now, _ = f.clock.Sample()
	g.healthDirect(p, now)
	if p.probeWindow.snapshot().Completed != 2 || p.probeWindow.snapshot().TimedOut != 1 {
		t.Fatal("sent Direct timeout not counted")
	}
}

func TestSelectedRelayHealthCountsSentTimeoutWithoutChangingTheLastRTT(t *testing.T) {
	channel, f, probe := relayHealthFixture(t)
	route, err := newPeerRoute(channel, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	packets, _ := switchFixture(t, f)
	p := &supervisedRelay{channel: channel, route: route, health: probe, cycle: probe.attempt.cycle}
	g := &transportSupervisor{current: f.verified, lease: f.lease, packets: packets, peers: map[string]*supervisedRelay{"peer": p}}
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	if err := probe.receive(replyControl(probe.request, transport.Echo)); err != nil {
		t.Fatal(err)
	}
	now, _ := f.clock.Sample()
	g.collectHealth(now, nil)
	lastRTT, lastProof := p.relayRTT, p.checkedRelay
	cycle, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "55667788990011223344556677889900")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cycle.cancel)
	probe, err = channel.BeginHealth(cycle)
	if err != nil {
		t.Fatal(err)
	}
	p.health, p.cycle = probe, cycle
	if err := probe.Send(); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(4*time.Second, 4*time.Second)
	now, _ = f.clock.Sample()
	g.collectHealth(now, nil)
	view := p.probeWindow.snapshot()
	if view == nil || view.Completed != 2 || view.TimedOut != 1 || p.relayRTT != lastRTT || p.checkedRelay != lastProof {
		t.Fatal("Relay timeout counters and successful RTT were mixed", view)
	}
}

func TestReplacingSpareRelayDoesNotResetSelectedDirectCounters(t *testing.T) {
	route, n, f, _ := routedDirectFixture(t)
	p := &supervisedRelay{route: route, direct: n.direct, channel: n.relay}
	now, _ := f.clock.Sample()
	p.recordProbe(peerRouteDirect, now, nil, true)
	if err := route.ReplaceRelay(n.relay); err != nil {
		t.Fatal(err)
	}
	p.recordProbe(peerRouteDirect, now, nil, true)
	if view := p.probeWindow.snapshot(); view == nil || view.Completed != 2 {
		t.Fatal("spare Relay replacement reset the active Direct window", view)
	}
}
