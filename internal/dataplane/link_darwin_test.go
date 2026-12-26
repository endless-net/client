package dataplane

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/tunnel-go/wireguard/tun"
)

func TestDarwinNativeLink(t *testing.T) {
	if testing.Short() || os.Geteuid() != 0 {
		t.Skip("requires isolated macOS runner and root")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	l, err := openDarwinLink(ctx, "198.18.221.1", 1420)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	var m coordinator.NetworkMapSnapshot
	m.Node.AssignedIP = l.local.String()
	m.Peers = []coordinator.Peer{{AllowedIPs: []string{"198.18.221.2/32"}}}
	if err = l.apply(ctx, m); err != nil {
		t.Fatal(err)
	}
	t.Log("verified utun host route", l.name)
	checkDarwinEcho(t, ctx, l)
	if err = l.Close(); err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		if _, err := net.InterfaceByName(l.name); err != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("utun still present")
}

func checkDarwinEcho(t *testing.T, ctx context.Context, link *darwinLink) {
	t.Helper()
	local := &net.UDPAddr{IP: net.IP(link.local.AsSlice())}
	peer := &net.UDPAddr{IP: net.IPv4(198, 18, 221, 2), Port: 49998}
	socket, err := net.DialUDP("udp4", local, peer)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = socket.Close() }()
	if err = socket.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	const payload = "endlessnet-utun"
	if _, err = socket.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		slab := make([]byte, 65536+2*tun.ReadPacketSpacing)
		var packets [1]tun.ReadPacket
		for {
			n, err := link.Read(slab, packets[:])
			if err != nil {
				result <- err
				return
			}
			if n != 1 {
				continue
			}
			p := packets[0]
			b := slab[p.Offset : p.Offset+p.Size]
			if len(b) != 28+len(payload) || b[0] != 0x45 || b[9] != 17 || string(b[28:]) != payload {
				continue
			}
			// Reversing the endpoints preserves both IPv4 and UDP checksums.
			for i := 12; i < 16; i++ {
				b[i], b[i+4] = b[i+4], b[i]
			}
			b[20], b[21], b[22], b[23] = b[22], b[23], b[20], b[21]
			_, err = link.Write([][]byte{b}, 0)
			result <- err
			return
		}
	}()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var reply [64]byte
	n, err := socket.Read(reply[:])
	if err != nil || string(reply[:n]) != payload {
		t.Fatalf("utun UDP echo: %d bytes, %v", n, err)
	}
	t.Log("verified UDP echo through utun")
}

func TestDarwinNativeSignedSession(t *testing.T) {
	if testing.Short() || os.Geteuid() != 0 {
		t.Skip("requires isolated macOS runner and root")
	}
	fixture := newCandidateFixture(t)
	fixture.snapshot.Peers = nil
	fixture.verify(t, nil)
	session, budget := darwinTestSession(t, fixture)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ctx = connectivity.WithOperationBudget(ctx, budget)
	if err := session.Start(ctx, fixture.verified); err != nil {
		t.Fatal(err)
	}
	if err := session.CheckReady(ctx); err != nil {
		t.Fatal(err)
	}
	if err := budget.Complete(); err != nil {
		t.Fatal(err)
	}
	if local := session.ConnectionLocal(); !local.Applied || !local.SoleNodeReady || local.Address != "100.70.0.1" || !local.Permission.NewFlows {
		t.Fatalf("unexpected macOS readiness: %#v", local)
	}
	session.RevokeSource()
	if local := session.ConnectionLocal(); local.Permission.NewFlows || local.Permission.ExistingFlows {
		t.Fatal("revoked session retained packet authority")
	}
}

func darwinTestSession(t *testing.T, fixture *candidateFixture) (*DarwinSession, *connectivity.OperationBudget) {
	t.Helper()
	store, _ := hintStoreFixture(t, fixture)
	resources, err := NewTransportResources(8, nil)
	if err != nil {
		t.Fatal(err)
	}
	sample, err := fixture.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	budget, err := connectivity.NewOperationBudget(fixture.clock, fixture.profile.ID, 1, sample, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	session, err := NewDarwinSession(t.Context(), store, fixture.clock, fixture.profile.ID, 1, DarwinSessionConfig{
		MTU: 1420, MaxPeers: 8, RandomListenPort: true,
		ProbeInterval: time.Second, RetryInterval: time.Second,
		Relay: RelayConfig{DialTimeout: time.Second, IOTimeout: 3 * time.Second, HeartbeatInterval: time.Second, Now: func() time.Time { return sample.Wall }},
	}, resources)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := session.Stop(cleanup); err != nil {
			t.Error(err)
		}
	})
	return session, budget
}
