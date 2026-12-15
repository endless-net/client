package app

import (
	"testing"
	"time"

	"github.com/endless-net/client/internal/state"
)

func TestCredentialScheduleAnchorsEarlyDeadlinesAcrossLifetimes(t *testing.T) {
	for _, ttl := range []time.Duration{time.Hour, 60 * time.Millisecond} {
		t.Run(ttl.String(), func(t *testing.T) {
			now := time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
			p := state.Profile{Secrets: state.RemoteSecrets{SessionID: "first", SessionExpiresAt: now.Add(ttl), RenewalExpiresAt: now.Add(24 * time.Hour)}}
			var schedule credentialDeadline
			observe := func(p state.Profile, now time.Time) (time.Time, bool, error) {
				session, err := p.SessionSchedule()
				if err != nil {
					return time.Time{}, false, err
				}
				at, due := schedule.observeSession(session, now)
				return at, due, nil
			}
			want := now.Add(ttl - min(5*time.Minute, ttl/3))
			at, due, err := observe(p, now)
			if err != nil || !at.Equal(want) || due {
				t.Fatal("premature renewal", err)
			}
			for _, observed := range []time.Time{now, want.Add(-time.Nanosecond)} {
				at, due, err = observe(p, observed)
				if err != nil || !at.Equal(want) || due {
					t.Fatal("poll shifted the renewal deadline", at, err)
				}
			}
			at, due, err = observe(p, want)
			if err != nil || !due || !want.Before(p.Secrets.SessionExpiresAt) {
				t.Fatal("not due before expiry", at, err)
			}
			// A newly admitted credential gets a new schedule, without a state migration.
			p.Secrets.SessionID = "rotated"
			p.Secrets.SessionExpiresAt = want.Add(ttl)
			at, due, err = observe(p, want)
			if err != nil || due || !at.After(want) {
				t.Fatal("new credential renewed in a loop", at, err)
			}
		})
	}
}
