package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/performance"
	"github.com/endless-net/client/internal/state"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	collector "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	"google.golang.org/protobuf/proto"
)

func assertOperationFailure(t *testing.T, data []byte, operation, code string) {
	t.Helper()
	var event struct{ Msg, Operation, Outcome, Code string }
	if err := json.Unmarshal(data, &event); err != nil || event.Msg != "client.operation.failed" || event.Operation != operation || event.Code != code || event.Outcome != "failure" || bytes.Contains(data, []byte("private-fixture")) {
		t.Fatalf("unexpected logged event %s", data)
	}
}

func TestMetricsConsentReadFailureIsLogged(t *testing.T) {
	store, memory := workerStore(t)
	memory.data = nil
	signals, _, logs, _ := requestSignals(t)
	telemetry := &Telemetry{signals: signals}
	config := TelemetryConfig{Export: "otlp-metrics", MetricsEndpoint: "https://metrics.invalid/v1/metrics", MetricsInterval: time.Minute, MetricsTimeout: time.Second}
	if err := telemetry.bindClientMetrics(&hooks{}, config, store); err != nil {
		t.Fatal(err)
	}
	signals.push.refresh(t.Context(), true)
	assertOperationFailure(t, logs.Bytes(), "metrics.read_consent", "state_missing")
}

type metricsRoundTrip func(*http.Request) (*http.Response, error)

func (fn metricsRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestClientMetricsOTLPUsesConfiguredReceiverAndStageOnly(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_HEADERS", "authorization=fixture")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "http://other.invalid/metrics")
	config := TelemetryConfig{MetricsEndpoint: "https://collector.invalid/v1/metrics", MetricsTimeout: time.Second}
	calls := 0
	status := http.StatusOK
	client := &http.Client{Transport: metricsRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != config.MetricsEndpoint || r.Method != http.MethodPost || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected receiver, method or inherited headers")
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		var msg collector.ExportMetricsServiceRequest
		if err := proto.Unmarshal(raw, &msg); err != nil {
			t.Fatal(err)
		}
		rm := msg.GetResourceMetrics()
		if len(rm) != 1 || len(rm[0].GetScopeMetrics()) != 1 || len(rm[0].GetScopeMetrics()[0].GetMetrics()) != 1 {
			t.Fatal("unexpected metrics payload")
		}
		m := rm[0].GetScopeMetrics()[0].GetMetrics()[0]
		points := m.GetHistogram().GetDataPoints()
		if m.GetName() != "client.performance.duration" || len(points) != 1 || points[0].GetCount() != 1 || points[0].GetSum() != 2 {
			t.Fatal("unexpected histogram", m)
		}
		attrs := points[0].GetAttributes()
		if len(attrs) != 1 || attrs[0].GetKey() != "stage" || attrs[0].GetValue().GetStringValue() != "login" {
			t.Fatal("unexpected attributes", attrs)
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/x-protobuf"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	client.Transport = metricsTransport{client.Transport}
	exp, err := newClientMetricsExporter(t.Context(), config, client)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := exp.Shutdown(context.Background()); err != nil {
			t.Errorf("shutdown metrics exporter: %v", err)
		}
	}()
	signals, _, logs, _ := requestSignals(t)
	p := &clientMetricsPush{logger: signals.logger, windows: make(map[performance.Stage]metricWindow), timeout: time.Second, export: exp.Export,
		read: func(context.Context) (metricsScope, time.Time) {
			return metricsScope{profile: "profile", account: "account"}, time.Now().Add(time.Hour)
		}}
	p.refresh(t.Context(), false)
	(&Signals{push: p}).Start("profile", performance.Login)(2 * time.Second)
	p.refresh(t.Context(), true)
	if calls != 1 {
		t.Fatalf("sent %d requests", calls)
	}
	status = http.StatusForbidden
	(&Signals{push: p}).Start("profile", performance.Login)(2 * time.Second)
	p.refresh(t.Context(), true)
	assertOperationFailure(t, logs.Bytes(), "metrics.export", "http_403")
}

func TestMetricsExportRequiresExplicitBoundedHTTPSReceiver(t *testing.T) {
	c := TelemetryConfig{Export: "otlp-metrics", MetricsInterval: time.Minute, MetricsTimeout: time.Second}
	for _, endpoint := range []string{"", "http://receiver/v1/metrics", "https://receiver", "https://user@receiver/v1/metrics", "https://receiver/v1/metrics?secret=value", "https://receiver/v1/metrics?", "https://receiver/v1/metrics#data"} {
		c.MetricsEndpoint = endpoint
		if c.validMetricsExport() {
			t.Fatalf("accepted endpoint %q", endpoint)
		}
	}
	c.MetricsEndpoint = "https://receiver/v1/metrics"
	if !c.validMetricsExport() {
		t.Fatal("rejected explicit metrics receiver")
	}
	c.MetricsTimeout = 2 * c.MetricsInterval
	if c.validMetricsExport() {
		t.Fatal("accepted timeout longer than interval")
	}
}

func TestClientMetricsRequireCurrentAcceptedAndAppliedConsent(t *testing.T) {
	now := time.Now()
	cursor := state.MapCursor{IssuedAt: now, MetricsUntil: now.Add(time.Hour)}
	cursor.ClientSettings.SourceRevision = 3
	cursor.ClientSettings.MetricsPushEnabled = true
	applied := cursor
	applied.MetricsUntil = now.Add(time.Minute)
	conn := &state.ConnectionState{Generation: 4, Intent: state.IntentConnected, MapCursor: &cursor, LastAppliedMap: &applied}
	attempt := &enrollment.Attempt{AccountID: "account", NodeID: "node", Phase: enrollment.Registered}
	s := state.State{OwnerSID: "owner", ActiveProfileID: "p", Profiles: map[string]state.Profile{"p": {ID: "p", Attempt: attempt, Connection: conn}}}
	checkDenied := func(at time.Time) {
		t.Helper()
		if got, _ := metricConsent(s, at, now.Add(time.Hour)); got != (metricsScope{}) {
			t.Fatalf("unexpected consent: %+v", got)
		}
	}
	got, until := metricConsent(s, now, now.Add(time.Hour))
	if got != (metricsScope{"p", "account", "node", 4, 3}) || !until.Equal(applied.MetricsUntil) {
		t.Fatalf("consent %+v expires %v", got, until)
	}
	checkDenied(applied.MetricsUntil)
	cursor.ClientSettings.MetricsPushEnabled = false
	checkDenied(now)
	cursor.ClientSettings.MetricsPushEnabled = true
	applied.ClientSettings.SourceRevision--
	checkDenied(now)
	applied = cursor
	conn.Intent = state.IntentDisconnected
	checkDenied(now)
	conn.Intent = state.IntentConnected
	s.ActiveProfileID = "other"
	checkDenied(now)
}

func TestMetricWindowsDiscardWithdrawnAndCrossAccountSamples(t *testing.T) {
	scope := metricsScope{"profile", "account", "node", 1, 1}
	until := time.Now().Add(time.Hour)
	var batches []*metricdata.ResourceMetrics
	p := &clientMetricsPush{
		timeout: time.Second, windows: make(map[performance.Stage]metricWindow), refreshRequest: make(chan struct{}, 1),
		read: func(context.Context) (metricsScope, time.Time) { return scope, until },
		export: func(_ context.Context, data *metricdata.ResourceMetrics) error {
			batches = append(batches, data)
			return nil
		},
	}
	signals := &Signals{push: p}
	beforeConsent := signals.Start("profile", performance.Sync)
	p.refresh(t.Context(), false)
	beforeConsent(time.Second)
	if len(p.refreshRequest) != 1 {
		t.Fatal("sync did not request consent refresh")
	}
	first := scope
	pending := signals.Start("profile", performance.Connect)
	signals.Start("profile", performance.Login)(time.Second)
	scope = metricsScope{}
	p.refresh(t.Context(), true)
	scope = first
	p.refresh(t.Context(), false)
	pending(time.Second)
	signals.Start("profile", performance.Connect)(time.Second)
	scope.account = "next"
	p.refresh(t.Context(), true)
	signals.Start("other-profile", performance.Sync)(time.Second)
	signals.Start("profile", performance.Stage("other"))(time.Second)
	signals.Start("profile", performance.Sync)(2 * time.Second)
	signals.Start("profile", performance.Sync)(3 * time.Second)
	p.refresh(t.Context(), true)
	p.refresh(t.Context(), true)
	signals.Start("profile", performance.Login)(time.Second)
	until = time.Now()
	p.refresh(t.Context(), true)
	if len(batches) != 1 {
		t.Fatalf("sent %d batches", len(batches))
	}
	data := batches[0]
	if attrs := data.Resource.Attributes(); len(attrs) != 1 || attrs[0] != attribute.String("service.name", "client") {
		t.Fatalf("unexpected resource %v", attrs)
	}
	points := data.ScopeMetrics[0].Metrics[0].Data.(metricdata.Histogram[float64]).DataPoints
	if len(points) != 1 || points[0].Count != 2 || points[0].Sum != 5 || points[0].Attributes.Len() != 1 || points[0].Attributes.ToSlice()[0] != attribute.String("stage", "sync") {
		t.Fatalf("unexpected aggregates %+v", points)
	}
}
