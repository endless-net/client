package dataplane

import (
	"encoding/binary"
	"net"
	"net/netip"
	"slices"

	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

func dumpIPv4Addresses() ([]netlink.Message, error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	request := make([]byte, unix.SizeofIfAddrmsg)
	request[0] = unix.AF_INET
	return conn.Execute(netlink.Message{Header: netlink.Header{Type: unix.RTM_GETADDR, Flags: netlink.Request | netlink.Dump}, Data: request})
}

// Interface.Addrs dumps the entire address table for each interface on Linux.
// Match one IPv4 dump to the eligible links from the same observation.
func linuxUnderlayIPv4(interfaces []net.Interface, tunnel string, dump func() ([]netlink.Message, error)) ([]netip.Addr, error) {
	active := make(map[uint32]bool)
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Name == tunnel || linuxObjectName.MatchString(iface.Name) || linuxPeerLinkName.MatchString(iface.Name) {
			continue
		}
		active[uint32(iface.Index)] = true
	}
	if len(active) == 0 {
		return nil, nil
	}
	rows, err := dump()
	if err != nil {
		return nil, err
	}
	var addresses []netip.Addr
	for _, row := range rows {
		if row.Header.Type != unix.RTM_NEWADDR || len(row.Data) < unix.SizeofIfAddrmsg {
			return nil, ErrConfiguration
		}
		if row.Data[0] != unix.AF_INET || !active[binary.NativeEndian.Uint32(row.Data[4:8])] {
			continue
		}
		attrs, err := netlink.NewAttributeDecoder(row.Data[unix.SizeofIfAddrmsg:])
		if err != nil {
			return nil, err
		}
		var addr netip.Addr
		for attrs.Next() {
			// IFA_ADDRESS can be the remote end of a point-to-point link.
			if attrs.Type() == unix.IFA_LOCAL || attrs.Type() == unix.IFA_ADDRESS && !addr.IsValid() {
				value := attrs.Bytes()
				if len(value) != 4 {
					return nil, ErrConfiguration
				}
				addr = netip.AddrFrom4([4]byte(value))
			}
		}
		if err := attrs.Err(); err != nil {
			return nil, err
		}
		if addr.IsGlobalUnicast() {
			addresses = append(addresses, addr)
		}
	}
	slices.SortFunc(addresses, netip.Addr.Compare)
	return slices.Compact(addresses), nil
}
