package app

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/performance"
	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/client/internal/underlay"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/sdk/instrumentation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.uber.org/fx"
)

func (c TelemetryConfig) validMetricsExport() bool {
	if c.Export == "disabled" {
		return true
	}
	u, err := url.Parse(c.MetricsEndpoint)
	return c.Export == "otlp-metrics" && err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Path != "" && !u.ForceQuery && u.RawQuery == "" && u.Fragment == "" && c.MetricsInterval > 0 && c.MetricsTimeout > 0 && c.MetricsTimeout <= c.MetricsInterval
}

type metricsScope struct {
	profile, account, node string
	generation, revision   uint64
}
type metricWindow struct {
	start   time.Time
	count   uint64
	seconds float64
}
type clientMetricsPush struct {
	logger         *slog.Logger
	mu             sync.Mutex
	scope          metricsScope
	epoch          uint64
	refreshRequest chan struct{}
	live           struct {
		ctx        context.Context
		profile    string
		generation uint64
		cursor     state.MapCursor
		until      time.Time
	}
	until             time.Time
	windows           map[performance.Stage]metricWindow
	read              func(context.Context) (metricsScope, time.Time)
	export            func(context.Context, *metricdata.ResourceMetrics) error
	interval, timeout time.Duration
}

func metricConsent(s state.State, now, heartbeatEnd time.Time) (metricsScope, time.Time) {
	p := s.Profiles[s.ActiveProfileID]
	a, c := p.Attempt, p.Connection
	if p.ID == "" || s.OwnerSID == "" || a == nil || a.Phase != enrollment.Registered || a.Uncertain || c == nil || c.Intent != state.IntentConnected || c.MapCursor == nil || c.LastAppliedMap == nil {
		return metricsScope{}, time.Time{}
	}
	cursor := c.MapCursor
	applied := c.LastAppliedMap
	settings := cursor.ClientSettings
	if a.AccountID == "" || a.NodeID == "" || settings.SourceRevision == 0 || !settings.MetricsPushEnabled || applied.ClientSettings != settings || !now.Before(heartbeatEnd) || !cursor.MetricsUntil.IsZero() && !now.Before(cursor.MetricsUntil) || !applied.MetricsUntil.IsZero() && !now.Before(applied.MetricsUntil) || now.Before(cursor.IssuedAt) {
		return metricsScope{}, time.Time{}
	}
	until := heartbeatEnd
	for _, end := range []time.Time{cursor.MetricsUntil, applied.MetricsUntil} {
		if !end.IsZero() && end.Before(until) {
			until = end
		}
	}
	return metricsScope{p.ID, a.AccountID, a.NodeID, c.Generation, settings.SourceRevision}, until
}

func (s *Signals) observeMetricsConsent(ctx context.Context, profile string, generation uint64, cursor state.MapCursor, until time.Time) {
	if s == nil || s.push == nil {
		return
	}
	p := s.push
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live.ctx, p.live.profile, p.live.generation, p.live.cursor, p.live.until = ctx, profile, generation, cursor, until
	if !cursor.ClientSettings.MetricsPushEnabled || p.scope.profile != profile || p.scope.generation != generation || p.scope.revision != cursor.ClientSettings.SourceRevision {
		clear(p.windows)
		p.scope = metricsScope{}
		p.epoch++
	}
}

func (s *Signals) Start(profile string, stage performance.Stage) func(time.Duration) {
	switch stage {
	case performance.Connect, performance.Sync, performance.Login:
	default:
		return func(time.Duration) {}
	}
	var scope metricsScope
	var epoch uint64
	if p := s.push; p != nil {
		p.mu.Lock()
		if p.scope.profile == profile && time.Now().Before(p.until) {
			scope = p.scope
			epoch = p.epoch
		}
		p.mu.Unlock()
	}
	return func(elapsed time.Duration) {
		if stage == performance.Sync && s.push != nil {
			select {
			case s.push.refreshRequest <- struct{}{}:
			default:
			}
		}
		if elapsed < 0 {
			return
		}
		if s.performanceDuration != nil {
			s.performanceDuration.Record(context.Background(), elapsed.Seconds(), metric.WithAttributes(attribute.String("stage", string(stage))))
		}
		if scope.profile == "" {
			return
		}
		p := s.push
		p.mu.Lock()
		defer p.mu.Unlock()
		now := time.Now()
		if p.scope != scope || p.epoch != epoch || !now.Before(p.until) {
			return
		}
		w := p.windows[stage]
		if w.count == 0 {
			w.start = now.Add(-elapsed)
		}
		w.count++
		w.seconds += elapsed.Seconds()
		p.windows[stage] = w
	}
}

func (p *clientMetricsPush) refresh(ctx context.Context, flush bool) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	scope, until := p.read(ctx)
	now := time.Now()
	p.mu.Lock()
	if !now.Before(until) || ctx.Err() != nil {
		scope = metricsScope{}
	}
	if p.scope != scope || !now.Before(p.until) {
		clear(p.windows)
		p.epoch++
	}
	p.scope, p.until = scope, until
	var points []metricdata.HistogramDataPoint[float64]
	if flush && scope.profile != "" {
		for _, stage := range []performance.Stage{performance.Connect, performance.Sync, performance.Login} {
			w := p.windows[stage]
			if w.count == 0 {
				continue
			}
			points = append(points, metricdata.HistogramDataPoint[float64]{Attributes: attribute.NewSet(attribute.String("stage", string(stage))), StartTime: w.start, Time: now, Count: w.count, Sum: w.seconds, BucketCounts: []uint64{w.count}})
		}
		clear(p.windows)
	}
	p.mu.Unlock()
	if len(points) == 0 {
		return
	}
	// A deployment can receive only these aggregates. Local IPC, logs, traces,
	// peer addresses, account identifiers and credentials never enter the payload.
	data := metricdata.ResourceMetrics{Resource: resource.NewSchemaless(attribute.String("service.name", "client")), ScopeMetrics: []metricdata.ScopeMetrics{{Scope: instrumentation.Scope{Name: "endlessnet/client"}, Metrics: []metricdata.Metrics{{Name: "client.performance.duration", Unit: "s", Data: metricdata.Histogram[float64]{Temporality: metricdata.DeltaTemporality, DataPoints: points}}}}}}
	send, stop := context.WithDeadline(ctx, until)
	defer stop()
	if send.Err() == nil {
		if err := p.export(send, &data); err != nil {
			logOperationFailure(send, p.logger, "metrics.export", err)
		}
	}
}

// Preserve the receiver status as a typed error before the exporter flattens
// the status, URL and response body into an opaque diagnostic string.
type metricsHTTPStatus int

func (s metricsHTTPStatus) Error() string { return "http_" + strconv.Itoa(int(s)) }

type metricsTransport struct{ http.RoundTripper }

func (t metricsTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	response, err := t.RoundTripper.RoundTrip(r)
	if err == nil && (response.StatusCode < 200 || response.StatusCode >= 300) {
		_ = response.Body.Close()
		return nil, metricsHTTPStatus(response.StatusCode)
	}
	return response, err
}

func newClientMetricsExporter(ctx context.Context, c TelemetryConfig, httpClient *http.Client) (sdkmetric.Exporter, error) {
	return otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpointURL(c.MetricsEndpoint),
		otlpmetrichttp.WithHTTPClient(httpClient),
		otlpmetrichttp.WithHeaders(map[string]string{}),
		otlpmetrichttp.WithTimeout(c.MetricsTimeout),
		otlpmetrichttp.WithRetry(otlpmetrichttp.RetryConfig{Enabled: false}),
	)
}

func (t *Telemetry) bindClientMetrics(lc fx.Lifecycle, c TelemetryConfig, store *state.Store) error {
	if c.Export == "disabled" {
		return nil
	}
	if !c.validMetricsExport() || store == nil {
		return ErrSignals
	}
	transport := &http.Transport{DialContext: underlay.Dialer(c.MetricsTimeout).DialContext, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13}, ResponseHeaderTimeout: c.MetricsTimeout, MaxConnsPerHost: 1}
	httpClient := &http.Client{Transport: metricsTransport{&observedHTTP{base: transport, signals: t.signals, metricsExport: true}}, Timeout: c.MetricsTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var exporter sdkmetric.Exporter
	p := &clientMetricsPush{logger: t.signals.logger, interval: c.MetricsInterval, timeout: c.MetricsTimeout, windows: make(map[performance.Stage]metricWindow), refreshRequest: make(chan struct{}, 1)}
	reporter := diagnostics.New(t.signals.logger, operationFailureCode)
	p.read = func(ctx context.Context) (metricsScope, time.Time) {
		s, err := store.Load(ctx)
		defer clearConnectionStateKeys(s)
		if err != nil {
			diagnostics.Report(reporter.Context(ctx), "metrics.read_consent", err)
			return metricsScope{}, time.Time{}
		}
		p.mu.Lock()
		live := p.live
		p.mu.Unlock()
		profile := s.Profiles[s.ActiveProfileID]
		if live.ctx == nil || live.ctx.Err() != nil || live.profile != profile.ID || profile.Connection == nil || profile.Connection.Generation != live.generation || profile.Connection.MapCursor == nil || live.cursor.PayloadHash != profile.Connection.MapCursor.PayloadHash {
			return metricsScope{}, time.Time{}
		}
		return metricConsent(s, time.Now(), live.until)
	}
	p.export = func(ctx context.Context, data *metricdata.ResourceMetrics) error { return exporter.Export(ctx, data) }
	t.signals.push = p
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error {
		var err error
		exporter, err = newClientMetricsExporter(ctx, c, httpClient)
		if err != nil {
			return ErrSignals
		}
		var run context.Context
		run, cancel = context.WithCancel(context.Background())
		go func() {
			defer close(done)
			p.refresh(run, false)
			tick := time.NewTicker(p.interval)
			defer tick.Stop()
			for {
				select {
				case <-run.Done():
					return
				case <-tick.C:
					p.refresh(run, true)
				case <-p.refreshRequest:
					p.refresh(run, false)
				}
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error {
		cancel()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
		}
		transport.CloseIdleConnections()
		return exporter.Shutdown(ctx)
	}})
	return nil
}
