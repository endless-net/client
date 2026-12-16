package dataplane

import (
	"encoding/binary"
	"net"
	"net/netip"
	"slices"
	"testing"

	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

func TestUnderlayUsesOneAddressDump(t *testing.T) {
	row := func(index uint32, ip byte, local bool) netlink.Message {
		data := make([]byte, unix.SizeofIfAddrmsg)
		data[0] = unix.AF_INET
		binary.NativeEndian.PutUint32(data[4:], index)
		attrs := []netlink.Attribute{{Type: unix.IFA_ADDRESS, Data: []byte{10, 0, 0, ip}}}
		if local {
			attrs = append(attrs, netlink.Attribute{Type: unix.IFA_LOCAL, Data: []byte{10, 0, 0, 1}})
		}
		raw, err := netlink.MarshalAttributes(attrs)
		if err != nil {
			t.Fatal(err)
		}
		return netlink.Message{Header: netlink.Header{Type: unix.RTM_NEWADDR}, Data: append(data, raw...)}
	}
	links := []net.Interface{{Index: 1, Name: "eth0", Flags: net.FlagUp}, {Index: 2, Name: "eth1", Flags: net.FlagUp}, {Index: 3, Name: "tun0", Flags: net.FlagUp}, {Index: 4, Name: "down"}}
	calls := 0
	got, err := linuxUnderlayIPv4(links, "tun0", func() ([]netlink.Message, error) {
		calls++
		return []netlink.Message{row(2, 2, false), row(1, 9, true), row(2, 2, false), row(3, 3, false), row(4, 4, false)}, nil
	})
	if err != nil || calls != 1 || !slices.Equal(got, []netip.Addr{netip.MustParseAddr("10.0.0.1"), netip.MustParseAddr("10.0.0.2")}) {
		t.Fatal(got, calls, err)
	}
}
