package dataplane

import (
	"context"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestSTUNDNSDiscovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newCandidateFixture(t)
		f.snapshot.STUNEndpoints = []coordinator.STUNEndpoint{
			{ID: "a", Addr: "stun.example:3478"},
			{ID: "b", Addr: "slow.example:3478"},
			{ID: "c", Addr: "192.0.2.3:3478"},
		}
		cursor := f.verified.Cursor()
		f.clock.advance(time.Millisecond, time.Millisecond)
		f.refresh(t, &cursor)
		snap, err := f.verified.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		bind := &packetBind{inertBind: &inertBind{}}
		socket := &sessionUDP{Bind: bind, port: 58707}
		g := transportSupervisor{ctx: t.Context(), config: supervisorConfig{sessionUDP: socket}, applied: true, current: f.verified, snapshot: snap, lease: f.lease, clock: f.clock, generation: 1}
		first := netip.MustParseAddrPort("192.0.2.1:3478")
		second := netip.MustParseAddrPort("192.0.2.2:3478")
		calls := 0
		socket.stunDNS.lookup = func(ctx context.Context, network, host string) ([]netip.Addr, error) {
			if network != "ip4" {
				t.Errorf("network %s", network)
			}
			if host == "slow.example." {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			if host != "stun.example." {
				t.Errorf("host %s", host)
			}
			calls++
			switch calls {
			case 1:
				return []netip.Addr{first.Addr(), second.Addr(), first.Addr(), netip.IPv4Unspecified(), netip.IPv6Loopback(), netip.MustParseAddr("127.0.0.1")}, nil
			case 2:
				return []netip.Addr{second.Addr()}, nil
			case 3:
				return nil, context.DeadlineExceeded
			default:
				return []netip.Addr{first.Addr()}, nil
			}
		}
		step := func() { g.discoverSTUN(); synctest.Wait(); g.discoverSTUN() }
		step()
		if len(bind.sent) != 3 || len(socket.discoveries) != 3 || calls != 1 {
			t.Fatalf("sent %d, servers %v, calls %d", len(bind.sent), socket.discoveries, calls)
		}
		time.Sleep(stunRefresh)
		step()
		if socket.discoveries[first] != nil || socket.discoveries[second] == nil {
			t.Fatal("old address survived rotation")
		}
		time.Sleep(stunRefresh)
		step()
		if len(socket.discoveries) != 1 || socket.discoveries[second] != nil {
			t.Fatal("lookup failure did not isolate the affected name")
		}
		time.Sleep(stunRefresh)
		step()
		if socket.discoveries[first] == nil {
			t.Fatal("lookup did not recover")
		}
		g.snapshot.STUNEndpoints = nil
		g.discoverSTUN()
		synctest.Wait()
		if len(socket.discoveries) != 0 || len(socket.stunDNS.names) != 0 {
			t.Fatal("withdrawal retained discovery state")
		}
	})
}

func TestSTUNDNSNetworkChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		socket := &sessionUDP{Bind: &packetBind{inertBind: &inertBind{}}, port: 1234}
		endpoints := []coordinator.STUNEndpoint{{ID: "a", Addr: "stun.example:3478"}}
		canceled := make(chan struct{})
		socket.stunDNS.lookup = func(ctx context.Context, _, _ string) ([]netip.Addr, error) {
			<-ctx.Done()
			close(canceled)
			return []netip.Addr{netip.MustParseAddr("192.0.2.1")}, nil
		}
		socket.discoverEndpoints(t.Context(), endpoints)
		synctest.Wait()
		socket.networkChanged(nil, nil)
		synctest.Wait()
		select {
		case <-canceled:
		default:
			t.Fatal("network change did not cancel lookup")
		}
		if len(socket.stunDNS.names) != 0 {
			t.Fatal("retained old network")
		}
	})
}
