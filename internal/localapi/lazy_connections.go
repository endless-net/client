package localapi

import (
	"context"
	"errors"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	ms "github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (c *Controller) loadSettings(ctx context.Context, caller localipc.Principal, ref *api.ProfileRef) (state.State, error) {
	s, err := c.store.Load(ctx)
	if err != nil {
		return state.State{}, rpcError(err)
	}
	clearProfileKeys(s)
	if err := owner(&s, caller, false); err != nil {
		return state.State{}, err
	}
	if s.ActiveProfileID == "" || profileID(ref, s.ActiveProfileID) != s.ActiveProfileID {
		return state.State{}, status.Error(codes.NotFound, "active profile required")
	}
	return s, nil
}

func (c *Controller) ListManagedSettings(ctx context.Context, req *api.ListManagedSettingsRequest) (*api.ListManagedSettingsResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	return c.listSettings(ctx, caller, req)
}

func (c *Controller) lazySetting(s state.State) (*api.ManagedSetting, *api.SnapshotMetadata) {
	p := s.Profiles[s.ActiveProfileID]
	value := true
	if p.Connection != nil && p.Connection.MapCursor != nil {
		value = ms.LazyConnectionsDefault(&p.Connection.MapCursor.ClientSettings)
	}
	ctl := &api.SettingControl{Source: api.SettingSource_SETTING_SOURCE_DEFAULT, Mutation: &api.Restriction{Availability: api.Availability_AVAILABILITY_AVAILABLE, ActionOwner: api.ActionOwner_ACTION_OWNER_USER}}
	row := &api.ManagedSetting{Key: api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS, Control: ctl}
	if requested, ok := p.Preferences[ms.LazyConnections]; ok {
		value = requested
		row.UserRequested = proto.Bool(requested)
		ctl.Source = api.SettingSource_SETTING_SOURCE_USER
	}
	row.EffectiveValue = &api.ManagedSetting_BooleanValue{BooleanValue: value}
	return row, &api.SnapshotMetadata{InstanceId: c.config.RuntimeID, Revision: s.Revision, GeneratedAt: timestamppb.New(c.config.Now())}
}

func (c *Controller) listSettings(ctx context.Context, caller localipc.Principal, req *api.ListManagedSettingsRequest) (*api.ListManagedSettingsResponse, error) {
	s, err := c.loadSettings(ctx, caller, req.GetProfile())
	if err != nil {
		return nil, err
	}
	row, meta := c.lazySetting(s)
	return &api.ListManagedSettingsResponse{Metadata: meta, Settings: []*api.ManagedSetting{row}, Observation: &api.DevicePolicyObservation{DeviceId: s.InstallationID, State: api.DevicePolicyState_DEVICE_POLICY_STATE_UNSUPPORTED}}, nil
}

func (c *Controller) GetPreferences(ctx context.Context, req *api.GetPreferencesRequest) (*api.GetPreferencesResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	s, err := c.loadSettings(ctx, caller, req.GetProfile())
	if err != nil {
		return nil, err
	}
	row, meta := c.lazySetting(s)
	return &api.GetPreferencesResponse{Preferences: &api.Preferences{Metadata: meta, ProfileId: s.ActiveProfileID, LazyConnections: &api.BooleanSetting{Effective: row.GetBooleanValue(), Requested: row.UserRequested, Control: row.Control}}}, nil
}

func (c *Controller) SetPreferences(ctx context.Context, req *api.SetPreferencesRequest) (*api.SetPreferencesResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	patch := req.GetPatch()
	if patch == nil || patch.LazyConnections == nil || !proto.Equal(patch, &api.PreferencesPatch{LazyConnections: patch.LazyConnections}) {
		return nil, status.Error(codes.InvalidArgument, "expected a lazy connection preference")
	}
	changed, err := c.changeLazyConnections(ctx, caller, req.GetMutation(), req.GetProfile(), patch.LazyConnections)
	if err != nil {
		return nil, err
	}
	return &api.SetPreferencesResponse{Change: &api.ChangeResult{Changed: changed}}, nil
}

func (c *Controller) ResetPreferences(ctx context.Context, req *api.ResetPreferencesRequest) (*api.ResetPreferencesResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	keys := req.GetKeys()
	if len(keys) != 1 || keys[0] != api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS {
		return nil, status.Error(codes.InvalidArgument, "expected the lazy connection preference key")
	}
	changed, err := c.changeLazyConnections(ctx, caller, req.GetMutation(), req.GetProfile(), nil)
	if err != nil {
		return nil, err
	}
	return &api.ResetPreferencesResponse{Change: &api.ChangeResult{Changed: changed}}, nil
}

func (c *Controller) changeLazyConnections(ctx context.Context, caller localipc.Principal, mutation *api.MutationContext, ref *api.ProfileRef, value *bool) (bool, error) {
	if err := c.mutation(mutation); err != nil {
		return false, err
	}
	unchanged := errors.New("preference unchanged")
	err := c.store.Update(ctx, mutation.ExpectedRevision, func(s *state.State) error {
		if err := owner(s, caller, false); err != nil {
			return err
		}
		if s.ActiveProfileID == "" || profileID(ref, s.ActiveProfileID) != s.ActiveProfileID {
			return status.Error(codes.NotFound, "active profile required")
		}
		p := s.Profiles[s.ActiveProfileID]
		prior, present := p.Preferences[ms.LazyConnections]
		if value == nil {
			if !present {
				return unchanged
			}
			delete(p.Preferences, ms.LazyConnections)
		} else {
			if present && prior == *value {
				return unchanged
			}
			if p.Preferences == nil {
				p.Preferences = ms.Values{}
			}
			p.Preferences[ms.LazyConnections] = *value
		}
		s.Profiles[p.ID] = p
		return nil
	})
	if errors.Is(err, unchanged) {
		return false, nil
	}
	if err != nil {
		return false, rpcError(err)
	}
	return true, nil
}
