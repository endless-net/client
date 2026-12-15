package dataplane

import (
	"math"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// A stable, applied pair fixes the WireGuard identities, overlay addresses and
// intent generations. The selected physical route can change during the session.
func (v *appliedView) remotePeer(p state.Profile, ref connectivity.RemotePeerSelector) (connectivity.RemotePeerPath, bool) {
	if v == nil || v.packets == nil || p.Connection == nil || p.Attempt == nil || p.Attempt.Phase != enrollment.Registered ||
		(ref.TargetNode != "") == ref.SourceIP.IsValid() {
		return connectivity.RemotePeerPath{}, false
	}
	s := v.packets
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mapValue.CheckBinding(p, p.Connection.Generation) != nil || !s.admittedLocked() {
		return connectivity.RemotePeerPath{}, false
	}
	id := ref.TargetNode
	incoming := ref.SourceIP.IsValid()
	if incoming {
		id = s.byIP[ref.SourceIP]
	}
	b, ok := s.pairs[id]
	if !ok || b.localID != p.Attempt.NodeID || b.account != p.Attempt.AccountID || b.network != p.Attempt.NetworkID ||
		s.byIP[b.peer] != id || !s.lease.AllowsPeerPath(s.mapValue, id) {
		return connectivity.RemotePeerPath{}, false
	}
	if incoming && s.mapValue.Restrictions().BlockInbound {
		return connectivity.RemotePeerPath{}, false
	}
	cursor := s.mapValue.Cursor()
	bind := func(owner bool, port uint16) (connectivity.RemoteTCPPermit, bool) {
		s.mu.Lock()
		defer s.mu.Unlock()
		permit := &remoteTCPPermit{packets: s, binding: b, incoming: incoming, port: port, owner: owner}
		if port == 0 || !s.lease.PeerBindingCurrent(cursor, id) || permit.remainingLocked() <= 0 {
			return nil, false
		}
		if s.remotePermits == nil {
			s.remotePermits = make(map[*remoteTCPPermit]struct{})
		}
		s.remotePermits[permit] = struct{}{}
		return permit, true
	}
	return connectivity.RemotePeerPath{Node: id, Local: b.local, Remote: b.peer, BindTCP: func(port uint16) (connectivity.RemoteTCPPermit, bool) { return bind(false, port) }, BindOwner: func(port uint16) (connectivity.RemoteTCPPermit, bool) { return bind(true, port) }}, true
}

type remoteTCPPermit struct {
	owner    bool
	packets  *packetSwitch
	binding  packetBinding
	incoming bool
	port     uint16
}

func (p *remoteTCPPermit) grantRemaining(policy packetPolicy, value connectivity.Map) time.Duration {
	id := p.binding.peerID
	if policy.pairs[id] != p.binding || policy.byIP[p.binding.peer] != id {
		return 0
	}
	if p.owner {
		if p.port != 22 && p.port != 3389 && p.port != connectivity.RemoteCarrierPort {
			return 0
		}
		end := policy.grants[id].ownerOut
		if p.incoming {
			end = policy.grants[id].ownerIn
		}
		if end == nil {
			return 0
		}
		return p.packets.lease.GrantTimeRemaining(value, *end)
	}
	grants := policy.grants[id].egress
	if p.incoming {
		grants = policy.grants[id].ingress
	}
	end, ok := grants.match(coordinator.ACLPort{Protocol: "tcp", Port: int(p.port)})
	if !ok {
		return 0
	}
	if end.IsZero() {
		return time.Duration(math.MaxInt64)
	}
	return p.packets.lease.GrantTimeRemaining(value, end)
}

func (p *remoteTCPPermit) remainingLocked() time.Duration {
	s := p.packets
	permission := s.permissionLocked()
	if !permission.ExistingFlows || !s.lease.AllowsPeerPath(s.mapValue, p.binding.peerID) {
		return 0
	}
	left := p.grantRemaining(s.packetPolicy, s.mapValue)
	if end := permission.ExpiresAt; !end.IsZero() {
		return min(left, s.lease.GrantTimeRemaining(s.mapValue, end))
	}
	return left
}

func (p *remoteTCPPermit) Remaining() time.Duration {
	s := p.packets
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, bound := s.remotePermits[p]; !bound {
		return 0
	}
	left := p.remainingLocked()
	if left <= 0 {
		delete(s.remotePermits, p)
	}
	return left
}

func (p *remoteTCPPermit) Close() {
	s := p.packets
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.remotePermits, p)
}

// A carrier transports the TLS attachment before the target knows its session
// ID. Only a peer with a TCP grant in this direction can reach the service.
// The exact target port is checked with BindTCP before any application I/O.
func remoteCarrierGrant(grants grantWindows) (time.Time, bool) {
	var end time.Time
	var found bool
	for port, until := range grants {
		if port.Protocol != "tcp" && port.Protocol != coordinator.ProtocolAll {
			continue
		}
		if until.IsZero() {
			return time.Time{}, true
		}
		if !found || end.Before(until) {
			end = until
		}
		found = true
	}
	return end, found
}

// An explicit grant that already covers the transport for this entire
// interval needs no companion rule.
func extraCarrierGrant(grants []coordinator.ACLGrant, owner *time.Time) (time.Time, bool) {
	windows := directionWindows(grants)
	c := carrierFor(windows, owner)
	end, ok := c.until, c.allowed
	existing, covered := windows.match(coordinator.ACLPort{Protocol: "tcp", Port: int(connectivity.RemoteCarrierPort)})
	if covered && (existing.IsZero() || !end.IsZero() && !existing.Before(end)) {
		return time.Time{}, false
	}
	return end, ok
}

type carrierWindow struct {
	until   time.Time
	allowed bool
}

func carrierFor(grants grantWindows, owner *time.Time) carrierWindow {
	end, ok := remoteCarrierGrant(grants)
	if owner != nil && (!ok || !end.IsZero() && owner.After(end)) {
		end, ok = *owner, true
	}
	return carrierWindow{until: end, allowed: ok}
}

func transportWindow(grants grantWindows, carrier carrierWindow, protocol string, port uint16) (time.Time, bool) {
	if carrier.allowed && protocol == "tcp" && port == connectivity.RemoteCarrierPort {
		return carrier.until, true
	}
	return grants.match(coordinator.ACLPort{Protocol: protocol, Port: int(port)})
}
