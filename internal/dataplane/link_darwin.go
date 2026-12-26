package dataplane

import (
	"context"
	"net"
	"net/netip"
	"os/exec"
	"strconv"
	"syscall"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/tunnel-go/wireguard/tun"
	"golang.org/x/net/route"
)

type darwinLink struct {
	tun.Device
	name       string
	index, mtu int
	local      netip.Addr
	routes     map[netip.Addr]bool
}

// utun requires four bytes of address-family headroom even when the
// packet switch delivers an unpadded plaintext packet.
func (l *darwinLink) Write(packets [][]byte, offset int) (int, error) {
	for i, p := range packets {
		if offset < 0 || offset >= len(p) || len(p)-offset > l.mtu {
			return i, ErrPacketIO
		}
		b := make([]byte, len(p)-offset+4)
		copy(b[4:], p[offset:])
		n, err := l.Device.Write([][]byte{b}, 4)
		clear(b)
		if err != nil || n != 1 {
			return i, ErrPacketIO
		}
	}
	return len(packets), nil
}

func openDarwinLink(ctx context.Context, address string, mtu int) (*darwinLink, error) {
	ip, err := netip.ParseAddr(address)
	if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() {
		return nil, ErrConfiguration
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	for _, a := range addrs {
		if prefix, e := netip.ParsePrefix(a.String()); e == nil && prefix.Addr() == ip {
			return nil, ErrIPConflict
		}
	}
	device, err := tun.CreateTUN("utun", mtu)
	if err != nil {
		return nil, err
	}
	go func() {
		for range device.Events() {
		}
	}()
	name, err := device.Name()
	if err != nil {
		_ = device.Close()
		return nil, err
	}
	iface, err := net.InterfaceByName(name)
	if err == nil {
		err = exec.CommandContext(ctx, "/sbin/ifconfig", name, "inet", ip.String(), ip.String(), "netmask", "255.255.255.255", "mtu", strconv.Itoa(mtu), "up").Run()
	}
	if err != nil {
		_ = device.Close()
		return nil, err
	}
	return &darwinLink{device, name, iface.Index, mtu, ip, map[netip.Addr]bool{}}, nil
}

// Interface-scoped host routes die with this exact utun descriptor.
// Keep withdrawn addresses directed to the dropping filter until teardown.
func (l *darwinLink) apply(ctx context.Context, m coordinator.NetworkMapSnapshot) error {
	if m.Node.AssignedIP != l.local.String() {
		return ErrIPConflict
	}
	for _, p := range m.Peers {
		if len(p.AllowedIPs) != 1 {
			return ErrConfiguration
		}
		prefix, err := netip.ParsePrefix(p.AllowedIPs[0])
		if err != nil || prefix.Bits() != 32 || !prefix.Addr().Is4() || prefix.Addr() == l.local {
			return ErrConfiguration
		}
		ip := prefix.Addr()
		if l.routes[ip] {
			continue
		}
		if len(l.routes) >= connectivity.DefaultMaxPeers {
			return ErrTransportCapacity
		}
		if err = exec.CommandContext(ctx, "/sbin/route", "-n", "add", "-host", ip.String(), "-interface", l.name).Run(); err != nil {
			return ErrIPConflict
		}
		l.routes[ip] = true
	}
	return l.verify()
}

func (l *darwinLink) verify() error {
	iface, err := net.InterfaceByIndex(l.index)
	if err != nil || iface.Name != l.name || iface.Flags&net.FlagUp == 0 || iface.MTU != l.mtu {
		return ErrPolicyOwnership
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return err
	}
	present := false
	for _, a := range addrs {
		if prefix, e := netip.ParsePrefix(a.String()); e == nil && prefix.Addr() == l.local {
			present = true
		}
	}
	if !present {
		return ErrPolicyOwnership
	}
	table, err := route.FetchRIB(syscall.AF_INET, route.RIBTypeRoute, 0)
	if err != nil {
		return err
	}
	entries, err := route.ParseRIB(route.RIBTypeRoute, table)
	if err != nil {
		return err
	}
	found := map[netip.Addr]bool{}
	for _, entry := range entries {
		r, ok := entry.(*route.RouteMessage)
		if !ok || len(r.Addrs) == 0 || r.Flags&syscall.RTF_HOST == 0 {
			continue
		}
		dst, ok := r.Addrs[syscall.RTAX_DST].(*route.Inet4Addr)
		if !ok {
			continue
		}
		ip := netip.AddrFrom4(dst.IP)
		if !l.routes[ip] {
			continue
		}
		if r.Index != l.index || r.Flags&(syscall.RTF_REJECT|syscall.RTF_BLACKHOLE) != 0 {
			return ErrPolicyOwnership
		}
		found[ip] = true
	}
	if len(found) != len(l.routes) {
		return ErrPolicyOwnership
	}
	return nil
}
