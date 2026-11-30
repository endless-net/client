package clientapp

import (
	"context"
	"errors"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
)

func credentialRetry(err error) bool {
	return errors.Is(err, control.ErrCredentialsUnavailable) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, state.ErrUncertain) || errors.Is(err, state.ErrStale)
}

// A deadline is anchored once per accepted credential, not moved closer to
// expiry on every poll. Restart observes the remaining lifetime afresh.
type credentialDeadline struct {
	key         string
	expires, at time.Time
}

func (d *credentialDeadline) observe(key string, expires, now time.Time) time.Time {
	if d.key != key || !d.expires.Equal(expires) || d.at.IsZero() {
		d.key, d.expires = key, expires
		d.at = expires.Add(-min(5*time.Minute, max(0, expires.Sub(now)/3)))
	}
	return d.at
}

func (d *credentialDeadline) observeSession(p state.Profile, now time.Time) (at time.Time, due bool, err error) {
	current, err := p.CurrentSession()
	if err != nil {
		return time.Time{}, false, err
	}
	expires := current.ExpiresAt
	if current.RenewalExpiresAt.Before(expires) {
		expires = current.RenewalExpiresAt
	}
	at = d.observe(current.SessionID, expires, now)
	pending := p.SessionRefresh != nil && (p.ActiveSession == nil || p.ActiveSession.RequestID != p.SessionRefresh.RequestID)
	return at, pending || !now.Before(at), nil
}
