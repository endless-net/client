package localapi

import (
	"context"
	"path/filepath"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FolderGrants interface {
	List(context.Context, state.Profile, *ipc.ListSharedFolderGrantsRequest) (*ipc.ListSharedFolderGrantsResponse, error)
	SetFolder(context.Context, state.Profile, *ipc.SetSharedFolderGrantRequest) (*ipc.SharedFolderGrant, error)
	RevokeFolder(context.Context, state.Profile, *ipc.RevokeSharedFolderGrantRequest) (*ipc.SharedFolderGrant, error)
}

func (c *Controller) ListSharedFolderGrants(ctx context.Context, r *ipc.ListSharedFolderGrantsRequest) (*ipc.ListSharedFolderGrantsResponse, error) {
	pr, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || r.PageSize > 100 || len(r.PageToken) > 4096 || (r.View != ipc.SharedFolderView_SHARED_FOLDER_VIEW_OWNED && r.View != ipc.SharedFolderView_SHARED_FOLDER_VIEW_RECEIVED) {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_grant_page")
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, pr, r.Profile)
	if err != nil {
		return nil, err
	}
	if c.config.FileGrants == nil {
		return nil, status.Error(codes.Unavailable, "client.files.grants_unavailable")
	}
	page, err := c.config.FileGrants.List(ctx, p, r)
	if err != nil {
		return nil, targetError(err)
	}
	latest, err := c.store.Load(ctx)
	defer clearProfileKeys(latest)
	if err != nil {
		return nil, rpcError(err)
	}
	if latest.Revision != s.Revision {
		return nil, rpcError(state.ErrStale)
	}
	if r.View == ipc.SharedFolderView_SHARED_FOLDER_VIEW_OWNED {
		for _, g := range page.Grants {
			if root := p.SharedRoots[g.GetFolderId()]; g != nil && root.Matches(p, c.config.Now()) {
				g.DisplayName = filepath.Base(root.Path)
			}
		}
	}
	return page, nil
}
