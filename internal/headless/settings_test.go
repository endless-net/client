package headless

import (
	"bytes"
	"context"
	"strings"
	"testing"

	api "github.com/endless-net/client/api/client/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type settingsFixture struct {
	Service
	sets, resets int
}

func (*settingsFixture) GetStatus(context.Context, *api.GetStatusRequest, ...grpc.CallOption) (*api.GetStatusResponse, error) {
	return &api.GetStatusResponse{Status: &api.Status{ActiveProfileId: "profile"}}, nil
}
func (*settingsFixture) ListManagedSettings(context.Context, *api.ListManagedSettingsRequest, ...grpc.CallOption) (*api.ListManagedSettingsResponse, error) {
	return &api.ListManagedSettingsResponse{Metadata: &api.SnapshotMetadata{InstanceId: "service", Revision: 3}, Observation: &api.DevicePolicyObservation{State: api.DevicePolicyState_DEVICE_POLICY_STATE_APPLIED}}, nil
}
func lockedFailure() error {
	s, err := status.New(codes.FailedPrecondition, "client.preference.locked").WithDetails(&api.Failure{Code: api.ErrorCode_ERROR_CODE_POLICY_BLOCKED, ActionOwner: api.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR})
	if err != nil {
		return err
	}
	return s.Err()
}
func (s *settingsFixture) SetPreferences(_ context.Context, r *api.SetPreferencesRequest, _ ...grpc.CallOption) (*api.SetPreferencesResponse, error) {
	if r.GetMutation().GetExpectedRevision() != 3 || r.GetProfile().GetProfileId() != "profile" || r.GetPatch().AllowInbound == nil {
		return nil, status.Error(codes.InvalidArgument, "wrong request")
	}
	s.sets++
	return nil, lockedFailure()
}
func (s *settingsFixture) ResetPreferences(_ context.Context, r *api.ResetPreferencesRequest, _ ...grpc.CallOption) (*api.ResetPreferencesResponse, error) {
	if len(r.Keys) != 1 || r.Keys[0] != api.PreferenceKey_PREFERENCE_KEY_ALLOW_INBOUND || r.Mutation.ExpectedRevision != 3 {
		return nil, status.Error(codes.InvalidArgument, "wrong request")
	}
	s.resets++
	return nil, lockedFailure()
}
func TestSettingsCLIReturnsOwnerPolicyRefusal(t *testing.T) {
	fixture := &settingsFixture{}
	for _, args := range [][]string{{"set", "allow_inbound", "true"}, {"reset", "allow_inbound"}} {
		var output bytes.Buffer
		err := Settings(t.Context(), fixture, args, &output)
		if err == nil || !strings.Contains(err.Error(), "заблокировано политикой устройства") || output.Len() != 0 {
			t.Fatal(args, output.String(), err)
		}
	}
	if fixture.sets != 1 || fixture.resets != 1 {
		t.Fatal(fixture.sets, fixture.resets)
	}
}
