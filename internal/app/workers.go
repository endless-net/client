// Package app owns the public Client's application composition. It does
// not install a service or open the installed Client's protected state.
package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/performance"
	"github.com/endless-net/client/internal/state"

	"go.uber.org/fx"
)

var ErrWorkers = errors.New("client mandatory worker failed")
var ErrLifecycle = errors.New("invalid client worker lifecycle")

// workerShutdown carries the original Fx OnStop bound through cancellation.
// An unexpected worker failure never grants this cleanup budget.
type workerShutdown struct{ deadline time.Time }

func (*workerShutdown) Error() string { return "client workers stopping" }
func (*workerShutdown) Unwrap() error { return context.Canceled }

// Workers binds enrollment, connection reconciliation and local IPC to one Fx
// lifetime. Resource acquisition and IPC self-bootstrap belong to earlier
// application hooks; Healthy alone is not application readiness.
type Workers struct {
	mu                          sync.Mutex
	ipc, enrollment, connection func(context.Context) error
	sessionLogin                func(context.Context) error
	fileReceipts                func(context.Context) error
	fileTransfers               func(context.Context) error
	shutdown                    fx.Shutdowner
	signals                     *Signals
	cancel                      context.CancelCauseFunc
	done                        chan struct{}
	used, running, stopping     bool
	failed                      bool
	failedComponent             string
	onFailure                   func(string, error)
}

// NewWorkers starts nothing and copies no private application implementation.
// All configured loops are mandatory and must return on context cancellation. Fx must be
// configured with explicit startup/stop budgets by the complete application.
func NewWorkers(lifecycle fx.Lifecycle, shutdown fx.Shutdowner, signals *Signals, ipc, enrollment, connection func(context.Context) error, sessionLogin ...func(context.Context) error) (*Workers, error) {
	if len(sessionLogin) > 1 || len(sessionLogin) == 1 && sessionLogin[0] == nil {
		return nil, ErrLifecycle
	}
	if lifecycle == nil || shutdown == nil || !signals.valid() || ipc == nil || enrollment == nil || connection == nil {
		return nil, ErrLifecycle
	}
	w := &Workers{ipc: ipc, enrollment: enrollment, connection: connection, shutdown: shutdown, signals: signals}
	if len(sessionLogin) == 1 {
		w.sessionLogin = sessionLogin[0]
	}
	lifecycle.Append(signals.hook("workers", w.start, w.stop))
	return w, nil
}

func (w *Workers) firstFailedComponent() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.failedComponent
}

func (w *Workers) start(ctx context.Context) error {
	if _, bounded := ctx.Deadline(); !bounded || ctx.Err() != nil {
		return ErrLifecycle
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.used || w.stopping {
		return ErrLifecycle
	}
	w.used, w.running = true, true
	runCtx, cancel := context.WithCancelCause(performance.WithRecorder(diagnostics.New(w.signals.logger, operationFailureCode).Context(context.Background()), w.signals))
	w.cancel, w.done = cancel, make(chan struct{})
	var joined sync.WaitGroup
	type workerLoop struct {
		component string
		run       func(context.Context) error
	}
	loops := []workerLoop{{"ipc", w.ipc}, {"enrollment", w.enrollment}, {"connection", w.connection}}
	if w.sessionLogin != nil {
		loops = append(loops, workerLoop{"session_login", w.sessionLogin})
	}
	if w.fileReceipts != nil {
		loops = append(loops, workerLoop{"file_receipts", w.fileReceipts})
	}
	if w.fileTransfers != nil {
		loops = append(loops, workerLoop{"file_transfers", w.fileTransfers})
	}
	joined.Add(len(loops))
	for _, worker := range loops {
		go func() {
			defer joined.Done()
			_ = w.signals.observe(runCtx, worker.component, "run", func(ctx context.Context) error {
				err := worker.run(state.WithWorker(ctx, worker.component))
				w.mu.Lock()
				unexpected := !w.stopping && !w.failed
				// A joined cancellation/cleanup error still means failed teardown.
				// Only a plain cancellation is a successful cancelled loop.
				cleanupFailed := w.stopping && err != nil && err != context.Canceled
				if cleanupFailed {
					w.failed = true
				}
				if unexpected {
					w.failedComponent = worker.component
					w.failed = true
					w.cancel(ErrWorkers)
				}
				w.mu.Unlock()
				if unexpected {
					// Health/cancellation/shutdown must precede telemetry delivery.
					// Only one worker may call Fx's concurrency-unsafe ExitCode.
					shutdownErr := w.shutdown.Shutdown(fx.ExitCode(1))
					w.signals.logger.ErrorContext(ctx, "client.worker.stopped_unexpectedly", "component", worker.component, "code", operationFailureCode(err))
					diagnostics.Report(ctx, "worker.request_shutdown", shutdownErr)
					if w.onFailure != nil {
						w.onFailure(worker.component, err)
					}
					return ErrWorkers
				}
				if cleanupFailed {
					w.signals.logger.ErrorContext(ctx, "client.worker.cleanup_failed", "component", worker.component, "code", operationFailureCode(err))
					return ErrWorkers
				}
				return ctx.Err()
			})
		}()
	}
	go func() { joined.Wait(); close(w.done) }()
	return nil
}

func (w *Workers) stop(ctx context.Context) error {
	w.mu.Lock()
	w.stopping = true
	if w.cancel == nil {
		w.mu.Unlock()
		return nil
	}
	deadline, bounded := ctx.Deadline()
	cause := context.Canceled
	if bounded {
		cause = &workerShutdown{deadline: deadline}
	}
	w.cancel(cause)
	done := w.done
	w.mu.Unlock()
	if !bounded {
		return ErrLifecycle
	}
	select {
	case <-ctx.Done():
		return ErrLifecycle
	case <-done:
		if ctx.Err() != nil {
			return ErrLifecycle
		}
		w.mu.Lock()
		defer w.mu.Unlock()
		w.running = false
		if w.failed {
			return ErrWorkers
		}
		return nil
	}
}
