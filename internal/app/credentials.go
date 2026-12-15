package app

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
		d.at = control.CredentialRefreshAt(expires, now)
	}
	return d.at
}

func (d *credentialDeadline) observeSession(session state.SessionSchedule, now time.Time) (time.Time, bool) {
	at := d.observe(session.ID, session.Expires, now)
	return at, session.Pending || !now.Before(at)
}
