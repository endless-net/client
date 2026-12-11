package control

import (
	"context"
	"net/http"
	"time"

	"connectrpc.com/connect"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"github.com/google/uuid"
)

type FileGrants struct {
	http     *http.Client
	trust    Announcements
	maxBytes int
	now      func() time.Time
}

func NewFileGrants(client *http.Client, trust Announcements, maxBytes int, now func() time.Time) (*FileGrants, error) {
	if trust == nil {
		return nil, ErrBootstrap
	}
	b, err := NewBootstrap(client, int64(maxBytes), now)
	if err != nil {
		return nil, err
	}
	return &FileGrants{http: b.client, trust: trust, maxBytes: maxBytes, now: b.now}, nil
}

func (f *FileGrants) options() connect.ClientOption {
	return connect.WithClientOptions(RPCDiagnostics(f.http), connect.WithReadMaxBytes(f.maxBytes), connect.WithSendMaxBytes(f.maxBytes))
}

func fileUUID(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id != uuid.Nil && id.String() == s
}

func folderProjection(g *wire.FileGrant, p state.Profile, user string, owned bool) (*ipc.SharedFolderGrant, error) {
	if g == nil || p.Attempt == nil || !fileUUID(g.GrantId) || !fileUUID(g.ResourceId) || g.Revision == 0 || g.AppliedRevision > g.Revision ||
		g.AccountId != p.Attempt.AccountID || g.NetworkId != p.Attempt.NetworkID || g.OwnerUserId == "" || g.OwnerNodeId == "" || g.RecipientUserId == "" ||
		(g.ExpiresAt != nil && g.ExpiresAt.CheckValid() != nil) || (g.RevokedAt != nil && g.RevokedAt.CheckValid() != nil) {
		return nil, ErrTargetProtocol
	}
	if owned {
		if g.OwnerNodeId != p.Attempt.NodeID || g.OwnerUserId != user {
			return nil, ErrTargetProtocol
		}
	} else if g.RecipientUserId != user || g.RecipientNodeId != "" && g.RecipientNodeId != p.Attempt.NodeID {
		return nil, ErrTargetProtocol
	}
	var mode ipc.FolderAccessMode
	switch g.Mode {
	case wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE:
		if g.RecipientNodeId == "" {
			return nil, ErrTargetProtocol
		}
		return nil, nil
	case wire.FileGrantMode_FILE_GRANT_MODE_READ:
		mode = ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ
	case wire.FileGrantMode_FILE_GRANT_MODE_READ_WRITE:
		mode = ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE
	default:
		return nil, ErrTargetProtocol
	}
	return &ipc.SharedFolderGrant{GrantId: g.GrantId, FolderId: g.ResourceId, Revision: g.Revision, AppliedRevision: g.AppliedRevision, Mode: mode, Owner: &ipc.FileRecipient{UserId: g.OwnerUserId, NodeId: g.OwnerNodeId}, Recipient: &ipc.FileRecipient{UserId: g.RecipientUserId, NodeId: g.RecipientNodeId}, ExpiresAt: g.ExpiresAt, RevokedAt: g.RevokedAt}, nil
}

func (f *FileGrants) List(ctx context.Context, p state.Profile, r *ipc.ListSharedFolderGrantsRequest) (*ipc.ListSharedFolderGrantsResponse, error) {
	return f.listFolders(ctx, p, r, nil)
}

func (f *FileGrants) listFolders(ctx context.Context, p state.Profile, r *ipc.ListSharedFolderGrantsRequest, lookup *wire.FolderGrantLookup) (*ipc.ListSharedFolderGrantsResponse, error) {
	if p.Attempt == nil || p.Attempt.Phase != enrollment.Registered {
		return nil, ErrSessionDenied
	}
	owned := r.View == ipc.SharedFolderView_SHARED_FOLDER_VIEW_OWNED
	if !owned && r.View != ipc.SharedFolderView_SHARED_FOLDER_VIEW_RECEIVED {
		return nil, ErrTargetProtocol
	}
	view := wire.FileGrantView_FILE_GRANT_VIEW_RECEIVED
	if owned {
		view = wire.FileGrantView_FILE_GRANT_VIEW_OWNED
	}
	session, err := p.CurrentSession()
	if err != nil {
		return nil, err
	}
	out := new(ipc.ListSharedFolderGrantsResponse)
	err = withNativeSession(ctx, p, f.trust, f.now, func(ctx context.Context, access string) error {
		client := rpc.NewFileGrantServiceClient(f.http, p.ControlOrigin, f.options())
		page, err := client.ListFileGrants(ctx, bearer(&wire.ListFileGrantsRequest{AccountId: p.Attempt.AccountID, NetworkId: p.Attempt.NetworkID, NodeId: p.Attempt.NodeID, View: view, PageSize: r.PageSize, PageToken: r.PageToken, Lookup: lookup}, access))
		if err != nil {
			switch connect.CodeOf(err) {
			case connect.CodePermissionDenied:
				return ErrTargetDenied
			case connect.CodeUnauthenticated:
				return ErrSessionDenied
			}
			return err
		}
		if !knownRPC(page.Msg.ProtoReflect()) || len(page.Msg.Grants) > 100 || len(page.Msg.NextPageToken) > 4096 {
			return ErrTargetProtocol
		}
		if lookup != nil && (len(page.Msg.Grants) > 1 || page.Msg.NextPageToken != "") {
			return ErrTargetProtocol
		}
		seen := make(map[string]bool, len(page.Msg.Grants))
		for _, g := range page.Msg.Grants {
			if lookup != nil && (g.GetGrantId() != lookup.GrantId || g.GetRevision() != lookup.ExpectedRevision || g.GetMode() == wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE) {
				return ErrTargetProtocol
			}
			if seen[g.GetGrantId()] {
				return ErrTargetProtocol
			}
			seen[g.GetGrantId()] = true
			grant, err := folderProjection(g, p, session.UserID, owned)
			if err != nil {
				return err
			}
			if grant != nil {
				out.Grants = append(out.Grants, grant)
			}
		}
		out.NextPageToken = page.Msg.NextPageToken
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
