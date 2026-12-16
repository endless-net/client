package connectivity

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	"golang.org/x/net/dns/dnsmessage"
)

var (
	ErrDNSUnmanaged = errors.New("no managed DNS route for this question")

	ErrDNSQuery    = errors.New("invalid DNS question")
	ErrDNSUpstream = errors.New("assigned DNS servers unavailable")
)

type dnsDialer interface {
	DialContext(context.Context, string, string) (net.Conn, error)
}

func dnsQuestion(packet []byte) (dnsmessage.Header, dnsmessage.Question, error) {
	var p dnsmessage.Parser
	h, err := p.Start(packet)
	if err != nil || h.OpCode != 0 || len(packet) > 65535 || binary.BigEndian.Uint16(packet[4:6]) != 1 {
		return h, dnsmessage.Question{}, ErrDNSQuery
	}
	q, err := p.Question()
	return h, q, err
}

// AnswersLocally reports whether the question is answered from the signed
// local directory rather than by a DNS upstream.
func (r DNSRoutes) AnswersLocally(packet []byte) bool {
	h, q, err := dnsQuestion(packet)
	if err != nil || h.Response {
		return false
	}
	name := q.Name.String()
	return r.local[r.match(name)] != nil || r.hasService(name)
}

// Exchange forwards one wire-format query under a caller-supplied deadline.
// Only ErrDNSUnmanaged permits handing the question to the system resolver.
func (r DNSRoutes) Exchange(ctx context.Context, packet []byte, dialer dnsDialer) ([]byte, error) {
	h, q, err := dnsQuestion(packet)
	if err != nil || h.Response {
		return nil, ErrDNSQuery
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	route := r.match(q.Name.String())
	if name, ok := peerQuestionName(q.Name.String()); ok && r.local[route] == nil {
		if app := r.peerDomains[name]; app.ID != "" {
			return r.peerReply(ctx, dialer, app, name, packet)
		}
	}
	if zone := r.local[route]; zone != nil || r.hasService(q.Name.String()) {
		return r.localReply(zone, h, q)
	}
	if _, found := r.publicBlock(q.Name.String(), route); found {
		if !r.FilterCurrent() {
			return nil, ErrExpired
		}
		reply := dnsmessage.Message{Header: dnsmessage.Header{ID: h.ID, Response: true, RecursionDesired: h.RecursionDesired, RecursionAvailable: true, RCode: dnsmessage.RCodeRefused}, Questions: []dnsmessage.Question{q}}
		return reply.Pack()
	}
	if name, ok := peerQuestionName(q.Name.String()); ok {
		if app := r.wildcard(name); app.ID != "" {
			return r.peerReply(ctx, dialer, app, name, packet)
		}
	}
	servers := r.zones[route]
	if len(servers) == 0 {
		return nil, ErrDNSUnmanaged
	}
	deadline, ok := ctx.Deadline()
	if !ok || dialer == nil {
		return nil, ErrConfig
	}
	servers, epoch := r.serverOrder(route, servers, time.Now())
	for i, ip := range servers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Leave time for the next assigned server when a preferred one is silent.
		budget := time.Until(deadline) / time.Duration(len(servers)-i)
		attempt, cancel := context.WithTimeout(ctx, budget)
		response, err := dnsExchange(attempt, dialer, ip, "udp", packet, h, q)
		diagnostics.Report(ctx, "dns.upstream_udp", err)
		if err == nil && response[2]&2 != 0 {
			response, err = dnsExchange(attempt, dialer, ip, "tcp", packet, h, q)
			diagnostics.Report(ctx, "dns.upstream_tcp", err)
		}
		cancel()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err == nil {
			return response, nil
		}
		if len(servers) > 1 && r.health != nil {
			r.health.failed(epoch, route, ip, time.Now())
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrDNSUpstream
}

func dnsExchange(ctx context.Context, dialer dnsDialer, ip netip.Addr, network string, packet []byte, h dnsmessage.Header, q dnsmessage.Question) ([]byte, error) {
	conn, err := dialer.DialContext(ctx, network, netip.AddrPortFrom(ip, 53).String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}

	request := packet
	var size [2]byte
	if network == "tcp" {
		binary.BigEndian.PutUint16(size[:], uint16(len(packet)))
		request = append(size[:], packet...)
	}
	n, err := conn.Write(request)
	if err != nil {
		return nil, err
	}
	if n != len(request) {
		return nil, io.ErrShortWrite
	}
	var reply []byte
	if network == "tcp" {
		if _, err := io.ReadFull(conn, size[:]); err != nil {
			return nil, err
		}
		reply = make([]byte, binary.BigEndian.Uint16(size[:]))
		if _, err := io.ReadFull(conn, reply); err != nil {
			return nil, err
		}
	} else {
		reply = make([]byte, 65535)
		n, err := conn.Read(reply)
		if err != nil {
			return nil, err
		}
		reply = reply[:n]
	}
	rh, rq, err := dnsQuestion(reply)
	if err != nil || !rh.Response || rh.ID != h.ID || rq.Type != q.Type || rq.Class != q.Class || foldDNSName(rq.Name.String()) != foldDNSName(q.Name.String()) || (network == "tcp" && rh.Truncated) {
		return nil, diagnostics.Code("dns_invalid_response")
	}
	if rh.RCode == dnsmessage.RCodeServerFailure {
		return nil, diagnostics.Code("dns_server_failure")
	}
	if rh.RCode == dnsmessage.RCodeRefused {
		return nil, diagnostics.Code("dns_refused")
	}
	return reply, nil
}

// Health only reorders an assignment's own servers. A retry of the
// preferred server happens on demand, without background DNS traffic.
type dnsHealth struct {
	mu    sync.Mutex
	epoch uint64
	retry map[dnsServer]time.Time
}
type dnsServer struct {
	zone string
	ip   netip.Addr
}

func (r DNSRoutes) ResetServerHealth() {
	if h := r.health; h != nil {
		h.mu.Lock()
		h.epoch++
		h.retry = nil
		h.mu.Unlock()
	}
}

func (h *dnsHealth) failed(epoch uint64, zone string, ip netip.Addr, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if epoch != h.epoch {
		return
	}
	if h.retry == nil {
		h.retry = make(map[dnsServer]time.Time)
	}
	h.retry[dnsServer{zone, ip}] = now.Add(30 * time.Second)
}

func (r DNSRoutes) serverOrder(zone string, servers []netip.Addr, now time.Time) ([]netip.Addr, uint64) {
	h := r.health
	if h == nil || len(servers) < 2 {
		return servers, 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.retry) == 0 {
		return servers, h.epoch
	}
	// Expired penalties must not change the configured order.
	for _, ip := range servers {
		key := dnsServer{zone, ip}
		if until, ok := h.retry[key]; ok && !now.Before(until) {
			delete(h.retry, key)
		}
	}
	ordered := slices.Clone(servers)
	slices.SortStableFunc(ordered, func(a, b netip.Addr) int {
		return h.retry[dnsServer{zone, a}].Compare(h.retry[dnsServer{zone, b}])
	})
	return ordered, h.epoch
}

func (r DNSRoutes) PeerQuestion(packet []byte) bool {
	_, q, err := dnsQuestion(packet)
	if err != nil {
		return false
	}
	name, ok := peerQuestionName(q.Name.String())
	return ok && (r.peerDomains[name].ID != "" || r.wildcard(name).ID != "")
}
