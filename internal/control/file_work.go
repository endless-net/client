package control

import (
	"context"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
)

type FileWork struct {
	Transfers map[string]state.FileOffer
	Folders   map[string]FileAccess
	Changes   []*wire.FileGrant
}

// IncomingFileWork matches device work with the current human's grants. A
// device operation alone does not identify the sending or receiving user.
func (f *FileGrants) IncomingFileWork(parent context.Context, p state.Profile, maxPages int) (FileWork, error) {
	if p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || maxPages <= 0 {
		return FileWork{}, ErrSessionDenied
	}
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	work := FileWork{Transfers: make(map[string]state.FileOffer), Folders: make(map[string]FileAccess)}
	ops := make(map[string]*wire.FileOperation)
	client := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options())
	token := ""
	for n := 0; ; n++ {
		if n >= maxPages {
			return FileWork{}, ErrQueryLimit
		}
		body := &wire.ListFileOperationsRequest{NodeId: p.Attempt.NodeID, NetworkId: p.Attempt.NetworkID, PageSize: 100, PageToken: token}
		auth, err := f.deviceProof(ctx, p, rpc.FileOperationServiceListFileOperationsProcedure, body)
		if err != nil {
			return FileWork{}, err
		}
		req := connect.NewRequest(body)
		req.Header().Set("Authorization", auth)
		reply, err := client.ListFileOperations(ctx, req)
		if err != nil {
			return FileWork{}, targetQueryError(err)
		}
		page := reply.Msg
		if !knownRPC(page.ProtoReflect()) || len(page.Operations)+len(page.ChangedGrants) > 100 || len(page.NextPageToken) > 4096 {
			return FileWork{}, ErrTargetProtocol
		}
		for _, g := range page.ChangedGrants {
			if !servingGrant(g, p) {
				return FileWork{}, ErrTargetProtocol
			}
			work.Changes = append(work.Changes, g)
		}
		for _, op := range page.Operations {
			if op == nil {
				return FileWork{}, ErrTargetProtocol
			}
			transfer := op.Action == wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE
			if transfer && op.RecipientNodeId != p.Attempt.NodeID || !transfer && op.OwnerNodeId != p.Attempt.NodeID {
				continue
			}
			if op.State != wire.FileOperationState_FILE_OPERATION_STATE_WAITING_FOR_PEER && op.State != wire.FileOperationState_FILE_OPERATION_STATE_AUTHORIZED {
				continue
			}
			if !fileUUID(op.OperationId) || !fileUUID(op.ResourceId) || !fileUUID(op.GrantId) || op.GrantRevision == 0 || op.ExpiresAt.CheckValid() != nil || op.OwnerNodeId == "" || op.OwnerNodeId == op.RecipientNodeId || op.RecipientNodeId == "" || transfer && ops[op.GrantId] != nil {
				return FileWork{}, ErrTargetProtocol
			}
			if f.now().Before(op.ExpiresAt.AsTime()) {
				if transfer {
					ops[op.GrantId] = op
				} else if op.Action >= wire.FileOperationAction_FILE_OPERATION_ACTION_LIST && op.Action <= wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE {
					work.Folders[op.OperationId] = FileAccess{Operation: op.OperationId, Grant: op.GrantId, Resource: op.ResourceId, Revision: op.GrantRevision, OwnerNode: op.OwnerNodeId, RecipientNode: op.RecipientNodeId, Action: op.Action}
				} else {
					return FileWork{}, ErrTargetProtocol
				}
			}
		}
		if page.NextPageToken == "" {
			break
		}
		token = page.NextPageToken
	}

	if len(ops) == 0 {
		return work, nil
	}
	session, err := p.CurrentSession()
	if err != nil {
		return FileWork{}, err
	}
	err = withNativeSession(ctx, p, f.trust, f.now, func(ctx context.Context, access string) error {
		grants := rpc.NewFileGrantServiceClient(f.http, p.ControlOrigin, f.options())
		token := ""
		for n := 0; n < maxPages; n++ {
			reply, err := grants.ListFileGrants(ctx, bearer(&wire.ListFileGrantsRequest{NodeId: p.Attempt.NodeID, AccountId: p.Attempt.AccountID, NetworkId: p.Attempt.NetworkID, View: wire.FileGrantView_FILE_GRANT_VIEW_RECEIVED, PageSize: 100, PageToken: token}, access))
			if err != nil {
				return targetQueryError(err)
			}
			page := reply.Msg
			if !knownRPC(page.ProtoReflect()) || len(page.Grants) > 100 || len(page.NextPageToken) > 4096 {
				return ErrTargetProtocol
			}
			for _, g := range page.Grants {
				op := ops[g.GetGrantId()]
				if op == nil {
					continue
				}
				if g.RevokedAt != nil || g.Revision != op.GrantRevision || g.ExpiresAt != nil && !f.now().Before(g.ExpiresAt.AsTime()) {
					continue
				}
				if g.Mode != wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE || g.AccountId != p.Attempt.AccountID || g.NetworkId != p.Attempt.NetworkID ||
					g.ResourceId != op.ResourceId || g.OwnerNodeId != op.OwnerNodeId || g.RecipientNodeId != op.RecipientNodeId || g.RecipientUserId != session.UserID || g.OwnerUserId == "" ||
					(g.ExpiresAt != nil && g.ExpiresAt.CheckValid() != nil) {
					return ErrTargetProtocol
				}
				work.Transfers[op.OperationId] = state.FileOffer{Operation: op.OperationId, Grant: g.GrantId, Resource: g.ResourceId, Revision: g.Revision, Account: g.AccountId, Network: g.NetworkId,
					SenderUser: g.OwnerUserId, SenderNode: g.OwnerNodeId, RecipientUser: g.RecipientUserId, RecipientNode: g.RecipientNodeId}
				delete(ops, g.GrantId)
			}
			if len(ops) == 0 || page.NextPageToken == "" {
				return nil
			}
			token = page.NextPageToken
		}
		return ErrQueryLimit
	})
	if err != nil {
		return FileWork{}, err
	}
	return work, nil
}

func servingGrant(g *wire.FileGrant, p state.Profile) bool {
	if g == nil || p.Attempt == nil || !fileUUID(g.GrantId) || !fileUUID(g.ResourceId) || g.Revision == 0 || g.AccountId != p.Attempt.AccountID || g.NetworkId != p.Attempt.NetworkID ||
		g.OwnerUserId == "" || g.RecipientUserId == "" || (g.RevokedAt != nil && g.RevokedAt.CheckValid() != nil) || (g.ExpiresAt != nil && g.ExpiresAt.CheckValid() != nil) {
		return false
	}
	switch g.Mode {
	case wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE:
		return g.RecipientNodeId == p.Attempt.NodeID
	case wire.FileGrantMode_FILE_GRANT_MODE_READ, wire.FileGrantMode_FILE_GRANT_MODE_READ_WRITE:
		return g.OwnerNodeId == p.Attempt.NodeID
	default:
		return false
	}
}

func (f *FileGrants) AckFileGrant(parent context.Context, p state.Profile, g *wire.FileGrant) error {
	sess, err := p.CurrentSession()
	if err != nil || !servingGrant(g, p) || p.Attempt.Phase != enrollment.Registered || sess.Access == "" || !f.now().Before(sess.ExpiresAt) {
		return ErrTargetDenied
	}
	user := g.OwnerUserId
	if g.Mode == wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE {
		user = g.RecipientUserId
	}
	if user != sess.UserID {
		return ErrTargetDenied
	}
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	body := &wire.AcknowledgeFileRestrictionRequest{NodeId: p.Attempt.NodeID, NetworkId: p.Attempt.NetworkID, GrantId: g.GrantId, Revision: g.Revision}
	token, err := f.deviceProof(ctx, p, rpc.FileOperationServiceAcknowledgeFileRestrictionProcedure, body)
	if err != nil {
		return err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", token)
	result, err := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options()).AcknowledgeFileRestriction(ctx, req)
	if err != nil {
		return targetQueryError(err)
	}
	if !knownRPC(result.Msg.ProtoReflect()) || result.Msg.AppliedRevision != g.Revision {
		return ErrTargetProtocol
	}
	return ctx.Err()
}
