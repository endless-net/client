package diagnostics

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// Steps records the boundaries of one sequential operation. Call sites supply
// fixed stage names and redacted identifiers, never request bodies or errors.
type Steps struct {
	ctx      context.Context
	reporter *Reporter
	logger   *slog.Logger
	Stage    string
	started  time.Time
}

func StartProbe(ctx context.Context, generation uint64) *Steps {
	return Start(ctx, "connection.probe", "preflight", "generation", generation)
}

func Start(ctx context.Context, operation, stage string, fields ...any) *Steps {
	s := &Steps{ctx: ctx}
	if ctx != nil {
		s.reporter, _ = ctx.Value(key{}).(*Reporter)
		if s.reporter != nil {
			s.logger = s.reporter.logger.With("operation", operation).With(fields...)
			if span := trace.SpanContextFromContext(ctx); span.IsValid() {
				s.logger = s.logger.With("trace_id", span.TraceID().String(), "span_id", span.SpanID().String())
			}
		}
	}
	s.Next(stage)
	return s
}
func (s *Steps) Next(stage string) {
	if s.Stage != "" {
		s.End(nil)
	}
	s.Stage = stage
	if s.logger != nil {
		s.started = time.Now()
		s.logger.InfoContext(s.ctx, "client.operation.step", "stage", stage, "outcome", "started")
	}
}
func (s *Steps) End(err error) {
	if s.logger == nil || s.Stage == "" {
		return
	}
	fields := []any{"stage", s.Stage, "elapsed_ms", time.Since(s.started).Milliseconds()}
	if err == nil {
		s.logger.InfoContext(s.ctx, "client.operation.step", append(fields, "outcome", "success")...)
	} else {
		outcome := "failed"
		if errors.Is(err, context.Canceled) {
			outcome = "cancelled"
		}
		s.logger.WarnContext(s.ctx, "client.operation.step", append(fields, "outcome", outcome, "code", s.reporter.code(err))...)
	}
	s.Stage = ""
}
