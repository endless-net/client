package localapi

import (
	"context"
	"errors"
	"maps"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	ms "github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ManagedBackend serializes session replacement, map updates and local policy
// changes. Apply touches the current packet path before the receipt is saved.
type ManagedBackend struct {
	Scope       api.DevicePolicyScope
	Read        func(context.Context) (*ms.Assignment, error)
	WithSession func(context.Context, string, func(map[ms.Key]ms.AccountValue, func(ms.Values, *ms.Assignment) error) error) error
}

var settingKeys = []struct {
	field ms.Key
	key   api.PreferenceKey
}{
	{ms.AllowInbound, api.PreferenceKey_PREFERENCE_KEY_ALLOW_INBOUND},
	{ms.AcceptDNS, api.PreferenceKey_PREFERENCE_KEY_ACCEPT_DNS},
	{ms.AcceptRoutes, api.PreferenceKey_PREFERENCE_KEY_ACCEPT_ROUTES},
}

func policyRef(a *ms.Assignment) *api.DevicePolicyRef {
	if a == nil {
		return nil
	}
	return &api.DevicePolicyRef{PolicyId: a.ID, Revision: a.Revision}
}

func policyRow(field ms.Key, key api.PreferenceKey, local ms.Values, active *ms.Assignment, accounts map[ms.Key]ms.AccountValue) *api.ManagedSetting {
	decision := ms.Resolve(field, local, active, accounts)
	ctl := &api.SettingControl{Locked: decision.Locked, Mutation: &api.Restriction{Availability: api.Availability_AVAILABILITY_AVAILABLE, ActionOwner: api.ActionOwner_ACTION_OWNER_USER}}
	row := &api.ManagedSetting{Key: key, Control: ctl, EffectiveValue: &api.ManagedSetting_BooleanValue{BooleanValue: decision.Value}}
	if v, ok := local[field]; ok {
		row.UserRequested = proto.Bool(v)
	}
	if active != nil {
		if v, ok := active.Fields[field]; ok {
			row.DeviceRequired = proto.Bool(v)
		}
	}
	if v, ok := accounts[field]; ok {
		row.AccountRequired = proto.Bool(v.Value)
		row.AccountPolicyId = v.PolicyID
	}
	switch decision.Source {
	case ms.Default:
		ctl.Source = api.SettingSource_SETTING_SOURCE_DEFAULT
	case ms.User:
		ctl.Source = api.SettingSource_SETTING_SOURCE_USER
	case ms.Device:
		ctl.Source, ctl.PolicyId = api.SettingSource_SETTING_SOURCE_DEVICE_POLICY, active.ID
		ctl.Mutation.ActionOwner = api.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR
	case ms.Account:
		ctl.Source, ctl.PolicyId = api.SettingSource_SETTING_SOURCE_ACCOUNT_POLICY, row.AccountPolicyId
		ctl.Mutation.ActionOwner = api.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR
	}
	if decision.Locked {
		ctl.Mutation.Availability = api.Availability_AVAILABILITY_POLICY_BLOCKED
		ctl.Mutation.ReasonKey = "client.preference.locked"
	}
	if decision.Conflict {
		ctl.Mutation.ReasonKey = "client.preference.conflict"
	}
	return row
}

func (c *Controller) settingsResult(s state.State, account map[ms.Key]ms.AccountValue) *api.ListManagedSettingsResponse {
	p := s.Profiles[s.ActiveProfileID]
	obs := &api.DevicePolicyObservation{DeviceId: s.InstallationID, State: api.DevicePolicyState_DEVICE_POLICY_STATE_UNCONFIRMED}
	result := &api.ListManagedSettingsResponse{Observation: obs, Metadata: &api.SnapshotMetadata{InstanceId: c.config.RuntimeID, Revision: s.Revision, GeneratedAt: timestamppb.New(c.config.Now())}}
	lazy := policyRow(ms.LazyConnections, api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS, p.Preferences, nil, nil)
	if lazy.UserRequested == nil && p.Connection != nil && p.Connection.MapCursor != nil {
		lazy.EffectiveValue = &api.ManagedSetting_BooleanValue{BooleanValue: ms.LazyConnectionsDefault(&p.Connection.MapCursor.ClientSettings)}
	}
	backend := c.config.Managed
	if backend == nil {
		obs.State = api.DevicePolicyState_DEVICE_POLICY_STATE_UNSUPPORTED
		obs.ReasonKey = "client.policy.unsupported"
		result.Settings = append(result.Settings, lazy)
		return result
	}
	obs.Scope = backend.Scope
	obs.ScopeId = s.InstallationID
	if backend.Scope == api.DevicePolicyScope_DEVICE_POLICY_SCOPE_ANDROID_WORK_PROFILE {
		obs.ScopeId = "net.endlessnet.endlessnet_client_ui/" + s.InstallationID
	}
	var active *ms.Assignment
	if r := s.DevicePolicy; r != nil {
		active = r.Active
		obs.State = map[ms.ObservationState]api.DevicePolicyState{ms.Unconfirmed: api.DevicePolicyState_DEVICE_POLICY_STATE_UNCONFIRMED, ms.Applied: api.DevicePolicyState_DEVICE_POLICY_STATE_APPLIED, ms.Removed: api.DevicePolicyState_DEVICE_POLICY_STATE_REMOVED, ms.Failed: api.DevicePolicyState_DEVICE_POLICY_STATE_FAILED, ms.Unsupported: api.DevicePolicyState_DEVICE_POLICY_STATE_UNSUPPORTED, ms.Unassigned: api.DevicePolicyState_DEVICE_POLICY_STATE_UNASSIGNED}[r.State]
		obs.ReasonKey = r.Reason
		obs.Observed, obs.LastApplied = policyRef(r.Observed), policyRef(r.LastApplied)
		obs.ObservedAt = timestamppb.New(r.ObservedAt)
		if !r.LastAppliedAt.IsZero() {
			obs.LastAppliedAt = timestamppb.New(r.LastAppliedAt)
		}
	}
	if account == nil {
		account = p.LastAccountSettings()
		if len(account) > 0 && obs.ReasonKey == "" {
			obs.State = api.DevicePolicyState_DEVICE_POLICY_STATE_UNCONFIRMED
			obs.ReasonKey = "client.policy.account_last_known"
		}
	}
	for _, pair := range settingKeys {
		if !pair.field.Supported(backend.Scope == api.DevicePolicyScope_DEVICE_POLICY_SCOPE_ANDROID_WORK_PROFILE) {
			continue
		}
		row := policyRow(pair.field, pair.key, p.Preferences, active, account)
		if obs.State == api.DevicePolicyState_DEVICE_POLICY_STATE_APPLIED && row.Control.Mutation.ReasonKey == "client.preference.conflict" {
			obs.State = api.DevicePolicyState_DEVICE_POLICY_STATE_CONFLICT
		}
		result.Settings = append(result.Settings, row)
	}
	result.Settings = append(result.Settings, lazy)
	return result
}

func (c *Controller) loadSettings(ctx context.Context, caller localipc.Principal, ref *api.ProfileRef) (state.State, error) {
	s, err := c.store.LoadListView(ctx)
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

func (c *Controller) listSettings(ctx context.Context, caller localipc.Principal, req *api.ListManagedSettingsRequest) (*api.ListManagedSettingsResponse, error) {
	s, err := c.loadSettings(ctx, caller, req.GetProfile())
	if err != nil {
		return nil, err
	}
	if c.config.Managed == nil {
		return c.settingsResult(s, nil), nil
	}
	var result *api.ListManagedSettingsResponse
	profile := &api.ProfileRef{ProfileId: s.ActiveProfileID}
	err = c.config.Managed.WithSession(ctx, profile.ProfileId, func(account map[ms.Key]ms.AccountValue, apply func(ms.Values, *ms.Assignment) error) error {
		s, err := c.loadSettings(ctx, caller, profile)
		if err != nil {
			return err
		}
		if req.GetRefresh() {
			if err := c.observePolicy(ctx, s, apply); err != nil {
				return err
			}
			s, err = c.loadSettings(ctx, caller, profile)
			if err != nil {
				return err
			}
		}
		result = c.settingsResult(s, account)
		return nil
	})
	return result, err
}

func (c *Controller) observePolicy(ctx context.Context, s state.State, apply func(ms.Values, *ms.Assignment) error) error {
	var prior ms.Receipt
	if s.DevicePolicy != nil {
		prior = *s.DevicePolicy
	}
	next, readErr := c.config.Managed.Read(ctx)
	receipt, _ := prior.Observe(next, readErr, c.config.Now(), func(a *ms.Assignment) error {
		err := apply(s.Profiles[s.ActiveProfileID].Preferences, a)
		if errors.Is(err, ms.ErrNoSession) && a == nil && prior.Active == nil {
			return nil
		}
		return err
	})
	return c.store.UpdateCurrent(ctx, func(current *state.State) error {
		if current.ActiveProfileID != s.ActiveProfileID {
			return state.ErrStale
		}
		current.DevicePolicy = &receipt
		return nil
	})
}

// RefreshMachine is also called by the trusted OS change watcher before any
// interactive owner exists.
func (c *Controller) RefreshMachine(ctx context.Context) error {
	s, err := c.store.Load(ctx)
	if err != nil {
		return err
	}
	clearProfileKeys(s)
	return c.config.Managed.WithSession(ctx, s.ActiveProfileID, func(_ map[ms.Key]ms.AccountValue, apply func(ms.Values, *ms.Assignment) error) error {
		latest, err := c.store.Load(ctx)
		if err != nil {
			return err
		}
		clearProfileKeys(latest)
		if latest.ActiveProfileID != s.ActiveProfileID {
			return state.ErrStale
		}
		return c.observePolicy(ctx, latest, apply)
	})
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
	list, err := c.listSettings(ctx, caller, &api.ListManagedSettingsRequest{Profile: &api.ProfileRef{ProfileId: s.ActiveProfileID}})
	if err != nil {
		return nil, err
	}
	p := &api.Preferences{Metadata: list.Metadata, ProfileId: s.ActiveProfileID}
	for _, row := range list.Settings {
		value := &api.BooleanSetting{Effective: row.GetBooleanValue(), Requested: row.UserRequested, Control: row.Control}
		switch row.Key {
		case api.PreferenceKey_PREFERENCE_KEY_ALLOW_INBOUND:
			p.AllowInbound = value
		case api.PreferenceKey_PREFERENCE_KEY_ACCEPT_DNS:
			p.AcceptDns = value
		case api.PreferenceKey_PREFERENCE_KEY_ACCEPT_ROUTES:
			p.AcceptRoutes = value
		case api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS:
			p.LazyConnections = value
		}
	}
	return &api.GetPreferencesResponse{Preferences: p}, nil
}

func (c *Controller) SetPreferences(ctx context.Context, req *api.SetPreferencesRequest) (*api.SetPreferencesResponse, error) {
	patch := req.GetPatch()
	if patch == nil || patch.RuntimeStart != nil || patch.UiQuit != nil || patch.UserLogoff != nil || patch.Suspend != nil || patch.Resume != nil {
		return nil, status.Error(codes.InvalidArgument, "unsupported setting")
	}
	updates := map[ms.Key]*bool{}
	for k, v := range map[ms.Key]*bool{ms.AllowInbound: patch.AllowInbound, ms.AcceptDNS: patch.AcceptDns, ms.AcceptRoutes: patch.AcceptRoutes, ms.LazyConnections: patch.LazyConnections} {
		if v != nil {
			updates[k] = v
		}
	}
	changed, err := c.changeSettings(ctx, req.GetMutation(), req.GetProfile(), updates)
	if err != nil {
		return nil, err
	}
	return &api.SetPreferencesResponse{Change: &api.ChangeResult{Changed: changed}}, nil
}

func (c *Controller) ResetPreferences(ctx context.Context, req *api.ResetPreferencesRequest) (*api.ResetPreferencesResponse, error) {
	updates := map[ms.Key]*bool{}
	for _, key := range req.GetKeys() {
		if key == api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS {
			updates[ms.LazyConnections] = nil
			continue
		}
		found := false
		for _, pair := range settingKeys {
			if pair.key == key {
				updates[pair.field] = nil
				found = true
				break
			}
		}
		if !found {
			return nil, status.Error(codes.InvalidArgument, "unsupported setting")
		}
	}
	changed, err := c.changeSettings(ctx, req.GetMutation(), req.GetProfile(), updates)
	if err != nil {
		return nil, err
	}
	return &api.ResetPreferencesResponse{Change: &api.ChangeResult{Changed: changed}}, nil
}

func (c *Controller) changeSettings(ctx context.Context, mutation *api.MutationContext, ref *api.ProfileRef, updates map[ms.Key]*bool) (bool, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return false, err
	}
	return c.changeSettingsAs(ctx, caller, mutation, ref, updates)
}

func (c *Controller) changeSettingsAs(ctx context.Context, caller localipc.Principal, mutation *api.MutationContext, ref *api.ProfileRef, updates map[ms.Key]*bool) (bool, error) {
	if err := c.mutation(mutation); err != nil {
		return false, err
	}
	if len(updates) == 0 {
		return false, status.Error(codes.InvalidArgument, "settings required")
	}
	s, err := c.loadSettings(ctx, caller, ref)
	if err != nil {
		return false, err
	}
	_, changesLazy := updates[ms.LazyConnections]
	localOnly := changesLazy && len(updates) == 1
	if !localOnly && c.config.Managed == nil {
		return false, status.Error(codes.Unimplemented, "unsupported platform")
	}
	profile := &api.ProfileRef{ProfileId: s.ActiveProfileID}
	changed := false
	change := func(account map[ms.Key]ms.AccountValue, apply func(ms.Values, *ms.Assignment) error) error {
		current, err := c.loadSettings(ctx, caller, profile)
		if err != nil {
			return err
		}
		if current.Revision != mutation.ExpectedRevision {
			return rpcError(state.ErrStale)
		}
		var active *ms.Assignment
		if current.DevicePolicy != nil {
			active = current.DevicePolicy.Active
		}
		// Re-read the OS before a mutation. A newly assigned lock can arrive
		// between the UI's snapshot and this request.
		var next *ms.Assignment
		if !localOnly {
			var readErr error
			next, readErr = c.config.Managed.Read(ctx)
			if readErr != nil {
				return status.Error(codes.FailedPrecondition, "client.policy.unconfirmed")
			}
		}
		p := current.Profiles[profile.ProfileId]
		if account == nil {
			account = p.LastAccountSettings()
		}
		local := p.Preferences
		desired := maps.Clone(local)
		if desired == nil {
			desired = ms.Values{}
		}
		for k, value := range updates {
			if k != ms.LazyConnections && !k.Supported(c.config.Managed.Scope == api.DevicePolicyScope_DEVICE_POLICY_SCOPE_ANDROID_WORK_PROFILE) {
				return status.Error(codes.InvalidArgument, "unsupported setting")
			}
			for _, policy := range []*ms.Assignment{active, next} {
				decision := ms.Resolve(k, local, policy, account)
				if decision.Locked {
					role := api.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR
					if decision.Source == ms.Account {
						role = api.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR
					}
					st, _ := status.New(codes.FailedPrecondition, "client.preference.locked").WithDetails(&api.Failure{Code: api.ErrorCode_ERROR_CODE_POLICY_BLOCKED, ReasonKey: "client.preference.locked", ActionOwner: role})
					return st.Err()
				}
			}
			if value == nil {
				delete(desired, k)
			} else {
				desired[k] = *value
			}
		}
		if maps.Equal(desired, local) {
			return nil
		}
		if apply != nil {
			if err := apply(desired, active); err != nil && !errors.Is(err, ms.ErrNoSession) {
				return status.Error(codes.Unavailable, "client.preference.apply_failed")
			}
		}
		err = c.store.UpdateCurrent(ctx, func(saved *state.State) error {
			p, ok := saved.Profiles[profile.ProfileId]
			if !ok || saved.ActiveProfileID != profile.ProfileId || saved.OwnerSID != caller.SID || !maps.Equal(local, p.Preferences) || localOnly && saved.Revision != mutation.ExpectedRevision {
				return state.ErrStale
			}
			p.Preferences = desired
			saved.Profiles[p.ID] = p
			return nil
		})
		if err != nil {
			return rpcError(err)
		}
		changed = true
		return nil
	}
	if localOnly {
		err = change(nil, nil)
	} else {
		err = c.config.Managed.WithSession(ctx, profile.ProfileId, change)
	}
	if errors.Is(err, state.ErrStale) {
		err = rpcError(err)
	}
	return changed, err
}
