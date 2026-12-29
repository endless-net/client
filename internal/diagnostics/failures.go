// Package diagnostics carries the local service journal through worker contexts.
package diagnostics

import (
	"context"
	"errors"
	"log/slog"
	"net"

	"go.opentelemetry.io/otel/trace"
)

// Code is a fixed diagnostic identifier supplied by local validation code.
type Code string

func (c Code) Error() string { return string(c) }

type key struct{}
type Reporter struct {
	logger *slog.Logger
	code   func(error) string
}

func New(logger *slog.Logger, code func(error) string) *Reporter {
	if logger == nil {
		return nil
	}
	return &Reporter{logger: logger, code: code}
}
func (r *Reporter) Context(ctx context.Context) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, key{}, r)
}

// DetachedContext preserves only the diagnostic sink and trace IDs for a
// background receipt. Do not retain request metadata or caller credentials.
func DetachedContext(ctx context.Context) context.Context {
	r, _ := ctx.Value(key{}).(*Reporter)
	return r.Context(trace.ContextWithSpanContext(context.Background(), trace.SpanContextFromContext(ctx)))
}

// Event carries the same correlation as the operation that caused it.
// Callers supply fixed identifiers and non-sensitive counters only.
func (r *Reporter) Event(ctx context.Context, operation, outcome string, err error, fields ...any) {
	if r == nil {
		return
	}
	level := slog.LevelInfo
	attrs := []any{"operation", operation, "outcome", outcome}
	if err != nil {
		level = slog.LevelWarn
		attrs = append(attrs, "code", r.code(err))
	}
	r.log(ctx, level, "client.operation.event", append(attrs, fields...)...)
}

func (r *Reporter) log(ctx context.Context, level slog.Level, message string, fields ...any) {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		fields = append(fields, "trace_id", sc.TraceID().String(), "span_id", sc.SpanID().String())
	}
	r.logger.Log(ctx, level, message, fields...)
}

// Event uses the reporter already bound to this worker.
func Event(ctx context.Context, operation, outcome string, err error, fields ...any) {
	if ctx == nil {
		return
	}
	r, _ := ctx.Value(key{}).(*Reporter)
	r.Event(ctx, operation, outcome, err, fields...)
}

func Report(ctx context.Context, operation string, err error) {
	if err == nil || ctx == nil {
		return
	}
	r, _ := ctx.Value(key{}).(*Reporter)
	if r == nil {
		return
	}
	if ctx.Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, net.ErrClosed)) {
		r.Event(ctx, operation, "cancelled", nil, "code", r.code(err))
		return
	}
	r.log(ctx, slog.LevelWarn, "client.operation.failed", "operation", operation, "outcome", "failure", "code", r.code(err))
}
