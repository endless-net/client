package app

import (
	"context"
	"errors"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
)

// Session maintenance has the lifetime of the desired profile/generation
// independently of the tunnel owner. It never obtains packet authority or starts cleanup.
type sessionMaintenance struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

func (m *sessionMaintenance) stop(ctx context.Context) error {
	if m == nil {
		return nil
	}
	m.cancel()
	select {
	case <-m.done:
		return nil
	default:
	}
	select {
	case <-m.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *ConnectionWorker) startSessionMaintenance(ctx context.Context, target connectionTarget, previous *sessionMaintenance) *sessionMaintenance {
	if w.config.RefreshSession == nil || previous != nil && previous.ctx.Err() == nil {
		return previous
	}
	ctx, cancel := context.WithCancel(ctx)
	m := &sessionMaintenance{ctx: ctx, cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(m.done)
		// A successor must still join its predecessor if its own generation is
		// superseded before the predecessor finishes its canceled request.
		if previous != nil {
			<-previous.done
		}
		if ctx.Err() == nil {
			err := w.maintainSession(ctx, target)
			if !errors.Is(err, context.Canceled) {
				diagnostics.Report(ctx, "session.maintenance", err)
			}
			if w.config.Logger != nil && errors.Is(err, context.Canceled) {
				w.config.Logger.InfoContext(ctx, "client.session.maintenance_stopped", "generation", target.generation, "outcome", "cancelled")
			}
		}
	}()
	return m
}

func (w *ConnectionWorker) maintainSession(ctx context.Context, target connectionTarget) error {
	var schedule credentialDeadline
	var rejectedSession string
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
		delay, err := w.maintainSessionOnce(ctx, target, &schedule, &rejectedSession)
		if err != nil {
			if !credentialRetry(err) {
				return err
			}
			delay = w.config.SessionRetryInterval
			if w.config.Logger != nil {
				w.config.Logger.WarnContext(ctx, "client.session.retry", "generation", target.generation, "retry_ms", delay.Milliseconds(), "code", operationFailureCode(err))
			}
		}
		timer.Reset(delay)
	}
}

func (w *ConnectionWorker) maintainSessionOnce(ctx context.Context, target connectionTarget, schedule *credentialDeadline, rejected *string) (time.Duration, error) {
	read, cancel := context.WithTimeout(ctx, w.config.ReadTimeout)
	value, err := w.store.PollConnection(read)
	cancel()
	if err != nil {
		return 0, err
	}
	if value.Profile != target.profile || !value.Registered || value.Generation != target.generation || value.Intent != state.IntentConnected {
		return 0, context.Canceled
	}
	sample, err := w.config.Clock.Sample()
	if err != nil || sample.Epoch != w.config.RuntimeID {
		return 0, connectivity.ErrClock
	}
	if value.Joined {
		return w.config.PollInterval, nil
	}
	at, due := schedule.observeSession(value.Renewal, sample.Wall)
	if *rejected != "" && *rejected == schedule.key {
		return w.config.PollInterval, nil
	}
	if !due {
		return min(w.config.PollInterval, at.Sub(sample.Wall)), nil
	}
	call, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	steps := diagnostics.Start(call, "session.refresh", "renew", "generation", target.generation)
	err = w.config.RefreshSession(call, target.profile, target.generation)
	steps.End(err)
	if errors.Is(err, control.ErrCredentialsLogin) {
		if w.config.Logger != nil {
			w.config.Logger.WarnContext(ctx, "client.session.login_required", "generation", target.generation)
		}
		*rejected = schedule.key
		return w.config.PollInterval, nil
	}
	return 0, err
}
