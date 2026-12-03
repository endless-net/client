package control

import (
	"context"
	"crypto/ed25519"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	device "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
)

func (f *FileGrants) deviceProof(ctx context.Context, p state.Profile, method string, body proto.Message) (string, error) {
	if p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || p.Secrets.RegistrationID == "" || len(p.Keys.IdentityPrivate) != ed25519.PrivateKeySize {
		return "", ErrSessionDenied
	}
	identity, err := p.RegistrationIdentity(f.maxBytes)
	if err != nil {
		return "", ErrSessionDenied
	}
	announcement, err := f.trust.Fetch(ctx, p.ControlOrigin)
	if err != nil || !announcement.MatchesProfile(p, f.now()) {
		return "", ErrBootstrap
	}
	node := rpc.NewConnectivityServiceClient(f.http, p.ControlOrigin, f.options())
	reply, err := node.GetDeviceChallenge(ctx, connect.NewRequest(&wire.GetDeviceChallengeRequest{NodeId: p.Attempt.NodeID, NetworkId: p.Attempt.NetworkID}))
	if err != nil {
		return "", targetQueryError(err)
	}
	ch := reply.Msg
	if !knownRPC(ch.ProtoReflect()) || ch.RegistrationId != p.Secrets.RegistrationID || ch.ExpiresAt.CheckValid() != nil || !f.now().Before(ch.ExpiresAt.AsTime()) {
		return "", ErrTargetProtocol
	}
	reg := device.DeviceRegistration{Origin: p.ControlOrigin, Network: p.Attempt.NetworkID, Node: p.Attempt.NodeID, RegistrationID: ch.RegistrationId, WireGuardKey: identity.PublicKey, IdentityKey: identity.IdentityPublicKey}
	proof, err := reg.Authorization(p.Keys.IdentityPrivate, method, ch.Challenge, body)
	if err != nil {
		return "", ErrTargetProtocol
	}
	return proof, nil
}

func (f *FileGrants) options() connect.ClientOption {
	return connect.WithClientOptions(RPCDiagnostics(f.http), connect.WithReadMaxBytes(f.maxBytes), connect.WithSendMaxBytes(f.maxBytes))
}

func receiptRequest(p state.Profile, r state.FileReceipt, now time.Time) (*wire.ReportFileOperationRequest, wire.FileOperationState, error) {
	if !p.FileRecipient(r.Offer, now) {
		return nil, 0, ErrTargetDenied
	}
	event := r.Offer.Operation
	var result wire.FileOperationResult
	var expected wire.FileOperationState
	switch r.State {
	case state.FileDelivered:
		result, expected = wire.FileOperationResult_FILE_OPERATION_RESULT_COMPLETED, wire.FileOperationState_FILE_OPERATION_STATE_COMPLETED
	case state.FileCancelled:
		result, expected = wire.FileOperationResult_FILE_OPERATION_RESULT_CANCELLED, wire.FileOperationState_FILE_OPERATION_STATE_CANCELLED
		event = r.CancelCommand
	case state.FileFailed:
		result, expected = wire.FileOperationResult_FILE_OPERATION_RESULT_FAILED, wire.FileOperationState_FILE_OPERATION_STATE_FAILED
	default:
		return nil, 0, ErrTargetDenied
	}
	if !fileUUID(event) || !fileUUID(r.Offer.Operation) || r.Offer.Revision == 0 {
		return nil, 0, ErrTargetProtocol
	}
	return &wire.ReportFileOperationRequest{NodeId: r.Offer.RecipientNode, NetworkId: r.Offer.Network, OperationId: r.Offer.Operation, GrantRevision: r.Offer.Revision, EventId: event, Result: result}, expected, nil
}

func matchingTransfer(o state.FileOffer, op *wire.FileOperation) bool {
	return transferAccess(o).matches(op)
}

// ReportReceipt uses only the verified receiver's protected record. A lost
// response is retried with the same event ID, including after grant expiry.
func (f *FileGrants) ReportReceipt(parent context.Context, p state.Profile, r state.FileReceipt) error {
	body, expected, err := receiptRequest(p, r, f.now())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, f.http.Timeout)
	defer cancel()
	auth, err := f.deviceProof(ctx, p, rpc.FileOperationServiceReportFileOperationProcedure, body)
	if err != nil {
		return err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", auth)
	operations := rpc.NewFileOperationServiceClient(f.http, p.ControlOrigin, f.options())
	reply, err := operations.ReportFileOperation(ctx, req)
	if err != nil {
		return targetQueryError(err)
	}
	op := reply.Msg.GetOperation()
	if !knownRPC(reply.Msg.ProtoReflect()) || !matchingTransfer(r.Offer, op) || op.State != expected {
		return ErrTargetProtocol
	}
	return ctx.Err()
}
