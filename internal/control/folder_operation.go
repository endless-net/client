package control

import (
	"context"
	"crypto/sha256"
	"time"

	"connectrpc.com/connect"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
)

// FileAccess identifies the exact device pair, action and revision registered
// for a peer connection. The identities of the users come from a native grant.
type FileAccess struct {
	Operation, Grant, Resource, OwnerNode, RecipientNode string
	Revision                                             uint64
	Action                                               wire.FileOperationAction
}

func (a FileAccess) matches(op *wire.FileOperation) bool {
	return op != nil && knownRPC(op.ProtoReflect()) && a.Operation == op.OperationId && a.Grant == op.GrantId && a.Resource == op.ResourceId &&
		a.Revision == op.GrantRevision && a.Action == op.Action && a.OwnerNode == op.OwnerNodeId && a.RecipientNode == op.RecipientNodeId
}

func transferAccess(o state.FileOffer) FileAccess {
	return FileAccess{Operation: o.Operation, Grant: o.Grant, Resource: o.Resource, OwnerNode: o.SenderNode, RecipientNode: o.RecipientNode, Revision: o.Revision, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE}
}

func folderAccess(p state.Profile, g *ipc.SharedFolderGrant, id string, revision uint64, recipient string, action wire.FileOperationAction, owned bool, now time.Time) (FileAccess, error) {
	session, err := p.CurrentSession()
	if err != nil || p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || session.Access == "" || session.UserID == "" || !now.Before(session.ExpiresAt) || g == nil ||
		!fileUUID(id) || !fileUUID(g.GrantId) || !fileUUID(g.FolderId) || revision == 0 || g.Revision != revision || g.RevokedAt != nil ||
		g.ExpiresAt != nil && (g.ExpiresAt.CheckValid() != nil || !now.Before(g.ExpiresAt.AsTime())) || recipient == "" || g.Owner.GetNodeId() == "" || g.Owner.NodeId == recipient ||
		g.Recipient.GetUserId() == "" || g.Owner.GetUserId() == "" || g.Recipient.NodeId != "" && g.Recipient.NodeId != recipient {
		return FileAccess{}, ErrTargetDenied
	}
	if owned {
		root, ok := p.SharedRoots[g.FolderId]
		if !ok || !root.Matches(p, now) || g.Owner.UserId != session.UserID || g.Owner.NodeId != p.Attempt.NodeID {
			return FileAccess{}, ErrTargetDenied
		}
	} else if g.Recipient.UserId != session.UserID || recipient != p.Attempt.NodeID {
		return FileAccess{}, ErrTargetDenied
	}
	if action < wire.FileOperationAction_FILE_OPERATION_ACTION_LIST || action > wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE {
		return FileAccess{}, ErrTargetDenied
	}
	a := FileAccess{Operation: id, Grant: g.GrantId, Resource: g.FolderId, OwnerNode: g.Owner.NodeId, RecipientNode: recipient, Revision: revision, Action: action}
	switch g.Mode {
	case ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ:
		if action != wire.FileOperationAction_FILE_OPERATION_ACTION_LIST && action != wire.FileOperationAction_FILE_OPERATION_ACTION_READ {
			return FileAccess{}, ErrTargetDenied
		}
	case ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE:
	default:
		return FileAccess{}, ErrTargetDenied
	}
	return a, nil
}

// ResolveFolder reads the current native user's grant, including pages which
// contain only one-shot transfers and project to an empty folder list.
func (f *FileGrants) ResolveFolder(ctx context.Context, p state.Profile, id, grant string, revision uint64, recipient string, action wire.FileOperationAction, owned bool, maxPages int) (FileAccess, error) {
	if !fileUUID(id) || !fileUUID(grant) || revision == 0 {
		return FileAccess{}, ErrTargetDenied
	}
	if !owned {
		query := &wire.FolderGrantLookup{OperationId: id, GrantId: grant, ExpectedRevision: revision, Action: action}
		page, err := f.listFolders(ctx, p, &ipc.ListSharedFolderGrantsRequest{View: ipc.SharedFolderView_SHARED_FOLDER_VIEW_RECEIVED}, query)
		if err != nil {
			return FileAccess{}, err
		}
		if len(page.Grants) == 0 {
			return FileAccess{}, ErrTargetDenied
		}
		return folderAccess(p, page.Grants[0], id, revision, recipient, action, false, f.now())
	}
	req := &ipc.ListSharedFolderGrantsRequest{View: ipc.SharedFolderView_SHARED_FOLDER_VIEW_OWNED, PageSize: 100}
	seen := map[string]bool{"": true}
	for range maxPages {
		page, err := f.List(ctx, p, req)
		if err != nil {
			return FileAccess{}, err
		}
		for _, g := range page.Grants {
			if g.GrantId == grant {
				return folderAccess(p, g, id, revision, recipient, action, true, f.now())
			}
		}
		if page.NextPageToken == "" {
			return FileAccess{}, ErrTargetDenied
		}
		if seen[page.NextPageToken] {
			return FileAccess{}, ErrTargetProtocol
		}
		seen[page.NextPageToken] = true
		req.PageToken = page.NextPageToken
	}
	return FileAccess{}, ErrQueryLimit
}

// AuthorizeFolder always resolves the grant immediately before signing. The
// caller cannot substitute the operation's owner or the optional pinned node.
func (f *FileGrants) AuthorizeFolder(ctx context.Context, p state.Profile, a FileAccess, key [sha256.Size]byte, pages int) (FilePeerDecision, error) {
	if p.Attempt == nil {
		return FilePeerDecision{}, ErrSessionDenied
	}
	owned := p.Attempt.NodeID == a.OwnerNode
	current, err := f.ResolveFolder(ctx, p, a.Operation, a.Grant, a.Revision, a.RecipientNode, a.Action, owned, pages)
	if err != nil {
		return FilePeerDecision{}, err
	}
	if current != a {
		return FilePeerDecision{}, ErrTargetDenied
	}
	peer := a.OwnerNode
	if owned {
		peer = a.RecipientNode
	}
	return f.authorizeAccess(ctx, p, a, peer, key)
}

func (f *FileGrants) ReportFolderOutcome(parent context.Context, p state.Profile, a FileAccess, success bool) error {
	reporter := a.OwnerNode
	switch a.Action {
	case wire.FileOperationAction_FILE_OPERATION_ACTION_LIST, wire.FileOperationAction_FILE_OPERATION_ACTION_READ:
		reporter = a.RecipientNode
	case wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME, wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE, wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE, wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE:
	default:
		return ErrTargetDenied
	}
	if p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || reporter != p.Attempt.NodeID {
		return ErrTargetDenied
	}
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	result := wire.FileOperationResult_FILE_OPERATION_RESULT_FAILED
	expected := wire.FileOperationState_FILE_OPERATION_STATE_FAILED
	if success {
		result = wire.FileOperationResult_FILE_OPERATION_RESULT_COMPLETED
		expected = wire.FileOperationState_FILE_OPERATION_STATE_COMPLETED
	}
	body := &wire.ReportFileOperationRequest{NodeId: p.Attempt.NodeID, NetworkId: p.Attempt.NetworkID, OperationId: a.Operation, GrantRevision: a.Revision, EventId: a.Operation, Result: result}
	auth, err := f.deviceProof(ctx, p, rpc.FileOperationServiceReportFileOperationProcedure, body)
	if err != nil {
		return err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", auth)
	reply, err := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options()).ReportFileOperation(ctx, req)
	if err != nil {
		return targetQueryError(err)
	}
	if !knownRPC(reply.Msg.ProtoReflect()) || !a.matches(reply.Msg.Operation) || reply.Msg.Operation.State != expected {
		return ErrTargetProtocol
	}
	return ctx.Err()
}
