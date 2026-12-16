package dataplane

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"

	"github.com/endless-net/client/internal/connectivity"
	c "github.com/endless-net/coordinator/api/enrollment"
)

func peerDNSFixture(t *testing.T, router bool) (*candidateFixture, *packetSwitch, c.Application) {
	t.Helper()
	return peerDNSFixtureFor(t, router, "*.example.com")
}

func peerDNSFixtureFor(t *testing.T, router bool, target string) (*candidateFixture, *packetSwitch, c.Application) {
	t.Helper()
	f := newCandidateFixture(t)
	f.resourceRoutes, f.resolverDNS = true, true
	p := &f.snapshot.Peers[0]
	f.snapshot.Network.DomainTransport = &c.DomainTransport{DNSPort: 22555, IPv6: map[string]string{f.snapshot.Node.ID: "fd12::1", p.ID: "fd12::2"}}
	p.ACLGrants = nil
	h := c.ServiceHost{NodeID: p.ID, PublicKey: p.PublicKey}
	a := c.Application{ID: "web", TargetType: "domain", Target: target, DNSEnabled: true, PolicyHash: strings.Repeat("ab", 32), AllowedPorts: []c.ServicePort{{Protocol: "tcp", Port: 443}}}
	if router {
		a.Sources = []c.ServiceHost{h}
		h = c.ServiceHost{NodeID: f.snapshot.Node.ID, PublicKey: f.snapshot.Node.PublicKey}
	}
	a.Connectors = []c.ServiceHost{h}
	a.DomainRouters = []c.DomainRouter{{Connector: h, Metric: 1, Masquerade: true, ExpiresAt: *p.EndpointExpiresAt}}
	f.snapshot.Network.Applications = []c.Application{a}
	previous := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Network.Revision++
	f.snapshot.Revision.Network++
	f.refresh(t, &previous)
	sw, _ := switchFixture(t, f)
	return f, sw, a
}

func dnsTestPair(t *testing.T) (*candidateFixture, *packetSwitch, *packetSwitch, c.Application, *atomic.Bool) {
	t.Helper()
	f, client, a := peerDNSFixtureFor(t, false, "*.amazonaws.com")
	_, router, _ := peerDNSFixtureFor(t, true, "*.amazonaws.com")
	router.mu.Lock()
	b := router.pairs["peer"]
	b.local, b.peer = b.peer, b.local
	router.pairs["peer"] = b
	router.mu.Unlock()
	var tcpSeen atomic.Bool
	for _, pair := range [][2]*packetSwitch{{client, router}, {router, client}} {
		src, dst := pair[0], pair[1]
		src.mu.Lock()
		src.primaryReady = func(packetBinding) bool { return true }
		src.mu.Unlock()
		src.enablePeerDNS(func(_ context.Context, m connectivity.Map, app c.Application, r c.DomainRouter, name string, ips []netip.Addr) error {
			_, _, err := m.WithNamedDomainAnswer(app.ID, app.PolicyHash, r.Connector, name, ips)
			return err
		})
		dst.mu.Lock()
		peer := dst.pairs["peer"]
		dst.mu.Unlock()
		go func() {
			for {
				pkt, err := src.primary.next()
				if err != nil {
					return
				}
				if pkt.data[9] == 6 {
					tcpSeen.Store(true)

				}
				_ = dst.ingress(peer, pkt.data)
			}
		}()
	}
	return f, client, router, a, &tcpSeen
}
func dnsTestQuery(t *testing.T, s *packetSwitch, a c.Application, name string) (*dns.Msg, error) {
	t.Helper()
	q := new(dns.Msg).SetQuestion(dns.Fqdn(name), dns.TypeA)
	raw, _ := q.Pack()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	packet, err := s.resolveDomain(ctx, a, name, raw)
	if err != nil {
		return nil, err
	}
	reply := new(dns.Msg)
	if err := reply.Unpack(packet); err != nil || reply.Id != q.Id {
		t.Fatal(err)
	}
	return reply, nil
}
func TestPeerDNSDemandAndRetention(t *testing.T) {
	_, client, router, a, tcpSeen := dnsTestPair(t)
	var ready atomic.Bool
	client.mu.Lock()
	client.primaryReady = func(packetBinding) bool { return ready.Load() }
	client.notifyDemand = func() { ready.Store(true) }
	client.mu.Unlock()
	var count atomic.Int32
	router.mu.Lock()
	router.dns.lookup = func(_ context.Context, network, name string) ([]netip.Addr, error) {
		if name != "bucket.s3.amazonaws.com." || (network != "ip4" && network != "ip6") {
			return nil, ErrPacketIO
		}
		n := count.Load()
		if n == 0 {
			return nil, &net.DNSError{IsTimeout: true}
		}
		if n < 0 {
			return nil, &net.DNSError{IsNotFound: true}
		}
		var ips []netip.Addr
		for i := 1; i <= int(n); i++ {
			ips = append(ips, netip.AddrFrom4([4]byte{18, 235, 169, byte(i)}))
		}
		return ips, nil
	}
	router.mu.Unlock()
	for _, tc := range []struct{ n, size, code int }{{1, 1, 0}, {120, 120, 0}, {0, 120, 0}, {-1, 0, dns.RcodeNameError}, {0, 0, dns.RcodeServerFailure}} {
		count.Store(int32(tc.n))
		reply, err := dnsTestQuery(t, client, a, "bucket.s3.amazonaws.com")
		if err != nil || len(reply.Answer) != tc.size || reply.Rcode != tc.code || !ready.Load() {
			t.Fatal(tc, reply, err)
		}
		if tc.n == 1 && tcpSeen.Load() {
			t.Fatal("unexpected TCP")
		}
		if tc.n == 120 && !tcpSeen.Load() {
			t.Fatal("missing TCP fallback")
		}
	}
	if _, err := dnsTestQuery(t, client, a, "amazonaws.com"); err == nil {
		t.Fatal("wildcard apex")
	}
}
func TestPeerDNSRouterChecksSourceNameAndAddress(t *testing.T) {
	_, _, router, _, _ := dnsTestPair(t)
	router.mu.Lock()
	b := router.pairs["peer"]
	router.dns.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("10.2.0.1"), b.peer, netip.MustParseAddr("8.8.8.8")}, nil
	}
	router.mu.Unlock()
	for _, name := range []string{"amazonaws.com.", "badamazonaws.com.", "host.amazonaws.com."} {
		q := new(dns.Msg).SetQuestion(name, dns.TypeA)
		r := router.forwardQuestion(t.Context(), b, q)
		if name != "host.amazonaws.com." {
			if r.Rcode != dns.RcodeRefused {
				t.Fatal(r)
			}
			continue
		}
		if len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != "8.8.8.8" || r.Answer[0].Header().Ttl != 60 {
			t.Fatal(r)
		}
		b.peerKey = "unassigned"
		if router.forwardQuestion(t.Context(), b, q).Rcode != dns.RcodeRefused {
			t.Fatal("unassigned source")
		}
	}
}

func TestPeerDNSDirectAndRelayBeforeFirstAnswer(t *testing.T) {
	f, _, app := peerDNSFixture(t, false)
	f.withRelayLifetime(t, "relay.example:443", 2*time.Minute)
	tr, _, _, _ := relayPipeFixtureFor(t, f)
	mux, err := newRelayMux(t.Context(), tr, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mux.Close)
	sink := func([]byte) error { return nil }
	socket := newCandidateSocketFixture()
	direct, err := buildAssignedCipher(t.Context(), f.verified, f.lease, "peer", "fixture-profile", f.profile.Keys.WireGuardPrivate, 1280, f.clock, sink, func(uint16) (candidateSocket, error) { return socket, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(direct.Close)
	relay, err := newRelayCipher(t.Context(), mux, f.verified, f.lease, "peer", f.profile.Keys.WireGuardPrivate, 576, sink)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(relay.Close)
	m := f.verified
	for i, raw := range []string{"1.1.1.1", "8.8.8.8", domain6TestIP.String()} {
		next, changed, err := m.WithDomainAnswer(app.ID, app.PolicyHash, app.Connectors[0], []netip.Addr{netip.MustParseAddr(raw)})
		if err != nil || !changed || m.Cursor() != next.Cursor() {
			t.Fatal("projection", err)
		}
		if err := direct.Update(t.Context(), next); err != nil {
			t.Fatal("direct", err)
		}
		if err := mux.Update(next); err != nil {
			t.Fatal("relay", err)
		}
		if direct.bind.socket != socket || relay.bind.ctx.Err() != nil || len(direct.bind.assignment.prefixes) != i+1 || len(relay.bind.prefixes) != i+1 {
			t.Fatal("channel reset or stale routes", i)
		}
		m = next
	}
	cursor := m.Cursor()
	f.clock.advance(time.Second, time.Second)
	f.refresh(t, &cursor)
	renewed := f.verified.RetainDomainRoutes(m, f.lease)
	if !renewed.SameDomainRoutes(m) {
		t.Fatal("lost routes on fresh signature")
	}
	f.snapshot.Network.Applications = nil
	f.snapshot.Network.Revision++
	f.snapshot.Revision.Network++
	f.clock.advance(time.Second, time.Second)
	cursor = renewed.Cursor()
	f.refresh(t, &cursor)
	gone := f.verified.RetainDomainRoutes(renewed, f.lease)
	if f.lease.ResourceAddressCurrent(renewed, netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("stale packet accepted")
	}
	if !gone.SameDomainRoutes(f.verified) {
		t.Fatal("retained revoked routes")
	}
	if err := direct.Update(t.Context(), gone); err == nil {
		t.Fatal("direct retained without assignment")
	}
}

func TestPeerDNSRouterDirectStaysConnected(t *testing.T) {
	f, _, app := peerDNSFixture(t, true)
	socket := newCandidateSocketFixture()
	direct, err := buildAssignedCipher(t.Context(), f.verified, f.lease, "peer", "fixture-profile", f.profile.Keys.WireGuardPrivate, 1280, f.clock, func([]byte) error { return nil }, func(uint16) (candidateSocket, error) { return socket, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(direct.Close)
	next, _, err := f.verified.WithDomainAnswer(app.ID, app.PolicyHash, app.Connectors[0], []netip.Addr{netip.MustParseAddr("8.8.8.8")})
	if err != nil {
		t.Fatal(err)
	}
	if err := direct.Update(t.Context(), next); err != nil {
		t.Fatal(err)
	}
	if direct.bind.socket != socket || len(direct.bind.assignment.transit) != 1 {
		t.Fatal("router channel reset or transit not installed")
	}
}

func TestPeerDNSRevokedInFlight(t *testing.T) {
	f, client, router, a, _ := dnsTestPair(t)
	router.mu.Lock()
	router.dns.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		f.lease.Revoke()
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}
	router.mu.Unlock()
	if _, err := dnsTestQuery(t, client, a, "host.amazonaws.com"); err == nil {
		t.Fatal("stale answer")
	}
}

func TestPeerDNSRetainedBeyondAnswerTTL(t *testing.T) {
	f, _, a := peerDNSFixture(t, false)
	ip := netip.MustParseAddr("8.8.8.8")
	m, _, err := f.verified.WithDomainAnswer(a.ID, a.PolicyHash, a.Connectors[0], []netip.Addr{ip, domain6TestIP})
	if err != nil {
		t.Fatal(err)
	}
	m, err = m.WithLocalConflicts([]netip.Addr{domain6TestIP}, []netip.Prefix{netip.PrefixFrom(domain6TestIP, 64)})
	if err != nil {
		t.Fatal(err)
	}
	alias := m.NativeAddress(domain6TestIP)
	initial := m.Cursor()
	for range 5 {
		cursor := m.Cursor()
		f.clock.advance(30*time.Second, 30*time.Second)
		sample, _ := f.clock.Sample()
		end := sample.Wall.Add(time.Minute)
		f.snapshot.Node.EndpointExpiresAt = &end
		f.snapshot.Peers[0].EndpointExpiresAt = &end
		f.snapshot.Network.Applications[0].DomainRouters[0].ExpiresAt = end
		f.refresh(t, &cursor)
		m = f.verified.RetainDomainRoutes(m, f.lease)
		if m.NativeAddress(domain6TestIP) != alias || alias == domain6TestIP || m.Cursor().Revision.Network != initial.Revision.Network || m.SameDomainRoutes(f.verified) || !f.lease.ResourceAddressCurrent(m, ip) {
			t.Fatal("lost continuous assignment", sample.Wall)
		}
	}

	cursor := m.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Network.Revision++
	f.snapshot.Revision.Network++
	f.snapshot.Network.Applications = nil
	f.refresh(t, &cursor)
	revoked := f.verified.RetainDomainRoutes(m, f.lease)
	if revoked.DomainDestination(alias) != alias || revoked.NativeAddress(domain6TestIP) != domain6TestIP || f.lease.ResourceAddressCurrent(m, domain6TestIP) {
		t.Fatal("stale translation after withdrawal")
	}
}

func TestPeerDNSAmazonAWSKeeps65Routes(t *testing.T) {
	for _, router := range []bool{false, true} {
		t.Run(fmt.Sprintf("router=%t", router), func(t *testing.T) {
			f, _, app := peerDNSFixtureFor(t, router, "*.amazonaws.com")
			var source c.ServiceHost
			if router {
				source = app.Sources[0]
			}
			m := f.verified
			var ips []netip.Addr
			for i := 1; i <= 65; i++ {
				name := fmt.Sprintf("bucket%d.s3.amazonaws.com", i)
				a, ok := m.DomainAssignment(name, source)
				if !ok || a.ID != app.ID {
					t.Fatal(name)
				}
				ip := netip.AddrFrom4([4]byte{18, 235, 169, byte(i)})
				ips = append(ips, ip)
				next, changed, err := m.WithNamedDomainAnswer(a.ID, a.PolicyHash, a.Connectors[0], name, []netip.Addr{ip})
				if err != nil || !changed || next.Cursor() != f.verified.Cursor() {
					t.Fatalf("%s IP #%d (%s): changed=%v err=%v", name, i, ip, changed, err)
				}
				m = next
			}
			check := func(m connectivity.Map) {
				t.Helper()
				snap, err := m.Snapshot()
				if err != nil {
					t.Fatal(err)
				}
				prefixes, err := connectivity.AssignedPrefixes(snap.Network.Applications[0], netip.MustParsePrefix(snap.Network.CIDR))
				if err != nil || len(prefixes) != len(ips) {
					t.Fatalf("expected 65 usable routes, got %d: %v", len(prefixes), err)
				}
				for _, ip := range ips {
					if !slices.Contains(prefixes, netip.PrefixFrom(ip, 32)) {
						t.Fatal("missing route", ip)
					}
				}
			}
			check(m)
			socket := newCandidateSocketFixture()
			direct, err := buildAssignedCipher(t.Context(), f.verified, f.lease, "peer", "fixture-profile", f.profile.Keys.WireGuardPrivate, 1280, f.clock, func([]byte) error { return nil }, func(uint16) (candidateSocket, error) { return socket, nil })
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(direct.Close)
			if err := direct.Update(t.Context(), m); err != nil {
				t.Fatal(err)
			}
			for _, ip := range ips {
				prefix := netip.PrefixFrom(ip, 32)
				if router {
					if len(direct.bind.assignment.transit[prefix]) == 0 {
						t.Fatal("missing transit rule", prefix)
					}
				} else if !slices.Contains(direct.bind.assignment.prefixes, prefix) {
					t.Fatal("missing peer prefix", prefix)
				}
			}
			repeated, changed, err := m.WithDomainAnswer(app.ID, app.PolicyHash, app.Connectors[0], ips)
			if err != nil || changed {
				t.Fatal("repeat", changed, err)
			}
			check(repeated)
			cursor := m.Cursor()
			f.clock.advance(time.Second, time.Second)
			f.refresh(t, &cursor)
			check(f.verified.RetainDomainRoutes(m, f.lease))
		})
	}
}

func manyPeerDNSRoutes(t *testing.T, router bool) c.NetworkMapSnapshot {
	t.Helper()
	f, _, a := peerDNSFixtureFor(t, router, "*.amazonaws.com")
	ips := make([]netip.Addr, 1025)
	for i := range ips {
		ips[i] = netip.AddrFrom4([4]byte{18, 235, byte(i >> 8), byte(i)})
	}
	m, _, err := f.verified.WithNamedDomainAnswer(a.ID, a.PolicyHash, a.Connectors[0], "s3.amazonaws.com", ips)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := m.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func TestPeerDNSApprovalExpansionAndWithdrawal(t *testing.T) {
	for _, router := range []bool{false, true} {
		f, _, a := peerDNSFixtureFor(t, router, "*.amazonaws.com")
		ip := netip.MustParseAddr("18.235.169.113")
		old, _, err := f.verified.WithNamedDomainAnswer(a.ID, a.PolicyHash, a.Connectors[0], "s3.amazonaws.com", []netip.Addr{ip})
		if err != nil {
			t.Fatal(err)
		}
		advance := func() {
			cursor := f.verified.Cursor()
			f.snapshot.Network.Revision++
			f.snapshot.Revision.Network++
			f.clock.advance(time.Second, time.Second)
			f.refresh(t, &cursor)
		}
		f.snapshot.Network.Applications[0].DomainRouters[0].ApprovedCIDRs = []string{"10.20.0.0/16"}
		advance()
		next := f.verified.RetainDomainRoutes(old, f.lease)
		if !next.SameDomainRoutes(old) {
			t.Fatal("adding a private CIDR lost a public route")
		}
		apps := f.snapshot.Network.Applications
		f.snapshot.Network.Applications = nil
		advance()
		f.snapshot.Network.Applications = apps
		advance()
		if !f.verified.RetainDomainRoutes(next, f.lease).SameDomainRoutes(f.verified) {
			t.Fatal("regrant reused a revoked answer")
		}
	}
}

// Keep requests in flight concurrently, pacing only packet delivery so
// the fixture's shared transport queue cannot mask DNS admission failures.
func TestPeerDNSConcurrentQuestions(t *testing.T) {
	_, client, router, a, _ := dnsTestPair(t)
	const n = 70
	ctx, cancel := context.WithTimeout(t.Context(), peerQueryTimeout)
	defer cancel()
	started := make(chan chan struct{}, n)
	router.mu.Lock()
	router.dns.lookup = func(ctx context.Context, _, _ string) ([]netip.Addr, error) {
		ready := make(chan struct{})
		started <- ready
		select {
		case <-ready:
			return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	router.mu.Unlock()
	results := make(chan error, n)
	var replies []chan struct{}
	for i := range n {
		name := fmt.Sprintf("bucket%d.s3.amazonaws.com", i)
		packet, _ := new(dns.Msg).SetQuestion(dns.Fqdn(name), dns.TypeA).Pack()
		go func() {
			raw, err := client.resolveDomain(ctx, a, name, packet)
			if err == nil {
				var m dns.Msg
				if m.Unpack(raw) != nil || len(m.Answer) != 1 {
					err = ErrPacketIO
				}
			}
			results <- err
		}()
		select {
		case ch := <-started:
			replies = append(replies, ch)
		case err := <-results:
			t.Fatal("premature response", i, err)
		case <-ctx.Done():
			t.Fatal("not admitted", i)
		}
	}
	for _, ready := range replies {
		close(ready)
		select {
		case err := <-results:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestPeerDNSNoDataAndExtendedError(t *testing.T) {
	_, client, _, app, _ := dnsTestPair(t)
	for _, edns := range []bool{false, true} {
		q := new(dns.Msg).SetQuestion("test.amazonaws.com.", dns.TypeHTTPS)
		if edns {
			q.SetEdns0(dns.DefaultMsgSize, false)
		}
		raw, _ := q.Pack()
		data, err := client.resolveDomain(t.Context(), app, "test.amazonaws.com", raw)
		var reply dns.Msg
		if err != nil || reply.Unpack(data) != nil || reply.Rcode != dns.RcodeSuccess || len(reply.Answer) != 0 || (reply.IsEdns0() != nil) != edns {
			t.Fatal(reply, err)
		}
		if edns && len(reply.IsEdns0().Option) != 1 {
			t.Fatal("missing extended DNS error")
		}
	}
}

func TestPeerDNSTCPAndNegativeFamily(t *testing.T) {
	_, client, router, app, tcpSeen := dnsTestPair(t)
	router.mu.Lock()
	router.dns.lookup = func(_ context.Context, network, _ string) ([]netip.Addr, error) {
		if network == "ip6" {
			return []netip.Addr{netip.MustParseAddr("2001:db8::1")}, nil
		}
		return nil, &net.DNSError{IsNotFound: true}
	}
	router.mu.Unlock()
	q := new(dns.Msg).SetQuestion("test.amazonaws.com.", dns.TypeA)
	raw, _ := q.Pack()
	data, err := client.resolveDomain(context.WithValue(t.Context(), peerTCPQuery{}, true), app, "test.amazonaws.com", raw)
	var reply dns.Msg
	if err != nil || reply.Unpack(data) != nil || reply.Rcode != dns.RcodeSuccess || len(reply.Answer) != 0 || !tcpSeen.Load() {
		t.Fatal("expected NODATA over TCP", err, reply)
	}
}

type testPeerRecords struct{}

func (testPeerRecords) LookupTXT(_ context.Context, name string) ([]string, error) {
	if name == "absent.amazonaws.com." {
		return nil, &net.DNSError{IsNotFound: true}
	}
	return []string{strings.Repeat("x", 300)}, nil
}
func (testPeerRecords) LookupNS(context.Context, string) ([]*net.NS, error) {
	return []*net.NS{{Host: "ns.example."}}, nil
}
func (testPeerRecords) LookupMX(context.Context, string) ([]*net.MX, error) {
	return []*net.MX{{Host: "mx.example.", Pref: 10}}, nil
}
func (testPeerRecords) LookupSRV(context.Context, string, string, string) (string, []*net.SRV, error) {
	return "", []*net.SRV{{Target: "srv.example.", Port: 443}}, nil
}
func (testPeerRecords) LookupCNAME(context.Context, string) (string, error) {
	return "alias.example.", nil
}
func (testPeerRecords) LookupAddr(context.Context, string) ([]string, error) {
	return []string{"ptr.example."}, nil
}

func TestPeerDNSRecordTypes(t *testing.T) {
	_, client, router, app, _ := dnsTestPair(t)
	router.mu.Lock()
	router.dns.records = testPeerRecords{}
	router.mu.Unlock()
	for _, typ := range []uint16{dns.TypeTXT, dns.TypeNS, dns.TypeMX, dns.TypeSRV, dns.TypeCNAME} {
		name := "test.amazonaws.com"
		if typ == dns.TypeSRV {
			name = "_https._tcp.test.amazonaws.com"
		}
		q := new(dns.Msg).SetQuestion(dns.Fqdn(name), typ)
		raw, _ := q.Pack()
		data, err := client.resolveDomain(t.Context(), app, name, raw)
		var reply dns.Msg
		if err != nil || reply.Unpack(data) != nil || len(reply.Answer) != 1 || reply.Answer[0].Header().Rrtype != typ || reply.Answer[0].Header().Ttl != 60 {
			t.Fatal(typ, reply, err)
		}
	}
	records, err := lookupRecords(t.Context(), testPeerRecords{}, dns.Question{Name: "4.3.2.1.in-addr.arpa.", Qtype: dns.TypePTR, Qclass: dns.ClassINET})
	if err != nil || len(records) != 1 || records[0].(*dns.PTR).Ptr != "ptr.example." {
		t.Fatal(records, err)
	}
}

func TestPeerDNSMoreSpecificAssignmentDropsOnlyItsName(t *testing.T) {
	f, _, app := peerDNSFixtureFor(t, false, "*.amazonaws.com")
	m := f.verified
	for i, name := range []string{"s3.amazonaws.com", "ec2.amazonaws.com"} {
		ip := netip.AddrFrom4([4]byte{18, 235, 169, byte(1 + i)})
		var err error
		m, _, err = m.WithNamedDomainAnswer(app.ID, app.PolicyHash, app.Connectors[0], name, []netip.Addr{ip})
		if err != nil {
			t.Fatal(err)
		}
	}
	exact := app
	exact.ID = "storage"
	exact.Target = "s3.amazonaws.com"
	exact.PolicyHash = strings.Repeat("cd", 32)
	f.snapshot.Network.Applications = append(f.snapshot.Network.Applications, exact)
	cursor := m.Cursor()
	f.snapshot.Network.Revision++
	f.snapshot.Revision.Network++
	f.clock.advance(time.Second, time.Second)
	f.refresh(t, &cursor)
	snap, err := f.verified.RetainDomainRoutes(m, f.lease).Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	routes := snap.Network.Applications[0].Routes
	if len(routes) != 1 || !slices.Equal(routes[0].CIDRs, []string{"18.235.169.2/32"}) {
		t.Fatal(routes)
	}
}

func TestPeerDNSCNAMEAndAdditional(t *testing.T) {
	q := dns.Question{Name: "s3.amazonaws.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	reply := new(dns.Msg)
	for _, line := range []string{"s3.amazonaws.com. 30 IN CNAME pool.example.", "pool.example. 30 IN A 8.8.8.8"} {
		rr, err := dns.NewRR(line)
		if err != nil {
			t.Fatal(err)
		}
		reply.Answer = append(reply.Answer, rr)
	}
	reply.Ns = []dns.RR{&dns.NS{}}
	glue, _ := dns.NewRR("ns.example. 30 IN A 1.1.1.1")
	reply.Extra = []dns.RR{glue}
	ips, err := domainAddresses(q, reply)
	if err != nil || len(ips) != 1 || ips[0].String() != "8.8.8.8" {
		t.Fatal(ips, err)
	}
	reply.Answer = append(reply.Answer, glue)
	if _, err = domainAddresses(q, reply); err == nil {
		t.Fatal("unrelated address")
	}
}
func TestPeerDNSReverseV6(t *testing.T) {
	name, _ := dns.ReverseAddr("2001:db8::1")
	rows, err := lookupRecords(t.Context(), testPeerRecords{}, dns.Question{Name: name, Qtype: dns.TypePTR, Qclass: dns.ClassINET})
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
}

func TestPeerDNSNegativeRecheck(t *testing.T) {
	_, client, router, a, _ := dnsTestPair(t)
	var n atomic.Int32
	router.mu.Lock()
	router.dns.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		switch n.Add(1) {
		case 1, 2:
			return nil, &net.DNSError{IsNotFound: true}
		case 3:
			return nil, &net.DNSError{IsTimeout: true}
		default:
			return []netip.Addr{netip.MustParseAddr("::ffff:8.8.8.8")}, nil
		}
	}
	router.mu.Unlock()
	first, err := dnsTestQuery(t, client, a, "s3.amazonaws.com")
	if err != nil || first.Rcode != dns.RcodeNameError {
		t.Fatal(first, err)
	}
	next, err := dnsTestQuery(t, client, a, "s3.amazonaws.com")
	if err != nil || len(next.Answer) != 0 || next.Rcode != dns.RcodeSuccess || n.Load() != 4 {
		t.Fatal(next, err)
	}
	fresh, err := dnsTestQuery(t, client, a, "s3.amazonaws.com")
	if err != nil || len(fresh.Answer) != 1 || fresh.Answer[0].(*dns.A).A.String() != "8.8.8.8" {
		t.Fatal(fresh, err)
	}
}

func TestPeerDNSMatchingAssignmentsOnGateway(t *testing.T) {
	f, _, app := peerDNSFixtureFor(t, true, "*.amazonaws.com")
	exact := app
	exact.ID = "storage"
	exact.Target = "s3.amazonaws.com"
	exact.PolicyHash = strings.Repeat("cd", 32)
	f.snapshot.Network.Applications = append(f.snapshot.Network.Applications, exact)
	cursor := f.verified.Cursor()
	f.snapshot.Network.Revision++
	f.snapshot.Revision.Network++
	f.clock.advance(time.Second, time.Second)
	f.refresh(t, &cursor)
	sw, _ := switchFixture(t, f)
	var ids []string
	sw.enablePeerDNS(func(_ context.Context, m connectivity.Map, a c.Application, r c.DomainRouter, name string, ips []netip.Addr) error {
		ids = append(ids, a.ID)
		_, _, err := m.WithNamedDomainAnswer(a.ID, a.PolicyHash, r.Connector, name, ips)
		return err
	})
	sw.dns.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}
	q := new(dns.Msg).SetQuestion("s3.amazonaws.com.", dns.TypeA)
	reply := sw.forwardQuestion(t.Context(), sw.pairs["peer"], q)
	if reply.Rcode != dns.RcodeSuccess || !slices.Equal(ids, []string{"storage", app.ID}) {
		t.Fatal(reply, ids)
	}
}

func TestDomainTransportRequiresUniqueSignedEndpoints(t *testing.T) {
	for _, test := range []string{"port", "oversize", "missing", "duplicate", "v4", "loopback"} {
		t.Run(test, func(t *testing.T) {
			f, _, _ := peerDNSFixture(t, false)
			before := f.verified.Cursor()
			d := f.snapshot.Network.DomainTransport
			switch test {
			case "port":
				d.DNSPort = 0
			case "oversize":
				d.DNSPort = 65536
			case "missing":
				delete(d.IPv6, "peer")
			case "duplicate":
				d.IPv6["peer"] = d.IPv6[f.snapshot.Node.ID]
			case "v4":
				d.IPv6["peer"] = "8.8.8.8"
			case "loopback":
				d.IPv6["peer"] = "::1"
			}
			f.snapshot.Network.Revision++
			f.snapshot.Revision.Network++
			f.clock.advance(time.Millisecond, time.Millisecond)
			if err := f.verifyResult(t, &before); err == nil {
				t.Fatal("invalid transport accepted")
			}
		})
	}
}
