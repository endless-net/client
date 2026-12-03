package localapi

import (
	"context"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localipc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *Controller) ListSharedFolderEntries(ctx context.Context, r *ipc.ListSharedFolderEntriesRequest) (*ipc.ListSharedFolderEntriesResponse, error) {
	pr, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || !validID(r.GrantId) || r.GrantRevision == 0 || !fileexchange.ValidDirectory(r.Directory) || r.PageSize > 100 || len(r.PageToken) > 4096 {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_folder_page")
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
	if c.config.BrowseFolder == nil {
		return nil, status.Error(codes.Unavailable, "client.files.folder_unavailable")
	}
	out, err := c.config.BrowseFolder(ctx, p, r)
	if err != nil {
		return nil, targetError(err)
	}
	current, err := c.store.Load(ctx)
	defer clearProfileKeys(current)
	if err != nil {
		return nil, rpcError(err)
	}
	active, err := fileProfile(&current, pr, r.Profile)
	if err != nil {
		return nil, err
	}
	old, e1 := p.CurrentSession()
	session, e2 := active.CurrentSession()
	if e1 != nil || e2 != nil || session.Access == "" || !c.config.Now().Before(session.ExpiresAt) || old.UserID != session.UserID || active.ID != p.ID ||
		active.Attempt.NodeID != p.Attempt.NodeID || active.Attempt.NetworkID != p.Attempt.NetworkID || active.Attempt.AccountID != p.Attempt.AccountID || active.Secrets.RegistrationID != p.Secrets.RegistrationID {
		return nil, status.Error(codes.PermissionDenied, "client.files.registration_changed")
	}
	return out, nil
}
