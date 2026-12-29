package app

import (
	"context"
	"io"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/caarlos0/env/v11"
	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/diagnostics"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

type TelemetryConfig struct {
	MetricsEndpoint string        `env:"METRICS_ENDPOINT" envDefault:""`
	MetricsInterval time.Duration `env:"METRICS_INTERVAL" envDefault:"1m"`
	MetricsTimeout  time.Duration `env:"METRICS_TIMEOUT" envDefault:"5s"`

	LogLevel     string  `env:"LOG_LEVEL" envDefault:"info"`
	LogQueueSize int     `env:"LOG_QUEUE_SIZE" envDefault:"16"`
	MaxLogBytes  int     `env:"MAX_LOG_BYTES" envDefault:"2048"`
	SampleRatio  float64 `env:"SAMPLE_RATIO" envDefault:"1"`
	Export       string  `env:"TELEMETRY_EXPORT" envDefault:"disabled"`
}

// parseTelemetryConfig shares explicit defaults across Linux and Windows profiles.
// Invalid overrides are rejected without exposing their values.
func parseTelemetryConfig(environment map[string]string) (TelemetryConfig, error) {
	var c TelemetryConfig
	if environment == nil || env.ParseWithOptions(&c, env.Options{Environment: environment, Prefix: "ENDLESSNET_CLIENT_"}) != nil || c.Validate() != nil {
		return TelemetryConfig{}, ErrSignals
	}
	return c, nil
}

func (c TelemetryConfig) Validate() error {
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return ErrSignals
	}
	if c.LogQueueSize <= 0 || c.MaxLogBytes <= 0 || c.LogQueueSize > math.MaxInt/c.MaxLogBytes || math.IsNaN(c.SampleRatio) || math.IsInf(c.SampleRatio, 0) || c.SampleRatio < 0 || c.SampleRatio > 1 || !c.validMetricsExport() {
		return ErrSignals
	}
	return nil
}

// Telemetry owns local SDK providers and a bounded asynchronous JSON sink.
// Account-scoped performance export uses a separate aggregate and explicit receiver.
type Telemetry struct {
	signals   *Signals
	traces    *sdktrace.TracerProvider
	metrics   *sdkmetric.MeterProvider
	reader    *sdkmetric.ManualReader
	logs      *logQueue
	mu        sync.Mutex
	failed    bool
	closeOnce sync.Once
	closed    chan struct{}
}

func NewTelemetry(lifecycle fx.Lifecycle, c TelemetryConfig, output io.Writer, build *clientv0.BuildIdentity) (*Telemetry, error) {
	if lifecycle == nil || output == nil || build.GetVersion() == "" || build.GetCommit() == "" || c.Validate() != nil {
		return nil, ErrSignals
	}
	r := resource.NewSchemaless(attribute.String("service.name", "client"), attribute.String("service.version", build.Version), attribute.String("vcs.ref.head.revision", build.Commit))
	tp := sdktrace.NewTracerProvider(sdktrace.WithResource(r), sdktrace.WithSampler(sdktrace.TraceIDRatioBased(c.SampleRatio)))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithResource(r), sdkmetric.WithReader(reader))
	dropped, err := mp.Meter("endlessnet/client").Int64Counter("client.logs.dropped")
	if err != nil {
		_ = tp.Shutdown(context.Background())
		_ = mp.Shutdown(context.Background())
		return nil, ErrSignals
	}
	// Reserve one extra disk batch for WARN/ERROR when regular traffic
	// fills the journal. Both priorities share a single ordered FIFO.
	q := &logQueue{
		loss:   logLoss{version: build.Version, commit: build.Commit, wake: make(chan struct{}, 1)},
		output: output, queue: make(chan []byte, c.LogQueueSize), outputDone: make(chan struct{}),
		archive: make(chan []byte, max(256, c.LogQueueSize)+journalBatchSize), archiveDone: make(chan struct{}),
		done: make(chan struct{}), max: c.MaxLogBytes, dropped: dropped,
	}
	level := map[string]slog.Level{"debug": slog.LevelDebug, "info": slog.LevelInfo, "warn": slog.LevelWarn, "error": slog.LevelError}[c.LogLevel]
	newLogger := func(opts *slog.HandlerOptions) *slog.Logger {
		return diagnostics.WithBuild(slog.New(slog.NewJSONHandler(q, opts)), build.Version, build.Commit)
	}
	logger := newLogger(&slog.HandlerOptions{Level: level})
	signals, err := NewSignals(logger, tp.Tracer("endlessnet/client"), mp.Meter("endlessnet/client"))
	if err != nil {
		_ = tp.Shutdown(context.Background())
		_ = mp.Shutdown(context.Background())
		return nil, ErrSignals
	}
	signals.httpLogger = newLogger(nil).With("service", "client")
	t := &Telemetry{signals: signals, traces: tp, metrics: mp, reader: reader, logs: q, closed: make(chan struct{})}
	// Register first: other components stop before their signal sink/providers.
	lifecycle.Append(fx.Hook{OnStart: t.start, OnStop: t.stop})
	return t, nil
}

func (t *Telemetry) Signals() *Signals   { return t.signals }
func (t *Telemetry) DroppedLogs() uint64 { return t.logs.total.Load() }

func (t *Telemetry) start(ctx context.Context) error {
	if err := t.logs.start(ctx); err != nil {
		_ = t.stop(ctx)
		return ErrSignals
	}
	return nil
}

func (t *Telemetry) stop(ctx context.Context) error {
	t.closeOnce.Do(func() {
		t.logs.closeAdmission(ctx)
		go func() {
			err := t.logs.stop(ctx)
			if e := t.traces.Shutdown(ctx); e != nil {
				err = ErrSignals
			}
			if e := t.metrics.Shutdown(ctx); e != nil {
				err = ErrSignals
			}
			t.mu.Lock()
			t.failed = t.failed || err != nil
			t.mu.Unlock()
			close(t.closed)
		}()
	})
	if _, bounded := ctx.Deadline(); !bounded {
		return t.failStop()
	}
	select {
	case <-ctx.Done():
		return t.failStop()
	case <-t.closed:
		if ctx.Err() != nil {
			return t.failStop()
		}
		t.mu.Lock()
		failed := t.failed
		t.mu.Unlock()
		if failed {
			return ErrSignals
		}
		return nil
	}
}

func (t *Telemetry) failStop() error { t.mu.Lock(); t.failed = true; t.mu.Unlock(); return ErrSignals }

const journalBatchSize = 64

type logQueue struct {
	outputDone      chan struct{}
	stopDeadline    <-chan struct{}
	mu              sync.Mutex
	output          io.Writer
	queue           chan []byte
	archive         chan []byte
	archiveDone     chan struct{}
	done            chan struct{}
	max             int
	started, closed bool
	dropped         metric.Int64Counter
	total           atomic.Uint64
	journal         recentJournal
	loss            logLoss
}

func (q *logQueue) Write(data []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		q.drop("inactive")
		return len(data), nil
	}
	line := data
	if len(line) > q.max {
		line = compactLog(data, q.max)
		if line == nil {
			q.drop("too_large")
			return len(data), nil
		}
	} else {
		line = append([]byte(nil), data...)
	}
	archived := line
	if len(archived) > journalRecordBytes {
		archived = compactLog(line, journalRecordBytes)
		if archived == nil {
			q.drop("journal_too_large")
		}
	}
	if retain, priority := archivePolicy(archived); retain {
		if !priority && len(q.archive) >= cap(q.archive)-journalBatchSize {
			q.drop("journal_queue_full")
		} else {
			select {
			case q.archive <- archived:
			default:
				q.drop("journal_queue_full")
			}
		}
	}
	select {
	case q.queue <- line:
	default:
		q.drop("queue_full")
	}
	return len(data), nil // Optional diagnostics never become a domain failure.
}

func (q *logQueue) start(ctx context.Context) error {
	if _, bounded := ctx.Deadline(); !bounded || ctx.Err() != nil {
		return ErrSignals
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.started || q.closed {
		return ErrSignals
	}
	q.started = true
	go q.drainJournal()
	go q.drainOutput()
	return nil
}

func (q *logQueue) drainOutput() {
	for line := range q.queue {
		if n, err := q.output.Write(line); err != nil || n != len(line) {
			q.drop("sink_failure")
		}
	}
	close(q.outputDone)
	<-q.archiveDone
	close(q.done)
}

func (q *logQueue) drainJournal() {
	defer close(q.archiveDone)
	defer func() {
		if q.journal.close() != nil {
			q.drop("journal_failure")
		}
	}()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	maintenance := make(chan struct{}, 1)
	scheduleMaintenance := func() {
		select {
		case maintenance <- struct{}{}:
		default:
		}
	}
	scheduleMaintenance()
	for {
		// Once admission closes, drain only accepted records. Shutdown must not
		// wait for the remaining historical backlog to expire.
		work := (<-chan struct{})(maintenance)
		q.mu.Lock()
		if q.closed {
			work = nil
		}
		q.mu.Unlock()
		select {
		case <-q.loss.wake:
			q.flushLoss()
		case <-ticker.C:
			scheduleMaintenance()
		case <-work:
			more, err := q.journal.expire(time.Now())
			if err != nil {
				q.drop("journal_failure")
			} else if more {
				scheduleMaintenance()
			}
		case data, ok := <-q.archive:
			if !ok {
				// Include short writes during shutdown, but never let a stalled
				// output extend the lifecycle's deadline for the local journal.
				if q.stopDeadline != nil {
					select {
					case <-q.outputDone:
					case <-q.stopDeadline:
					}
				}
				q.flushLoss()
				return
			}
			batch := [][]byte{data}
			// Amortize disk commits over the records already waiting in the queue.
			n := min(len(q.archive), journalBatchSize-1)
			for range n {
				batch = append(batch, <-q.archive)
			}
			if err := q.journal.write(batch, time.Now()); err != nil {
				q.dropN("journal_failure", len(batch))
			} else {
				q.flushLoss()
			}
			scheduleMaintenance()
		}
	}
}

func (q *logQueue) stop(ctx context.Context) error {
	q.closeAdmission(ctx)
	q.mu.Lock()
	started := q.started
	q.mu.Unlock()
	if !started {
		return nil
	}
	if _, bounded := ctx.Deadline(); !bounded {
		return ErrSignals
	}
	select {
	case <-q.done:
		if ctx.Err() != nil {
			return ErrSignals
		}
		return nil
	case <-ctx.Done():
		return ErrSignals
	}
}

func (q *logQueue) closeAdmission(ctx context.Context) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.closed {
		q.closed = true
		if _, bounded := ctx.Deadline(); bounded {
			q.stopDeadline = ctx.Done()
		}
		close(q.queue)
		close(q.archive)
	}
}

// FXLogger deliberately ignores constructor names/arguments and raw event
// errors. Only fixed lifecycle outcomes enter the bounded application logger.
func (t *Telemetry) FXLogger() fxevent.Logger { return safeFXLogger{logger: t.signals.logger} }

type safeFXLogger struct{ logger *slog.Logger }

func (l safeFXLogger) LogEvent(event fxevent.Event) {
	phase, failed := "", false
	switch e := event.(type) {
	case *fxevent.Started:
		phase, failed = "start", e.Err != nil
	case *fxevent.Stopped:
		phase, failed = "stop", e.Err != nil
	case *fxevent.RollingBack:
		phase, failed = "rollback", true
	default:
		return
	}
	outcome, level := "success", slog.LevelInfo
	if failed {
		outcome, level = "failure", slog.LevelError
	}
	l.logger.Log(context.Background(), level, "client.fx", "component", "fx", "phase", phase, "outcome", outcome)
}
