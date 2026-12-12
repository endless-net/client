package control

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type RegistrationExecutorConfig struct {
	MaxCommitRetries           int
	RetryInterval, WriteBudget time.Duration
	Now                        func() time.Time
}

func (c *RegistrationExecutorConfig) validateAndDefault() bool {
	if c.MaxCommitRetries <= 0 || c.RetryInterval <= 0 || c.RetryInterval > 30*time.Second || c.WriteBudget <= 0 || c.WriteBudget > 30*time.Second {
		return false
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	return true
}

type RegistrationExecutor struct {
	run    sync.Mutex
	store  *state.Store
	remote *Registration
	config RegistrationExecutorConfig
}

func NewRegistrationExecutor(store *state.Store, remote *Registration, config RegistrationExecutorConfig) (*RegistrationExecutor, error) {
	if store == nil || remote == nil || !config.validateAndDefault() {
		return nil, ErrRegistrationProtocol
	}
	return &RegistrationExecutor{store: store, remote: remote, config: config}, nil
}

// Reconcile performs at most one direct registration call. It persists the exact
// request and send marker together before dispatch; restart reuses those bytes.
// It never switches to an approval operation or generates an ID/key/session.
func (e *RegistrationExecutor) Reconcile(ctx context.Context, id, attempt string) (time.Time, error) {
	if !e.run.TryLock() {
		return time.Time{}, state.ErrStale
	}
	defer e.run.Unlock()
	s, err := e.store.Load(ctx)
	if err != nil {
		return time.Time{}, err
	}
	p, ok := s.Profiles[id]
	if !ok || p.Attempt == nil || p.Attempt.AttemptID != attempt {
		return time.Time{}, nil
	}
	now := e.config.Now()
	a := *p.Attempt
	if p.RemoteInFlight && !a.Uncertain {
		a, err = a.RecoverLostCall(p.InFlightAt, now)
		if err == nil {
			a, err = boundRegistrationRecovery(p, a, now)
		}
	} else {
		a, err = a.Observe(now)
	}
	if err != nil {
		return time.Time{}, err
	}
	p.Attempt = &a
	if a != *s.Profiles[id].Attempt {
		if err = e.store.Update(ctx, s.Revision, func(s *state.State) error { s.Profiles[id] = p; return nil }); err != nil {
			return time.Time{}, err
		}
		s.Revision++
	}
	if a.Phase != enrollment.Registering || p.Trust.KeyID == "" || enrollmentFailureStopsCalls(p.Registration.BlockedReason) {
		return time.Time{}, nil
	}
	if p.JoinTokenDigest == "" && !now.Before(p.Secrets.SessionExpiresAt) {
		// A retry never refreshes the authority of the original request.
		return time.Time{}, nil
	}
	if now.Before(p.Registration.NextCallAt) {
		return p.Registration.NextCallAt, nil
	}
	original, err := PrepareRegistration(p)
	if err != nil {
		return time.Time{}, err
	}
	if len(original) > e.remote.config.MaxRequestBytes {
		return time.Time{}, ErrRegistrationProtocol
	}
	if p.Secrets.RegistrationRequest != "" && !bytes.Equal(original, []byte(p.Secrets.RegistrationRequest)) {
		return time.Time{}, ErrRegistrationProtocol
	}
	p.Secrets.RegistrationRequest = string(original)
	if !p.RemoteInFlight {
		p.RemoteInFlight = true
		p.InFlightAt = now
	}
	if err = e.store.Update(ctx, s.Revision, func(s *state.State) error { s.Profiles[id] = p; return nil }); err != nil {
		return time.Time{}, err
	}
	result, callErr := e.remote.Register(ctx, p, original)
	// A cancelled network context does not discard a potentially committed call.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), e.config.WriteBudget)
	defer cancel()
	for range e.config.MaxCommitRetries {
		current, err := e.store.Load(saveCtx)
		if err != nil {
			return time.Time{}, err
		}
		latest, ok := current.Profiles[id]
		if !ok || latest.Attempt == nil || latest.Attempt.Binding != p.Attempt.Binding || latest.Secrets.RegistrationID != p.Secrets.RegistrationID || latest.Secrets.RegistrationRequest != p.Secrets.RegistrationRequest || latest.Attempt.AccountID != p.Attempt.AccountID || latest.Attempt.NetworkID != p.Attempt.NetworkID {
			return time.Time{}, state.ErrStale
		}
		if latest.Trust.KeyID != p.Trust.KeyID || latest.Trust.AnnouncementID != p.Trust.AnnouncementID || !bytes.Equal(latest.Trust.Bundle, p.Trust.Bundle) {
			return time.Time{}, state.ErrStale
		}
		next, err := e.apply(latest, result, callErr)
		if err != nil {
			return time.Time{}, err
		}
		err = e.store.Update(saveCtx, current.Revision, func(s *state.State) error { s.Profiles[id] = next; return nil })
		if errors.Is(err, state.ErrStale) {
			continue
		}
		if err != nil {
			return time.Time{}, err
		}
		if next.Attempt.Phase != enrollment.Registering || enrollmentFailureStopsCalls(next.Registration.BlockedReason) {
			return time.Time{}, nil
		}
		return next.Registration.NextCallAt, nil
	}
	return time.Time{}, state.ErrStale
}

// Only shorten a newly opened window. A persisted recovery deadline is immutable.
func boundRegistrationRecovery(p state.Profile, a enrollment.Attempt, now time.Time) (enrollment.Attempt, error) {
	end := p.Secrets.SessionExpiresAt
	if p.JoinTokenDigest == "" && p.Attempt.RecoveryUntil.IsZero() && a.Phase == enrollment.Registering && a.Uncertain && end.After(a.CreatedAt) && end.Before(a.RecoveryUntil) {
		a.RecoveryUntil = end
		return a.Observe(now)
	}
	return a, nil
}

func (e *RegistrationExecutor) apply(p state.Profile, result RegisteredResult, callErr error) (state.Profile, error) {
	now := e.config.Now()
	a, err := p.Attempt.Observe(now)
	if err != nil {
		return p, err
	}
	if p.JoinTokenDigest != "" && coordinator.IsDeviceQuotaExhausted(callErr) {
		denied, err := a.Reject(now)
		if err != nil {
			return p, err
		}
		if denied.Phase != enrollment.Denied {
			return p, state.ErrStale
		}
		p.Attempt = &denied
		p.Secrets.RegistrationRequest = ""
		p.RemoteInFlight = false
		p.InFlightAt = time.Time{}
		p.Registration = state.RegistrationProgress{BlockedReason: state.QuotaDeniedReason}
		return p, nil
	}
	if callErr != nil {
		reason, rejected := enrollmentFailureReason(callErr)
		if rejected {
			// A rejection here cannot settle an earlier invocation's outcome.
			if !a.Uncertain {
				p.RemoteInFlight = false
				p.InFlightAt = time.Time{}
			}
		} else {
			if a.Phase == enrollment.Registering {
				a, err = a.MarkUncertain(now)
				if err == nil {
					a, err = boundRegistrationRecovery(p, a, now)
				}
			} else {
				a, err = a.RecoverLostCall(p.InFlightAt, now)
			}
			if err != nil {
				return p, err
			}
			if errors.Is(callErr, ErrRegistrationProtocol) {
				reason = "invalid_response"
			}
		}
		if reason != "" {
			p.Registration.BlockedReason = "client.registration." + reason
		} else {
			p.Registration.BlockedReason = ""
		}
		p.Attempt = &a
		interval := e.config.RetryInterval
		if a.Uncertain && !p.InFlightAt.IsZero() && now.Sub(p.InFlightAt) >= enrollment.RecoveryTTL {
			interval = max(interval, 30*time.Second)
		}
		p.Registration.NextCallAt = registrationNextCall(a, now.Add(interval))
		return p, nil
	}
	if result.AccountID != a.AccountID || result.NetworkID != a.NetworkID || result.NodeID == "" || result.response == nil || result.response.MapSignature == nil {
		return p, ErrRegistrationProtocol
	}
	// A fresh verified result is the only path to Registered. The projection
	// remains disconnected; no map or OS network effect is applied here.
	a, err = a.ResolveCommittedRegistration(result.NodeID, now)
	if err != nil {
		return p, err
	}
	p.Attempt = &a
	if p.JoinTokenDigest != "" {
		identity, err := p.RegistrationIdentity(len(p.Secrets.RegistrationRequest))
		if err != nil {
			return p, err
		}
		p.JoinReceipt = &identity
		p.Secrets.RegistrationRequest = ""
	}
	p.RemoteInFlight = false
	p.InFlightAt = time.Time{}
	p.Registration = state.RegistrationProgress{}
	return p, nil
}

func registrationNextCall(a enrollment.Attempt, due time.Time) time.Time {
	for _, deadline := range []time.Time{a.Deadline, a.RecoveryUntil} {
		if !deadline.IsZero() && deadline.Before(due) {
			due = deadline
		}
	}
	return due
}
