package dataplane

import (
	"net/netip"
	"testing"

	"github.com/tailscale/wf"
)

func TestWindowsDomainIPv6(t *testing.T) {
	m, _ := domainFixture(t, false, domain6TestIP)
	snap, _ := m.NativeSnapshot()
	plan, err := filterPlan(snap, policySession, 12345, 7, 32, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	var deny, permit bool
	for _, rule := range plan.rules {
		var arena filterArena
		defer arena.close()
		actual, err := marshalNativeFilter(&arena, rule)
		if err != nil {
			t.Fatal(err)
		}
		expected, err := marshalNativeFilter(&arena, rule)
		if err != nil || !sameNativeFilter(actual, expected) {
			t.Fatal("filter identity", rule, err)
		}
		if p, ok := resourceGuardPrefix(rule); ok && p == netip.PrefixFrom(domain6TestIP, 128) {
			deny = true
		}
		if rule.Layer == wf.LayerALEAuthConnectV6 && rule.Action == wf.ActionPermit {
			permit = true
		}
	}
	if !deny || !permit {
		t.Fatal(deny, permit)
	}
	previous := plan
	snap.Network.Applications = nil
	plan, err = filterPlan(snap, policySession, 12345, 7, 32, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = plan.retainDomainGuards(previous); err != nil {
		t.Fatal(err)
	}
	retained := false
	for _, rule := range plan.rules {
		if rule.Layer == wf.LayerALEAuthConnectV6 && rule.Action == wf.ActionPermit {
			t.Fatal("stale authorization")
		}
		if p, ok := resourceGuardPrefix(rule); ok && p.Addr() == domain6TestIP {
			retained = true
		}
	}
	if !retained {
		t.Fatal("missing guard after withdrawal")
	}
	ip, err := PrepareIPPlan(m, policySession, 12345, 5, 16)
	if err != nil {
		t.Fatal(err)
	}
	_, routes := ip.Prepared()
	for _, r := range routes {
		if r.Destination == domain6TestIP.String()+"/128" && r.NextHop == "::" && r.Resource {
			return
		}
	}
	t.Fatal(routes)
}

func TestWindowsDomainConflictProtectsOnlyVirtualAddress(t *testing.T) {
	for _, ip := range []netip.Addr{domain6TestIP, netip.MustParseAddr("8.8.8.8")} {
		m, _ := domainFixture(t, false, ip)
		native, err := m.WithLocalConflicts([]netip.Addr{ip}, []netip.Prefix{netip.PrefixFrom(ip, ip.BitLen())})
		if err != nil {
			t.Fatal(err)
		}
		alias := native.NativeAddress(ip)
		snap, _ := native.NativeSnapshot()
		policy, err := filterPlan(snap, policySession, 12345, 7, 32, 16, false)
		if err != nil {
			t.Fatal(err)
		}
		if !policy.peerGuards[netip.PrefixFrom(alias, alias.BitLen())] || policy.peerGuards[netip.PrefixFrom(ip, ip.BitLen())] {
			t.Fatal("guard collision")
		}
		plan, err := PrepareIPPlan(native, policySession, 12345, 5, 16)
		if err != nil {
			t.Fatal(err)
		}
		if !plan.resources[netip.PrefixFrom(alias, alias.BitLen())] || plan.resources[netip.PrefixFrom(ip, ip.BitLen())] {
			t.Fatal("route collision")
		}
	}
}
