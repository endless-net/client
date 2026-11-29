package localapi

import (
	"testing"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListProfilesUsesDurableActiveIDAndOwner(t *testing.T) {
	c, _, _, _ := fixture(t)
	c.config.LogPageKey = [32]byte{1}
	ctx := t.Context()
	caller := localipc.Principal{SID: "S-1-5-21-11"}
	create := func(revision uint64) string {
		t.Helper()
		result, err := c.createProfile(ctx, caller, &clientv0.CreateProfileRequest{DisplayName: "device", ControlOrigin: "https://control.example", Mutation: request(revision).Mutation})
		if err != nil {
			t.Fatal(err)
		}
		return result.Profile.ProfileId
	}
	first, second := create(1), create(2)
	req := &clientv0.ListProfilesRequest{Page: &clientv0.PageRequest{PageSize: 1}}
	page, err := c.listProfiles(ctx, caller, req)
	if err != nil || page.ActiveProfileId != first || len(page.Profiles) != 1 || page.Profiles[0].Id != first || !page.Profiles[0].Active || page.Profiles[0].ControlOrigin != "https://control.example" || page.Page.GetNextPageToken() == "" {
		t.Fatal(page, err)
	}
	req.Page.PageToken = page.Page.NextPageToken
	next, err := c.listProfiles(ctx, caller, req)
	if err != nil || len(next.Profiles) != 1 || next.Profiles[0].Id != second || next.Profiles[0].Active || next.Page.NextPageToken != "" {
		t.Fatal(next, err)
	}
	if _, err = c.listProfiles(ctx, localipc.Principal{SID: "other"}, req); status.Code(err) != codes.PermissionDenied {
		t.Fatal(err)
	}
}

func TestFirstEnrollmentAllocatesAndReusesStoredProfile(t *testing.T) {
	ctx := t.Context()
	caller := localipc.Principal{SID: "S-1-5-21-11"}
	var previous string
	for range 2 {
		c, _, _, _ := fixture(t)
		foreign := request(1)
		foreign.Profile = &clientv0.ProfileRef{ProfileId: fixtureProfileID}
		if _, err := c.begin(ctx, caller, foreign); status.Code(err) != codes.NotFound {
			t.Fatal("accepted an unknown caller-selected profile", err)
		}
		first, err := c.begin(ctx, caller, request(1))
		if err != nil {
			t.Fatal(err)
		}
		stored, err := c.store.Load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		id := first.Attempt.ProfileId
		if !validID(id) || id == previous || stored.ActiveProfileID != id || len(stored.Profiles) != 1 {
			t.Fatal("expected one installation-local profile")
		}
		replay, err := c.begin(ctx, caller, request(stored.Revision))
		if err != nil || replay.Attempt.ProfileId != id || replay.Attempt.AttemptId != first.Attempt.AttemptId {
			t.Fatal("replay changed the profile or attempt", err)
		}
		previous = id
	}
}
