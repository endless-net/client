// Package diagnostics carries the local service journal through worker contexts.
package diagnostics

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync"
	"time"
)

// Code is a fixed diagnostic identifier supplied by local validation code.
type Code string

func (c Code) Error() string { return string(c) }

type key struct{}
type failure struct {
	code string
	at   time.Time
}
type Reporter struct {
	logger *slog.Logger
	code   func(error) string
	mu     sync.Mutex
	last   map[string]failure
}

func New(logger *slog.Logger, code func(error) string) *Reporter {
	if logger == nil {
		return nil
	}
	return &Reporter{logger: logger, code: code, last: make(map[string]failure)}
}
func (r *Reporter) Context(ctx context.Context) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, key{}, r)
}

// Operation names are constants at call sites. Retain one entry per operation
// and emit a changed cause immediately, even within the repeat interval.
func Report(ctx context.Context, operation string, err error) {
	if err == nil || (ctx.Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, net.ErrClosed))) {
		return
	}
	r, _ := ctx.Value(key{}).(*Reporter)
	if r == nil {
		return
	}
	code := r.code(err)
	now := time.Now()
	r.mu.Lock()
	last := r.last[operation]
	emit := last.code != code || now.Sub(last.at) >= time.Minute
	if emit {
		r.last[operation] = failure{code, now}
	}
	r.mu.Unlock()
	if emit {
		r.logger.WarnContext(ctx, "client.operation.failed", "operation", operation, "outcome", "failure", "code", code)
	}
}
