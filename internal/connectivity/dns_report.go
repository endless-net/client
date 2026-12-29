package connectivity

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"connectrpc.com/connect"
	clientv0 "github.com/endless-net/client/api/client/v0"
	contract "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const dnsReportRetention = 24 * time.Hour

// Failed deliveries may leave a device challenge outstanding. Pace the whole
// queue, including newly produced reports and workers restarted by WatchMaps.
const dnsReportFailureInterval = 30 * time.Second

type dnsReport struct {
	source      DNSFilterSource
	id          string
	at          time.Time
	block       *wire.ReportDNSBlockRequest
	application *wire.ReportDNSFilterApplicationRequest
}

// DNSReportQueue belongs to a single connection intent. Closing it releases
// all pending names. Expiry runs even when the control stream is offline.
type DNSReportQueue struct {
	reporter     *diagnostics.Reporter
	mu           sync.Mutex
	now          func() time.Time
	capacity     int
	blocks       []*dnsReport
	status       *dnsReport
	lastApplied  uint64
	hadFilter    bool
	wake         chan struct{}
	expiry       *time.Timer
	closed       bool
	nextDelivery time.Time // owned by the single delivery worker across stream rotations
}

func NewDNSReportQueue(capacity int, now func() time.Time, reporter *diagnostics.Reporter) *DNSReportQueue {
	if capacity < 1 || now == nil {
		return nil
	}
	return &DNSReportQueue{reporter: reporter, capacity: capacity, now: now, wake: make(chan struct{}, 1)}
}

func (q *DNSReportQueue) Close() {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	if q.expiry != nil {
		q.expiry.Stop()
	}
	clear(q.blocks)
	q.blocks = nil
	q.status = nil
}

func (q *DNSReportQueue) signalLocked() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *DNSReportQueue) expireLocked(now time.Time) {
	before := len(q.blocks)
	q.blocks = slices.DeleteFunc(q.blocks, func(r *dnsReport) bool { return now.Before(r.at) || !now.Before(r.at.Add(dnsReportRetention)) })
	if n := before - len(q.blocks); n > 0 {
		q.reporter.Event(context.Background(), "dns.report.blocks", "expired", diagnostics.Code("expired"), "count", n)
	}
	if q.status != nil && (now.Before(q.status.at) || !now.Before(q.status.at.Add(dnsReportRetention))) {
		q.reporter.Event(context.Background(), "dns.report.status", "expired", diagnostics.Code("expired"))
		q.status = nil
	}
}

func (q *DNSReportQueue) armLocked(now time.Time) {
	if q.expiry != nil {
		q.expiry.Stop()
		q.expiry = nil
	}
	var first *dnsReport
	if len(q.blocks) > 0 {
		first = q.blocks[0]
	}
	if q.status != nil && (first == nil || q.status.at.Before(first.at)) {
		first = q.status
	}
	if first == nil || q.closed {
		return
	}
	q.expiry = time.AfterFunc(first.at.Add(dnsReportRetention).Sub(now), func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		at := q.now()
		q.expireLocked(at)
		q.armLocked(at)
	})
}

// Block is called only after a locally generated REFUSED was written.
func (q *DNSReportQueue) Block(s DNSFilterSource, r contract.DNSFilterRule) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	at := q.now()
	if q.closed || at.Before(s.Issued) || !at.Before(s.Until) || !r.Valid() {
		return
	}
	q.expireLocked(at)
	if len(q.blocks) >= q.capacity {
		q.reporter.Event(context.Background(), "dns.report.blocks", "dropped", diagnostics.Code("queue_full"), "network_revision", s.Revision)
		return
	}
	id := rand.Text()
	report := &wire.ReportDNSBlockRequest{ReportId: id, NodeId: s.Node, MapRevision: s.Revision, MapHash: s.Hash, MapIssuedAt: timestamppb.New(s.Issued), ObservedAt: timestamppb.New(at), ValidUntil: timestamppb.New(s.Until), Qname: r.QName,
		Rule: &wire.MapDNSFilterRule{PolicyId: r.PolicyID, PolicyVersion: r.PolicyVersion, RuleId: r.RuleID, GroupId: r.GroupID, Qname: r.QName}}
	q.reporter.Event(context.Background(), "dns.report.blocks", "queued", nil, "network_revision", s.Revision)
	q.blocks = append(q.blocks, &dnsReport{source: s, id: id, at: at, block: report})
	q.armLocked(at)
	q.signalLocked()
}

// Application observes the native apply result after its map authority fence.
// Only a confirmed filter advances lastApplied. Ordinary DNS may stay applied
// when the public filtering assignment has been withdrawn.
func (q *DNSReportQueue) Application(s DNSFilterSource, local *clientv0.DnsApplication, active bool, applyErr error) {
	if q == nil || s.Revision == 0 {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	at := q.now()
	if q.closed || at.Before(s.Issued) {
		return
	}
	state := wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_UNCOVERED
	switch {
	case applyErr != nil && !errors.Is(applyErr, ErrDNSUnsupported):
		state = wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_FAILED
	case applyErr != nil:
	case s.Until.IsZero():
		if q.hadFilter {
			state = wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_WITHDRAWN
		}
		q.lastApplied = 0
	case active && at.Before(s.Until) && local != nil && local.AccountId == s.Account && local.NetworkId == s.Network && local.NodeId == s.Node && local.TargetMapRevision == s.Revision && local.GetLastAppliedMapRevision() == s.Revision && local.State == clientv0.DnsApplyState_DNS_APPLY_STATE_APPLIED:
		state = wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_APPLIED
		q.lastApplied = s.Revision
	}
	if applyErr == nil || !s.Until.IsZero() {
		q.hadFilter = !s.Until.IsZero()
	}
	id := rand.Text()
	receipt := &wire.ReportDNSFilterApplicationRequest{ReportId: id, NodeId: s.Node, MapRevision: s.Revision, MapHash: s.Hash, MapIssuedAt: timestamppb.New(s.Issued), ObservedAt: timestamppb.New(at), State: state}
	if q.lastApplied != 0 && q.lastApplied <= s.Revision {
		receipt.LastAppliedRevision = proto.Uint64(q.lastApplied)
	}
	if state == wire.DNSFilterApplicationState_DNS_FILTER_APPLICATION_STATE_APPLIED {
		receipt.ValidUntil = timestamppb.New(s.Until)
	}
	q.expireLocked(at)
	q.reporter.Event(context.Background(), "dns.report.status", "queued", applyErr, "network_revision", s.Revision, "state", state.String(), "replaced", q.status != nil)
	q.status = &dnsReport{source: s, id: id, at: at, application: receipt}
	q.armLocked(at)
	q.signalLocked()
}

func (q *DNSReportQueue) next() *dnsReport {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expireLocked(q.now())
	if q.status != nil {
		return q.status
	}
	if len(q.blocks) > 0 {
		return q.blocks[0]
	}
	return nil
}

func (q *DNSReportQueue) remove(r *dnsReport) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.status == r {
		q.status = nil
	}
	if len(q.blocks) > 0 && q.blocks[0] == r {
		q.blocks = slices.Delete(q.blocks, 0, 1)
	}
	q.armLocked(q.now())
}

func (q *DNSReportQueue) Run(ctx context.Context, t *Transport, v *Verifier, retry time.Duration) {
	if q == nil || t == nil || v == nil || retry <= 0 {
		return
	}
	q.deliver(ctx, max(retry, dnsReportFailureInterval), func(send context.Context, r *dnsReport) error { return t.reportDNS(send, v, r) })
}

func (q *DNSReportQueue) deliver(ctx context.Context, retry time.Duration, sendReport func(context.Context, *dnsReport) error) {
	for ctx.Err() == nil {
		if wait := time.Until(q.nextDelivery); wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		r := q.next()
		if r == nil {
			select {
			case <-ctx.Done():
				return
			case <-q.wake:
			}
			continue
		}
		left := r.at.Add(dnsReportRetention).Sub(q.now())
		if left <= 0 {
			q.remove(r)
			continue
		}
		send, cancel := context.WithTimeout(ctx, left)
		err := sendReport(send, r)
		diagnostics.Report(ctx, "dns.report.delivery", err)
		cancel()
		if err != nil {
			q.nextDelivery = time.Now().Add(retry)
		}
		if err == nil || errors.Is(err, ErrDenied) || errors.Is(err, ErrProtocol) || errors.Is(err, ErrRevoked) {
			q.remove(r)
		}
	}
}

func (t *Transport) reportDNS(parent context.Context, v *Verifier, r *dnsReport) error {
	if r.source.Account != v.account || r.source.Network != v.network || r.source.Node != v.node {
		return ErrDenied
	}
	select {
	case t.activeCalls <- struct{}{}:
		defer func() { <-t.activeCalls }()
	default:
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, t.config.CallTimeout)
	defer cancel()
	s, err := t.deviceSession(ctx, v)
	if err != nil {
		return err
	}
	sdk := t.client(t.calls, v.origin)
	var acknowledged string
	if r.block != nil {
		req := connect.NewRequest(r.block)
		if err = t.authorizeDeviceRequest(ctx, s, publicqueryv1connect.ConnectivityServiceReportDNSBlockProcedure, req.Msg, req.Header()); err != nil {
			return err
		}
		var ack *connect.Response[wire.ReportDNSBlockResponse]
		ack, err = sdk.ReportDNSBlock(ctx, req)
		if ack != nil && ack.Msg != nil && len(ack.Msg.ProtoReflect().GetUnknown()) == 0 {
			acknowledged = ack.Msg.ReportId
		}
	} else {
		req := connect.NewRequest(r.application)
		if err = t.authorizeDeviceRequest(ctx, s, publicqueryv1connect.ConnectivityServiceReportDNSFilterApplicationProcedure, req.Msg, req.Header()); err != nil {
			return err
		}
		var ack *connect.Response[wire.ReportDNSFilterApplicationResponse]
		ack, err = sdk.ReportDNSFilterApplication(ctx, req)
		if ack != nil && ack.Msg != nil && len(ack.Msg.ProtoReflect().GetUnknown()) == 0 {
			acknowledged = ack.Msg.ReportId
		}
	}
	if err != nil {
		// Connect also maps a plain HTTP 403 to PermissionDenied. A denied
		// report is terminal for this queue item regardless of response format.
		if connect.CodeOf(err) == connect.CodePermissionDenied {
			return ErrDenied
		}
		if connect.IsWireError(err) {
			switch connect.CodeOf(err) {
			case connect.CodeUnauthenticated:
				return ErrDenied
			case connect.CodeInvalidArgument, connect.CodeAlreadyExists, connect.CodeFailedPrecondition:
				return ErrProtocol
			}
		}
		return ErrUnavailable
	}
	if ctx.Err() != nil || acknowledged != r.id {
		return ErrUnavailable
	}
	return nil
}
