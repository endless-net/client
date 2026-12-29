package dataplane

import (
	"context"
	"encoding/binary"
	"net"
	"net/netip"
	"slices"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/miekg/dns"
	"gvisor.dev/gvisor/pkg/buffer"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/header"
	"gvisor.dev/gvisor/pkg/tcpip/link/channel"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
	"gvisor.dev/gvisor/pkg/tcpip/transport/udp"
)

const peerQueryTimeout = 8 * time.Second
const peerLookupTimeout = 15 * time.Second

// One private IP stack per active binding. It has no host network interface
// and cannot exchange TCP streams or DNS responses across peer keys.
type dnsLink struct {
	ctx     context.Context
	cancel  context.CancelFunc
	binding packetBinding
	owner   *packetSwitch
	stack   *stack.Stack
	ep      *channel.Endpoint
	mtu     int
}

func peerDNSPacket(raw []byte, peerDNSPort uint16) bool {
	if peerDNSPort == 0 {
		return false
	}
	if len(raw) < 24 || raw[0]>>4 != 4 || (raw[9] != 6 && raw[9] != 17) || binary.BigEndian.Uint16(raw[6:8])&0x3fff != 0 {
		return false
	}
	i := int(raw[0]&15) * 4
	return i >= 20 && i+4 <= len(raw) && (binary.BigEndian.Uint16(raw[i:]) == peerDNSPort || binary.BigEndian.Uint16(raw[i+2:]) == peerDNSPort)
}

func dnsAddr(ip netip.Addr, peerDNSPort uint16) tcpip.FullAddress {
	return tcpip.FullAddress{NIC: 1, Addr: ip, Port: peerDNSPort}
}

// Caller holds s.mu.
func (s *packetSwitch) dnsLinkLocked(b packetBinding) (*dnsLink, error) {
	if s.closed || s.dns.install == nil || b.peerID == "" || s.pairs[b.peerID] != b || !s.lease.AllowsPeerPath(s.mapValue, b.peerID) || !s.permissionLocked().NewFlows || !s.mapValue.HasDomainPeer(b.peerID) {
		return nil, ErrNoAuthority
	}
	if l := s.dns.links[b]; l != nil {
		return l, nil
	}
	ns := stack.New(stack.Options{NetworkProtocols: []stack.NetworkProtocolFactory{ipv4.NewProtocol}, TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol, udp.NewProtocol}})
	ep := channel.New(portQueueFrames, uint32(s.primary.mtu), "")
	cleanup := func() { ns.Close(); ep.Close() }
	if err := ns.CreateNIC(1, ep); err != nil {
		cleanup()
		return nil, ErrConfiguration
	}
	local := dnsAddr(b.local, b.dnsPort)
	if err := ns.AddProtocolAddress(1, tcpip.ProtocolAddress{Protocol: ipv4.ProtocolNumber, AddressWithPrefix: netip.PrefixFrom(local.Addr, 32)}, stack.AddressProperties{}); err != nil {
		cleanup()
		return nil, ErrConfiguration
	}
	ns.AddRoute(tcpip.Route{Destination: header.IPv4EmptySubnet, NIC: 1})
	u, err := gonet.DialUDP(ns, &local, nil, ipv4.ProtocolNumber)
	if err != nil {
		cleanup()
		return nil, err
	}
	listener, err := gonet.ListenTCP(ns, local, ipv4.ProtocolNumber)
	if err != nil {
		_ = u.Close()
		cleanup()
		return nil, err
	}
	ctx, cancel := context.WithCancel(s.ctx)
	l := &dnsLink{ctx: ctx, cancel: cancel, binding: b, owner: s, stack: ns, ep: ep, mtu: s.primary.mtu}
	s.dns.links[b] = l
	us := &dns.Server{PacketConn: u, Handler: l, UDPSize: l.mtu, ReadTimeout: peerLookupTimeout, WriteTimeout: peerLookupTimeout}
	ts := &dns.Server{Listener: listener, Handler: l, ReadTimeout: peerLookupTimeout, WriteTimeout: peerLookupTimeout}
	go func() { diagnostics.Report(ctx, "dns.peer.udp_serve", us.ActivateAndServe()) }()
	go func() { diagnostics.Report(ctx, "dns.peer.tcp_serve", ts.ActivateAndServe()) }()
	go func() {
		defer cleanup()
		defer func() { _ = listener.Close() }()
		defer func() { _ = u.Close() }()
		for {
			p := ep.ReadContext(ctx)
			if p == nil {
				return
			}
			raw := p.ToView()
			p.DecRef()
			data := slices.Clone(raw.AsSlice())
			raw.Release()
			if peerDNSPacket(data, b.dnsPort) && applicationForPair(data, b.local, b.peer) == nil {
				s.sendDNS(l, data)
			}
		}
	}()
	return l, nil
}

func (s *packetSwitch) receivePeerDNS(b packetBinding, raw []byte) error {
	if applicationForPair(raw, b.peer, b.local) != nil {
		return ErrNoAuthority
	}
	s.mu.Lock()
	l, err := s.dnsLinkLocked(b)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{Payload: buffer.MakeWithData(slices.Clone(raw))})
	defer pkt.DecRef()
	l.ep.InjectInbound(ipv4.ProtocolNumber, pkt)
	return nil
}

func (s *packetSwitch) sendDNS(l *dnsLink, raw []byte) {
	s.mu.Lock()
	b := l.binding
	route, epoch := s.routes[b.peerID], s.routeEpoch[b.peerID]
	ready := s.dns.links[b] == l && s.permissionLocked().NewFlows && s.mapValue.HasDomainPeer(b.peerID)
	s.mu.Unlock()
	if !ready {
		return
	}
	current := func() bool { return l.ctx.Err() == nil && s.routeCurrent(b, route, epoch) }
	if route != nil {
		diagnostics.Report(l.ctx, "dns.peer.send_route", route.sendChecked(raw, current))
	} else {
		diagnostics.Report(l.ctx, "dns.peer.enqueue", s.primary.enqueueChecked(raw, false, current))
	}
}

func (l *dnsLink) exchange(ctx context.Context, q *dns.Msg, useTCP bool) (*dns.Msg, error) {
	dst := dnsAddr(l.binding.peer, l.binding.dnsPort)
	var conn net.Conn
	var err error
	if useTCP {
		conn, err = gonet.DialContextTCP(ctx, l.stack, dst, ipv4.ProtocolNumber)
	} else {
		conn, err = gonet.DialUDP(l.stack, nil, &dst, ipv4.ProtocolNumber)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	client := dns.Client{Timeout: peerQueryTimeout, UDPSize: uint16(l.mtu)}
	reply, _, err := client.ExchangeWithConnContext(ctx, q, &dns.Conn{Conn: conn, UDPSize: uint16(l.mtu)})
	if err != nil {
		return nil, err
	}
	if !reply.Response || reply.Id != q.Id || len(reply.Question) != 1 || reply.Question[0] != q.Question[0] {
		return nil, ErrPacketIO
	}
	if reply.Truncated && !useTCP {
		return l.exchange(ctx, q, true)
	}
	if reply.Truncated {
		return nil, ErrPacketIO
	}
	return reply, nil
}
