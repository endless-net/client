package dataplane

import (
	"context"
	"encoding/json"
	"net/netip"

	"os/exec"
)

func (s *LinuxSession) foreignNetworks(ctx context.Context) ([]netip.Prefix, error) {
	var result []netip.Prefix
	for _, family := range []string{"-4", "-6"} {
		data, err := exec.CommandContext(ctx, linuxIP, "-j", family, "route", "show", "table", "all").Output()
		if err != nil {
			return nil, err
		}
		var routes []linuxInventoryRoute
		if err = json.Unmarshal(data, &routes); err != nil {
			return nil, err
		}
		for _, r := range routes {
			if r.Device == s.link.name || r.Destination == "default" {
				continue
			}
			p, e := netip.ParsePrefix(r.Destination)
			if e != nil {
				if ip, e := netip.ParseAddr(r.Destination); e == nil {
					p = netip.PrefixFrom(ip, ip.BitLen())
				}
			}
			if p.Bits() > 0 {
				result = append(result, p)
			}
		}
	}
	return result, nil
}

func (p linuxFilterPlan) domain6Routes() (map[netip.Prefix]bool, bool) {
	wanted := map[netip.Prefix]bool{}
	transit := false
	for _, dst := range p.activeResources {
		if dst.Addr().Is6() {
			wanted[dst] = true
		}
	}
	for dst, grants := range p.transit {
		if !dst.Addr().Is6() {
			continue
		}
		for _, g := range grants {
			wanted[netip.PrefixFrom(g.source, 128)] = true
			transit = true
		}
	}
	return wanted, transit
}

// These routes and address exist only on the owned non-persistent TUN.
func (l *linuxLink) configureDomain6(ctx context.Context, p linuxFilterPlan) error {
	wanted, _ := p.domain6Routes()
	if len(wanted) > 0 && !p.address6.Is6() {
		return ErrConfiguration
	}
	if l.routes6 != nil && p.address6 != l.address6 && len(wanted) > 0 {
		if err := l.configureDomain6(ctx, linuxFilterPlan{}); err != nil {
			return err
		}
	}
	if l.routes6 == nil {
		l.address6 = p.address6
	}
	local := l.address6.String()
	if len(wanted) > 0 && l.routes6 == nil {
		if err := l.ip(ctx, "-6", "addr", "add", local+"/128", "dev", l.name, "nodad"); err != nil {
			return err
		}
		l.routes6 = make(map[netip.Prefix]bool)
	}
	route := func(op string, p netip.Prefix) error {
		return l.ip(ctx, "-6", "route", op, p.String(), "dev", l.name, "src", local, "proto", linuxRouteProtocol)
	}
	for dst := range l.routes6 {
		if !wanted[dst] {
			if err := route("del", dst); err != nil {
				return err
			}
			delete(l.routes6, dst)
		}
	}
	for dst := range wanted {
		if !l.routes6[dst] {
			if err := route("add", dst); err != nil {
				return err
			}
			l.routes6[dst] = true
		}
	}
	if len(wanted) == 0 && l.routes6 != nil {
		if err := l.ip(ctx, "-6", "addr", "del", local+"/128", "dev", l.name); err != nil {
			return err
		}
		l.routes6 = nil
	}
	return nil
}
func nftFamily(p netip.Prefix) string {
	if p.Addr().Is6() {
		return "ip6"
	}
	return "ip"
}
