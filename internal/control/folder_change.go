package control

import (
	"context"
	"math"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
)

// Keep the local path exclusively in Client. The server authorizes the owner
// and applies each stable command once at the supplied grant revision.
func (f *FileGrants) SetFolder(ctx context.Context, p state.Profile, r *ipc.SetSharedFolderGrantRequest) (*ipc.SharedFolderGrant, error) {
	if p.Attempt == nil || r == nil || !fileUUID(r.GrantId) || !fileUUID(r.FolderId) || !fileUUID(r.CommandId) || r.Recipient.GetUserId() == "" || r.ExpectedRevision >= math.MaxInt64 {
		return nil, ErrTargetProtocol
	}
	m := &wire.SetFileGrantRequest{CommandId: r.CommandId, AccountId: p.Attempt.AccountID, NetworkId: p.Attempt.NetworkID, OwnerNodeId: p.Attempt.NodeID, GrantId: r.GrantId, ResourceId: r.FolderId, RecipientUserId: r.Recipient.UserId, RecipientNodeId: r.Recipient.NodeId, ExpectedRevision: r.ExpectedRevision, ExpiresAt: r.ExpiresAt}
	switch r.Mode {
	case ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ:
		m.Mode = wire.FileGrantMode_FILE_GRANT_MODE_READ
	case ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE:
		m.Mode = wire.FileGrantMode_FILE_GRANT_MODE_READ_WRITE
	default:
		return nil, ErrTargetProtocol
	}
	return f.folderChange(ctx, p, r.GrantId, r.ExpectedRevision, func(ctx context.Context, c rpc.FileGrantServiceClient, access string) (*wire.FileGrant, error) {
		reply, err := c.SetFileGrant(ctx, bearer(m, access))
		if err != nil {
			return nil, targetQueryError(err)
		}
		g := reply.Msg.GetGrant()
		if !knownRPC(reply.Msg.ProtoReflect()) || g == nil || g.ResourceId != m.ResourceId || g.Mode != m.Mode || g.RecipientUserId != m.RecipientUserId || g.RecipientNodeId != m.RecipientNodeId || g.RevokedAt != nil || !proto.Equal(g.ExpiresAt, m.ExpiresAt) {
			return nil, ErrTargetProtocol
		}
		return g, nil
	})
}

func (f *FileGrants) RevokeFolder(ctx context.Context, p state.Profile, r *ipc.RevokeSharedFolderGrantRequest) (*ipc.SharedFolderGrant, error) {
	if p.Attempt == nil || r == nil || !fileUUID(r.GrantId) || !fileUUID(r.CommandId) || r.ExpectedRevision == 0 || r.ExpectedRevision >= math.MaxInt64 {
		return nil, ErrTargetProtocol
	}
	m := &wire.RevokeFileGrantRequest{CommandId: r.CommandId, AccountId: p.Attempt.AccountID, NetworkId: p.Attempt.NetworkID, OwnerNodeId: p.Attempt.NodeID, GrantId: r.GrantId, ExpectedRevision: r.ExpectedRevision}
	return f.folderChange(ctx, p, r.GrantId, r.ExpectedRevision, func(ctx context.Context, c rpc.FileGrantServiceClient, access string) (*wire.FileGrant, error) {
		reply, err := c.RevokeFileGrant(ctx, bearer(m, access))
		if err != nil {
			return nil, targetQueryError(err)
		}
		g := reply.Msg.GetGrant()
		if !knownRPC(reply.Msg.ProtoReflect()) || g.GetRevokedAt() == nil {
			return nil, ErrTargetProtocol
		}
		return g, nil
	})
}

type folderCommand func(context.Context, rpc.FileGrantServiceClient, string) (*wire.FileGrant, error)

func (f *FileGrants) folderChange(ctx context.Context, p state.Profile, id string, revision uint64, call folderCommand) (*ipc.SharedFolderGrant, error) {
	session, err := p.CurrentSession()
	if err != nil {
		return nil, err
	}
	var result *ipc.SharedFolderGrant
	err = withNativeSession(ctx, p, f.trust, f.now, func(ctx context.Context, access string) error {
		client := rpc.NewFileGrantServiceClient(f.http, p.ControlOrigin, f.options())
		g, e := call(ctx, client, access)
		if e != nil {
			return e
		}
		if g.GetGrantId() != id || g.GetRevision() != revision+1 {
			return ErrTargetProtocol
		}
		result, e = folderProjection(g, p, session.UserID, true)
		if e != nil || result == nil {
			return ErrTargetProtocol
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
