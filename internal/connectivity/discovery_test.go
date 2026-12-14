package connectivity

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/testwire"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/public/v1"
	"github.com/endless-net/coordinator/api/public/v1/publicv1connect"
	"google.golang.org/protobuf/proto"
)

func TestWildcardDiscoveryRequestsAndAnswers(t *testing.T) {
	f := newMapFixture(t)
	f.config.Clock = &leaseClock{sample: ClockSample{Wall: f.now, Uptime: time.Hour, UpperUptime: time.Hour, Epoch: "boot"}}
	f.config.UnavailableResourceGuards = true
	parent := coordinator.Application{ID: "aws", Target: "*.amazonaws.com", TargetType: "domain", DNSEnabled: true, PolicyHash: strings.Repeat("ab", 32), Connectors: []coordinator.ServiceHost{{NodeID: f.value.Node.ID, PublicKey: f.value.Node.PublicKey}}}
	child := parent
	child.ID, child.WildcardID, child.Target = "derived", "aws", "checkip.amazonaws.com"
	f.value.Network.Applications = []coordinator.Application{parent, child}
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	m, err := v.Verify(t.Context(), f.sign(t, nil, f.now), nil)
	if err != nil {
		t.Fatal(err)
	}
	var sent []*wire.ReportApplicationDiscoveryRequest
	tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		assertNodeRequest(t, r, f)
		raw, e := io.ReadAll(r.Body)
		req := new(wire.ReportApplicationDiscoveryRequest)
		if e != nil || proto.Unmarshal(raw, req) != nil || req.ApplicationId != parent.ID || req.DomainName != child.Target || req.PolicyHash != parent.PolicyHash {
			t.Fatal(req, e)
		}
		sent = append(sent, req)
		return testwire.UnaryResponse(r, &wire.ReportApplicationDiscoveryResponse{})
	})
	m = m.WithDomainDiscovery(tr, v, 15*time.Second)
	if err := m.requestDomain(t.Context(), parent, child.Target); err != nil {
		t.Fatal(err)
	}
	err = tr.discoverDomain(t.Context(), v, m, child, 15*time.Second, func(_ context.Context, network, name string) ([]netip.Addr, error) {
		if network != "ip4" || name != "checkip.amazonaws.com." {
			t.Fatal(network, name)
		}
		return []netip.Addr{netip.MustParseAddr("18.235.169.113")}, nil
	})
	if err != nil || len(sent) != 2 || !sent[0].RequestResolution || len(sent[0].Addresses) != 0 || sent[1].RequestResolution || !slices.Equal(sent[1].Addresses, []string{"18.235.169.113"}) {
		t.Fatal(sent, err)
	}
}

func TestDomainDiscoveryReportsFreshAnswersAndWithdrawals(t *testing.T) {
	f := newMapFixture(t)
	clock := &leaseClock{sample: ClockSample{Wall: f.now, Uptime: time.Hour, UpperUptime: time.Hour, Epoch: "boot"}}
	f.config.Clock = clock
	f.config.UnavailableResourceGuards = true
	app := coordinator.Application{ID: "printer", TargetType: "domain", Target: "printer.example", PolicyHash: strings.Repeat("ab", 32), Connectors: []coordinator.ServiceHost{{NodeID: f.value.Node.ID, PublicKey: f.value.Node.PublicKey}}}
	f.value.Network.Applications = []coordinator.Application{app}
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	m, err := v.Verify(t.Context(), f.sign(t, nil, f.now), nil)
	if err != nil {
		t.Fatal(err)
	}
	var reports []*wire.ReportApplicationDiscoveryRequest
	transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		assertNodeRequest(t, r, f)
		data, err := io.ReadAll(r.Body)
		req := new(wire.ReportApplicationDiscoveryRequest)
		if err != nil || proto.Unmarshal(data, req) != nil || r.URL.Path != publicv1connect.ConnectorServiceReportApplicationDiscoveryProcedure || req.NodeId != v.node || req.ApplicationId != app.ID || req.PolicyHash != app.PolicyHash || req.TtlSeconds != 30 {
			t.Fatal("incorrect report", req, err)
		}
		reports = append(reports, req)
		return testwire.UnaryResponse(r, &wire.ReportApplicationDiscoveryResponse{})
	})
	var logs bytes.Buffer
	ctx := diagnostics.New(slog.New(slog.NewJSONHandler(&logs, nil)), func(err error) string {
		if errors.Is(err, ErrExpired) {
			return "expired"
		}
		return "dns_timeout"
	}).Context(t.Context())
	for _, outcome := range []string{"resolved", "timeout", "not found", "slow lookup"} {
		count := len(reports)
		logs.Reset()
		err := transport.discoverDomain(ctx, v, m, app, 15*time.Second, func(_ context.Context, network, name string) ([]netip.Addr, error) {
			if network != "ip4" || name != "printer.example." {
				t.Fatal(network, name)
			}
			switch outcome {
			case "timeout":
				return nil, &net.DNSError{IsTimeout: true}
			case "not found":
				return nil, &net.DNSError{IsNotFound: true}
			case "slow lookup":
				clock.advance(0, 20*time.Second)
			}
			return []netip.Addr{netip.MustParseAddr("10.2.0.2"), netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("10.2.0.2"), netip.MustParseAddr("10.2.0.1")}, nil
		})
		switch outcome {
		case "resolved", "slow lookup":
			if err != nil || len(reports) != count+1 || !slices.Equal(reports[count].Addresses, []string{"10.2.0.1", "10.2.0.2"}) {
				t.Fatal(outcome, reports, err)
			}
		case "not found":
			if err != nil || len(reports) != count+1 || len(reports[count].Addresses) != 0 {
				t.Fatal(outcome, reports, err)
			}
		case "timeout":
			if !strings.Contains(logs.String(), `"operation":"discovery.lookup"`) || strings.Contains(logs.String(), app.Target) || err == nil || len(reports) != count {
				t.Fatal(outcome, reports, err)
			}
		}
	}
	t.Run("map renewals do not trigger a reporting loop", func(t *testing.T) {
		// Start an independent assignment for the renewal sequence.
		f.config.Clock = &leaseClock{sample: ClockSample{Wall: f.now, Uptime: time.Hour, UpperUptime: time.Hour, Epoch: "boot"}}
		v, err := NewVerifier(f.profile, f.config)
		if err != nil {
			t.Fatal(err)
		}
		m, err := v.Verify(t.Context(), f.sign(t, nil, f.now), nil)
		if err != nil {
			t.Fatal(err)
		}
		lookupCount := 0
		maps := make(chan Map)
		ticks := make(chan time.Time)
		done := make(chan struct{})
		secondLookup := make(chan struct{})
		go func() {
			defer close(done)
			transport.runDomainDiscovery(t.Context(), v, maps, 15*time.Second, ticks, func(context.Context, string, string) ([]netip.Addr, error) {
				lookupCount++
				if lookupCount == 2 {
					close(secondLookup)
				}
				return nil, &net.DNSError{IsTimeout: true}
			})
		}()
		maps <- m
		maps <- m
		ticks <- f.now
		select {
		case <-secondLookup:
		case <-time.After(time.Second):
			t.Fatal("periodic resolution missing")
		}
		close(maps)
		<-done
		if lookupCount != 2 {
			t.Fatal("initial and periodic lookups", lookupCount)
		}
	})
}
