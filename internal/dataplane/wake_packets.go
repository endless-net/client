package dataplane

import (
	"bytes"
	"net/netip"
	"time"
)

const (
	wakePacketLifetime = 10 * time.Second
	maxWakePackets     = 64
)

type wakePacket struct {
	binding         packetBinding
	raw             []byte
	resource        netip.Addr
	resourceTraffic bool
	expires         time.Time
	withinDeadline  func() bool
}

func (s *packetSwitch) pathReadyLocked(binding packetBinding, route *peerRoute) bool {
	if route != nil {
		return route.Current() != peerRouteNone
	}
	return s.primaryReady != nil && s.primaryReady(binding)
}

// Hold the trigger packet for each peer. Other packets can be sent by the
// normal path after the supervisor has installed a confirmed route.
func (s *packetSwitch) holdWakePacketLocked(binding packetBinding, raw []byte, resource netip.Addr, resourceTraffic bool, now time.Time, withinDeadline func() bool) error {
	if len(raw) > s.primary.mtu {
		return ErrPacketIO
	}
	id := binding.peerID
	if pending, ok := s.wakePackets[id]; ok {
		if now.Before(pending.expires) {
			return ErrPacketIO
		}
		s.removeWakePacketLocked(id)
	}
	if len(s.wakePackets) == maxWakePackets {
		return ErrPacketIO
	}
	if s.wakePackets == nil {
		s.wakePackets = make(map[string]wakePacket)
	}
	s.wakePackets[id] = wakePacket{binding: binding, raw: bytes.Clone(raw), resource: resource, resourceTraffic: resourceTraffic, expires: now.Add(wakePacketLifetime), withinDeadline: withinDeadline}
	return nil
}

func (s *packetSwitch) removeWakePacketLocked(peer string) {
	clear(s.wakePackets[peer].raw)
	delete(s.wakePackets, peer)
}

func (s *packetSwitch) clearWakePacketsLocked() {
	for id := range s.wakePackets {
		s.removeWakePacketLocked(id)
	}
}

func (s *packetSwitch) flushWakePackets(now time.Time) {
	type delivery struct {
		wakePacket
		route *peerRoute
		epoch uint64
	}
	var ready []delivery
	s.mu.Lock()
	permission := s.lease.Permissions()
	if s.closed || s.ctx.Err() != nil || permission.Inactive || permission.Revoked || permission.ClockUnsafe {
		s.clearWakePacketsLocked()
		s.mu.Unlock()
		return
	}
	canSend := !s.switchingResources && permission.ExistingFlows && s.lease.AllowsPathMap(s.mapValue)
	cursor := s.mapValue.Cursor()
	for id, pending := range s.wakePackets {
		if !now.Before(pending.expires) || !s.lease.PeerAccessCurrent(cursor, id) ||
			pending.resourceTraffic && !s.lease.ResourceScopeCurrent(cursor) || !pending.withinDeadline() {
			s.removeWakePacketLocked(id)
			continue
		}
		if !canSend || !s.lease.AllowsPeerPath(s.mapValue, id) {
			continue
		}
		peer := id
		if pending.resource.IsValid() {
			rule := s.resources.lookup(pending.resource)
			if !rule.permits(pending.raw, true) || !s.lease.AllowsPeerPath(s.mapValue, rule.peer) ||
				!s.lease.GrantDeadlineCurrent(s.mapValue, rule.end) {
				continue
			}
			observed := s.mapValue
			originalDeadline := pending.withinDeadline
			pending.withinDeadline = func() bool {
				return originalDeadline() && s.lease.GrantDeadlineCurrent(observed, rule.end)
			}
			peer = rule.peer
			pending.binding = s.pairs[peer]
		}
		route := s.routes[peer]
		if !s.pathReadyLocked(pending.binding, route) {
			continue
		}
		ready = append(ready, delivery{wakePacket: pending, route: route, epoch: s.routeEpoch[peer]})
		delete(s.wakePackets, id)
	}
	s.mu.Unlock()

	for _, pending := range ready {
		current := func() bool {
			return time.Now().Before(pending.expires) && pending.withinDeadline() &&
				s.routeCurrent(pending.binding, pending.route, pending.epoch)
		}
		if pending.route == nil {
			_ = s.primary.enqueueChecked(pending.raw, false, current)
		} else {
			_ = pending.route.sendChecked(pending.raw, current)
		}
		clear(pending.raw)
	}
}
