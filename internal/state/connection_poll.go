package state

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/endless-net/client/internal/enrollment"
)

// ConnectionPoll holds scheduling inputs only. No private keys, bearer tokens,
// map contents or packet authority survive in this projection.
type ConnectionPoll struct {
	Profile            string
	Generation         uint64
	Intent             DesiredIntent
	AcceptedAt         time.Time
	Request            ConnectionRequest
	DirectStopPending  bool
	LoginRequest       string
	Registered, Joined bool
	Renewal            SessionSchedule
}

type SessionSchedule struct {
	ID      string
	Expires time.Time
	Pending bool
}

func (p Profile) SessionSchedule() (SessionSchedule, error) {
	current, err := p.CurrentSession()
	if err != nil {
		return SessionSchedule{}, err
	}
	expires := current.ExpiresAt
	if current.RenewalExpiresAt.Before(expires) {
		expires = current.RenewalExpiresAt
	}
	pending := p.SessionRefresh != nil && (p.ActiveSession == nil || p.ActiveSession.RequestID != p.SessionRefresh.RequestID)
	return SessionSchedule{ID: current.SessionID, Expires: expires, Pending: pending}, nil
}

type pollCache struct {
	version *ObservationVersion
	digest  [sha256.Size]byte
	view    ConnectionPoll
	lazy    *lazyConnectionOverride
}

// ObservationVersion identifies one checked, write-protected file object.
// A nil version requires a fresh read. Never reuse a caller authorization decision.
type ObservationVersion struct{ _ byte }

type observationSlot interface {
	observation() (Slot, *ObservationVersion, error)
}

func observationSource(slot Slot) (Slot, *ObservationVersion, error) {
	if versioned, ok := slot.(observationSlot); ok {
		return versioned.observation()
	}
	return slot, nil, nil
}

// LoadObservation returns nil data only when the caller's validated version
// is still current. Mutations always use the full store.
func (s *Store) LoadObservation(ctx context.Context, prior *ObservationVersion) (*State, *ObservationVersion, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var value *State
	var version *ObservationVersion
	err := s.backend.Exclusive(ctx, func(slot Slot) error {
		src, current, err := observationSource(slot)
		if err != nil {
			return err
		}
		version = current
		if current != nil && prior == current {
			return nil
		}
		saved, err := s.read(src)
		if err != nil {
			return err
		}
		value = &saved
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return value, version, nil
}

// PollConnection never caches credentials. The scheduler still samples the
// clock independently on every poll, even when the file has not changed.
func (s *Store) PollConnection(ctx context.Context) (ConnectionPoll, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var view ConnectionPoll
	err := s.backend.Exclusive(ctx, func(slot Slot) error {
		src, version, err := observationSource(slot)
		if err != nil {
			return err
		}
		if prior := s.poll; version != nil && prior != nil && prior.version == version {
			view = prior.view
			s.lazyOverride.Store(prior.lazy)
			return nil
		}
		plain, err := s.openSlot(src)
		if err != nil {
			return err
		}
		defer clear(plain)
		digest := sha256.Sum256(plain)
		if prior := s.poll; prior != nil && prior.digest == digest {
			prior.version = version
			view = prior.view
			s.lazyOverride.Store(prior.lazy)
			return nil
		}
		saved, err := s.decodeState(plain)
		if err != nil {
			return err
		}
		for _, p := range saved.Profiles {
			p.ClearPrivate()
		}
		p := saved.Profiles[saved.ActiveProfileID]
		if c := p.Connection; c != nil {
			view = ConnectionPoll{
				Profile: p.ID, Generation: c.Generation, Intent: c.Intent,
				AcceptedAt: c.AcceptedAt, DirectStopPending: c.DirectStop != nil,
				Registered: p.Attempt != nil && p.Attempt.Phase == enrollment.Registered,
				Joined:     p.JoinReceipt != nil,
			}
			if c.Request != nil {
				view.Request = *c.Request
			}
			if p.ActiveSession != nil && p.ActiveSession.Native != nil {
				view.LoginRequest = p.ActiveSession.RequestID
			}
			if view.Registered && !view.Joined && view.Intent == IntentConnected {
				view.Renewal, err = p.SessionSchedule()
				if err != nil {
					return err
				}
			}
		}
		s.poll = &pollCache{version: version, digest: digest, view: view, lazy: s.lazyOverride.Load()}
		return nil
	})
	if err != nil {
		return ConnectionPoll{}, err
	}
	return view, nil
}
