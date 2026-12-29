package connectivity

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	clientv0 "github.com/endless-net/client/api/client/v0"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"golang.org/x/net/dns/dnsmessage"
	"google.golang.org/protobuf/proto"
)

func TestDNSReportRetainsHistoricalCauseAndOriginalExpiry(t *testing.T) {
	m := publicFilterMap()
	s := DNSFilterSourceFromMap(m)
	now := s.Issued.Add(time.Minute)
	var logs bytes.Buffer
	reporter := diagnostics.New(slog.New(slog.NewJSONHandler(&logs, nil)), func(e error) string { return e.Error() })
	q := NewDNSReportQueue(1, func() time.Time { return now }, reporter)
	defer q.Close()
	routes, err := CompileMapDNS(m, func(time.Time) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	source, rule, ok := routes.BlockDecision(filterQuery(t, "BLOCKED.EXAMPLE.", dnsmessage.TypeAAAA))
	if !ok || source != s || rule != m.Network.DNSConfig.PublicFilter.Rules[0] {
		t.Fatal(source, rule, ok)
	}
	q.Block(s, rule)
	first := q.next()
	if first == nil || first.block == nil {
		t.Fatal("missing decision")
	}
	original := proto.CloneOf(first.block)
	rule.PolicyVersion++
	q.Block(s, rule)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	attempts := 0
	q.deliver(ctx, time.Millisecond, func(_ context.Context, retry *dnsReport) error {
		attempts++
		if retry != first || !proto.Equal(retry.block, original) || retry.block.Qname != "blocked.example" || retry.block.MapHash != s.Hash || !retry.block.MapIssuedAt.AsTime().Equal(s.Issued) {
			t.Fatal("retry changed historical decision", retry.block)
		}
		if attempts == 1 {
			return ErrUnavailable
		}
		cancel()
		return nil
	})
	if attempts != 2 || q.next() != nil {
		t.Fatal("retry not acknowledged", attempts)
	}
	q.Block(s, rule)
	now = now.Add(dnsReportRetention)
	if q.next() != nil {
		t.Fatal("retained decision at expiry")
	}
	if !bytes.Contains(logs.Bytes(), []byte("queue_full")) || !bytes.Contains(logs.Bytes(), []byte("expired")) || bytes.Contains(logs.Bytes(), []byte("blocked.example")) {
		t.Fatal(logs.String())
	}
	q.Block(s, rule)
	if q.next() != nil {
		t.Fatal("late delivery recreated expired report")
	}
	for _, name := range []string{"allowed.example.", "www.blocked.example.", "remote.split.example.", "local.internal.example."} {
		if _, _, ok := routes.BlockDecision(filterQuery(t, name, dnsmessage.TypeA)); ok {
			t.Fatal("non-public decision", name)
		}
	}
	if !routes.ForeignRouteOverridesPublicDNS("example") || !routes.ForeignRouteOverridesPublicDNS("unrelated.example") || routes.ForeignRouteOverridesPublicDNS("split.example") || routes.ForeignRouteOverridesPublicDNS("child.internal.example") || routes.WithoutPublicFilter().ForeignRouteOverridesPublicDNS("example") {
		t.Fatal("incorrect public route shadow detection")
	}
}

func TestDNSApplicationRequiresActualPathAndUsesSignedDeadline(t *testing.T) {
	m := publicFilterMap()
	s := DNSFilterSourceFromMap(m)
	now := s.Issued.Add(time.Minute)
	q := NewDNSReportQueue(1, func() time.Time { return now }, nil)
	defer q.Close()
	confirmed := &clientv0.DnsApplication{AccountId: s.Account, NetworkId: s.Network, NodeId: s.Node, TargetMapRevision: s.Revision, LastAppliedMapRevision: proto.Uint64(s.Revision), State: clientv0.DnsApplyState_DNS_APPLY_STATE_APPLIED}
	check := func(src DNSFilterSource, local *clientv0.DnsApplication, active bool, err error, want wire.DNSFilterApplicationState) {
		t.Helper()
		q.Application(src, local, active, err)
		r := q.next()
		if r == nil || r.application == nil || r.application.State != want || r.application.MapHash != src.Hash {
			t.Fatal("wrong DNS coverage", r)
		}
		applied := want == wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_APPLIED
		if (r.application.ValidUntil != nil) != applied || applied && (!r.application.ValidUntil.AsTime().Equal(src.Until) || r.application.GetLastAppliedRevision() != src.Revision) {
			t.Fatal(r.application)
		}
		q.remove(r)
	}
	check(s, nil, true, nil, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_UNCOVERED)
	check(s, confirmed, false, nil, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_UNCOVERED)
	check(s, confirmed, true, nil, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_APPLIED)
	check(s, confirmed, true, ErrDNSUnsupported, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_UNCOVERED)
	check(s, confirmed, true, errors.New("apply failed"), wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_FAILED)
	now = s.Until
	check(s, confirmed, true, nil, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_UNCOVERED)
	s.Until = time.Time{}
	check(s, confirmed, true, nil, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_WITHDRAWN)
	check(s, confirmed, true, nil, wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_UNCOVERED)
}
