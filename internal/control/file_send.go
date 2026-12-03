package control

import (
	"bytes"
	"context"
	"crypto/sha256"
	"time"

	"connectrpc.com/connect"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PrepareSend retries the same user grant after ambiguous responses. The file
// name, local path, size and content digest are never inputs to this service.
func (f *FileGrants) PrepareSend(ctx context.Context, p state.Profile, s state.FileSend) error {
	o := s.Offer
	if !p.FileSender(o, f.now()) || o.Revision != 1 || s.CancelCommand != "" {
		return ErrTargetDenied
	}
	body := &wire.SetFileGrantRequest{CommandId: o.Operation, AccountId: o.Account, NetworkId: o.Network, OwnerNodeId: o.SenderNode, GrantId: o.Grant,
		ResourceId: o.Resource, RecipientUserId: o.RecipientUser, RecipientNodeId: o.RecipientNode, Mode: wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE}
	if !s.ExpiresAt.IsZero() {
		body.ExpiresAt = timestamppb.New(s.ExpiresAt)
	}
	return withNativeSession(ctx, p, f.trust, f.now, func(ctx context.Context, access string) error {
		client := rpc.NewFileGrantServiceClient(f.http, p.ControlOrigin, f.options())
		reply, err := client.SetFileGrant(ctx, bearer(body, access))
		if err != nil {
			return targetQueryError(err)
		}
		g := reply.Msg.GetGrant()
		if !knownRPC(reply.Msg.ProtoReflect()) || g == nil || g.GrantId != o.Grant || g.ResourceId != o.Resource || g.AccountId != o.Account || g.NetworkId != o.Network ||
			g.OwnerUserId != o.SenderUser || g.OwnerNodeId != o.SenderNode || g.RecipientUserId != o.RecipientUser || g.RecipientNodeId != o.RecipientNode ||
			g.Revision != o.Revision || g.Mode != body.Mode || g.RevokedAt != nil || !proto.Equal(g.ExpiresAt, body.ExpiresAt) {
			return ErrTargetProtocol
		}
		return nil
	})
}

type FilePeerDecision struct {
	State   wire.FileOperationState
	PeerKey [sha256.Size]byte
	Until   time.Time
}

func peerDecision(a FileAccess, local [sha256.Size]byte, reply *wire.AuthorizeFileOperationResponse, now time.Time) (FilePeerDecision, error) {
	op := reply.GetOperation()
	if reply == nil || !knownRPC(reply.ProtoReflect()) || !a.matches(op) || op.ExpiresAt.CheckValid() != nil || !now.Before(op.ExpiresAt.AsTime()) {
		return FilePeerDecision{}, ErrTargetProtocol
	}
	out := FilePeerDecision{State: op.State, Until: op.ExpiresAt.AsTime()}
	switch op.State {
	case wire.FileOperationState_FILE_OPERATION_STATE_WAITING_FOR_PEER:
		if len(reply.PeerSpkiSha256) != 0 {
			return FilePeerDecision{}, ErrTargetProtocol
		}
	case wire.FileOperationState_FILE_OPERATION_STATE_AUTHORIZED:
		if len(reply.PeerSpkiSha256) != sha256.Size || bytes.Equal(reply.PeerSpkiSha256, local[:]) {
			return FilePeerDecision{}, ErrTargetProtocol
		}
		copy(out.PeerKey[:], reply.PeerSpkiSha256)
		if out.PeerKey == [sha256.Size]byte{} {
			return FilePeerDecision{}, ErrTargetProtocol
		}
	default:
		return FilePeerDecision{}, ErrTargetDenied
	}
	return out, nil
}

func (f *FileGrants) AuthorizeTransfer(parent context.Context, p state.Profile, o state.FileOffer, key [sha256.Size]byte) (FilePeerDecision, error) {
	peer := o.RecipientNode
	if !p.FileSender(o, f.now()) {
		if !p.FileRecipient(o, f.now()) {
			return FilePeerDecision{}, ErrTargetDenied
		}
		peer = o.SenderNode
	}
	return f.authorizeAccess(parent, p, transferAccess(o), peer, key)
}

func (f *FileGrants) authorizeAccess(parent context.Context, p state.Profile, a FileAccess, peer string, key [sha256.Size]byte) (FilePeerDecision, error) {
	if key == [sha256.Size]byte{} {
		return FilePeerDecision{}, ErrTargetProtocol
	}
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	body := &wire.AuthorizeFileOperationRequest{NodeId: p.Attempt.NodeID, NetworkId: p.Attempt.NetworkID, OperationId: a.Operation, GrantId: a.Grant, ResourceId: a.Resource, GrantRevision: a.Revision, PeerNodeId: peer, Action: a.Action, EndpointSpkiSha256: key[:]}
	auth, err := f.deviceProof(ctx, p, rpc.FileOperationServiceAuthorizeFileOperationProcedure, body)
	if err != nil {
		return FilePeerDecision{}, err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", auth)
	client := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options())
	reply, err := client.AuthorizeFileOperation(ctx, req)
	if err != nil {
		return FilePeerDecision{}, targetQueryError(err)
	}
	if err = ctx.Err(); err != nil {
		return FilePeerDecision{}, err
	}
	return peerDecision(a, key, reply.Msg, f.now())
}

// TransferResult reconciles the original immutable operation even after its
// data-access deadline. A receipt read never provides a peer key.
func (f *FileGrants) TransferResult(parent context.Context, p state.Profile, o state.FileOffer) (wire.FileOperationState, error) {
	if !p.FileSender(o, f.now()) && !p.FileRecipient(o, f.now()) {
		return 0, ErrTargetDenied
	}
	return f.operationResult(parent, p, transferAccess(o))
}
func (f *FileGrants) FolderResult(parent context.Context, p state.Profile, a FileAccess) (wire.FileOperationState, error) {
	if p.Attempt == nil || p.Attempt.NodeID != a.RecipientNode || a.OwnerNode == a.RecipientNode {
		return 0, ErrTargetDenied
	}
	return f.operationResult(parent, p, a)
}
func (f *FileGrants) operationResult(parent context.Context, p state.Profile, a FileAccess) (wire.FileOperationState, error) {
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	body := &wire.GetFileOperationRequest{NodeId: p.Attempt.NodeID, NetworkId: p.Attempt.NetworkID, OperationId: a.Operation}
	auth, err := f.deviceProof(ctx, p, rpc.FileOperationServiceGetFileOperationProcedure, body)
	if err != nil {
		return 0, err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", auth)
	client := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options())
	reply, err := client.GetFileOperation(ctx, req)
	if err != nil {
		return 0, targetQueryError(err)
	}
	op := reply.Msg.GetOperation()
	if !knownRPC(reply.Msg.ProtoReflect()) || !a.matches(op) || op.State < wire.FileOperationState_FILE_OPERATION_STATE_WAITING_FOR_PEER || op.State > wire.FileOperationState_FILE_OPERATION_STATE_RESTRICTED {
		return 0, ErrTargetProtocol
	}
	return op.State, ctx.Err()
}

// ReconcileSend accepts terminal delivery only from the original operation's
// Coordinator receipt. Restriction can race a save that the receiver has yet to report.
func (f *FileGrants) ReconcileSend(ctx context.Context, p state.Profile, s state.FileSend) (ipc.FileDeliveryState, error) {
	remote, err := f.TransferResult(ctx, p, s.Offer)
	if err != nil {
		return s.State, err
	}
	if s.CancelCommand != "" && (remote == wire.FileOperationState_FILE_OPERATION_STATE_WAITING_FOR_PEER || remote == wire.FileOperationState_FILE_OPERATION_STATE_AUTHORIZED) {
		remote, err = f.stopSend(ctx, p, s)
		if err != nil {
			return s.State, err
		}
	}
	switch remote {
	case wire.FileOperationState_FILE_OPERATION_STATE_COMPLETED:
		return state.FileDelivered, nil
	case wire.FileOperationState_FILE_OPERATION_STATE_FAILED:
		return state.FileFailed, nil
	case wire.FileOperationState_FILE_OPERATION_STATE_CANCELLED:
		return state.FileCancelled, nil
	case wire.FileOperationState_FILE_OPERATION_STATE_RESTRICTED:
		if s.State == ipc.FileDeliveryState_FILE_DELIVERY_STATE_TRANSFERRING || s.State == ipc.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED {
			return ipc.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED, nil
		}
		return state.FileRestricted, nil
	default:
		return s.State, nil
	}
}

func (f *FileGrants) stopSend(parent context.Context, p state.Profile, s state.FileSend) (wire.FileOperationState, error) {
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	if !p.FileSender(s.Offer, f.now()) || !fileUUID(s.CancelCommand) {
		return 0, ErrTargetDenied
	}
	body := &wire.ReportFileOperationRequest{NodeId: s.Offer.SenderNode, NetworkId: s.Offer.Network, OperationId: s.Offer.Operation, GrantRevision: s.Offer.Revision, EventId: s.CancelCommand, Result: wire.FileOperationResult_FILE_OPERATION_RESULT_CANCELLED}
	auth, err := f.deviceProof(ctx, p, rpc.FileOperationServiceReportFileOperationProcedure, body)
	if err != nil {
		return 0, err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", auth)
	client := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options())
	reply, err := client.ReportFileOperation(ctx, req)
	if err != nil {
		return 0, targetQueryError(err)
	}
	op := reply.Msg.GetOperation()
	if !knownRPC(reply.Msg.ProtoReflect()) || !matchingTransfer(s.Offer, op) || (op.State != wire.FileOperationState_FILE_OPERATION_STATE_CANCELLED && op.State != wire.FileOperationState_FILE_OPERATION_STATE_RESTRICTED) {
		return 0, ErrTargetProtocol
	}
	return op.State, ctx.Err()
}
