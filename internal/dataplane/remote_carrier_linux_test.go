package dataplane

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestRemoteCarrierLinuxRequiresMarkedTargetListener(t *testing.T) {
	id, _ := linuxPolicyFixture()
	prefix, _ := linuxPeerScope(id.owner)
	directName := prefix + "00001"
	local, peer := "100.96.0.1", "100.96.0.2"
	end := time.Unix(1900000000, 0)
	snapshot := coordinator.NetworkMapSnapshot{Node: coordinator.Node{AssignedIP: local}, Peers: []coordinator.Peer{{ACLRestricted: true, AllowedIPs: []string{peer + "/32"}, IngressACLGrants: []coordinator.ACLGrant{{DestinationCIDRs: []string{local + "/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 3390}}, ValidUntil: &end}}}}}
	check := func(want bool) {
		t.Helper()
		plan, err := prepareLinuxFilter(snapshot, 8, 2)
		if err != nil {
			t.Fatal(err)
		}
		for _, direct := range []bool{false, true} {
			if direct {
				plan.direct = map[netip.Addr]string{netip.MustParseAddr(peer): directName}
			}
			for _, mode := range []linuxFilterMode{linuxOnline, linuxExisting, linuxDeny} {
				rules, err := plan.transaction(id, false, mode, nil)
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, line := range strings.Split(rules, "\n") {
					if !strings.Contains(line, fmt.Sprintf("tcp dport %d", connectivity.RemoteCarrierPort)) {
						continue
					}
					count++
					expectedInterface := fmt.Sprintf("input iifname %q", id.tunnel)
					if direct {
						expectedInterface = fmt.Sprintf("iifname %q", directName)
					}
					if !strings.Contains(line, expectedInterface) || !strings.Contains(line, "ip saddr "+peer+" ip daddr "+local) ||
						!strings.Contains(line, fmt.Sprintf("socket wildcard 0 socket mark %#x", connectivity.RemoteSocketMark)) ||
						!strings.Contains(line, "meta time < 1900000000") {
						t.Fatal("overbroad native carrier", line)
					}
				}
				if (count > 0) != (mode == linuxOnline && want) {
					t.Fatal("carrier admission", mode, count, want)
				}
			}
		}
	}
	check(true)
	snapshot.Peers[0].IngressACLGrants[0].AllowedPorts[0].Protocol = "udp"
	check(false)
}
