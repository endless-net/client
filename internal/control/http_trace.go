package control

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type httpSpanObserverKey struct{}

// WithHTTPSpanObserver lets a caller correlate a failure with the HTTP request
// that carried it. The transport supplies the local span, never a response header.
func WithHTTPSpanObserver(ctx context.Context, observe func(trace.SpanContext)) context.Context {
	return context.WithValue(ctx, httpSpanObserverKey{}, observe)
}

func ObserveHTTPSpan(ctx context.Context) {
	observe, ok := ctx.Value(httpSpanObserverKey{}).(func(trace.SpanContext))
	if sc := trace.SpanContextFromContext(ctx); ok && sc.IsValid() {
		observe(sc)
	}
}
