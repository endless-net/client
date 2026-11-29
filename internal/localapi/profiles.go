package localapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"maps"
	"slices"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ListProfiles reads the owner's local snapshot. The active profile is first.
func (c *Controller) ListProfiles(ctx context.Context, req *clientv0.ListProfilesRequest) (*clientv0.ListProfilesResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	return c.listProfiles(ctx, caller, req)
}

func (c *Controller) listProfiles(ctx context.Context, caller localipc.Principal, req *clientv0.ListProfilesRequest) (*clientv0.ListProfilesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	s, err := c.store.Load(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	defer clearProfileKeys(s)
	if err := owner(&s, caller, false); err != nil {
		return nil, err
	}
	size := req.GetPage().GetPageSize()
	if size == 0 {
		size = 100
	}
	if size > 500 {
		return nil, status.Error(codes.InvalidArgument, "page size exceeds 500")
	}
	ids := slices.Sorted(maps.Keys(s.Profiles))
	if active := slices.Index(ids, s.ActiveProfileID); active > 0 {
		copy(ids[1:active+1], ids[:active])
		ids[0] = s.ActiveProfileID
	}
	cursor := func(id string) string {
		mac := hmac.New(sha256.New, c.config.LogPageKey[:])
		_, _ = fmt.Fprintf(mac, "client-profile-page/v1 %q %q %d %q %d %q", c.config.RuntimeID, caller.SID, s.Revision, s.ActiveProfileID, size, id)
		return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	}
	start := 0
	if token := req.GetPage().GetPageToken(); token != "" {
		start = slices.IndexFunc(ids, func(id string) bool { return hmac.Equal([]byte(cursor(id)), []byte(token)) })
		if c.config.LogPageKey == [32]byte{} || start <= 0 {
			return nil, rpcError(state.ErrStale)
		}
	}
	page := &clientv0.PageResponse{Metadata: &clientv0.SnapshotMetadata{InstanceId: c.config.RuntimeID, Revision: s.Revision, GeneratedAt: timestamppb.New(c.config.Now())}}
	out := &clientv0.ListProfilesResponse{ActiveProfileId: s.ActiveProfileID, Page: page}
	end := min(start+int(size), len(ids))
	for _, id := range ids[start:end] {
		p := s.Profiles[id]
		profile := &clientv0.Profile{Id: id, DisplayName: p.DisplayName, ControlOrigin: p.ControlOrigin, Active: id == s.ActiveProfileID, State: clientv0.ProfileState_PROFILE_STATE_EMPTY}
		if a := p.Attempt; a != nil {
			profile.AccountId = a.AccountID
			profile.SelectedNetworkId = a.NetworkID
			switch a.Phase {
			case enrollment.Registered:
				profile.State = clientv0.ProfileState_PROFILE_STATE_REGISTERED
			case enrollment.AwaitingLogin:
				profile.State = clientv0.ProfileState_PROFILE_STATE_NEEDS_LOGIN
			case enrollment.PendingApproval:
				profile.State = clientv0.ProfileState_PROFILE_STATE_NEEDS_APPROVAL
			case enrollment.Denied, enrollment.Expired, enrollment.Cancelled:
				profile.State = clientv0.ProfileState_PROFILE_STATE_BLOCKED
			default:
				profile.State = clientv0.ProfileState_PROFILE_STATE_UNSPECIFIED
			}
		}
		out.Profiles = append(out.Profiles, profile)
	}
	if end < len(ids) {
		if c.config.LogPageKey == [32]byte{} {
			return nil, status.Error(codes.ResourceExhausted, "profile page unavailable")
		}
		page.NextPageToken = cursor(ids[end])
	}
	return out, nil
}
