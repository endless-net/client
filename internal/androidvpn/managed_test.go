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
