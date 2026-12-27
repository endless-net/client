package state

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// ErrBusy means the backend could not acquire access. A write with an
// uncertain outcome must never be reported as busy.
var ErrBusy = errors.New("client state temporarily busy")

func TemporaryAccess(err error) bool {
	return (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrBusy)) &&
		!errors.Is(err, ErrCorrupt) && !errors.Is(err, ErrMissing) && !errors.Is(err, ErrUnsupportedFormat) &&
		!errors.Is(err, ErrUncertain) && !errors.Is(err, context.Canceled)
}

type workerKey struct{}

func WithWorker(ctx context.Context, component string) context.Context {
	return context.WithValue(ctx, workerKey{}, component)
}

func workerName(ctx context.Context) string {
	name, _ := ctx.Value(workerKey{}).(string)
	if name == "" {
		return "state"
	}
	return name
}

// AccessReason is safe for logs even when the underlying error contains paths.
func AccessReason(err error) string {
	switch {
	case err == nil:
		return "recovered"
	case errors.Is(err, ErrCorrupt):
		return "state_invalid_or_inaccessible"
	case errors.Is(err, ErrMissing):
		return "state_missing"
	case errors.Is(err, ErrUnsupportedFormat):
		return "unsupported_format"
	case errors.Is(err, ErrBusy):
		return "busy"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	default:
		return "other"
	}
}

// RetryScan repeats a background scan from current state after contention.
// Each attempt has its own store deadline. Never replay remote calls here.
func RetryScan(ctx context.Context, logger *slog.Logger, operation string, interval time.Duration, scan func(context.Context) error) error {
	started := time.Now()
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := scan(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && attempt == 1 {
			return nil
		}
		retry := TemporaryAccess(err) && interval > 0
		if logger != nil && (!retry || attempt&(attempt-1) == 0) {
			reason := AccessReason(err)
			level, outcome := slog.LevelError, "failure"
			if retry {
				level, outcome = slog.LevelWarn, "retry"
			} else if err == nil {
				level, outcome = slog.LevelInfo, "success"
			}
			logger.Log(ctx, level, "client.state.scan", "component", workerName(ctx), "operation", operation, "outcome", outcome, "reason", reason, "attempt", attempt, "elapsed_ms", time.Since(started).Milliseconds(), "retry_ms", interval.Milliseconds())
		}
		if !retry {
			return err
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
