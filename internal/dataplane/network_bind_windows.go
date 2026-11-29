package dataplane

import (
	"net"
	"net/netip"

	"golang.org/x/sys/windows"
)

func openNetworkUDP(port uint16) (*net.UDPConn, error) {
	return openNATUDP(netip.IPv4Unspecified(), port)
}
func writeNetworkUDP(c *net.UDPConn, raw []byte, peer netip.AddrPort, source netip.Addr, index uint32) (int, error) {
	if !source.Is4() && index == 0 {
		return c.WriteToUDPAddrPort(raw, peer)
	}
	info := windows.IN_PKTINFO{Ifindex: index}
	if source.Is4() {
		info.Addr = source.As4()
	}
	return writeCandidatePacket(c, raw, peer, info)
}
func (b *networkBind) SetMark(mark uint32) error {
	if mark != 0 {
		return ErrConfiguration
	}
	return nil
}
func (b *networkBind) BindSocketToInterface4(index uint32, blackhole bool) error {
	if blackhole {
		return ErrConfiguration
	}
	b.ifindex.Store(index)
	return nil
}
