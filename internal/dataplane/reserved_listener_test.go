package dataplane

import (
	"net/netip"
	"slices"
	"testing"
	"time"
)

func TestSharedEndpointDuringSourcePause(t *testing.T) {
	for _, action := range []string{"resume", "expire", "plan_expire", "removed_peer", "revoke"} {
		t.Run(action, func(t *testing.T) {
			f := newCandidateFixture(t)
			if action == "plan_expire" {
				f.planTTL = 5 * time.Second
				cursor := f.verified.Cursor()
				f.clock.advance(time.Millisecond, time.Millisecond)
				f.refresh(t, &cursor)
			}
			snap, err := f.verified.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			const port = 51999
			socket := &sessionUDP{port: port}
			g := &transportSupervisor{clock: f.clock, lease: f.lease, current: f.verified, snapshot: snap, applied: true, generation: 1, config: supervisorConfig{sessionUDP: socket}}
			updates := 0
			g.config.advertise = func() { updates++ }
			g.publishListeners()
			g.publishListeners()
			if updates != 1 {
				t.Fatalf("unchanged endpoints produced %d announcements", updates)
			}
			mapped := netip.MustParseAddrPort("192.0.2.1:43122")
			socket.discoveries = map[netip.AddrPort]*stunObservation{netip.MustParseAddrPort("192.0.2.2:3478"): {public: mapped, observed: time.Now()}}
			g.publishListeners()
			g.publishListeners()
			if updates != 2 || !slices.Equal(g.listeners[0].mapped, []netip.AddrPort{mapped}) {
				t.Fatal("mapping change was not published exactly once")
			}
			if len(g.listeners) != 1 || g.listeners[0].port != port {
				t.Fatal("missing initial endpoint")
			}
			f.lease.PausePackets(true)
			g.publishListeners()
			if len(g.listeners) != 1 {
				t.Fatal("lost an authorized port during a temporary pause")
			}
			switch action {
			case "resume":
				f.lease.PausePackets(false)
				g.publishListeners()
				if len(g.listeners) != 1 || g.listeners[0].port != port {
					t.Fatal("did not retain authorized listener")
				}
				return
			case "expire":
				f.clock.advance(2*time.Minute, 2*time.Minute)
			case "plan_expire":
				f.clock.advance(6*time.Second, 6*time.Second)
			case "removed_peer":
				g.snapshot.Peers = nil
			case "revoke":
				f.lease.Revoke()
			}
			g.publishListeners()
			if len(g.listeners) != 0 {
				t.Fatal("obsolete listener retained after " + action)
			}
			if socket.port != port {
				t.Fatal("peer withdrawal closed session socket")
			}
		})
	}
}
