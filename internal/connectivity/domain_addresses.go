package connectivity

import (
	"maps"
	"net/netip"

	c "github.com/endless-net/coordinator/api/enrollment"
)

func DomainIPv6(s c.NetworkMapSnapshot, id string) netip.Addr {
	if d := s.Network.DomainTransport; d != nil {
		ip, _ := netip.ParseAddr(d.IPv6[id])
		return ip
	}
	return netip.Addr{}
}
func (m Map) DomainIP(id string) netip.Addr { return DomainIPv6(m.snapshot, id) }
func (m Map) DNSPort() uint16 {
	if d := m.snapshot.Network.DomainTransport; d != nil {
		return uint16(d.DNSPort)
	}
	return 0
}
func (m Map) tunnelAddress(ip netip.Addr) bool {
	if d := m.snapshot.Network.DomainTransport; d != nil && ip.Is6() {
		target := ip.String()
		for _, addr := range d.IPv6 {
			if addr == target {
				return true
			}
		}
	}
	return false
}
func hostCIDR(ip netip.Addr) string { return netip.PrefixFrom(ip, ip.BitLen()).String() }

type translations struct {
	virtual, real map[netip.Addr]netip.Addr
	last4, last6  netip.Addr
}

func (m *Map) bindVirtual(ip, alias netip.Addr) {
	if m.virtual == nil {
		m.virtual = make(map[netip.Addr]netip.Addr)
		m.real = make(map[netip.Addr]netip.Addr)
	}
	m.virtual[ip] = alias
	m.real[alias] = ip
}
func (m Map) NativeAddress(ip netip.Addr) netip.Addr {
	if v, ok := m.virtual[ip]; ok {
		return v
	}
	return ip
}
func (m Map) DomainDestination(ip netip.Addr) netip.Addr {
	if v, ok := m.real[ip]; ok {
		return v
	}
	return ip
}

// WithLocalConflicts leaves the signed policy and the peer's addresses intact.
func (m Map) WithLocalConflicts(ips []netip.Addr, foreign []netip.Prefix) (Map, error) {
	occupied := append([]netip.Prefix{}, foreign...)
	overlay, _ := netip.ParsePrefix(m.snapshot.Network.CIDR)
	occupied = append(occupied, overlay)
	for _, a := range m.snapshot.Network.Applications {
		if p, e := netip.ParsePrefix(a.Target); e == nil {
			occupied = append(occupied, p)
		}
	}
	for _, routes := range m.peerRoutes {
		for _, r := range routes {
			for _, raw := range r.CIDRs {
				p, _ := netip.ParsePrefix(raw)
				occupied = append(occupied, p)
			}
		}
	}
	cloned := false
	for _, ip := range ips {
		if m.real[ip].IsValid() {
			return Map{}, ErrMap
		}
		if m.virtual[ip].IsValid() {
			continue
		}
		conflict := false
		for _, p := range foreign {
			if p.Bits() > 0 && p.Contains(ip) {
				conflict = true
				break
			}
		}
		if !conflict {
			continue
		}
		if !cloned {
			m.virtual = maps.Clone(m.virtual)
			m.real = maps.Clone(m.real)
			cloned = true
		}
		pool, last := netip.MustParsePrefix("240.0.0.0/8"), &m.last4
		if ip.Is6() {
			pool, last = netip.MustParsePrefix("100::/64"), &m.last6
		}
		if !last.IsValid() {
			*last = pool.Addr()
		}
		start, wrapped := *last, false
		for {
			v := last.Next()
			if !pool.Contains(v.Next()) {
				if wrapped {
					return Map{}, ErrMap
				}
				v = pool.Addr().Next()
				wrapped = true
			}
			if wrapped && v.Compare(start) > 0 {
				return Map{}, ErrMap
			}
			if m.real[v].IsValid() || m.tunnelAddress(v) {
				*last = v
				continue
			}
			*last = v
			blocked := false
			for _, p := range occupied {
				if p.Bits() <= 0 || !p.Contains(v) {
					continue
				}
				// Skip the entire occupied subnet even for very large IPv6 routes.
				b := p.Masked().Addr().AsSlice()
				for i := p.Bits(); i < len(b)*8; i++ {
					b[i/8] |= 128 >> uint(i%8)
				}
				*last, _ = netip.AddrFromSlice(b)
				blocked = true
				break
			}
			if !blocked {
				m.bindVirtual(ip, v)
				break
			}
		}
	}
	return m, nil
}

func (m Map) NativeSnapshot() (c.NetworkMapSnapshot, error) {
	s, err := m.Snapshot()
	if err != nil || len(m.virtual) == 0 {
		return s, err
	}
	for _, a := range s.Network.Applications {
		if len(a.DomainRouters) == 0 {
			continue
		}
		for _, r := range a.Routes {
			if r.Connector.NodeID == s.Node.ID {
				continue
			}
			for i, raw := range r.CIDRs {
				p, _ := netip.ParsePrefix(raw)
				if v := m.virtual[p.Addr()]; v.IsValid() {
					r.CIDRs[i] = hostCIDR(v)
				}
			}
		}
	}
	return s, nil
}
