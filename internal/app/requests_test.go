package app

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localapi"
	identityapi "github.com/endless-net/identity/api/v1"
	"github.com/endless-net/identity/api/v1/identityapiconnect"
	"google.golang.org/protobuf/proto"

	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"

	"github.com/endless-net/client/internal/localipc"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func requestSignals(t *testing.T) (*Signals, *tracetest.SpanRecorder, *bytes.Buffer, *sdkmetric.ManualReader) {
	t.Helper()
	logs := &bytes.Buffer{}
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()), sdktrace.WithSpanProcessor(recorder))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
		if err := mp.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	s, err := NewSignals(slog.New(slog.NewJSONHandler(logs, nil)), tp.Tracer("client"), mp.Meter("client"))
	if err != nil {
		t.Fatal(err)
	}
	return s, recorder, logs, reader
}

func TestHTTPPropagationWaitsForBodyAndPreservesOriginalRequest(t *testing.T) {
	s, recorder, logs, reader := requestSignals(t)
	ctx, parent := s.tracer.Start(context.Background(), "parent")
	var observed trace.SpanContext
	ctx = control.WithHTTPSpanObserver(ctx, func(sc trace.SpanContext) { observed = sc })
	transport, err := s.HTTPTransport(roundTrip(func(r *http.Request) (*http.Response, error) {
		remote := (propagation.TraceContext{}).Extract(context.Background(), propagation.HeaderCarrier(r.Header))
		sc := trace.SpanContextFromContext(remote)
		if !sc.IsRemote() || sc.TraceID() != parent.SpanContext().TraceID() {
			t.Fatal("HTTP trace not propagated")
		}
		if observed.TraceID() != sc.TraceID() || observed.SpanID() != sc.SpanID() {
			t.Fatal("diagnostic IDs do not match traceparent on the wire")
		}
		if r.Header.Get("Authorization") != "Bearer synthetic-secret" || r.Header.Get("Baggage") != "" {
			t.Fatal("credential altered or baggage propagated")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "private-payload" {
			t.Fatal("request bytes changed", err)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("private-response"))}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://control.invalid/nodes/register?secret-query=private", strings.NewReader("private-payload"))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer synthetic-secret")
	request.Header.Set("Traceparent", "forged-parent")
	request.Header.Set("Baggage", "private-baggage")
	response, err := transport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.Ended()) != 0 {
		t.Fatal("span ended before body read")
	}
	if _, err := io.ReadAll(response.Body); err != nil {
		t.Fatal(err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if request.Header.Get("Traceparent") != "forged-parent" || request.Header.Get("Baggage") != "private-baggage" {
		t.Fatal("original headers mutated")
	}
	parent.End()
	spans := recorder.Ended()
	if len(spans) != 2 || spans[0].Parent().SpanID() != parent.SpanContext().SpanID() || spans[0].SpanKind() != trace.SpanKindClient {
		t.Fatal("HTTP span/count correlation lost")
	}
	for _, secret := range []string{"synthetic-secret", "secret-query", "private-payload", "private-response", "private-baggage", "control.invalid"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("HTTP signal disclosed", secret)
		}
	}
	for _, field := range []string{"client.http.request_started", `"http_method":"POST"`, `"http_status":200`, `"response_bytes_read":16`, `"body_end":"eof"`, "elapsed_ms"} {
		if !strings.Contains(logs.String(), field) {
			t.Errorf("missing HTTP diagnostic %q", field)
		}
	}
	var data metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &data); err != nil {
		t.Fatal(err)
	}
	for _, metric := range data.ScopeMetrics[0].Metrics {
		if sum, ok := metric.Data.(metricdata.Sum[int64]); ok {
			if len(sum.DataPoints) != 1 || sum.DataPoints[0].Value != 1 || sum.DataPoints[0].Attributes.Len() != 4 {
				t.Fatal("response counted more than once or unsafe labels")
			}
		}
	}
}

func TestDeviceLoginHTTPDenialLogsExactRPCAndStatus(t *testing.T) {
	s, _, logs, _ := requestSignals(t)
	transport, err := s.HTTPTransport(roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://control.invalid"+publicqueryv1connect.ConnectivityServiceGetDeviceRelayAccessProcedure, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"http_status":403`, `"operation":"get_device_relay_access"`, publicqueryv1connect.ConnectivityServiceGetDeviceRelayAccessProcedure, `"outcome":"denied"`} {
		if !strings.Contains(logs.String(), field) {
			t.Errorf("missing %s in %s", field, logs.String())
		}
	}
}

func TestHTTPLogsDistinguishDeniedLoginStateFromRPCDenial(t *testing.T) {
	s, _, logs, _ := requestSignals(t)
	msg := &identityapi.GetNativeLoginResponse{Transaction: &identityapi.NativeLoginTransaction{State: identityapi.NativeLoginState_NATIVE_LOGIN_STATE_DENIED, TransactionId: "secret-transaction"}}
	raw, err := proto.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	statusCode := 200
	transport, err := s.HTTPTransport(roundTrip(func(r *http.Request) (*http.Response, error) {
		body, media := raw, "application/proto"
		if statusCode == 403 {
			body = []byte(`{"code":"permission_denied","message":"secret-message"}`)
			media = "application/json"
		}
		return &http.Response{StatusCode: statusCode, Header: http.Header{"Content-Type": {media}}, Body: io.NopCloser(bytes.NewReader(body))}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	httpClient := &http.Client{Transport: transport}
	client := identityapiconnect.NewNativeLoginServiceClient(httpClient, "https://control.invalid", control.RPCDiagnostics(httpClient))
	for _, code := range []int{200, 403} {
		statusCode = code
		_, err = client.GetNativeLogin(t.Context(), connect.NewRequest(&identityapi.GetNativeLoginRequest{}))
		if code == 200 && err != nil || code == 403 && connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Fatal(err)
		}
	}
	for _, field := range []string{"client.http.response_received", `"http_status":200`, `"response_state":"NATIVE_LOGIN_STATE_DENIED"`, `"http_status":403`, `"rpc_code":"permission_denied"`, `"wire_error":true`, `"server_message_redacted":true`} {
		if !strings.Contains(logs.String(), field) {
			t.Errorf("missing %s", field)
		}
	}
	if strings.Contains(logs.String(), "secret-") {
		t.Fatal("RPC diagnostic disclosed payload")
	}
}

func TestMapStreamReportsRPCDenialAfterHTTP200(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	transport, err := signals.HTTPTransport(roundTrip(func(*http.Request) (*http.Response, error) {
		// A Connect EndStreamResponse carrying a server error after headers were sent.
		body := []byte(`{"error":{"code":"permission_denied","message":"coordinator connectivity request failed"}}`)
		frame := binary.BigEndian.AppendUint32([]byte{2}, uint32(len(body)))
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/connect+proto"}}, Body: io.NopCloser(bytes.NewReader(append(frame, body...)))}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: transport}
	rpc := publicqueryv1connect.NewConnectivityServiceClient(client, "https://control.invalid", control.RPCDiagnostics(client))
	stream, err := rpc.WatchMaps(t.Context(), connect.NewRequest(&wire.WatchMapsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stream.Close(); err != nil {
			t.Error(err)
		}
	}()
	if stream.Receive() || connect.CodeOf(stream.Err()) != connect.CodePermissionDenied {
		t.Fatal(stream.Err())
	}
	for _, field := range []string{`"http_status":200`, `"rpc_code":"permission_denied"`, `"server_message":"coordinator connectivity request failed"`, publicqueryv1connect.ConnectivityServiceWatchMapsProcedure} {
		if !strings.Contains(logs.String(), field) {
			t.Errorf("missing %s", field)
		}
	}
}

func TestRequestAndResponseReachJournalAtErrorLogLevel(t *testing.T) {
	config := telemetryConfig()
	config.LogLevel = "error"
	config.SampleRatio = 0
	h := &hooks{}
	tel, err := NewTelemetry(h, config, io.Discard, telemetryBuild())
	if err != nil {
		t.Fatal(err)
	}
	if err = h.hook.OnStart(budget(t)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := h.hook.OnStop(budget(t)); err != nil {
			t.Error(err)
		}
	}()
	if err := tel.logs.journal.open(t.TempDir(), time.Now()); err != nil {
		t.Fatal(err)
	}
	transport, err := tel.Signals().HTTPTransport(roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://control.invalid"+publicqueryv1connect.ConnectivityServiceGetDeviceChallengeProcedure, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	waitLogs := func(count int) []localapi.RecentLog {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			logs, err := tel.RecentLogs(0, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(logs) >= count {
				return logs
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("journal did not reach %d entries", count)
		return nil
	}
	beforeClose := waitLogs(2)
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if len(beforeClose) != 2 || !strings.Contains(beforeClose[1].Message, "request_started") || !strings.Contains(beforeClose[0].Message, `"http_status":201`) || len(waitLogs(3)) != 3 {
		t.Fatal("HTTP lifecycle missing from journal")
	}
}

func TestEndpointTimeoutLog(t *testing.T) {
	s, _, logs, _ := requestSignals(t)
	transport, err := s.HTTPTransport(roundTrip(func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://control.invalid"+publicqueryv1connect.ConnectivityServiceUpdateNodeEndpointProcedure, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := transport.RoundTrip(request)
	if response != nil {
		_ = response.Body.Close()
		t.Fatal("unexpected response after deadline")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	for _, field := range []string{"client.endpoint.request_started", "UpdateNodeEndpoint: время ожидания ответа истекло", "remaining_timeout_ms", "elapsed_ms", `"outcome":"deadline"`, `"level":"WARN"`} {
		if !strings.Contains(logs.String(), field) {
			t.Fatalf("missing %q in %s", field, logs)
		}
	}
}

type failedBody struct{}

func (failedBody) Read([]byte) (int, error) { return 0, errors.New("private-body-failure") }
func (failedBody) Close() error             { return errors.New("private-close-failure") }

func TestHTTPBodyFailureAndUnknownURLUseBoundedSignals(t *testing.T) {
	s, recorder, logs, _ := requestSignals(t)
	transport, err := s.HTTPTransport(roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: failedBody{}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://control.invalid/private-unknown-path", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := transport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(response.Body)
	_ = response.Body.Close()
	if len(recorder.Ended()) != 1 {
		t.Fatal("body failure double counted")
	}
	if strings.Contains(logs.String(), "private-") || !strings.Contains(logs.String(), "unsupported") || !strings.Contains(logs.String(), "network_error") {
		t.Fatal("unbounded or missing body failure signals")
	}
	unsafe := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	if _, err := s.HTTPTransport(unsafe); err != ErrSignals {
		t.Fatal("unsafe TLS transport hidden by instrumentation")
	}
	certificate := &http.Transport{TLSClientConfig: &tls.Config{Certificates: []tls.Certificate{{}}}}
	if _, err := s.HTTPTransport(certificate); err != ErrSignals {
		t.Fatal("workload certificate hidden by instrumentation")
	}
}

func TestIPCObservationRecordsAuthorizationRefusalWithoutTrustingMetadata(t *testing.T) {
	s, recorder, logs, _ := requestSignals(t)
	ctx, parent := s.tracer.Start(context.Background(), "caller")
	carrier := propagation.MapCarrier{}
	(propagation.TraceContext{}).Inject(ctx, carrier)
	ctx = metadata.NewIncomingContext(context.Background(), metadata.Pairs("traceparent", carrier["traceparent"], "x-caller-sid", "S-1-5-18", "baggage", "private-baggage"))
	info := &grpc.UnaryServerInfo{FullMethod: "/client.v0.ClientService/GetRuntimeInfo"}
	_, err := s.Unary(ctx, "private-request", info, func(ctx context.Context, request any) (any, error) {
		return localipc.Unary(func(context.Context) (string, error) { return "", nil })(ctx, request, info, func(context.Context, any) (any, error) { t.Fatal("forged caller reached handler"); return nil, nil })
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatal(err)
	}
	parent.End()
	spans := recorder.Ended()
	if len(spans) != 2 || spans[0].Parent().SpanID() != parent.SpanContext().SpanID() || spans[0].SpanKind() != trace.SpanKindServer {
		t.Fatal("IPC correlation lost")
	}
	for _, secret := range []string{"private-request", "S-1-5-18", "private-baggage"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("IPC signal disclosed", secret)
		}
	}
	if !strings.Contains(logs.String(), "denied") || !strings.Contains(logs.String(), "Unauthenticated") {
		t.Fatal("authorization refusal not observed")
	}
	if got := ipcOperation("/private-unknown-method"); got != "unsupported" {
		t.Fatal(got)
	}
}

type fixtureStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *fixtureStream) Context() context.Context { return s.ctx }

func TestIPCStreamObservationKeepsAuthorizationAndRejectsMalformedTraceParent(t *testing.T) {
	s, recorder, logs, _ := requestSignals(t)
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("traceparent", "private-invalid-trace", "x-caller-sid", "S-1-5-18"))
	stream := &fixtureStream{ctx: ctx}
	info := &grpc.StreamServerInfo{FullMethod: "/client.v0.ClientService/WatchEvents", IsServerStream: true}
	err := s.Stream(nil, stream, info, func(server any, stream grpc.ServerStream) error {
		return localipc.Stream(func(context.Context) (string, error) { return "", nil })(server, stream, info, func(any, grpc.ServerStream) error { t.Fatal("stream metadata forged caller"); return nil })
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatal(err)
	}
	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Parent().IsValid() {
		t.Fatal("malformed traceparent trusted")
	}
	if strings.Contains(logs.String(), "private-invalid-trace") || strings.Contains(logs.String(), "S-1-5-18") || !strings.Contains(logs.String(), "WatchEvents") {
		t.Fatal("stream signals unbounded or missing")
	}
}
