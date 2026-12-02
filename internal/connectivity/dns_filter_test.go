package connectivity

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	contract "github.com/endless-net/coordinator/api/enrollment"
	"golang.org/x/net/dns/dnsmessage"
)

func publicFilterMap() contract.NetworkMapSnapshot {
	issued := time.Unix(1_801_000_000, 0).UTC()
	return contract.NetworkMapSnapshot{
		Revision:     contract.MapRevision{Network: 7},
		MapSignature: &contract.MapSignature{IssuedAt: issued, PayloadHash: strings.Repeat("a", 64)},
		Node:         contract.Node{ID: "node-a", NetworkID: "network-a"},
		Network: contract.Network{ID: "network-a", AccountID: "account-a", DNSConfig: &contract.DNSConfig{
			OverrideLocalDNS: true,
			Nameservers: []contract.DNSNameserver{
				{ID: "public", Scope: "primary", Address: "192.0.2.10"},
				{ID: "private", Scope: "split", Address: "192.0.2.11", SplitDomains: []string{"split.example"}},
			},
			Zones: []contract.DNSZone{{Name: "internal.example.", Version: 1,
				Records: []contract.DNSRecord{{Name: "local.internal.example.", Type: "A", Value: "192.0.2.7", TTL: 30}}}},
			PublicFilter: &contract.DNSFilterAssignment{ValidUntil: issued.Add(time.Hour), Rules: []contract.DNSFilterRule{
				{PolicyID: "policy-a", PolicyVersion: 2, RuleID: "rule-a", GroupID: "group-a", QName: "blocked.example"},
				{PolicyID: "policy-a", PolicyVersion: 2, RuleID: "rule-b", GroupID: "group-a", QName: "local.internal.example"},
				{PolicyID: "policy-a", PolicyVersion: 2, RuleID: "rule-c", GroupID: "group-a", QName: "remote.split.example"},
				{PolicyID: "policy-b", PolicyVersion: 9, RuleID: "rule-d", GroupID: "group-b", QName: "blocked.example"},
			}},
		}},
	}
}

func TestVerifiedPublicFilterChangeAndRemovalRejectOldMap(t *testing.T) {
	f := newMapFixture(t)
	f.config.ResolverDNS = true
	f.value.Network.DNSConfig = publicFilterMap().Network.DNSConfig
	d := f.value.Network.DNSConfig
	d.PublicFilter.ValidUntil = f.now.Add(time.Hour)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	old := f.sign(t, nil, f.now)
	m, err := v.Verify(t.Context(), old, nil)
	if err != nil {
		t.Fatal(err)
	}
	cursor := m.Cursor()
	f.now = f.now.Add(time.Second)
	f.value.Network.Revision++
	f.value.Revision.Network++
	d.PublicFilter.Rules[0].QName = "new.example"
	d.PublicFilter.Rules[3].QName = "new.example"
	update := f.sign(t, &cursor, f.now)
	m, err = v.Verify(t.Context(), update, &cursor)
	if err != nil {
		t.Fatal(err)
	}
	current, err := m.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := CompileMapDNS(current, func(until time.Time) bool { return f.now.Before(until) })
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := r.BlockDecision(filterQuery(t, "new.example.", dnsmessage.TypeA)); !ok {
		t.Fatal("new domain missing")
	}
	if _, _, ok := r.BlockDecision(filterQuery(t, "blocked.example.", dnsmessage.TypeA)); ok {
		t.Fatal("old domain still assigned")
	}
	cursor = m.Cursor()
	f.now = f.now.Add(time.Second)
	f.value.Network.Revision++
	f.value.Revision.Network++
	d.PublicFilter = nil
	m, err = v.Verify(t.Context(), f.sign(t, &cursor, f.now), &cursor)
	if err != nil || !m.DNSFilterSource().Until.IsZero() {
		t.Fatal("withdrawal", err)
	}
	cursor = m.Cursor()
	if _, err := v.VerifySnapshot(t.Context(), old, &cursor); err == nil {
		t.Fatal("replayed old filter after withdrawal")
	}
}

type publicFilterUpstream struct {
	calls   []string
	code    dnsmessage.RCode
	address netip.Addr
	alias   bool
}

func (u *publicFilterUpstream) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	u.calls = append(u.calls, network+"/"+addr)
	client, server := net.Pipe()
	go func() {
		defer func() { _ = server.Close() }()
		var raw [512]byte
		n, err := server.Read(raw[:])
		if err != nil {
			return
		}
		var msg dnsmessage.Message
		if msg.Unpack(raw[:n]) != nil || len(msg.Questions) != 1 {
			return
		}
		msg.Response = true
		msg.RCode = u.code
		if u.address.IsValid() {
			h := dnsmessage.ResourceHeader{Name: msg.Questions[0].Name, Type: msg.Questions[0].Type, Class: dnsmessage.ClassINET, TTL: 60}
			switch {
			case h.Type == dnsmessage.TypeA && u.address.Is4():
				msg.Answers = []dnsmessage.Resource{{Header: h, Body: &dnsmessage.AResource{A: u.address.As4()}}}
			case h.Type == dnsmessage.TypeAAAA && u.address.Is6():
				msg.Answers = []dnsmessage.Resource{{Header: h, Body: &dnsmessage.AAAAResource{AAAA: u.address.As16()}}}
			}
		}
		if u.alias {
			msg.Answers = []dnsmessage.Resource{
				{Header: dnsmessage.ResourceHeader{Name: msg.Questions[0].Name, Type: dnsmessage.TypeCNAME, Class: dnsmessage.ClassINET}, Body: &dnsmessage.CNAMEResource{CNAME: dnsmessage.MustNewName("blocked.example.")}},
				{Header: dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName("blocked.example."), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}, Body: &dnsmessage.AResource{A: [4]byte{192, 0, 2, 8}}},
			}
		}
		if reply, err := msg.Pack(); err == nil {
			_, _ = server.Write(reply)
		}
	}()
	return client, nil
}

func filterQuery(t *testing.T, name string, kind dnsmessage.Type) []byte {
	t.Helper()
	m := dnsmessage.Message{Header: dnsmessage.Header{ID: 784, RecursionDesired: true}, Questions: []dnsmessage.Question{{Name: dnsmessage.MustNewName(name), Class: dnsmessage.ClassINET, Type: kind}}}
	raw, err := m.Pack()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestPublicFilterAssignedAndOutsideAddressesUseTheSelectedServer(t *testing.T) {
	selected := publicFilterMap()
	outside := publicFilterMap()
	outside.Node.ID = "node-b"
	outside.Network.DNSConfig.PublicFilter = nil
	primary, private := "udp/192.0.2.10:53", "udp/192.0.2.11:53"
	for _, tc := range []struct {
		node            contract.NetworkMapSnapshot
		name            string
		kind            dnsmessage.Type
		server, address string
	}{
		{selected, "allowed.example.", dnsmessage.TypeA, primary, "192.0.2.81"},
		{selected, "allowed.example.", dnsmessage.TypeAAAA, primary, "2001:db8::81"},
		{outside, "blocked.example.", dnsmessage.TypeA, primary, "192.0.2.82"},
		{outside, "blocked.example.", dnsmessage.TypeAAAA, primary, "2001:db8::82"},
		{selected, "remote.split.example.", dnsmessage.TypeA, private, "10.32.1.43"},
		{selected, "remote.split.example.", dnsmessage.TypeAAAA, private, "fd00:32::43"},
	} {
		t.Run(tc.node.Node.ID+"/"+tc.name+"/"+tc.kind.String(), func(t *testing.T) {
			routes, err := CompileMapDNS(tc.node, func(time.Time) bool { return true })
			if err != nil {
				t.Fatal(err)
			}
			up := &publicFilterUpstream{address: netip.MustParseAddr(tc.address)}
			packet := filterQuery(t, tc.name, tc.kind)
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			raw, err := routes.Exchange(ctx, packet, up)
			var reply dnsmessage.Message
			if err != nil || reply.Unpack(raw) != nil || reply.RCode != dnsmessage.RCodeSuccess || len(reply.Answers) != 1 || !slices.Equal(up.calls, []string{tc.server}) {
				t.Fatal("incorrect route or answer", err, reply, up.calls)
			}
			rr := reply.Answers[0]
			var address netip.Addr
			switch body := rr.Body.(type) {
			case *dnsmessage.AResource:
				address = netip.AddrFrom4(body.A)
			case *dnsmessage.AAAAResource:
				address = netip.AddrFrom16(body.AAAA)
			}
			if rr.Header.Type != tc.kind || rr.Header.Name.String() != tc.name || address != up.address {
				t.Fatal("incorrect RDATA", rr, address)
			}
			if _, _, known := routes.BlockDecision(packet); known {
				t.Fatal("allowed query generated rule evidence")
			}
		})
	}
	routes, err := CompileMapDNS(selected, func(time.Time) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	failed := &dnsTestDialer{}
	query := filterQuery(t, "remote.split.example.", dnsmessage.TypeA)
	if _, err := routes.Exchange(ctx, query, failed); !errors.Is(err, ErrDNSUpstream) || !slices.Equal(failed.calls, []string{private}) {
		t.Fatal("failed private lookup touched another resolver", err, failed.calls)
	}
	if _, _, known := routes.BlockDecision(query); known {
		t.Fatal("private failure generated block evidence")
	}
}

func TestUnsupportedPublicFilterRetainsOtherManagedDNS(t *testing.T) {
	m := publicFilterMap()
	routes, err := CompileMapDNS(m, func(time.Time) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	routes = routes.WithoutPublicFilter()
	if _, _, ok := routes.BlockDecision(filterQuery(t, "blocked.example.", dnsmessage.TypeA)); ok {
		t.Fatal("unsupported platform enforced filter")
	}
	if !routes.AnswersLocally(filterQuery(t, "local.internal.example.", dnsmessage.TypeA)) {
		t.Fatal("lost local zone")
	}
	if got := routes.Servers("remote.split.example."); len(got) != 1 || got[0].String() != "192.0.2.11" {
		t.Fatal("lost split DNS", got)
	}
	if got := routes.Servers("blocked.example."); len(got) != 1 || got[0].String() != "192.0.2.10" {
		t.Fatal("lost primary", got)
	}
}

func TestDNSPrimaryOutageAndNegativeUpstreamRepliesProduceNoBlockEvidence(t *testing.T) {
	m := publicFilterMap()
	routes, err := CompileMapDNS(m, func(time.Time) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	dead := &dnsTestDialer{}
	blocked := filterQuery(t, "blocked.example.", dnsmessage.TypeA)
	allowed := filterQuery(t, "allowed.example.", dnsmessage.TypeA)
	raw, err := routes.Exchange(ctx, blocked, dead)
	var result dnsmessage.Message
	if err != nil || result.Unpack(raw) != nil || result.RCode != dnsmessage.RCodeRefused || len(dead.calls) != 0 {
		t.Fatal("block used failed primary", result, err, dead.calls)
	}
	if _, err := routes.Exchange(ctx, allowed, dead); !errors.Is(err, ErrDNSUpstream) || !slices.Equal(dead.calls, []string{"udp/192.0.2.10:53"}) {
		t.Fatal("outage did not stay with assigned primary", err, dead.calls)
	}
	for _, code := range []dnsmessage.RCode{dnsmessage.RCodeNameError, dnsmessage.RCodeRefused, dnsmessage.RCodeServerFailure} {
		up := &publicFilterUpstream{code: code}
		raw, err := routes.Exchange(ctx, allowed, up)
		if code == dnsmessage.RCodeNameError {
			if err != nil || result.Unpack(raw) != nil || result.RCode != code {
				t.Fatal("lost upstream NXDOMAIN", err, result)
			}
		} else if !errors.Is(err, ErrDNSUpstream) {
			t.Fatal("unreported upstream error", code, err)
		}
		if !slices.Equal(up.calls, dead.calls) {
			t.Fatal("different resolver after upstream failure", code, up.calls)
		}
		if _, _, matched := routes.BlockDecision(allowed); matched {
			t.Fatal("upstream result manufactured rule evidence", code)
		}
	}
}

func TestPublicFilterOnlyRefusesAssignedExactPublicQName(t *testing.T) {
	m := publicFilterMap()
	end := m.Network.DNSConfig.PublicFilter.ValidUntil
	now := end.Add(-time.Minute)
	routes, err := CompileMapDNS(m, func(until time.Time) bool { return until.Equal(end) && now.Before(until) })
	if err != nil {
		t.Fatal(err)
	}
	const primary = "udp/192.0.2.10:53"
	const split = "udp/192.0.2.11:53"
	for _, tc := range []struct {
		name      string
		kind      dnsmessage.Type
		code      dnsmessage.RCode
		answers   int
		wantCalls []string
		upstream  publicFilterUpstream
	}{
		{"BlockEd.Example.", dnsmessage.TypeA, dnsmessage.RCodeRefused, 0, nil, publicFilterUpstream{}},
		{"blocked.example.", dnsmessage.TypeAAAA, dnsmessage.RCodeRefused, 0, nil, publicFilterUpstream{}},
		{"blocked.example.", dnsmessage.Type(65), dnsmessage.RCodeRefused, 0, nil, publicFilterUpstream{}},
		{"a.blocked.example.", dnsmessage.TypeA, dnsmessage.RCodeSuccess, 0, []string{primary}, publicFilterUpstream{}},
		{"notblocked.example.", dnsmessage.TypeA, dnsmessage.RCodeNameError, 0, []string{primary}, publicFilterUpstream{code: dnsmessage.RCodeNameError}},
		{"alias.example.", dnsmessage.TypeA, dnsmessage.RCodeSuccess, 2, []string{primary}, publicFilterUpstream{alias: true}},
		{"local.internal.example.", dnsmessage.TypeA, dnsmessage.RCodeSuccess, 1, nil, publicFilterUpstream{}},
		{"remote.split.example.", dnsmessage.TypeAAAA, dnsmessage.RCodeNameError, 0, []string{split}, publicFilterUpstream{code: dnsmessage.RCodeNameError}},
	} {
		t.Run(tc.name+tc.kind.String(), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			raw, err := routes.Exchange(ctx, filterQuery(t, tc.name, tc.kind), &tc.upstream)
			var reply dnsmessage.Message
			if err != nil || reply.Unpack(raw) != nil || !reply.Response || reply.ID != 784 || reply.RCode != tc.code || len(reply.Answers) != tc.answers || !slices.Equal(tc.upstream.calls, tc.wantCalls) {
				t.Fatalf("reply = %+v, calls = %v, error = %v", reply, tc.upstream.calls, err)
			}
		})
	}
	t.Run("signed deadline is exclusive", func(t *testing.T) {
		now = end
		up := &publicFilterUpstream{}
		_, err := routes.Exchange(t.Context(), filterQuery(t, "blocked.example.", dnsmessage.TypeA), up)
		if !errors.Is(err, ErrExpired) || len(up.calls) != 0 {
			t.Fatal("expired decision", err, up.calls)
		}
	})
	t.Run("withdrawal and separate recipient", func(t *testing.T) {
		m.Node.ID = "node-b"
		m.Network.DNSConfig.PublicFilter = nil
		outside, err := CompileMapDNS(m, func(time.Time) bool { return false })
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		up := &publicFilterUpstream{}
		raw, err := outside.Exchange(ctx, filterQuery(t, "blocked.example.", dnsmessage.TypeA), up)
		var reply dnsmessage.Message
		if err != nil || reply.Unpack(raw) != nil || reply.RCode != dnsmessage.RCodeSuccess || !slices.Equal(up.calls, []string{primary}) {
			t.Fatal(reply, err, up.calls)
		}
	})
}
