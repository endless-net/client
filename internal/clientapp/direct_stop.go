package clientapp

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
)

// Mutate only the observation loaded for the active registration. On revision
// contention the caller reloads the profile, including any newer observation.
func changeDirectStop(ctx context.Context, store *state.Store, profile string, old, next *state.DirectStopReadback) error {
	for ctx.Err() == nil {
		s, err := store.Load(ctx)
		if err != nil {
			return err
		}
		p := s.Profiles[profile]
		clearConnectionKeys(s)
		if s.ActiveProfileID != profile || p.Connection == nil {
			return state.ErrStale
		}
		current := p.Connection.DirectStop
		if next != nil && current != nil && *next == *current || next == nil && current == nil {
			return nil
		}
		if current == nil && old != nil || current != nil && (old == nil || *old != *current) {
			return state.ErrStale
		}
		if next != nil && (!next.Matches(p) || next.Generation != p.Connection.Generation) {
			return state.ErrStale
		}
		err = store.Update(ctx, s.Revision, func(value *state.State) error {
			value.Profiles[profile].Connection.DirectStop = next
			return nil
		})
		if !errors.Is(err, state.ErrStale) && !errors.Is(err, state.ErrUncertain) {
			return err
		}
	}
	return ctx.Err()
}

type directStopDelivery struct {
	store     *state.Store
	transport *connectivity.Transport
	verifier  connectivity.VerifierConfig
	logger    *slog.Logger
}

func (d directStopDelivery) deliver(ctx context.Context) {
	s, err := d.store.Load(ctx)
	if err != nil {
		logOperationFailure(ctx, d.logger, "direct_stop.load", err)
		return
	}
	defer clearConnectionKeys(s)
	p := s.Profiles[s.ActiveProfileID]
	if p.Connection == nil || p.Connection.DirectStop == nil {
		return
	}
	pending := p.Connection.DirectStop
	if !pending.Matches(p) {
		return
	}
	if err := d.transport.ReportStoppedDirectPaths(ctx, p, d.verifier, pending); err != nil {
		logOperationFailure(ctx, d.logger, "direct_stop.report", err)
		return
	}
	if err := changeDirectStop(ctx, d.store, p.ID, pending, nil); err != nil {
		logOperationFailure(ctx, d.logger, "direct_stop.clear", err)
	}
}

func (w *ConnectionWorker) deliverDirectStops(ctx context.Context, wake <-chan struct{}) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-wake:
		}
		call, cancel := context.WithTimeout(ctx, w.config.CleanupTimeout)
		w.config.DeliverDirectStops(call)
		cancel()
		timer := time.NewTimer(max(time.Second, w.config.PollInterval))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
