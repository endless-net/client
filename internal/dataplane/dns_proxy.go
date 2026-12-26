//go:build linux || windows || darwin

package dataplane

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/diagnostics"
	contract "github.com/endless-net/coordinator/api/enrollment"
	"golang.org/x/net/dns/dnsmessage"
)

// The OS resolver sends managed names to this session-owned loopback socket.
type sessionDNSProxy struct {
	ctx         context.Context
	cancel      context.CancelFunc
	addr        netip.AddrPort
	udp         *net.UDPConn
	tcp         *net.TCPListener
	routes      atomic.Pointer[connectivity.DNSRoutes]
	packets     atomic.Pointer[packetSwitch]
	reports     atomic.Pointer[connectivity.DNSReportQueue]
	unconfirmed atomic.Bool
	timeout     time.Duration
	active      func() bool
	wg          sync.WaitGroup
}

func openSessionDNSProxy(parent context.Context, bind netip.AddrPort, listener net.ListenConfig, routes connectivity.DNSRoutes, timeout time.Duration, active func() bool) (*sessionDNSProxy, error) {
	if !bind.Addr().Is4() || !bind.Addr().IsLoopback() || timeout <= 0 || active == nil {
		return nil, ErrConfiguration
	}
	tcpListener, err := listener.Listen(parent, "tcp4", bind.String())
	if err != nil {
		return nil, err
	}
	tcp := tcpListener.(*net.TCPListener)
	addr := tcp.Addr().(*net.TCPAddr).AddrPort()
	packet, err := listener.ListenPacket(parent, "udp4", addr.String())
	if err != nil {
		_ = tcp.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	p := &sessionDNSProxy{ctx: ctx, cancel: cancel, addr: addr, tcp: tcp, udp: packet.(*net.UDPConn), timeout: timeout, active: active}
	p.routes.Store(&routes)
	p.wg.Add(2)
	go p.serveUDP()
	go p.serveTCP()
	return p, nil
}

func (p *sessionDNSProxy) close() {
	p.cancel()
	_ = p.udp.Close()
	_ = p.tcp.Close()
	p.wg.Wait()
}

// Recheck permission at each upstream attempt and write. Losing the source
// or lease while a server is silent must not authorize the next retry.
func (p *sessionDNSProxy) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if !p.usable() {
		return nil, ErrNoAuthority
	}
	if address == p.addr.String() {
		return nil, connectivity.ErrDNSUpstream
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}
	return dnsUpstreamConn{Conn: conn, proxy: p}, nil
}

type dnsUpstreamConn struct {
	net.Conn
	proxy *sessionDNSProxy
}

func (c dnsUpstreamConn) Write(packet []byte) (int, error) {
	if !c.proxy.usable() {
		return 0, ErrNoAuthority
	}
	return c.Conn.Write(packet)
}

func (p *sessionDNSProxy) usable() bool {
	return !p.unconfirmed.Load() && p.active() && p.ctx.Err() == nil
}

func (p *sessionDNSProxy) reply(packet []byte, write func([]byte) error, observed func(connectivity.DNSFilterSource, contract.DNSFilterRule)) {
	p.replyContext(p.ctx, packet, write, observed)
}
func (p *sessionDNSProxy) replyContext(parent context.Context, packet []byte, write func([]byte) error, observed func(connectivity.DNSFilterSource, contract.DNSFilterRule)) {
	if p.usable() {
		routes := p.routes.Load()
		timeout := p.timeout
		if routes.PeerQuestion(packet) {
			timeout = peerQueryTimeout
		}
		ctx, cancel := context.WithTimeout(parent, timeout)
		response, err := routes.Exchange(ctx, packet, p)
		diagnostics.Report(p.ctx, "dns.exchange", err)
		if err == nil && p.usable() && routes == p.routes.Load() {
			if packets := p.packets.Load(); packets != nil && routes.AnswersLocally(packet) {
				packets.warmDNS(ctx, dnsAnswerAddresses(response))
			}
		}
		cancel()
		if err == nil && p.usable() && routes == p.routes.Load() {
			source, rule, blocked := routes.BlockDecision(packet)
			if !blocked || routes.FilterCurrent() {
				err := write(response)
				if err == nil && blocked && p.usable() && routes == p.routes.Load() && routes.FilterCurrent() {
					observed(source, rule)
				}
				return
			}
		}
	}
	var parser dnsmessage.Parser
	h, err := parser.Start(packet)
	if err != nil || h.Response {
		return
	}
	q, err := parser.Question()
	if err != nil {
		return
	}
	failure := dnsmessage.Message{Header: dnsmessage.Header{ID: h.ID, Response: true, RecursionDesired: h.RecursionDesired, RecursionAvailable: true, RCode: dnsmessage.RCodeServerFailure}, Questions: []dnsmessage.Question{q}}
	wire, _ := failure.Pack()
	_ = write(wire)
}

func dnsAnswerAddresses(packet []byte) []netip.Addr {
	var answer dnsmessage.Message
	if answer.Unpack(packet) != nil || !answer.Response || answer.RCode != dnsmessage.RCodeSuccess {
		return nil
	}
	var addresses []netip.Addr
	for _, rr := range answer.Answers {
		switch body := rr.Body.(type) {
		case *dnsmessage.AResource:
			addresses = append(addresses, netip.AddrFrom4(body.A))
		case *dnsmessage.AAAAResource:
			addresses = append(addresses, netip.AddrFrom16(body.AAAA))
		}
	}
	return addresses
}
func (p *sessionDNSProxy) serveUDP() {
	defer p.wg.Done()
	buf := make([]byte, 65535)
	for {
		n, from, err := p.udp.ReadFromUDPAddrPort(buf)
		if err != nil {
			diagnostics.Report(p.ctx, "dns.udp_read", err)
			return
		}
		if !from.Addr().IsLoopback() {
			continue
		}
		query := slices.Clone(buf[:n])
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			p.reply(query, func(reply []byte) error {
				datagram := dnsUDPReply(query, reply)
				if len(datagram) == 0 {
					return connectivity.ErrDNSQuery
				}
				written, err := p.udp.WriteToUDPAddrPort(datagram, from)
				if err == nil && written != len(datagram) {
					err = io.ErrShortWrite
				}
				diagnostics.Report(p.ctx, "dns.udp_reply", err)
				return err
			}, p.reports.Load().Block)
		}()
	}
}

// Honor the stub caller's UDP size. A larger upstream TCP answer is
// available when the caller repeats its question over TCP.
func dnsUDPReply(query, reply []byte) []byte {
	if len(reply) <= 512 {
		return reply
	}
	var p dnsmessage.Parser
	_, err := p.Start(query)
	if err != nil {
		return nil
	}
	q, err := p.Question()
	if err != nil || p.SkipAllQuestions() != nil || p.SkipAllAnswers() != nil || p.SkipAllAuthorities() != nil {
		return nil
	}
	limit := 512
	for {
		h, err := p.AdditionalHeader()
		if err == dnsmessage.ErrSectionDone {
			break
		}
		if err != nil {
			return nil
		}
		if h.Type == dnsmessage.TypeOPT {
			limit = max(limit, int(h.Class))
		}
		if p.SkipAdditional() != nil {
			return nil
		}
	}
	// The loopback listener is UDP/IPv4. EDNS may advertise more than
	// fits after the IPv4 and UDP headers, even on a local connection.
	const maxIPv4UDPPayload = 65535 - 20 - 8
	if len(reply) <= min(limit, maxIPv4UDPPayload) {
		return reply
	}
	head, err := p.Start(reply)
	if err != nil {
		return nil
	}
	head.Truncated = true
	m := dnsmessage.Message{Header: head, Questions: []dnsmessage.Question{q}}
	wire, _ := m.Pack()
	return wire
}

func (p *sessionDNSProxy) serveTCP() {
	defer p.wg.Done()
	for {
		c, err := p.tcp.AcceptTCP()
		if err != nil {
			diagnostics.Report(p.ctx, "dns.tcp_accept", err)
			return
		}
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			if c.RemoteAddr().(*net.TCPAddr).AddrPort().Addr().IsLoopback() {
				stop := context.AfterFunc(p.ctx, func() { _ = c.Close() })
				if err := c.SetDeadline(time.Now().Add(max(p.timeout, peerQueryTimeout))); err != nil {
					diagnostics.Report(p.ctx, "dns.tcp_deadline", err)
				} else {
					p.tcpQuery(c)
				}
				stop()
			}
			_ = c.Close()
		}()
	}
}
func (p *sessionDNSProxy) tcpQuery(c *net.TCPConn) {
	var length [2]byte
	if _, err := io.ReadFull(c, length[:]); err != nil {
		if !errors.Is(err, io.EOF) {
			diagnostics.Report(p.ctx, "dns.tcp_read_length", err)
		}
		return
	}
	packet := make([]byte, binary.BigEndian.Uint16(length[:]))
	if _, err := io.ReadFull(c, packet); err != nil {
		diagnostics.Report(p.ctx, "dns.tcp_read_query", err)
		return
	}
	p.replyContext(context.WithValue(p.ctx, peerTCPQuery{}, true), packet, func(reply []byte) error {
		binary.BigEndian.PutUint16(length[:], uint16(len(reply)))
		written, err := c.Write(append(length[:], reply...))
		if err == nil && written != len(reply)+2 {
			err = io.ErrShortWrite
		}
		diagnostics.Report(p.ctx, "dns.tcp_reply", err)
		return err
	}, p.reports.Load().Block)
}

func (p *sessionDNSProxy) ResolvePeerDomain(ctx context.Context, a contract.Application, name string, packet []byte) ([]byte, error) {
	s := p.packets.Load()
	if s == nil {
		return nil, connectivity.ErrDNSUpstream
	}
	return s.resolveDomain(ctx, a, name, packet)
}
