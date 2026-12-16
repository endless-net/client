package dataplane

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	c "github.com/endless-net/coordinator/api/enrollment"
	"github.com/miekg/dns"
)

var domain6TestIP = netip.MustParseAddr("2606:4700:4700::1111")

func domainFixture(t *testing.T, router bool, ip netip.Addr) (connectivity.Map, *packetSwitch) {
	t.Helper()
	f, s, a := peerDNSFixture(t, router)
	m, changed, err := f.verified.WithDomainAnswer(a.ID, a.PolicyHash, a.Connectors[0], []netip.Addr{ip})
	if err != nil || !changed {
		t.Fatal(err)
	}
	return m, s
}

func domainTCP(src, dst netip.Addr, from, to uint16) []byte {
	off := 20
	if src.Is6() {
		off = 40
	}
	raw := make([]byte, off+20)
	if src.Is6() {
		raw[0], raw[5], raw[6], raw[7] = 0x60, 20, 6, 64
		copy(raw[8:], src.AsSlice())
		copy(raw[24:], dst.AsSlice())
	} else {
		raw[0], raw[3], raw[8], raw[9] = 0x45, 40, 64, 6
		copy(raw[12:], src.AsSlice())
		copy(raw[16:], dst.AsSlice())
		binary.BigEndian.PutUint16(raw[10:], packetChecksum(raw[:20], 0))
	}
	h := raw[off:]
	binary.BigEndian.PutUint16(h, from)
	binary.BigEndian.PutUint16(h[2:], to)
	h[12], h[13] = 0x50, 0x10
	pseudo := append(src.AsSlice(), dst.AsSlice()...)
	pseudo = append(pseudo, 0, 6, 0, 20)
	binary.BigEndian.PutUint16(h[16:], packetChecksum(append(pseudo, h...), 0))
	return raw
}
func TestDomainTranslationRoundTrip(t *testing.T) {
	for _, ip := range []netip.Addr{netip.MustParseAddr("8.8.8.8"), domain6TestIP} {
		m, s := domainFixture(t, false, ip)
		native, err := m.WithLocalConflicts([]netip.Addr{ip}, []netip.Prefix{netip.PrefixFrom(ip, 0)})
		if err != nil || native.NativeAddress(ip) != ip {
			t.Fatal("default route conflict")
		}
		native, err = m.WithLocalConflicts([]netip.Addr{ip}, []netip.Prefix{netip.PrefixFrom(ip, ip.BitLen()), netip.MustParsePrefix("240.0.0.1/32"), netip.MustParsePrefix("100::1/128")})
		alias := native.NativeAddress(ip)
		if err != nil || alias == ip || alias != netip.MustParseAddr("240.0.0.2") && alias != netip.MustParseAddr("100::2") || native.DomainDestination(alias) != ip || m.NativeAddress(ip) != ip {
			t.Fatal(alias, err)
		}
		if err = s.Update(native); err != nil {
			t.Fatal(err)
		}
		b := s.pairs["peer"]
		local := tunnelFor(b.local, b.local6, ip)
		if err = s.send(domainTCP(local, alias, 4567, 443)); err != nil {
			t.Fatal(err)
		}
		pkt, err := s.primary.next()
		if err != nil || !bytes.Equal(pkt.data, domainTCP(local, ip, 4567, 443)) {
			t.Fatal("destination translation", err)
		}
		if err = s.ingress(b, domainTCP(ip, local, 443, 4567)); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(<-s.native.(*switchTUN).output, domainTCP(alias, local, 443, 4567)) {
			t.Fatal("reverse translation")
		}
		if err = s.send(domainTCP(local, alias, 4567, 80)); err == nil {
			t.Fatal("unsigned port")
		}
		if err = s.ingress(b, domainTCP(ip, local, 80, 4567)); err == nil {
			t.Fatal("wrong reply port")
		}
		if native.RetainDomainRoutes(native, s.lease).NativeAddress(ip) != alias {
			t.Fatal("unstable alias")
		}
		if err = s.send(domainTCP(local, ip, 4567, 443)); err == nil {
			t.Fatal("untranslated bypass")
		}
	}
}

func TestDomainIPv6Transit(t *testing.T) {
	m, s := domainFixture(t, true, domain6TestIP)
	if err := s.Update(m); err != nil {
		t.Fatal(err)
	}
	b := s.pairs["peer"]
	src := b.peer6
	snap, _ := m.Snapshot()
	prefixes, err := resourcePeerPrefixes(snap)
	if err != nil || len(prefixes[b.peerKey]) != 1 || prefixes[b.peerKey][0] != src.String()+"/128" {
		t.Fatal("gateway allowed ips", prefixes, err)
	}
	pkt := domainTCP(src, domain6TestIP, 4567, 443)
	if err := s.ingress(b, pkt); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(<-s.native.(*switchTUN).output, pkt) {
		t.Fatal("forward")
	}
	if err := s.ingress(b, domainTCP(src.Next(), domain6TestIP, 4567, 443)); err == nil {
		t.Fatal("spoof")
	}
	reply := domainTCP(domain6TestIP, src, 443, 4567)
	if err := s.send(reply); err != nil {
		t.Fatal(err)
	}
	p, err := s.primary.next()
	if err != nil || !bytes.Equal(p.data, reply) {
		t.Fatal("return", err)
	}
}

func TestPeerDNSAAAAConflict(t *testing.T) {
	_, client, router, a, _ := dnsTestPair(t)
	router.mu.Lock()
	router.dns.lookup = func(_ context.Context, family, _ string) ([]netip.Addr, error) {
		if family != "ip6" {
			return nil, ErrPacketIO
		}
		return []netip.Addr{domain6TestIP}, nil
	}
	router.mu.Unlock()
	client.mu.Lock()
	client.dns.install = func(_ context.Context, m connectivity.Map, app c.Application, r c.DomainRouter, name string, ips []netip.Addr) error {
		next, _, err := m.WithNamedDomainAnswer(app.ID, app.PolicyHash, r.Connector, name, ips)
		if err != nil {
			return err
		}
		next, err = next.WithLocalConflicts(ips, []netip.Prefix{netip.PrefixFrom(domain6TestIP, 64)})
		if err != nil {
			return err
		}
		return client.Update(next)
	}
	client.mu.Unlock()
	name := "bucket.s3.amazonaws.com"
	for range 2 {
		q := new(dns.Msg).SetQuestion(dns.Fqdn(name), dns.TypeAAAA)
		raw, _ := q.Pack()
		data, err := client.resolveDomain(t.Context(), a, name, raw)
		if err != nil {
			t.Fatal(err)
		}
		var reply dns.Msg
		if reply.Unpack(data) != nil || len(reply.Answer) != 1 || reply.Answer[0].(*dns.AAAA).AAAA.String() != "100::1" {
			t.Fatal(reply.String())
		}
	}
}

func TestDomainIPv6Approval(t *testing.T) {
	f, _, app := peerDNSFixture(t, false)
	r := app.DomainRouters[0]
	private := netip.MustParseAddr("fd12:3456::1")
	invalid := []netip.Addr{
		private, netip.MustParseAddr("fd12:3457::1"), netip.MustParseAddr("::ffff:8.8.8.8"),
		netip.MustParseAddr("fe80::1"), netip.MustParseAddr("ff02::1"), netip.IPv6Loopback(),
		f.verified.DomainIP(f.snapshot.Node.ID),
	}
	if accepted := f.verified.DomainAnswer(r, invalid); len(accepted) > 0 {
		t.Fatal(accepted)
	}
	r.ApprovedCIDRs = []string{"fd12:3456::/48"}
	accepted := f.verified.DomainAnswer(r, invalid)
	if len(accepted) != 1 || accepted[0] != private {
		t.Fatal(accepted)
	}
}

func TestPeerDNSSeparateAddressCaches(t *testing.T) {
	_, client, router, a, _ := dnsTestPair(t)
	name := "bucket.s3.amazonaws.com"
	router.mu.Lock()
	router.dns.lookup = func(_ context.Context, family, _ string) ([]netip.Addr, error) {
		if family == "ip4" {
			return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
		}
		return []netip.Addr{domain6TestIP}, nil
	}
	router.mu.Unlock()
	for round := 0; round < 2; round++ {
		for _, typ := range []uint16{dns.TypeA, dns.TypeAAAA} {
			raw, _ := new(dns.Msg).SetQuestion(dns.Fqdn(name), typ).Pack()
			data, err := client.resolveDomain(t.Context(), a, name, raw)
			if err != nil {
				t.Fatal(err)
			}
			var reply dns.Msg
			if reply.Unpack(data) != nil || len(reply.Answer) != 1 || reply.Answer[0].Header().Rrtype != typ {
				t.Fatal(round, typ, reply.String())
			}
		}
		router.mu.Lock()
		router.dns.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
			return nil, &net.DNSError{IsTimeout: true}
		}
		router.mu.Unlock()
	}
}

func TestDomainExtensionHeaders(t *testing.T) {
	src := netip.MustParseAddr("fd12::1")
	alias := netip.MustParseAddr("100::1")
	tcp := domainTCP(src, alias, 2030, 443)
	raw := append([]byte{}, tcp[:40]...)
	raw[5], raw[6] = 44, 0
	raw = append(raw, 60, 0, 0, 0, 0, 0, 0, 0, 44, 0, 0, 0, 0, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 1)
	raw = append(raw, tcp[40:]...)
	got, err := translateDomain(raw, false, domain6TestIP)
	if err != nil || !slices.Equal(got[64:], domainTCP(src, domain6TestIP, 2030, 443)[40:]) {
		t.Fatal(err)
	}
	raw[59] = 1
	if _, _, ok := outboundFlowPort(raw); ok {
		t.Fatal("unverified fragment")
	}
	raw[59] = 0
	raw[41] = 255
	if _, err := translateDomain(raw, false, domain6TestIP); err == nil {
		t.Fatal("malformed extension")
	}
}

func TestDomainFragments(t *testing.T) {
	for _, dst := range []netip.Addr{domain6TestIP, netip.MustParseAddr("8.8.8.8")} {
		m, sw := domainFixture(t, false, dst)
		snap, _ := m.Snapshot()
		rules, _, err := recipientPacketRules(snap)
		if err != nil {
			t.Fatal(err)
		}
		b := sw.pairs["peer"]
		src := tunnelFor(b.local, b.local6, dst)
		alias := netip.MustParseAddr("240.0.0.1")
		if dst.Is6() {
			alias = netip.MustParseAddr("100::1")
		}
		split := func(ip netip.Addr, port uint16, offset int, more bool) []byte {
			raw := domainTCP(src, ip, 1234, port)
			h := transportOffset(raw)
			segment := append(raw[h:], make([]byte, 12)...)
			size := 32 - offset
			if more {
				size = 24
			}
			part := append([]byte(nil), raw[:h]...)
			flags := uint16(offset)
			if dst.Is6() {
				part[6] = 44
				part[5] = byte(size + 8)
				part = append(part, 6, 0, 0, 0, 0, 0, 0, 1)
				if more {
					flags |= 1
				}
				binary.BigEndian.PutUint16(part[42:], flags)
			} else {
				flags >>= 3
				if more {
					flags |= 0x2000
				}
				binary.BigEndian.PutUint16(part[6:], flags)
				part[3] = byte(size + h)
				clear(part[10:12])
				binary.BigEndian.PutUint16(part[10:], packetChecksum(part, 0))
			}
			return append(part, segment[offset:offset+size]...)
		}
		first, tail := split(dst, 443, 0, true), split(dst, 443, 24, false)
		r := rules.lookup(dst)
		if r.permits(tail, true) || !r.permits(first, true) || !r.permits(tail, true) || r.permits(tail, false) {
			t.Fatal("fragment continuity", dst)
		}
		if r.permits(split(dst, 443, 8, false), true) || r.permits(tail, true) {
			t.Fatal("overlap", dst)
		}
		if r.permits(split(dst, 80, 0, true), true) || r.permits(tail, true) {
			t.Fatal("wrong port", dst)
		}
		now := time.Now()
		f, _ := resourceFragment(first)
		g, _ := resourceFragment(tail)
		other := r
		other.peer = "different"
		if !r.fragments.allow(f, first, r, true, now) || other.permits(tail, true) || r.fragments.allow(g, tail, r, true, now.Add(30*time.Second)) {
			t.Fatal("identity or time", dst)
		}
		if !r.permits(first, true) {
			t.Fatal("first fragment")
		}
		fresh, _, err := recipientPacketRules(snap)
		if err != nil || fresh.lookup(dst).permits(tail, true) {
			t.Fatal("stale authorization")
		}
		for _, packet := range [][]byte{first, tail} {
			if !validApplication(packet, src, dst, true) {
				t.Fatal("packet boundary")
			}
		}
		if err := sw.Update(m); err != nil {
			t.Fatal(err)
		}
		for _, part := range [][]byte{first, tail} {
			if err := sw.send(part); err != nil {
				t.Fatal("send", err)
			}
			if pkt, err := sw.primary.next(); err != nil || !bytes.Equal(pkt.data, part) {
				t.Fatal("fragment wire", err)
			}
		}

		// UDP replies use the source service port. A non-initial fragment
		// contains no checksum and must carry the payload unchanged.
		udp := func(ip netip.Addr, off int) []byte {
			packet := split(ip, 443, off, off == 0)
			h := transportOffset(packet)
			if dst.Is6() {
				packet[40] = 17
				copy(packet[8:24], ip.AsSlice())
				copy(packet[24:40], src.AsSlice())
			} else {
				packet[9] = 17
				copy(packet[12:16], ip.AsSlice())
				copy(packet[16:20], src.AsSlice())
				clear(packet[10:12])
				binary.BigEndian.PutUint16(packet[10:], packetChecksum(packet[:h], 0))
			}
			if off == 0 {
				clear(packet[h:])
				binary.BigEndian.PutUint16(packet[h:], 443)
				binary.BigEndian.PutUint16(packet[h+2:], 1234)
				binary.BigEndian.PutUint16(packet[h+4:], 32)
				pseudo := append(ip.AsSlice(), src.AsSlice()...)
				pseudo = append(pseudo, 0, 17, 0, 32)
				binary.BigEndian.PutUint16(packet[h+6:], packetChecksum(append(pseudo, packet[h:]...), 0))
			}
			return packet
		}
		r.ports = map[c.ACLPort]bool{{Protocol: "udp", Port: 443}: true}
		for _, off := range []int{0, 24} {
			packet := udp(dst, off)
			if !r.permits(packet, false) || !validApplication(packet, dst, src, true) {
				t.Fatal("UDP reply", dst, off)
			}
			rewritten, e := translateDomain(packet, true, alias)
			if e != nil || !bytes.Equal(rewritten, udp(alias, off)) {
				t.Fatal("UDP translation", dst, off, e)
			}

			got, err := translateDomain(split(alias, 443, off, off == 0), false, dst)
			if err != nil || !bytes.Equal(got, split(dst, 443, off, off == 0)) {
				t.Fatal("translation", dst, off, err)
			}
		}
	}
}

func TestDomainFragmentCapacity(t *testing.T) {
	if fragmentCapacity("0") != 16384 || fragmentCapacity("-1") != 16384 || fragmentCapacity("") != 16384 || fragmentCapacity("32000") != 32000 {
		t.Fatal("fragment settings")
	}
}
