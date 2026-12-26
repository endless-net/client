//go:build linux || windows || darwin

package dataplane

import (
	"context"
	"net/netip"
	"time"
)

const dnsWarmupTimeout = 2 * time.Second

func (s *packetSwitch) warmDNS(ctx context.Context, addresses []netip.Addr) {
	if len(addresses) < 2 || ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	if !s.lazyEnabledLocked() || !s.admittedLocked() || !s.lease.Permissions().NewFlows {
		s.mu.Unlock()
		return
	}
	cursor := s.mapValue.Cursor()
	targets := make(map[string]packetBinding, len(addresses))
	for _, address := range addresses {
		id := s.byIP[address]
		binding, known := s.pairs[id]
		if known && binding.peerGeneration != 0 && s.dnsPeerAllowedLocked(id) {
			targets[id] = binding
		}
	}
	if len(targets) < 2 {
		s.mu.Unlock()
		return
	}
	now := time.Now()
	ready := false
	for id, binding := range targets {
		if s.pathReadyLocked(binding, s.routes[id]) {
			ready = true
		} else {
			s.noteActivityLocked(id, now)
		}
	}
	s.mu.Unlock()
	if ready {
		return
	}

	wait, cancel := context.WithTimeout(ctx, dnsWarmupTimeout)
	defer cancel()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-wait.Done():
			return
		case <-tick.C:
		}
		s.mu.Lock()
		valid := s.lazyEnabledLocked() && s.admittedLocked() && s.mapValue.Cursor() == cursor
		for id, binding := range targets {
			if valid && s.dnsPeerAllowedLocked(id) && s.pathReadyLocked(binding, s.routes[id]) {
				ready = true
				break
			}
		}
		s.mu.Unlock()
		if ready || !valid {
			return
		}
	}
}

func (s *packetSwitch) dnsPeerAllowedLocked(id string) bool {
	if !s.lease.AllowsPeerPath(s.mapValue, id) {
		return false
	}
	for _, end := range s.grants[id].egress {
		if end.IsZero() || s.lease.GrantDeadlineCurrent(s.mapValue, end) {
			return true
		}
	}
	return false
}
