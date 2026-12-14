package connectivity

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/diagnostics"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/public/v1"
	"github.com/endless-net/coordinator/api/public/v1/publicv1connect"
)

type lookupDomain func(context.Context, string, string) ([]netip.Addr, error)

type domainRequest func(context.Context, coordinator.Application, string) error

// WithDomainDiscovery attaches the authenticated control path, never a DNS
// result. Only a subsequent verified map can supply a routable answer.
func (m Map) WithDomainDiscovery(t *Transport, v *Verifier, interval time.Duration) Map {
	if t == nil || v == nil || interval <= 0 {
		return m
	}
	m.requestDomain = func(ctx context.Context, app coordinator.Application, name string) error {
		select {
		case t.activeCalls <- struct{}{}:
			defer func() { <-t.activeCalls }()
		default:
			return ErrUnavailable
		}
		call, cancel := context.WithTimeout(ctx, t.config.CallTimeout)
		defer cancel()
		session, err := t.deviceSession(call, v)
		if err != nil {
			return err
		}
		ttl := 2 * interval / time.Second
		if ttl < 1 || ttl > 1<<32-1 {
			return ErrConfig
		}
		return t.reportDomain(call, v, session, &wire.ReportApplicationDiscoveryRequest{NodeId: v.node, ApplicationId: app.ID, PolicyHash: app.PolicyHash, DomainName: name, RequestResolution: true, TtlSeconds: uint32(ttl)})
	}
	return m
}

// Discovery runs independently of map application. In particular the map
// revision produced by a report must not immediately cause another report.
func (t *Transport) RunDomainDiscovery(ctx context.Context, v *Verifier, maps <-chan Map, interval time.Duration) {
	if t == nil || v == nil || v.config.Clock == nil || interval <= 0 {
		return
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	t.runDomainDiscovery(ctx, v, maps, interval, tick.C, net.DefaultResolver.LookupNetIP)
}

func (t *Transport) runDomainDiscovery(ctx context.Context, v *Verifier, maps <-chan Map, interval time.Duration, ticks <-chan time.Time, lookup lookupDomain) {
	var latest Map
	for {
		var previous []coordinator.Application
		select {
		case <-ctx.Done():
			return
		case m, ok := <-maps:
			if !ok {
				return
			}
			previous = latest.snapshot.Network.Applications
			latest = m
		case <-ticks:
			// A replacement can arrive during DNS or RPC. Prefer it before
			// starting the next round, including when a tick is already due.
			select {
			case m, ok := <-maps:
				if !ok {
					return
				}
				latest = m
			default:
			}
		}
		if latest.Denied() || latest.profileID != v.profileID || latest.generation != v.generation {
			continue
		}
		snapshot := latest.snapshot
		local := coordinator.ServiceHost{NodeID: v.node, PublicKey: v.public}
		for _, app := range snapshot.Network.Applications {
			if ctx.Err() != nil {
				return
			}
			if app.TargetType != "domain" || strings.HasPrefix(app.Target, "*.") || !slices.Contains(app.Connectors, local) {
				continue
			}
			if previous != nil && (app.WildcardID == "" || slices.ContainsFunc(previous, func(old coordinator.Application) bool {
				return old.ID == app.ID && slices.Contains(old.Connectors, local)
			})) {
				continue
			}
			call, cancel := context.WithTimeout(ctx, t.config.CallTimeout)
			// Lookup and delivery failures leave the previous observation to
			// expire. The next round performs a fresh lookup.
			_ = t.discoverDomain(call, v, latest, app, interval, lookup)
			cancel()
		}
	}
}

func (t *Transport) discoverDomain(ctx context.Context, v *Verifier, m Map, app coordinator.Application, interval time.Duration, lookup lookupDomain) (failure error) {
	operation := "discovery.validate_map"
	defer func() { diagnostics.Report(ctx, operation, failure) }()
	checkLease := func() error {
		now, err := v.config.Clock.Sample()
		if err != nil {
			return errors.Join(ErrMap, ErrClock, err)
		}
		_, err = m.WallDeadlineAdvance(now)
		if err != nil {
			return errors.Join(ErrMap, err)
		}
		return nil
	}
	name, valid := dnsDomain(app.Target)
	if !valid || !validDiscoveryHash(app.PolicyHash) {
		return ErrMap
	}
	operation = "discovery.check_lease"
	if err := checkLease(); err != nil {
		return err
	}
	select {
	case t.activeCalls <- struct{}{}:
		defer func() { <-t.activeCalls }()
	default:
		operation = "discovery.acquire_call"
		return ErrUnavailable
	}
	operation = "discovery.check_trust"
	session, err := t.deviceSession(ctx, v)
	if err != nil {
		return err
	}
	operation = "discovery.lookup"
	answers, err := lookup(ctx, "ip4", name+".")
	if err != nil {
		var dnsErr *net.DNSError
		if !errors.As(err, &dnsErr) || !dnsErr.IsNotFound {
			return err
		}
		answers = nil
	}
	operation = "discovery.validate_addresses"
	overlay, err := netip.ParsePrefix(m.snapshot.Network.CIDR)
	if err != nil {
		return ErrMap
	}
	var addresses []string
	for _, ip := range answers {
		ip = ip.Unmap()
		if ip.Is4() && ip.IsGlobalUnicast() && !overlay.Contains(ip) && !slices.Contains(addresses, ip.String()) {
			addresses = append(addresses, ip.String())
			if len(addresses) > 64 {
				return ErrMap
			}
		}
	}
	slices.Sort(addresses)
	// A fresh observation can extend an earlier path. The server clips the
	// requested interval to the router's current membership and endpoint.
	ttl := 2 * interval / time.Second
	operation = "discovery.check_lease"
	if err := checkLease(); err != nil {
		return err
	}
	operation = "discovery.validate_ttl"
	if ttl < 1 || ttl > 1<<32-1 {
		return ErrMap
	}
	message := &wire.ReportApplicationDiscoveryRequest{NodeId: v.node, ApplicationId: app.ID, PolicyHash: app.PolicyHash, Addresses: addresses, TtlSeconds: uint32(ttl)}
	if app.WildcardID != "" {
		message.ApplicationId, message.DomainName = app.WildcardID, name
	}
	operation = "discovery.report"
	return t.reportDomain(ctx, v, session, message)
}

func (t *Transport) reportDomain(ctx context.Context, v *Verifier, session *deviceSession, message *wire.ReportApplicationDiscoveryRequest) error {
	req := connect.NewRequest(message)
	client := publicv1connect.NewConnectorServiceClient(t.calls, v.origin, control.RPCDiagnostics(t.calls), connect.WithReadMaxBytes(t.config.MaxResponseBytes), connect.WithSendMaxBytes(t.config.MaxRequestBytes))
	if err := t.authorizeDeviceRequest(ctx, session, publicv1connect.ConnectorServiceReportApplicationDiscoveryProcedure, req.Msg, req.Header()); err != nil {
		return err
	}
	reply, err := client.ReportApplicationDiscovery(ctx, req)
	if err != nil {
		return errors.Join(connectivityCallError(err, false), err)
	}
	if reply == nil || reply.Msg == nil || len(reply.Msg.ProtoReflect().GetUnknown()) != 0 {
		return ErrProtocol
	}
	return nil
}
