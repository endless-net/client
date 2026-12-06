package app

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/billing/api/public/v1/billingpublicapiconnect"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/coordinator/api/public/v1/publicv1connect"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"github.com/endless-net/identity/api/session/v1/sessionv1connect"
	"github.com/endless-net/identity/api/v1/identityapiconnect"
	"github.com/endless-net/management/api/v1/managementapiconnect"
	"github.com/endless-net/signing/api/v1/signingapiconnect"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type observedHTTP struct {
	base          http.RoundTripper
	signals       *Signals
	metricsExport bool
}

func (s *Signals) HTTPTransport(base http.RoundTripper) (http.RoundTripper, error) {
	if !s.valid() || base == nil {
		return nil, ErrSignals
	}
	// Preserve the existing native control adapters' rejection of workload
	// credentials and disabled server-certificate verification.
	if transport, ok := base.(*http.Transport); ok {
		if c := transport.TLSClientConfig; c != nil && (c.InsecureSkipVerify || len(c.Certificates) != 0 || c.GetClientCertificate != nil) {
			return nil, ErrSignals
		}
		base = transport.Clone()
	}
	return &observedHTTP{base: base, signals: s}, nil
}

func httpOperation(r *http.Request) string {
	if r.Method != http.MethodPost {
		return "unsupported"
	}
	switch r.URL.Path {
	case publicqueryv1connect.ConnectivityServiceSendDirectSignalProcedure:
		return "send_direct_signal"
	case publicqueryv1connect.ConnectivityServiceGetDeviceChallengeProcedure:
		return "get_device_challenge"
	case publicqueryv1connect.ConnectivityServiceGetDeviceRelayAccessProcedure:
		return "get_device_relay_access"
	case publicqueryv1connect.ConnectivityServiceGetDirectStopChallengeProcedure:
		return "get_direct_stop_challenge"
	case publicqueryv1connect.ConnectivityServiceReportDirectStopProcedure:
		return "report_direct_stop"
	case publicqueryv1connect.EnrollmentServiceCreateNodeEnrollmentRequestProcedure:
		return "create_node_enrollment_request"
	case publicqueryv1connect.EnrollmentServiceGetNodeEnrollmentRequestProcedure:
		return "get_node_enrollment_request"
	case publicqueryv1connect.EnrollmentServiceCompleteNodeEnrollmentRequestProcedure:
		return "complete_node_enrollment_request"
	case publicqueryv1connect.EnrollmentServiceEnsureDefaultEnrollmentTargetProcedure:
		return "ensure_default_enrollment_target"
	case publicqueryv1connect.NodeManagementServiceListNodesProcedure:
		return "list_nodes"
	case publicqueryv1connect.NodeManagementServiceGetNodeRevocationProcedure:
		return "get_node_revocation"
	case publicqueryv1connect.NodeManagementServiceRevokeNodeProcedure:
		return "revoke_node"
	case billingpublicapiconnect.BillingUserServiceGetPrimaryAccountProcedure:
		return "get_primary_account"
	case sessionv1connect.SessionServiceRenewSessionProcedure:
		return "renew_session"
	case sessionv1connect.SessionServiceGetSessionRenewalProcedure:
		return "get_session_renewal"
	case managementapiconnect.ManagementDashboardServiceReplaceBoardProcedure:
		return "replace_board"
	case managementapiconnect.ManagementDashboardServiceGetBoardProcedure:
		return "get_board"
	case publicqueryv1connect.ConnectivityServiceReportDNSBlockProcedure:
		return "report_dns_block"
	case publicqueryv1connect.ConnectivityServiceReportDNSFilterApplicationProcedure:
		return "report_dns_filter_application"
	case publicv1connect.FlowLogServiceGetFlowLogPolicyProcedure:
		return "get_flow_log_policy"
	case publicv1connect.FlowLogServiceReportFlowLogProcedure:
		return "report_flow_log"
	case publicv1connect.FlowLogServiceReportFlowCoverageProcedure:
		return "report_flow_coverage"
	case publicv1connect.ConnectorServiceReportApplicationDiscoveryProcedure:
		return "report_application_discovery"
	case signingapiconnect.BootstrapServiceGetBootstrapProcedure:
		return "server_key"
	case publicqueryv1connect.ConnectivityServiceWatchMapsProcedure:
		return "watch_maps"
	case publicqueryv1connect.ConnectivityServiceUpdateNodeEndpointProcedure:
		return "update_node_endpoint"
	case publicqueryv1connect.EnrollmentServiceRegisterNodeProcedure:
		return "register_node"
	case identityapiconnect.NativeLoginServiceStartNativeLoginProcedure:
		return "start_native_login"
	case identityapiconnect.NativeLoginServiceGetNativeLoginProcedure:
		return "get_native_login"
	case identityapiconnect.NativeLoginServiceCancelNativeLoginProcedure:
		return "cancel_native_login"
	case billingpublicapiconnect.BillingUserServiceListAccountsProcedure:
		return "list_accounts"
	case publicqueryv1connect.CoordinatorUserServiceListNetworksProcedure:
		return "list_networks"
	default:
		return "unsupported"
	}
}

func httpResult(ctx context.Context, status int, err error) (string, string) {
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return "cancelled", "cancelled"
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "deadline", "deadline"
		}
		return "network_error", "failure"
	}
	switch {
	case status >= 100 && status < 200:
		return "1xx", "success"
	case status >= 200 && status < 300:
		return "2xx", "success"
	case status >= 300 && status < 400:
		return "3xx", "failure"
	case status == 401 || status == 403:
		return "4xx", "denied"
	case status == 429:
		return "4xx", "limited"
	case status >= 400 && status < 500:
		return "4xx", "failure"
	case status >= 500 && status < 600:
		return "5xx", "failure"
	default:
		return "other", "failure"
	}
}

func httpMediaType(header http.Header) string {
	media, _, _ := strings.Cut(header.Get("Content-Type"), ";")
	switch media = strings.ToLower(strings.TrimSpace(media)); media {
	case "", "application/json", "application/proto", "application/x-protobuf", "application/connect+proto", "application/connect+json",
		"application/grpc", "application/grpc+proto", "text/html", "text/plain", "application/octet-stream":
		return media
	default:
		return "other"
	}
}

// Use bounded error classes because transport errors can contain URLs and hosts.
func httpErrorKind(err error) string {
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var op *net.OpError
	var timeout net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &cert):
		return "tls_certificate"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "unexpected_eof"
	case errors.As(err, &timeout) && timeout.Timeout():
		return "timeout"
	case errors.As(err, &op) && op.Op == "dial":
		return "dial"
	default:
		return "transport_error"
	}
}

func (t *observedHTTP) RoundTrip(request *http.Request) (*http.Response, error) {
	if request == nil || request.URL == nil {
		return nil, ErrSignals
	}
	operation := httpOperation(request)
	if t.metricsExport {
		operation = "export_metrics"
	}
	method := request.Method
	switch method {
	case "":
		method = http.MethodGet
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodHead, http.MethodOptions, http.MethodConnect, http.MethodTrace:
	default:
		method = "other"
	}
	fields := []any{"http_method", method, "request_content_length", request.ContentLength, "request_content_type", httpMediaType(request.Header)}
	if operation != "unsupported" && !t.metricsExport {
		fields = append(fields, "procedure", request.URL.Path)
	}
	ctx, complete := t.signals.request(request.Context(), "http", operation, trace.SpanKindClient, fields...)
	outgoing := request.Clone(ctx)
	if outgoing.Header == nil {
		outgoing.Header = make(http.Header)
	}
	for _, key := range []string{"traceparent", "tracestate", "baggage"} {
		outgoing.Header.Del(key)
	}
	if !t.metricsExport {
		(propagation.TraceContext{}).Inject(ctx, propagation.HeaderCarrier(outgoing.Header))
		control.ObserveHTTPSpan(ctx)
	}
	started := time.Now()
	response, err := t.base.RoundTrip(outgoing)
	if err != nil {
		code, outcome := httpResult(ctx, 0, err)
		complete(code, outcome, "http_step", "await_headers", "error_code", httpErrorKind(err))
		return response, err
	}
	if response == nil {
		code, outcome := httpResult(ctx, 0, ErrSignals)
		complete(code, outcome, "http_step", "await_headers", "error_code", "missing_response")
		return nil, ErrSignals
	}
	status := response.StatusCode
	headersMS := time.Since(started).Milliseconds()
	headerFields := append(fields, "transport", "http", "operation", operation, "http_status", status, "response_content_length", response.ContentLength, "response_content_type", httpMediaType(response.Header), "headers_elapsed_ms", headersMS, "http_version_major", response.ProtoMajor, "http_version_minor", response.ProtoMinor)
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		headerFields = append(headerFields, "trace_id", sc.TraceID().String(), "span_id", sc.SpanID().String())
	}
	level := slog.LevelInfo
	if status >= 400 {
		level = slog.LevelWarn
	}
	t.signals.httpLogger.Log(ctx, level, "client.http.response_received", headerFields...)
	finish := func(err error, bytes int64, phase string) {
		code, outcome := httpResult(ctx, status, err)
		details := []any{"http_status", status, "response_content_length", response.ContentLength, "response_bytes_read", bytes, "headers_elapsed_ms", headersMS, "body_end", phase}
		if err != nil {
			details = append(details, "error_code", httpErrorKind(err))
		}
		complete(code, outcome, details...)
	}
	if response.Body == nil {
		finish(nil, 0, "no_body")
	} else {
		response.Body = &observedBody{ReadCloser: response.Body, finish: finish}
	}
	return response, nil
}

func (t *observedHTTP) CloseIdleConnections() {
	if idle, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		idle.CloseIdleConnections()
	}
}

type observedBody struct {
	io.ReadCloser
	once   sync.Once
	bytes  atomic.Int64
	finish func(error, int64, string)
}

func (b *observedBody) Read(data []byte) (int, error) {
	n, err := b.ReadCloser.Read(data)
	b.bytes.Add(int64(n))
	if err != nil {
		b.once.Do(func() {
			if errors.Is(err, io.EOF) {
				b.finish(nil, b.bytes.Load(), "eof")
			} else {
				b.finish(err, b.bytes.Load(), "read_error")
			}
		})
	}
	return n, err
}
func (b *observedBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(func() { b.finish(err, b.bytes.Load(), "close") })
	return err
}
