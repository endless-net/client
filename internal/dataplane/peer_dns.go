package dataplane

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	c "github.com/endless-net/coordinator/api/enrollment"
	"github.com/miekg/dns"
)

func domainPair(m c.NetworkMapSnapshot, id string) bool { return connectivity.DomainPair(m, id) }

type peerTCPQuery struct{}

type installDomain func(context.Context, connectivity.Map, c.Application, c.DomainRouter, string, []netip.Addr) error
type cachedAnswer struct {
	ips   []netip.Addr
	scope state.MapCursor
}
type answerKey struct {
	app, name string

	kind uint16
}
type peerDNSState struct {
	links   map[packetBinding]*dnsLink
	cache   map[answerKey]cachedAnswer
	install installDomain
	records recordResolver
	lookup  func(context.Context, string, string) ([]netip.Addr, error)
}

func (s *packetSwitch) enablePeerDNS(install installDomain) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dns = peerDNSState{links: make(map[packetBinding]*dnsLink), cache: make(map[answerKey]cachedAnswer), install: install, records: net.DefaultResolver, lookup: net.DefaultResolver.LookupNetIP}
}
func (s *packetSwitch) dnsAllowed(b packetBinding, m connectivity.Map, id string, end time.Time) bool {
	return s.dns.install != nil && b.peerID != "" && s.pairs[b.peerID] == b && s.permissionLocked().NewFlows && s.lease.DomainCurrent(m, id) && s.lease.AllowsPeerPath(m, b.peerID) && s.lease.GrantDeadlineCurrent(m, end) && !s.mapValue.Restrictions().DeclineRoutes
}

func (s *packetSwitch) resolveDomain(ctx context.Context, a c.Application, name string, packet []byte) ([]byte, error) {
	var q dns.Msg
	if q.Unpack(packet) != nil || len(q.Question) != 1 || q.Question[0].Qclass != dns.ClassINET || q.Response || q.Opcode != dns.OpcodeQuery || !strings.EqualFold(q.Question[0].Name, dns.Fqdn(name)) {
		return nil, connectivity.ErrDNSQuery
	}
	s.mu.Lock()
	routers := slices.Clone(a.DomainRouters)
	paths := make(map[c.ServiceHost]peerRouteKind, len(routers))
	for _, r := range routers {
		b := s.pairs[r.Connector.NodeID]
		if b.peerID == "" {
			continue
		}
		if path := s.routes[b.peerID]; path != nil {
			paths[r.Connector] = path.Current()
		} else if s.pathReadyLocked(b, nil) {
			paths[r.Connector] = peerRouteDirect
		}
	}
	preferred := s.preference.choice(a.ID)
	// Preserve signed order on ties. A ready path wins over a sleeping peer,
	// then the configured metric and a direct connection decide.
	slices.SortStableFunc(routers, func(x, y c.DomainRouter) int {
		left, right := paths[x.Connector], paths[y.Connector]
		if left == peerRouteNone && right != peerRouteNone {
			return 1
		}
		if right == peerRouteNone && left != peerRouteNone {
			return -1
		}
		if x.Metric != y.Metric {
			return int(x.Metric) - int(y.Metric)
		}
		if x.Connector != y.Connector {
			if x.Connector == preferred {
				return -1
			}
			if y.Connector == preferred {
				return 1
			}
		}
		return int(right) - int(left)
	})
	s.mu.Unlock()
	for _, r := range routers {
		reply, err := s.queryDomain(ctx, a, name, r, &q)
		if err == nil {
			return reply.Pack()
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return nil, connectivity.ErrDNSUpstream
}

func (s *packetSwitch) queryDomain(ctx context.Context, app c.Application, name string, r c.DomainRouter, q *dns.Msg) (*dns.Msg, error) {
	s.mu.Lock()
	b, m := s.pairs[r.Connector.NodeID], s.mapValue
	actual, ok := m.DomainAssignment(name, c.ServiceHost{})
	i := slices.IndexFunc(actual.DomainRouters, func(current c.DomainRouter) bool { return current.Connector == r.Connector })
	if !ok || i < 0 || actual.ID != app.ID || actual.PolicyHash != app.PolicyHash || b.peerKey != r.Connector.PublicKey {
		s.mu.Unlock()
		return nil, ErrNoAuthority
	}
	r = actual.DomainRouters[i]
	install := s.dns.install
	for {
		if !s.dnsAllowed(b, m, app.ID, r.ExpiresAt) {
			s.mu.Unlock()
			return nil, ErrNoAuthority
		}
		route := s.routes[b.peerID]
		s.noteActivityLocked(b.peerID, time.Now())
		if s.pathReadyLocked(b, route) || route == nil && b.peerGeneration == 0 {
			break
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-s.ctx.Done():
			return nil, ErrClosed
		case <-time.After(25 * time.Millisecond):
		}
		s.mu.Lock()
	}
	link, err := s.dnsLinkLocked(b)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	var id [2]byte
	rand.Read(id[:])
	request := q.Copy()
	request.Id = binary.BigEndian.Uint16(id[:])
	if request.Extra == nil {
		request.AuthenticatedData = true
	}
	if request.IsEdns0() == nil {
		request.SetEdns0(dns.DefaultMsgSize, false)
	}
	useTCP, _ := ctx.Value(peerTCPQuery{}).(bool)
	reply, err := link.exchange(ctx, request, useTCP)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	allowed := s.dnsAllowed(b, m, app.ID, r.ExpiresAt)
	s.mu.Unlock()
	if !allowed {
		return nil, ErrNoAuthority
	}
	ips, err := domainAddresses(q.Question[0], reply)
	if err != nil {
		return nil, err
	}
	if len(ips) > 0 {
		if reply.Rcode != dns.RcodeSuccess || len(m.DomainAnswer(r, ips)) != len(ips) {
			return nil, ErrNoAuthority
		}
		if err = install(ctx, m, actual, r, name, ips); err != nil {
			return nil, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dnsAllowed(b, m, app.ID, r.ExpiresAt) {
		return nil, ErrNoAuthority
	}
	for _, answer := range reply.Answer {
		switch rr := answer.(type) {
		case *dns.A:
			ip, _ := netip.AddrFromSlice(rr.A)
			rr.A = s.mapValue.NativeAddress(ip.Unmap()).AsSlice()
		case *dns.AAAA:
			ip, _ := netip.AddrFromSlice(rr.AAAA)
			v := s.mapValue.NativeAddress(ip.Unmap()).As16()
			rr.AAAA = v[:]
		}
	}
	reply.Id = q.Id
	reply.RecursionDesired = q.RecursionDesired
	reply.Zero = false
	reply.AuthenticatedData = false
	if q.IsEdns0() == nil {
		reply.Extra = slices.DeleteFunc(reply.Extra, func(rr dns.RR) bool { return rr.Header().Rrtype == dns.TypeOPT })
	}
	return reply, nil
}

func (l *dnsLink) ServeDNS(w dns.ResponseWriter, q *dns.Msg) {
	if len(q.Question) != 1 || q.Response || q.Opcode != dns.OpcodeQuery {
		return
	}
	ctx, cancel := context.WithTimeout(l.ctx, peerLookupTimeout)
	defer cancel()
	reply := l.owner.forwardQuestion(ctx, l.binding, q)
	if w.RemoteAddr().Network() == "udp" {
		size := dns.MinMsgSize
		if opt := q.IsEdns0(); opt != nil {
			size = max(size, int(opt.UDPSize()))
		}
		reply.Truncate(min(size, l.mtu-28))
	}
	_ = w.WriteMsg(reply)
}

func (s *packetSwitch) forwardQuestion(ctx context.Context, b packetBinding, q *dns.Msg) *dns.Msg {
	reply := new(dns.Msg).SetReply(q)
	reply.RecursionAvailable = true
	reply.Rcode = dns.RcodeRefused
	query := q.Question[0]
	name := strings.ToLower(strings.TrimSuffix(query.Name, "."))
	source := c.ServiceHost{NodeID: b.peerID, PublicKey: b.peerKey}
	s.mu.Lock()
	m := s.mapValue
	app, ok := m.DomainAssignment(name, source)
	i := slices.IndexFunc(app.DomainRouters, func(r c.DomainRouter) bool {
		return r.Connector.NodeID == b.localID && r.Connector.PublicKey == b.localKey
	})
	if !ok || i < 0 || query.Qclass != dns.ClassINET || m.Restrictions().BlockInbound || !s.dnsAllowed(b, m, app.ID, app.DomainRouters[i].ExpiresAt) {
		s.mu.Unlock()
		return reply
	}
	r := app.DomainRouters[i]
	s.noteActivityLocked(b.peerID, time.Now())
	lookup, install, records := s.dns.lookup, s.dns.install, s.dns.records
	key := answerKey{app.ID, name, query.Qtype}
	cached, hit := s.dns.cache[key]
	s.mu.Unlock()
	reply.Rcode = dns.RcodeSuccess
	var err error
	var accepted []netip.Addr
	if query.Qtype == dns.TypeA || query.Qtype == dns.TypeAAAA {
		var ips []netip.Addr
		family, otherFamily := "ip4", "ip6"
		if query.Qtype == dns.TypeAAAA {
			family, otherFamily = otherFamily, family
		}
		ips, err = lookup(ctx, family, name+".")
		var failure *net.DNSError
		var addressError *net.AddrError
		if errors.As(err, &addressError) && addressError.Err == "no suitable address found" {
			err = nil
		}
		if err != nil && hit && len(cached.ips) == 0 && s.lease.DomainContinuous(cached.scope, app.ID) && (!errors.As(err, &failure) || !failure.IsNotFound) {
			// This retry only disambiguates the negative response code.
			_, err = lookup(ctx, family, name+".")
			ips = nil
		}
		if errors.As(err, &addressError) && addressError.Err == "no suitable address found" {
			err = nil
		}
		if errors.As(err, &failure) && failure.IsNotFound {
			// A negative A lookup can mean the name exists with only AAAA.
			// Never poison an existing name with NXDOMAIN.
			_, otherErr := lookup(ctx, otherFamily, name+".")
			var other *net.DNSError
			if !errors.As(otherErr, &other) || !other.IsNotFound {
				err = nil
			}
			s.mu.Lock()
			s.dns.cache[key] = cachedAnswer{scope: m.Cursor()}
			s.mu.Unlock()
		} else if err != nil && len(cached.ips) > 0 && s.lease.DomainContinuous(cached.scope, app.ID) {
			ips, err = cached.ips, nil
		}
		if err == nil {
			ips = slices.Clone(ips)
			for i, ip := range ips {
				ips[i] = ip.Unmap()
			}
			for _, ip := range m.DomainAnswer(r, ips) {
				if ip.Is4() == (query.Qtype == dns.TypeA) {
					accepted = append(accepted, ip)
				}
			}
			if len(accepted) == 0 && len(ips) > 0 {
				err = ErrNoAuthority
			}
			if len(accepted) > 0 {
				err = install(ctx, m, app, r, name, accepted)
				if err == nil {
					for _, other := range m.MatchingDomainAssignments(name, source) {
						if other.ID == app.ID {
							continue
						}
						for _, grant := range other.DomainRouters {
							if grant.Connector != r.Connector || !s.lease.GrantDeadlineCurrent(m, grant.ExpiresAt) {
								continue
							}
							if allowed := m.DomainAnswer(grant, accepted); len(allowed) > 0 {
								if err = install(ctx, m, other, grant, name, allowed); err != nil {
									break
								}
							}
						}
						if err != nil {
							break
						}
					}
				}
				for _, ip := range accepted {
					if ip.Is6() {
						reply.Answer = append(reply.Answer, &dns.AAAA{Hdr: peerHeader(query), AAAA: ip.AsSlice()})
					} else {
						reply.Answer = append(reply.Answer, &dns.A{Hdr: peerHeader(query), A: ip.AsSlice()})
					}
				}
			}
		}
	} else {
		reply.Answer, err = lookupRecords(ctx, records, query)
		if q.IsEdns0() != nil && !supportedPeerRecord(query.Qtype) {
			reply.SetEdns0(q.IsEdns0().UDPSize(), false)
			reply.IsEdns0().Option = append(reply.IsEdns0().Option, &dns.EDNS0_EDE{InfoCode: dns.ExtendedErrorCodeNotSupported, ExtraText: "unsupported query type"})
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dnsAllowed(b, m, app.ID, r.ExpiresAt) || s.mapValue.Restrictions().BlockInbound {
		reply.Answer = nil
		reply.Rcode = dns.RcodeRefused
		return reply
	}
	if err != nil {
		reply.Answer = nil
		reply.Rcode = dns.RcodeServerFailure
		var failure *net.DNSError
		if errors.As(err, &failure) && failure.IsNotFound {
			if query.Qtype == dns.TypeA || query.Qtype == dns.TypeAAAA {
				reply.Rcode = dns.RcodeNameError
			} else {
				reply.Rcode = dns.RcodeSuccess
			}
		} else if q.IsEdns0() != nil {
			reply.SetEdns0(q.IsEdns0().UDPSize(), false)
			reply.IsEdns0().Option = append(reply.IsEdns0().Option, &dns.EDNS0_EDE{InfoCode: dns.ExtendedErrorCodeNetworkError})
		}
	} else if query.Qtype == dns.TypeA || query.Qtype == dns.TypeAAAA {
		s.dns.cache[key] = cachedAnswer{accepted, m.Cursor()}
	}
	return reply
}

func supportedPeerRecord(t uint16) bool {
	switch t {
	case dns.TypeA, dns.TypeAAAA, dns.TypeTXT, dns.TypeMX, dns.TypeNS, dns.TypeSRV, dns.TypeCNAME, dns.TypePTR:
		return true
	}
	return false
}

func domainAddresses(q dns.Question, reply *dns.Msg) ([]netip.Addr, error) {
	var ips []netip.Addr
	names := map[string]bool{strings.ToLower(q.Name): true}
	aliases := map[string]string{}
	for _, rr := range reply.Answer {
		if cn, ok := rr.(*dns.CNAME); ok {
			aliases[strings.ToLower(cn.Hdr.Name)] = strings.ToLower(cn.Target)
		}
	}
	for n := aliases[strings.ToLower(q.Name)]; n != ""; n = aliases[n] {
		if names[n] {
			return nil, ErrPacketIO
		}
		names[n] = true
	}
	for _, answer := range reply.Answer {
		h := answer.Header()
		if h.Class != dns.ClassINET || h.Rrtype != q.Qtype && h.Rrtype != dns.TypeCNAME || !names[strings.ToLower(h.Name)] {
			return nil, ErrPacketIO
		}
		if rr, ok := answer.(*dns.A); ok {
			ip, valid := netip.AddrFromSlice(rr.A)
			if !valid {
				return nil, ErrPacketIO
			}
			ips = append(ips, ip.Unmap())
		} else if rr, ok := answer.(*dns.AAAA); ok {
			ip, valid := netip.AddrFromSlice(rr.AAAA)
			if !valid || !ip.Is6() {
				return nil, ErrPacketIO
			}
			ips = append(ips, ip.Unmap())
		}
	}
	slices.SortFunc(ips, netip.Addr.Compare)
	return slices.Compact(ips), nil
}
