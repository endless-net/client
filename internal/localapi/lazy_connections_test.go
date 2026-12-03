package localapi

import (
	"testing"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"google.golang.org/protobuf/proto"
)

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
		_, err := c.changeLazyConnections(ctx, owner, request(read().Metadata.Revision).Mutation, nil, value)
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
