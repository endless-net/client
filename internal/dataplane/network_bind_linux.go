package dataplane

import (
	"errors"
	"net"
	"net/netip"
	"syscall"

	"github.com/endless-net/client/internal/underlay"
	"golang.org/x/net/ipv4"
)

func openNetworkUDP(port uint16) (*net.UDPConn, error) {
	c, err := openNATUDP(netip.IPv4Unspecified(), port)
	if errors.Is(err, syscall.EADDRINUSE) {
		return nil, errUDPPortUnavailable
	}
	if err != nil {
		return nil, err
	}
	if err := ipv4.NewPacketConn(c).SetControlMessage(ipv4.FlagDst|ipv4.FlagInterface, true); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}
func readNetworkUDP(c *net.UDPConn, buf []byte) (int, netip.AddrPort, netip.Addr, error) {
	var control [128]byte
	n, oob, _, peer, err := c.ReadMsgUDPAddrPort(buf, control[:])
	if err != nil {
		return 0, peer, netip.Addr{}, err
	}
	var cm ipv4.ControlMessage
	if err = cm.Parse(control[:oob]); err != nil {
		return 0, peer, netip.Addr{}, err
	}
	dst, _ := netip.AddrFromSlice(cm.Dst)
	return n, peer, dst.Unmap(), nil
}
func writeNetworkUDP(c *net.UDPConn, raw []byte, peer netip.AddrPort, source netip.Addr, index uint32) (int, error) {
	if !source.Is4() && index == 0 {
		return c.WriteToUDPAddrPort(raw, peer)
	}
	cm := ipv4.ControlMessage{Src: source.AsSlice(), IfIndex: int(index)}
	n, _, err := c.WriteMsgUDPAddrPort(raw, cm.Marshal(), peer)
	return n, err
}

// openNATUDP applies underlay.Control before bind.
func (*networkBind) SetMark(mark uint32) error {
	if mark != 0 && mark != underlay.Mark {
		return ErrConfiguration
	}
	return nil
}
