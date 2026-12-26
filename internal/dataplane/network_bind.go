//go:build windows || linux || darwin

package dataplane

import (
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/tunnel-go/wireguard/conn"
)

// networkBind owns the session's sole external IPv4 socket. Loopback links
// to kernel engines remain private to their adapters.
type networkBind struct {
	openUDP func(uint16) (*net.UDPConn, error)
	mu      sync.RWMutex
	sendMu  sync.Mutex
	socket  *net.UDPConn
	ifindex atomic.Uint32
}

type networkEndpoint struct {
	conn.StdNetEndpoint
	source netip.Addr
}

func (ep *networkEndpoint) SrcIP() netip.Addr   { return ep.source }
func (ep *networkEndpoint) SrcToString() string { return ep.source.String() }
func (ep *networkEndpoint) ClearSrc()           { ep.source = netip.Addr{} }
func (*networkBind) BatchSize() int             { return 1 }
func (*networkBind) ParseEndpoint(raw string) (conn.Endpoint, error) {
	ap, err := netip.ParseAddrPort(raw)
	if err != nil || !ap.Addr().Is4() || ap.Port() == 0 {
		return nil, ErrConfiguration
	}
	return &networkEndpoint{StdNetEndpoint: conn.StdNetEndpoint{AddrPort: ap}}, nil
}
func (b *networkBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.socket != nil {
		return nil, 0, conn.ErrBindAlreadyOpen
	}
	open := b.openUDP
	if open == nil {
		open = openNetworkUDP
	}
	c, err := open(port)
	if err != nil {
		return nil, 0, err
	}
	b.socket = c
	receive := func(slab []byte, packets []conn.ReceivedPacket) (int, error) {
		if len(packets) < 1 {
			return 0, ErrPacketIO
		}
		n, peer, dst, err := readNetworkUDP(c, slab)
		if err != nil || n == 0 || !dst.Is4() {
			return 0, err
		}
		packets[0] = conn.ReceivedPacket{Size: n, Endpoint: &networkEndpoint{StdNetEndpoint: conn.StdNetEndpoint{AddrPort: peer}, source: dst}}
		return 1, nil
	}
	return []conn.ReceiveFunc{receive}, uint16(c.LocalAddr().(*net.UDPAddr).Port), nil
}
func (b *networkBind) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.socket == nil {
		return nil
	}
	err := b.socket.Close()
	b.socket = nil
	return err
}
func (b *networkBind) Send(bufs [][]byte, ep conn.Endpoint, offset int) error {
	if len(bufs) != 1 || ep == nil || offset < 0 || offset > len(bufs[0]) {
		return ErrPacketIO
	}
	peer, err := netip.ParseAddrPort(ep.DstToString())
	if err != nil {
		return err
	}
	_, err = b.writeFrom(bufs[0][offset:], peer, ep.SrcIP(), b.ifindex.Load(), time.Now().Add(3*time.Second))
	return err
}
func (b *networkBind) writeFrom(raw []byte, peer netip.AddrPort, source netip.Addr, index uint32, deadline time.Time) (uint32, error) {
	b.mu.RLock()
	c := b.socket
	b.mu.RUnlock()
	if c == nil {
		return index, net.ErrClosed
	}
	b.sendMu.Lock()
	defer b.sendMu.Unlock()
	if err := c.SetWriteDeadline(deadline); err != nil {
		return index, err
	}
	n, err := writeNetworkUDP(c, raw, peer, source, index)
	if err == nil && n != len(raw) {
		return index, ErrPacketIO
	}
	return index, err
}
