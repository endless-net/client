//go:build windows || linux

package dataplane

import (
	"fmt"
	"testing"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func checkProtectedCapacity(t *testing.T, prepare func(coordinator.NetworkMapSnapshot, int) error) {
	t.Helper()
	for _, n := range []int{31, 32, 179, connectivity.DefaultMaxPeers} {
		m := coordinator.NetworkMapSnapshot{Node: coordinator.Node{AssignedIP: "100.64.0.1"}}
		for i := 0; i < n; i++ {
			addr := fmt.Sprintf("100.64.%d.%d/32", i/250, i%250+2)
			m.Peers = append(m.Peers, coordinator.Peer{ID: fmt.Sprint(i), ACLRestricted: true, AllowedIPs: []string{addr}, ACLGrants: []coordinator.ACLGrant{{DestinationCIDRs: []string{addr}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 443}}}}})
		}
		for _, limit := range []int{32, DefaultMaxProtected, n, n + 1} {
			if err := prepare(m, limit); (err == nil) != (n < limit) {
				t.Fatalf("peers=%d protected=%d err=%v", n, limit, err)
			}
		}
	}
}
