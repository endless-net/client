package dataplane

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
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
	defer l.Close()
	var m coordinator.NetworkMapSnapshot
	m.Node.AssignedIP = l.local.String()
	m.Peers = []coordinator.Peer{{AllowedIPs: []string{"198.18.221.2/32"}}}
	if err = l.apply(ctx, m); err != nil {
		t.Fatal(err)
	}
	t.Log("verified utun host route", l.name)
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
