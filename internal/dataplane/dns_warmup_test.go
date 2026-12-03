//go:build linux || windows

package dataplane

import (
	"context"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestLazyDNSWarmsAuthorizedPeersAndWaitsForOne(t *testing.T) {
	f := threeSearchFixtures(t, false)[0]
	f.snapshot.Network.ClientSettings = &coordinator.MapClientSettings{SourceRevision: 2, LazyConnectionsEnabled: true}
	f.withRelay(t)
	s, _ := switchFixture(t, f)
	first, second := f.snapshot.Peers[0], f.snapshot.Peers[1]
	addresses := []netip.Addr{
		netip.MustParsePrefix(first.AllowedIPs[0]).Addr(),
		netip.MustParsePrefix(second.AllowedIPs[0]).Addr(),
	}
	notified := make(chan struct{}, 2)
	var ready atomic.Bool
	s.mu.Lock()
	s.notifyDemand = func() { notified <- struct{}{} }
	s.primaryReady = func(b packetBinding) bool { return b.peerID == second.ID && ready.Load() }
	s.mu.Unlock()
	// A repeated record and an address outside the peer map cannot turn a
	// single eligible answer into a multi-peer warm-up.
	s.warmDNS(t.Context(), []netip.Addr{addresses[0], addresses[0], netip.MustParseAddr("198.51.100.1")})
	if len(notified) != 0 {
		t.Fatal("invalid targets triggered demand")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	finished := make(chan struct{})
	go func() {
		s.warmDNS(ctx, addresses)
		close(finished)
	}()
	for range addresses {
		select {
		case <-notified:
		case <-ctx.Done():
			t.Fatal("DNS did not wake both eligible peers")
		}
	}
	select {
	case <-finished:
		t.Fatal("DNS returned before a route was ready")
	default:
	}
	ready.Store(true)
	select {
	case <-finished:
		if ctx.Err() != nil {
			t.Fatal("DNS timed out with a usable path")
		}
	case <-ctx.Done():
		t.Fatal("DNS waited for both routes")
	}
}
