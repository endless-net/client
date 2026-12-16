package dataplane

import (
	"encoding/binary"
	"net"
	"os"
	"os/exec"
	"time"

	"github.com/endless-net/tunnel-go/wireguard/tun"

	"net/netip"
	"strings"
	"testing"
)

func TestLinuxDomainIPv6(t *testing.T) {
	for _, router := range []bool{false, true} {
		m, _ := domainFixture(t, router, domain6TestIP)
		snap, _ := m.NativeSnapshot()
		p, err := prepareLinuxFilter(snap, 32, 32)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := linuxPolicyFixture()
		rules, err := p.transaction(id, false, linuxOnline, nil)
		if err != nil || !strings.Contains(rules, "ip6 daddr "+domain6TestIP.String()) || !strings.Contains(rules, "ip6 saddr fd12:") || strings.Contains(rules, "masquerade") != router {
			t.Fatal(err, rules)
		}
		wanted, transit := p.domain6Routes()
		if transit != router || len(wanted) != 1 || wanted[netip.PrefixFrom(domain6TestIP, 128)] == router {
			t.Fatal(wanted)
		}
	}
}

func TestLinuxNativeDomainIPv6(t *testing.T) {
	if testing.Short() || os.Geteuid() != 0 {
		t.Skip("requires isolated network namespace")
	}
	if os.Getenv("EN_DOMAIN6_TEST") != t.Name() {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		// The forwarding switch belongs exclusively to the child network namespace.
		cmd := exec.CommandContext(t.Context(), "unshare", "--net", "--", "sh", "-ec", `sysctl -qw net.ipv6.conf.all.forwarding=0 && exec "$@"`, "sh", exe, "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "EN_DOMAIN6_TEST="+t.Name())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return
	}
	ctx := t.Context()
	id, _ := linuxPolicyFixture()
	l, err := openLinuxLink(ctx, id.tunnel, 1280)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.device.Close() }()
	m, _ := domainFixture(t, false, domain6TestIP)
	m, err = m.WithLocalConflicts([]netip.Addr{domain6TestIP}, []netip.Prefix{netip.PrefixFrom(domain6TestIP, 64)})
	if err != nil {
		t.Fatal(err)
	}
	snap, _ := m.NativeSnapshot()
	p, err := prepareLinuxFilter(snap, 32, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err = l.configure(ctx, p.address, nil); err != nil {
		t.Fatal(err)
	}
	if err = l.configureDomain6(ctx, p); err != nil {
		t.Fatal(err)
	}
	for i := range p.grants {
		p.grants[i].protocol = "udp"
		p.grants[i].validUntil = time.Now().Add(time.Minute)
	}
	apply := func(p linuxFilterPlan, create bool) {
		rules, e := p.transaction(id, create, linuxOnline, nil)
		if e != nil {
			t.Fatal(e)
		}
		cmd := exec.CommandContext(ctx, "nft", "-f", "-")
		cmd.Stdin = strings.NewReader(rules)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, out)
		}
	}
	apply(p, true)
	alias := m.NativeAddress(domain6TestIP)
	conn, err := net.DialUDP("udp6", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(alias, 443)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err = conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	readUDP := func(l *linuxLink) []byte {
		t.Helper()
		if err := l.device.File().SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		slab := make([]byte, 65536)
		packets := make([]tun.ReadPacket, 1)
		var raw []byte
		var n int
		var err error
		for {
			n, err = l.device.Read(slab, packets)
			if n != 1 || err != nil {
				t.Fatal(n, err)
			}
			raw = slab[packets[0].Offset : packets[0].Offset+packets[0].Size]
			if validV6Packet(raw) && raw[6] == 17 {
				break
			}
		}
		return raw
	}
	raw := readUDP(l)
	local := p.address6
	if applicationForPair(raw, local, alias) != nil || len(raw) != 52 {
		t.Fatalf("outgoing %x", raw)
	}
	raw, err = translateDomain(raw, false, domain6TestIP)
	if err != nil {
		t.Fatal(err)
	}
	request := append([]byte(nil), raw...)
	copy(raw[8:24], domain6TestIP.AsSlice())
	copy(raw[24:40], local.AsSlice())
	from := binary.BigEndian.Uint16(raw[40:])
	binary.BigEndian.PutUint16(raw[40:], 443)
	binary.BigEndian.PutUint16(raw[42:], from)
	raw, err = translateDomain(raw, true, alias)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = l.device.Write([][]byte{raw}, 0); err != nil {
		t.Fatal(err)
	}
	var buf [8]byte
	n, err := conn.Read(buf[:])
	if err != nil || string(buf[:n]) != "ping" {
		t.Fatal(n, err)
	}
	if err = l.configureDomain6(ctx, linuxFilterPlan{address: p.address}); err != nil {
		t.Fatal(err)
	}
	if err = exec.CommandContext(ctx, linuxIP, "-6", "route", "get", alias.String()).Run(); err == nil {
		t.Fatal("route retained")
	}
	router, _ := domainFixture(t, true, domain6TestIP)
	gateway, _ := router.NativeSnapshot()
	transit, err := prepareLinuxFilter(gateway, 32, 32)
	if err != nil {
		t.Fatal(err)
	}
	prefix := netip.PrefixFrom(domain6TestIP, 128)
	g := &transit.transit[prefix][0]
	g.protocol = "udp"
	g.validUntil = time.Now().Add(time.Minute)
	apply(transit, false)
	saved, err := prepareIPv6(ipv6Conf, l.name)
	if err != nil || saved == "" {
		t.Fatal(err)
	}
	if err = applyIPv6(ipv6Conf, saved); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := restoreIPv6(ipv6Conf, saved); err != nil || sysctlValue(ipv6Conf, "all", "forwarding") != "0" {
			t.Error("restore", err)
		}
	}()
	if err = l.configureDomain6(ctx, transit); err != nil {
		t.Fatal(err)
	}
	wan, err := openLinuxLink(ctx, "enabcdef012345", 1280)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wan.device.Close() }()
	public := netip.MustParseAddr("2001:db8:1::1")
	for _, args := range [][]string{{"link", "set", wan.name, "up"}, {"-6", "addr", "add", public.String() + "/128", "dev", wan.name, "nodad"}, {"-6", "route", "add", prefix.String(), "dev", wan.name, "src", public.String()}} {
		if err = wan.ip(ctx, args...); err != nil {
			t.Fatal(args, err)
		}
	}
	request, err = translateDomain(request, true, g.source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = l.device.Write([][]byte{request}, 0); err != nil {
		t.Fatal(err)
	}
	forwarded := readUDP(wan)
	if applicationForPair(forwarded, public, domain6TestIP) != nil || len(forwarded) != 52 {
		t.Fatalf("masquerade %x", forwarded)
	}
	copy(forwarded[8:24], domain6TestIP.AsSlice())
	copy(forwarded[24:40], public.AsSlice())
	fromWAN := binary.BigEndian.Uint16(forwarded[40:])
	binary.BigEndian.PutUint16(forwarded[40:], 443)
	binary.BigEndian.PutUint16(forwarded[42:], fromWAN)
	if _, err = wan.device.Write([][]byte{forwarded}, 0); err != nil {
		t.Fatal(err)
	}
	reply := readUDP(l)
	if applicationForPair(reply, domain6TestIP, g.source) != nil || binary.BigEndian.Uint16(reply[42:]) != from {
		t.Fatalf("return %x", reply)
	}

}

func TestDomainForwardingRecovery(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"all", "default", "eth0", "eth1", "eth2"} {
		if err := os.Mkdir(root+"/"+name, 0700); err != nil {
			t.Fatal(err)
		}
		value := "1"
		if name == "eth1" {
			value = "0"
		}
		if name == "eth2" {
			value = "2"
		}
		if err := os.WriteFile(root+"/"+name+"/accept_ra", []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(root+"/all/forwarding", []byte("0"), 0600); err != nil {
		t.Fatal(err)
	}
	saved, err := prepareIPv6(root, "tun")
	if err != nil || saved == "" {
		t.Fatal(err)
	}
	if err := applyIPv6(root, saved); err != nil {
		t.Fatal(err)
	}
	if sysctlValue(root, "eth0", "accept_ra") != "2" || sysctlValue(root, "default", "accept_ra") != "2" || sysctlValue(root, "eth1", "accept_ra") != "0" {
		t.Fatal("RA")
	}
	if more, err := prepareIPv6(root, "tun"); err != nil || more != "" {
		t.Fatal("already enabled")
	}
	if err := changeIPv6(root, "eth0", "accept_ra", "2", "0"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := restoreIPv6(root, saved); err != nil {
			t.Fatal(err)
		}
	}
	if sysctlValue(root, "all", "forwarding") != "0" || sysctlValue(root, "default", "accept_ra") != "1" || sysctlValue(root, "eth0", "accept_ra") != "0" || sysctlValue(root, "eth2", "accept_ra") != "2" {
		t.Fatal("restore")
	}
}
