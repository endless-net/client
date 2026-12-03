package dataplane

import (
	"context"
	"errors"

	"github.com/endless-net/client/internal/connectivity"
	ms "github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
)

func (s *WindowsSession) managedMap(ctx context.Context, m connectivity.Map) (connectivity.Map, error) {
	saved, err := s.store.Load(ctx)
	if err != nil {
		return m, err
	}
	defer clearSessionKeys(saved)
	p, ok := saved.Profiles[s.profileID]
	if !ok || saved.ActiveProfileID != s.profileID {
		return m, state.ErrStale
	}
	account, err := m.AccountSettings(false)
	if err != nil {
		return m, err
	}
	var active *ms.Assignment
	if saved.DevicePolicy != nil {
		active = saved.DevicePolicy.Active
	}
	return m.WithRestrictions(ms.Restricted(p.Preferences, active, account)), nil
}

// WithManagedSettings keeps a signed map change from racing the lock check,
// the native filter replacement or the durable preference commit.
func (s *WindowsSession) WithManagedSettings(ctx context.Context, profile string, visit func(map[ms.Key]ms.AccountValue, func(ms.Values, *ms.Assignment) error) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if profile != s.profileID && !s.stopped {
		return state.ErrStale
	}
	if s.stopped || s.engine == nil {
		return visit(nil, func(ms.Values, *ms.Assignment) error { return nil })
	}
	account, err := s.current.AccountSettings(false)
	if err != nil {
		return err
	}
	changed := false
	err = visit(account, func(local ms.Values, device *ms.Assignment) error {
		restrictions := ms.Restricted(local, device, account)
		if s.current.Restrictions() == restrictions {
			return nil
		}
		if !s.lease.Permissions().NewFlows {
			// Retire an offline flow before changing its rules. A fresh authority
			// pass or cleanup must precede confirmation of the replacement.
			return s.failUpdate(ms.ErrPending)
		}
		if err := s.refreshLocked(ctx, s.current.WithRestrictions(restrictions), true); err != nil {
			return err
		}
		changed = true
		return nil
	})
	if err != nil && changed {
		// Native success plus uncertain persistence cannot be advertised as a
		// usable session. The next generation starts from authoritative state.
		return errors.Join(err, s.failUpdate(state.ErrUncertain))
	}
	return err
}
