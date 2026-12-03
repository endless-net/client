package localapi

import (
	"context"
	"testing"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localipc"
	ms "github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func TestManagedPreferenceLifecycleAndMixedPatch(t *testing.T) {
	c, _, _, _ := fixture(t)
	ctx := t.Context()
	owner := localipc.Principal{SID: "owner"}
	if _, err := c.createProfile(ctx, owner, &api.CreateProfileRequest{DisplayName: "device", ControlOrigin: "https://control.example", Mutation: request(1).Mutation}); err != nil {
		t.Fatal(err)
	}
	var policy *ms.Assignment
	var readErr error
	var effective ms.Restrictions
	account := map[ms.Key]ms.AccountValue{}
	c.config.Managed = &ManagedBackend{Scope: api.DevicePolicyScope_DEVICE_POLICY_SCOPE_WINDOWS_MACHINE,
		Read: func(context.Context) (*ms.Assignment, error) { return policy, readErr },
		WithSession: func(_ context.Context, _ string, fn func(map[ms.Key]ms.AccountValue, func(ms.Values, *ms.Assignment) error) error) error {
			return fn(account, func(local ms.Values, active *ms.Assignment) error {
				effective = ms.Restricted(local, active, account)
				return nil
			})
		}}
	read := func() *api.ListManagedSettingsResponse {
		t.Helper()
		r, err := c.listSettings(ctx, owner, &api.ListManagedSettingsRequest{Refresh: true})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	mutate := func(values map[ms.Key]*bool) error {
		t.Helper()
		r := read()
		_, err := c.changeSettingsAs(ctx, owner, request(r.Metadata.Revision).Mutation, nil, values)
		return err
	}
	if err := mutate(map[ms.Key]*bool{ms.AllowInbound: proto.Bool(false)}); err != nil {
		t.Fatal(err)
	}
	policy = &ms.Assignment{ID: "fleet", Revision: 1, Fields: ms.Values{ms.AllowInbound: true, ms.AcceptDNS: false}}
	r := read()
	if !r.Settings[0].GetBooleanValue() || r.Settings[0].UserRequested == nil || r.Settings[0].GetUserRequested() || !r.Settings[0].Control.Locked || effective.BlockInbound || !effective.DeclineDNS {
		t.Fatal(r)
	}
	for _, value := range []*bool{proto.Bool(false), nil} {
		err := mutate(map[ms.Key]*bool{ms.AllowInbound: value, ms.AcceptRoutes: proto.Bool(false)})
		if status.Code(err) != codes.FailedPrecondition || read().Settings[2].UserRequested != nil {
			t.Fatal("partial or accepted locked patch", err)
		}
	}
	account[ms.AllowInbound] = ms.AccountValue{PolicyID: "account", Value: false}
	r = read()
	if !effective.BlockInbound || r.Observation.State != api.DevicePolicyState_DEVICE_POLICY_STATE_CONFLICT || r.Settings[0].Control.Source != api.SettingSource_SETTING_SOURCE_ACCOUNT_POLICY {
		t.Fatal(r)
	}
	delete(account, ms.AllowInbound)
	policy = &ms.Assignment{ID: "fleet", Revision: 2, Fields: ms.Values{ms.AllowInbound: false}}
	r = read()
	if !effective.BlockInbound || r.Settings[1].Control.Locked || r.Observation.LastApplied.Revision != 2 {
		t.Fatal(r)
	}
	readErr = ms.ErrPending
	policy = nil
	r = read()
	if !r.Settings[0].Control.Locked || r.Observation.State != api.DevicePolicyState_DEVICE_POLICY_STATE_UNCONFIRMED || r.Observation.LastApplied.Revision != 2 {
		t.Fatal(r)
	}
	readErr = nil
	r = read()
	if !effective.BlockInbound || r.Settings[0].Control.Locked || r.Settings[0].Control.Source != api.SettingSource_SETTING_SOURCE_USER || r.Observation.State != api.DevicePolicyState_DEVICE_POLICY_STATE_REMOVED {
		t.Fatal(r)
	}
	if err := mutate(map[ms.Key]*bool{ms.AllowInbound: nil}); err != nil {
		t.Fatal(err)
	}
	if r = read(); effective.BlockInbound || r.Settings[0].Control.Source != api.SettingSource_SETTING_SOURCE_DEFAULT {
		t.Fatal(r)
	}
	if _, err := c.listSettings(ctx, localipc.Principal{SID: "other"}, &api.ListManagedSettingsRequest{Refresh: true}); status.Code(err) != codes.PermissionDenied {
		t.Fatal(err)
	}
	c.config.Managed = nil
	r = read()
	if r.Observation.State != api.DevicePolicyState_DEVICE_POLICY_STATE_UNSUPPORTED || len(r.Settings) != 1 || r.Settings[0].Key != api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS {
		t.Fatal(r)
	}
}

func TestLazyConnectionsLocalOverrideSurvivesRestartAndReset(t *testing.T) {
	c, disk, _, _ := fixture(t)
	ctx := t.Context()
	owner := localipc.Principal{SID: "owner"}
	created, err := c.createProfile(ctx, owner, &api.CreateProfileRequest{DisplayName: "device", ControlOrigin: "https://control.example", Mutation: request(1).Mutation})
	if err != nil {
		t.Fatal(err)
	}
	profile := created.GetProfile().GetProfileId()
	read := func() *api.ListManagedSettingsResponse {
		t.Helper()
		r, err := c.listSettings(ctx, owner, &api.ListManagedSettingsRequest{})
		if err != nil || len(r.GetSettings()) != 1 {
			t.Fatal(r, err)
		}
		return r
	}
	set := func(value *bool) {
		t.Helper()
		_, err := c.changeSettingsAs(ctx, owner, request(read().Metadata.Revision).Mutation, nil, map[ms.Key]*bool{ms.LazyConnections: value})
		if err != nil {
			t.Fatal(err)
		}
	}
	if row := read().Settings[0]; !row.GetBooleanValue() || row.UserRequested != nil {
		t.Fatal(row)
	}
	set(proto.Bool(false))
	reopened, newDisk, _, _ := fixture(t)
	newDisk.data = append([]byte(nil), disk.data...)
	c = reopened
	if row := read().Settings[0]; row.GetBooleanValue() || row.UserRequested == nil || c.store.LazyConnectionsEnabled(profile, true) || !c.store.LazyConnectionsEnabled("other", true) {
		t.Fatal("restart or profile isolation lost local false", row)
	}
	set(proto.Bool(true))
	if !c.store.LazyConnectionsEnabled(profile, false) {
		t.Fatal("local true did not override Account false")
	}
	set(nil)
	if row := read().Settings[0]; row.UserRequested != nil || !row.GetBooleanValue() || c.store.LazyConnectionsEnabled(profile, false) {
		t.Fatal("reset did not restore inheritance", row)
	}
}

func TestManagedSettingsMarksDisconnectedAccountAsLastKnown(t *testing.T) {
	c, _, _, _ := fixture(t)
	c.config.Managed = &ManagedBackend{Scope: api.DevicePolicyScope_DEVICE_POLICY_SCOPE_WINDOWS_MACHINE}
	profile := state.Profile{ID: "p", Attempt: &enrollment.Attempt{AccountID: "a", NetworkID: "n", NodeID: "node"}, Connection: &state.ConnectionState{MapCursor: &state.MapCursor{AccountPolicy: state.AccountPolicySnapshot{AccountID: "a", NetworkID: "n", NodeID: "node", AllowInbound: ms.AccountValue{PolicyID: "org", Value: false}}}}}
	profile.Connection.MapCursor.ClientSettings.SourceRevision = 1 // Account explicitly disabled lazy connections.
	s := state.State{ActiveProfileID: "p", Profiles: map[string]state.Profile{"p": profile}, DevicePolicy: &ms.Receipt{State: ms.Removed}}
	result := c.settingsResult(s, nil)
	lazy := result.Settings[len(result.Settings)-1]
	if lazy.Key != api.PreferenceKey_PREFERENCE_KEY_LAZY_CONNECTIONS || lazy.GetBooleanValue() || lazy.UserRequested != nil || lazy.Control.Locked {
		t.Fatal("Account opt-out must be inherited and locally overridable", lazy)
	}
	if result.Observation.State != api.DevicePolicyState_DEVICE_POLICY_STATE_UNCONFIRMED || !result.Settings[0].Control.Locked || result.Settings[0].GetBooleanValue() || result.Settings[0].Control.Source != api.SettingSource_SETTING_SOURCE_ACCOUNT_POLICY {
		t.Fatal(result)
	}
	fresh := c.settingsResult(s, map[ms.Key]ms.AccountValue{})
	if fresh.Settings[0].Control.Locked || !fresh.Settings[0].GetBooleanValue() {
		t.Fatal("fresh signed removal still locked", fresh)
	}
}
