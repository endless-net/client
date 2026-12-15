package state

import (
	"context"
	"maps"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/managedsettings"
)

type listReadKey struct{}

// A store-local projection of a validated, pinned file. Never cache the
// caller or the outcome of comparing its SID with OwnerSID.
type listSnapshot struct {
	version *ObservationVersion
	view    State
}

// WithListRead is only for ListPeers and non-refreshing ListManagedSettings.
func WithListRead(ctx context.Context) context.Context {
	return context.WithValue(ctx, listReadKey{}, true)
}

func (s *Store) Owner(ctx context.Context) (string, error) {
	saved, err := s.loadList(ctx, true)
	return saved.OwnerSID, err
}

// LoadListView is limited to ListPeers and ListManagedSettings. It does not
// supply a state suitable for an update or a credential-dependent operation.
func (s *Store) LoadListView(ctx context.Context) (State, error) {
	return s.loadList(ctx, false)
}

func (s *Store) loadList(ctx context.Context, authorize bool) (State, error) {
	enabled, _ := ctx.Value(listReadKey{}).(bool)
	if !enabled {
		saved, err := s.Load(ctx)
		if authorize {
			for _, p := range saved.Profiles {
				p.ClearPrivate()
			}
		}
		return saved, err
	}
	// Recheck the protected object even between interceptor and handler.
	// Look up and populate under the same lock so concurrent cold reads
	// decrypt the new file only once.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var view State
	err := s.backend.Exclusive(ctx, func(slot Slot) error {
		src, version, err := observationSource(slot)
		if err != nil {
			return err
		}
		if version != nil && s.list != nil && s.list.version == version {
			view = s.list.view
			return nil
		}
		saved, err := s.read(src)
		if err != nil {
			return err
		}
		for _, p := range saved.Profiles {
			p.ClearPrivate()
		}
		view = listProjection(saved)
		if version != nil {
			s.list = &listSnapshot{version: version, view: view}
		}
		return nil
	})
	if err != nil {
		return State{}, err
	}
	if authorize {
		return State{OwnerSID: view.OwnerSID}, nil
	}
	// No handler may mutate a subsequent request's view.
	return listProjection(view), nil
}

func listAssignment(a *managedsettings.Assignment) *managedsettings.Assignment {
	if a == nil {
		return nil
	}
	v := *a
	v.Fields = maps.Clone(a.Fields)
	return &v
}

func listCursor(c *MapCursor) *MapCursor {
	if c == nil {
		return nil
	}
	v := *c
	return &v
}

func listProjection(saved State) State {
	var policy *managedsettings.Receipt
	if r := saved.DevicePolicy; r != nil {
		v := *r
		v.Active, v.Observed = listAssignment(r.Active), listAssignment(r.Observed)
		v.LastApplied, v.Withdrawal = listAssignment(r.LastApplied), listAssignment(r.Withdrawal)
		policy = &v
	}
	p := saved.Profiles[saved.ActiveProfileID]
	profile := Profile{ID: p.ID, Preferences: maps.Clone(p.Preferences)}
	if a := p.Attempt; a != nil {
		profile.Attempt = &enrollment.Attempt{Phase: a.Phase}
		profile.Attempt.AccountID, profile.Attempt.NetworkID, profile.Attempt.NodeID = a.AccountID, a.NetworkID, a.NodeID
	}
	if c := p.Connection; c != nil {
		profile.Connection = &ConnectionState{Generation: c.Generation, Intent: c.Intent, MapCursor: listCursor(c.MapCursor), LastAppliedMap: listCursor(c.LastAppliedMap)}
	}
	return State{OwnerSID: saved.OwnerSID, InstallationID: saved.InstallationID, Revision: saved.Revision, ActiveProfileID: saved.ActiveProfileID, DevicePolicy: policy, Profiles: map[string]Profile{saved.ActiveProfileID: profile}}
}
