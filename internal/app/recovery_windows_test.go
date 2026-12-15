//go:build windows

package app

import (
	"net/netip"
	"reflect"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

func TestRecoveryUnderlayIgnoresOwnSplitRoutesAndDetectsInterfaceChange(t *testing.T) {
	route := func(prefix string, index uint32) winipcfg.MibIPforwardRow2 {
		var r winipcfg.MibIPforwardRow2
		r.InterfaceIndex = index
		if err := r.DestinationPrefix.SetPrefix(netip.MustParsePrefix(prefix)); err != nil {
			t.Fatal(err)
		}
		if err := r.NextHop.SetAddr(netip.MustParseAddr("192.0.2.1")); err != nil {
			t.Fatal(err)
		}
		return r
	}
	base := []winipcfg.MibIPforwardRow2{route("0.0.0.0/0", 7)}
	a, ids := underlayRoutes(base)
	b, _ := underlayRoutes(append(base, route("100.64.0.9/32", 99)))
	if !reflect.DeepEqual(a, b) || len(ids) != 1 || !ids[7] {
		t.Fatal("own overlay created underlay event")
	}
	c, _ := underlayRoutes([]winipcfg.MibIPforwardRow2{route("0.0.0.0/0", 8)})
	if reflect.DeepEqual(a, c) {
		t.Fatal("new physical interface ignored")
	}
}

func TestRecoveryAdvertisesChangedLocalAddressWithoutInventingNATMapping(t *testing.T) {
	configured := netip.MustParseAddrPort("192.0.2.7:51820")
	changed := netip.MustParseAddr("198.51.100.8")
	got, err := selectUnderlayEndpoint(configured, []netip.Addr{changed})
	if err != nil || got != netip.AddrPortFrom(changed, configured.Port()) {
		t.Fatal("old endpoint retained across network change", got, err)
	}
	if _, err := selectUnderlayEndpoint(configured, nil); err == nil {
		t.Fatal("no-path selected stale endpoint")
	}
	if got, err := selectUnderlayEndpoint(configured, []netip.Addr{netip.MustParseAddr("203.0.113.4"), changed}); err != nil || got.Addr() != changed {
		t.Fatal("registration endpoint depends on interface enumeration order")
	}
	got, err = selectUnderlayEndpoint(configured, []netip.Addr{configured.Addr(), changed})
	if err != nil || got != configured {
		t.Fatal("explicit available address changed")
	}
}

func TestUnderlayChangePrefersNewDefaultOverConnectedLAN(t *testing.T) {
	old := netip.MustParseAddrPort("192.0.2.1:51820")
	moved := netip.MustParseAddr("198.51.100.1")
	addresses := map[netip.Addr]uint32{old.Addr(): 1, moved: 2}
	got, err := endpointOnDefaultInterface(old, addresses, map[uint32]bool{2: true})
	if err != nil || got != netip.AddrPortFrom(moved, old.Port()) {
		t.Fatal(got, err)
	}
	got, err = endpointOnDefaultInterface(old, addresses, nil)
	if err != nil || got != old {
		t.Fatal("LAN-only registration changed", got, err)
	}
}

func TestUnderlayFingerprint(t *testing.T) {
	raw := new(syscall.RawSockaddrAny)
	v4 := (*windows.RawSockaddrInet4)(unsafe.Pointer(raw))
	v4.Family = windows.AF_INET
	v4.Addr = [4]byte{192, 0, 2, 1}
	addr := &windows.IpAdapterUnicastAddress{Address: windows.SocketAddress{Sockaddr: raw, SockaddrLength: int32(unsafe.Sizeof(*v4))}, OnLinkPrefixLength: 24}
	nic := &winipcfg.IPAdapterAddresses{IfIndex: 7, MTU: 1500, OperStatus: winipcfg.IfOperStatusUp, FirstUnicastAddress: addr}
	other := &winipcfg.IPAdapterAddresses{IfIndex: 8}
	overlay := &winipcfg.IPAdapterAddresses{IfIndex: 99}
	indices := map[uint32]bool{7: true, 8: true}
	read := func(adapters ...*winipcfg.IPAdapterAddresses) string {
		s, err := underlayFingerprint(nil, indices, adapters, 1)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	base := read(nic, other)
	if read(other, overlay, nic) != base {
		t.Fatal("order or overlay changed snapshot")
	}
	for _, change := range []func(){func() { v4.Addr[3]++ }, func() { addr.OnLinkPrefixLength++ }, func() { nic.MTU-- }, func() { nic.OperStatus = winipcfg.IfOperStatusDown }} {
		change()
		next := read(nic, other)
		if next == base {
			t.Fatal("underlay change missed")
		}
		base = next
	}
	for _, table := range [][]*winipcfg.IPAdapterAddresses{{nic}, {nic, nic, other}} {
		if _, err := underlayFingerprint(nil, indices, table, 1); err == nil {
			t.Fatal("ambiguous table accepted")
		}
	}
	addr.Next = &windows.IpAdapterUnicastAddress{Address: addr.Address}
	if _, err := underlayFingerprint(nil, indices, []*winipcfg.IPAdapterAddresses{nic, other}, 1); err == nil {
		t.Fatal("address limit ignored")
	}
}
