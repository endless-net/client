package androidvpn

import (
	"context"
	"encoding/binary"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	ms "github.com/endless-net/client/internal/managedsettings"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type currentLease struct{}

func (currentLease) Permissions() connectivity.Permission {
	return connectivity.Permission{NewFlows: true, ExistingFlows: true}
}
func (currentLease) AllowsPathMap(connectivity.Map) bool                   { return true }
func (currentLease) AllowsPeerPath(connectivity.Map, string) bool          { return true }
func (currentLease) GrantDeadlineCurrent(connectivity.Map, time.Time) bool { return true }

func TestWorkProfilePolicyPreservesOutboundReplies(t *testing.T) {
	local, remote := netip.MustParseAddr("100.64.0.1"), netip.MustParseAddr("100.64.0.2")
	grant := func(ip netip.Addr) []coordinator.ACLGrant {
		return []coordinator.ACLGrant{{DestinationCIDRs: []string{ip.String() + "/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: coordinator.ProtocolAll}}}}
	}
	var gate InboundPolicy
	f := DatagramFilter{local: local, lease: currentLease{}, managed: &gate, peers: map[netip.Addr]peerGrants{remote: {id: "peer", egress: grant(remote), ingress: grant(local)}}, replies: map[datagram]time.Time{}}
	packet := func(src, dst netip.Addr, from, to uint16) []byte {
		raw := []byte{0x45, 0, 0, 28, 0, 0, 0, 0, 64, 17, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 0, 0}
		copy(raw[12:16], src.AsSlice())
		copy(raw[16:20], dst.AsSlice())
		binary.BigEndian.PutUint16(raw[20:], from)
		binary.BigEndian.PutUint16(raw[22:], to)
		return raw
	}
	gate.filter = &f
	now := time.Now()
	update := func(a *ms.Assignment) {
		t.Helper()
		err := gate.WithSession(context.Background(), "", func(_ map[ms.Key]ms.AccountValue, apply func(ms.Values, *ms.Assignment) error) error {
			return apply(nil, a)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	update(&ms.Assignment{ID: "work", Revision: 1, Fields: ms.Values{ms.AllowInbound: false}})
	if f.Allow(packet(remote, local, 7000, 5000), false, now) {
		t.Fatal("new inbound UDP permitted")
	}
	if !f.Allow(packet(local, remote, 5000, 53), true, now) || !f.Allow(packet(remote, local, 53, 5000), false, now) {
		t.Fatal("lost reply to allowed outgoing flow")
	}
	f.replies = map[datagram]time.Time{}
	if f.Allow(packet(remote, local, 53, 5000), false, now) {
		t.Fatal("reply state survived replacement")
	}
	update(nil)
	if !f.Allow(packet(remote, local, 7000, 5000), false, now) {
		t.Fatal("lost signed ingress grant on removal")
	}
	f.accountBlocksInbound = true
	if f.Allow(packet(remote, local, 7001, 5001), false, now) {
		t.Fatal("device removal relaxed account denial")
	}
}

func TestDetachedFilterRetainsRestrictionUntilObservation(t *testing.T) {
	var gate InboundPolicy
	gate.blocked.Store(true)
	err := gate.WithSession(t.Context(), "", func(_ map[ms.Key]ms.AccountValue, apply func(ms.Values, *ms.Assignment) error) error {
		return apply(nil, nil)
	})
	if !errors.Is(err, ms.ErrNoSession) || !gate.blocked.Load() {
		t.Fatal("detached filter lost the previous restriction", err)
	}
}

func TestTCPGrantAndReplyScope(t *testing.T) {
	local, remote := netip.MustParseAddr("100.64.0.1"), netip.MustParseAddr("100.64.0.2")
	now := time.Now()
	expiry := now.Add(time.Second)
	grant := coordinator.ACLGrant{DestinationCIDRs: []string{"100.64.0.2/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 443}}, ValidUntil: &expiry}
	f := DatagramFilter{accountBlocksInbound: true, local: local, lease: currentLease{}, peers: map[netip.Addr]peerGrants{remote: {id: "peer", egress: []coordinator.ACLGrant{grant}}}, replies: map[datagram]time.Time{}}
	p := make([]byte, 40)
	p[0], p[3], p[9], p[32], p[33] = 0x45, 40, 6, 0x50, 2
	copy(p[12:], local.AsSlice())
	copy(p[16:], remote.AsSlice())
	binary.BigEndian.PutUint16(p[20:], 40000)
	binary.BigEndian.PutUint16(p[22:], 443)
	q := append([]byte(nil), p...)
	copy(q[12:], p[16:20])
	copy(q[16:], p[12:16])
	copy(q[20:], p[22:24])
	copy(q[22:], p[20:22])
	q[33] = 18
	if f.Allow(q, false, now) || !f.Allow(p, true, now) || !f.Allow(q, false, now) {
		t.Fatal("TCP reply scope")
	}
	q[33] = 2
	if f.Allow(q, false, now) {
		t.Fatal("reverse SYN")
	}
	q[33] = 16
	if f.Allow(q, false, expiry) {
		t.Fatal("expired ACL")
	}
	f.peers[remote] = peerGrants{id: "peer", ownerOut: &expiry}
	binary.BigEndian.PutUint16(p[22:], 3389)
	if f.Allow(p, true, now) {
		t.Fatal("owner path exposed RDP port")
	}
	binary.BigEndian.PutUint16(p[22:], connectivity.RemoteCarrierPort)
	binary.BigEndian.PutUint16(q[20:], connectivity.RemoteCarrierPort)
	if !f.Allow(p, true, now) || !f.Allow(q, false, now) || f.Allow(p, true, expiry) || f.Allow(q, false, expiry) {
		t.Fatal("owner carrier lifetime")
	}
	p[32] = 0xf0
	if f.Allow(p, true, now) {
		t.Fatal("truncated TCP header")
	}
}
