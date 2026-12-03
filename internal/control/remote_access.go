package control

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	device "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
	id "github.com/endless-net/identity/api/v1"
	idrpc "github.com/endless-net/identity/api/v1/identityapiconnect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// RemoteAccess calls only the installed profile's authenticated control origin.
// User operations bind the bearer digest into the registered device signature.
type RemoteAccess struct {
	http          *http.Client
	announcements Announcements
	maxBytes      int
	now           func() time.Time
}

func NewRemoteAccess(client *http.Client, announcements Announcements, maxBytes int, now func() time.Time) (*RemoteAccess, error) {
	if announcements == nil || now == nil {
		return nil, ErrBootstrap
	}
	b, err := NewBootstrap(client, int64(maxBytes), now)
	if err != nil {
		return nil, err
	}
	return &RemoteAccess{b.client, announcements, maxBytes, now}, nil
}

func (r *RemoteAccess) options() connect.ClientOption {
	return connect.WithClientOptions(RPCDiagnostics(r.http), connect.WithReadMaxBytes(r.maxBytes), connect.WithSendMaxBytes(r.maxBytes))
}

func (r *RemoteAccess) trusted(ctx context.Context, p state.Profile) error {
	if p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || p.Secrets.RegistrationID == "" || p.Attempt.NodeID == "" || p.Attempt.NetworkID == "" {
		return ErrSessionDenied
	}
	a, err := r.announcements.Fetch(ctx, p.ControlOrigin)
	if err != nil || !a.MatchesProfile(p, r.now()) {
		return ErrBootstrap
	}
	return ctx.Err()
}

// A fresh challenge is checked against the registration from protected storage.
// This also lets the original device report an actual stop after its user grant ends.
func (r *RemoteAccess) proof(ctx context.Context, p state.Profile, method string, body proto.Message) (string, error) {
	identity, err := p.RegistrationIdentity(r.maxBytes)
	if err != nil || len(p.Keys.IdentityPrivate) != ed25519.PrivateKeySize {
		return "", ErrSessionDenied
	}
	node := rpc.NewConnectivityServiceClient(r.http, p.ControlOrigin, r.options())
	ch, err := node.GetDeviceChallenge(ctx, connect.NewRequest(&wire.GetDeviceChallengeRequest{NetworkId: p.Attempt.NetworkID, NodeId: p.Attempt.NodeID}))
	if err != nil {
		return "", remoteAccessError(err)
	}
	m := ch.Msg
	if !knownRPC(m.ProtoReflect()) || m.RegistrationId != p.Secrets.RegistrationID || m.ExpiresAt.CheckValid() != nil || !r.now().Before(m.ExpiresAt.AsTime()) {
		return "", ErrTargetProtocol
	}
	reg := device.DeviceRegistration{Origin: p.ControlOrigin, Network: p.Attempt.NetworkID, Node: p.Attempt.NodeID, RegistrationID: m.RegistrationId, WireGuardKey: identity.PublicKey, IdentityKey: identity.IdentityPublicKey}
	auth, err := reg.Authorization(p.Keys.IdentityPrivate, method, m.Challenge, body)
	if err != nil {
		return "", ErrTargetProtocol
	}
	return auth, nil
}

func remoteAccessError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), connect.CodeOf(err) == connect.CodeCanceled:
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded), connect.CodeOf(err) == connect.CodeDeadlineExceeded:
		return context.DeadlineExceeded
	}
	switch connect.CodeOf(err) {
	case connect.CodeUnauthenticated:
		return ErrSessionDenied
	case connect.CodePermissionDenied, connect.CodeNotFound:
		return ErrTargetDenied
	case connect.CodeAborted:
		return ErrRemoteConflict
	case connect.CodeFailedPrecondition:
		return ErrRemoteStepUp
	case connect.CodeInvalidArgument:
		return ErrTargetProtocol
	default:
		return ErrRemoteUnavailable
	}
}

var (
	ErrRemoteStepUp      = errors.New("remote access confirmation required")
	ErrRemoteUnavailable = errors.New("remote access unavailable")
	ErrRemoteConflict    = errors.New("remote access attempt conflicts")
)

func remoteUserCall[Req, Res any](parent context.Context, r *RemoteAccess, p state.Profile, method string,
	makeBody func(*wire.RemoteAccessCaller) *Req,
	send func(rpc.RemoteAccessSessionServiceClient, context.Context, *connect.Request[Req]) (*connect.Response[Res], error),
) (*Res, error) {
	session, err := p.CurrentSession()
	if err != nil || p.JoinReceipt != nil || session.Access == "" || session.SessionID == "" || session.UserID == "" || !r.now().Before(session.ExpiresAt) {
		return nil, ErrSessionDenied
	}
	ctx, cancel := context.WithTimeout(parent, min(limits.LeaseLifetime, session.ExpiresAt.Sub(r.now())))
	defer cancel()
	if err := r.trusted(ctx, p); err != nil {
		return nil, err
	}
	digest := sha256.Sum256([]byte(session.Access))
	body := makeBody(&wire.RemoteAccessCaller{SourceNodeId: p.Attempt.NodeID, BearerSha256: digest[:]})
	proof, err := r.proof(ctx, p, method, any(body).(proto.Message))
	if err != nil {
		return nil, err
	}
	req := bearer(body, session.Access)
	req.Header().Set("Endlessnet-Device-Proof", proof)
	client := rpc.NewRemoteAccessSessionServiceClient(r.http, p.ControlOrigin, r.options())
	out, err := send(client, ctx, req)
	if err != nil {
		return nil, remoteAccessError(err)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !r.now().Before(session.ExpiresAt) {
		return nil, ErrSessionDenied
	}
	if !knownRPC(any(out.Msg).(proto.Message).ProtoReflect()) {
		return nil, ErrTargetProtocol
	}
	return out.Msg, nil
}

func (r *RemoteAccess) List(ctx context.Context, p state.Profile, node, page string) (*wire.ListRemoteAccessOptionsResponse, error) {
	return remoteUserCall(ctx, r, p, rpc.RemoteAccessSessionServiceListRemoteAccessOptionsProcedure, func(c *wire.RemoteAccessCaller) *wire.ListRemoteAccessOptionsRequest {
		return &wire.ListRemoteAccessOptionsRequest{Caller: c, AccountId: p.Attempt.AccountID, NetworkId: p.Attempt.NetworkID, TargetNodeId: node, PageToken: page}
	}, rpc.RemoteAccessSessionServiceClient.ListRemoteAccessOptions)
}

func (r *RemoteAccess) Prepare(ctx context.Context, p state.Profile, attempt string, target *wire.RemoteAccessTarget, until *timestamppb.Timestamp) (*wire.PrepareRemoteAccessResponse, error) {
	return remoteUserCall(ctx, r, p, rpc.RemoteAccessSessionServicePrepareRemoteAccessProcedure, func(c *wire.RemoteAccessCaller) *wire.PrepareRemoteAccessRequest {
		return &wire.PrepareRemoteAccessRequest{Caller: c, AttemptId: attempt, Target: target, RequestedAccessUntil: until}
	}, rpc.RemoteAccessSessionServiceClient.PrepareRemoteAccess)
}
func (r *RemoteAccess) Verify(ctx context.Context, p state.Profile, attempt, challenge, code string) error {
	s, err := p.CurrentSession()
	if err != nil || p.JoinReceipt != nil || s.SessionID == "" || s.UserID == "" || s.Access == "" || !r.now().Before(s.ExpiresAt) {
		return ErrSessionDenied
	}
	ctx, cancel := context.WithTimeout(ctx, min(limits.LeaseLifetime, s.ExpiresAt.Sub(r.now())))
	defer cancel()
	if err := r.trusted(ctx, p); err != nil {
		return err
	}
	client := idrpc.NewNativeRemoteAccessMFAServiceClient(r.http, p.ControlOrigin, r.options())
	out, err := client.VerifyRemoteAccessStepUp(ctx, bearer(&id.VerifyRemoteAccessStepUpRequest{AttemptId: attempt, ChallengeId: challenge, TotpCode: code}, s.Access))
	if err != nil {
		return remoteAccessError(err)
	}
	if !knownRPC(out.Msg.ProtoReflect()) || !r.now().Before(s.ExpiresAt) {
		return ErrTargetProtocol
	}
	return ctx.Err()
}
func (r *RemoteAccess) Activate(ctx context.Context, p state.Profile, attempt string) (*wire.ActivateRemoteAccessResponse, error) {
	return remoteUserCall(ctx, r, p, rpc.RemoteAccessSessionServiceActivateRemoteAccessProcedure, func(c *wire.RemoteAccessCaller) *wire.ActivateRemoteAccessRequest {
		return &wire.ActivateRemoteAccessRequest{Caller: c, AttemptId: attempt}
	}, rpc.RemoteAccessSessionServiceClient.ActivateRemoteAccess)
}
func (r *RemoteAccess) Get(ctx context.Context, p state.Profile, attempt string) (*wire.GetRemoteAccessStateResponse, error) {
	return remoteUserCall(ctx, r, p, rpc.RemoteAccessSessionServiceGetRemoteAccessStateProcedure, func(c *wire.RemoteAccessCaller) *wire.GetRemoteAccessStateRequest {
		return &wire.GetRemoteAccessStateRequest{Caller: c, AttemptId: attempt}
	}, rpc.RemoteAccessSessionServiceClient.GetRemoteAccessState)
}
func (r *RemoteAccess) Close(ctx context.Context, p state.Profile, attempt string) (*wire.CloseRemoteAccessResponse, error) {
	return remoteUserCall(ctx, r, p, rpc.RemoteAccessSessionServiceCloseRemoteAccessProcedure, func(c *wire.RemoteAccessCaller) *wire.CloseRemoteAccessRequest {
		return &wire.CloseRemoteAccessRequest{Caller: c, AttemptId: attempt}
	}, rpc.RemoteAccessSessionServiceClient.CloseRemoteAccess)
}

func remoteDeviceCall[Req, Res any](parent context.Context, r *RemoteAccess, p state.Profile, method string, body *Req,
	send func(rpc.RemoteAccessDeviceServiceClient, context.Context, *connect.Request[Req]) (*connect.Response[Res], error),
) (*Res, error) {
	ctx, cancel := context.WithTimeout(parent, limits.LeaseLifetime)
	defer cancel()
	if err := r.trusted(ctx, p); err != nil {
		return nil, err
	}
	auth, err := r.proof(ctx, p, method, any(body).(proto.Message))
	if err != nil {
		return nil, err
	}
	req := connect.NewRequest(body)
	req.Header().Set("Authorization", auth)
	out, err := send(rpc.NewRemoteAccessDeviceServiceClient(r.http, p.ControlOrigin, r.options()), ctx, req)
	if err != nil {
		return nil, remoteAccessError(err)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !knownRPC(any(out.Msg).(proto.Message).ProtoReflect()) {
		return nil, ErrTargetProtocol
	}
	return out.Msg, nil
}

func (r *RemoteAccess) Check(ctx context.Context, p state.Profile, req *wire.CheckRemoteAccessChannelRequest) (*wire.CheckRemoteAccessChannelResponse, error) {
	started := r.now()
	out, err := remoteDeviceCall(ctx, r, p, rpc.RemoteAccessDeviceServiceCheckRemoteAccessChannelProcedure, req, rpc.RemoteAccessDeviceServiceClient.CheckRemoteAccessChannel)
	if err != nil {
		return nil, err
	}
	if err := validateRemoteCheck(p, req, out, started, r.now()); err != nil {
		return nil, err
	}
	return out, nil
}

// The destination is taken from a fresh decision for this registration and
// exporter. A socket address supplied by a peer is never an authorization.
func validateRemoteCheck(p state.Profile, req *wire.CheckRemoteAccessChannelRequest, out *wire.CheckRemoteAccessChannelResponse, started, now time.Time) error {
	if p.Attempt == nil || out == nil || req.GetChannel() == nil || !now.Before(started.Add(limits.LeaseLifetime)) || now.Before(started) {
		return ErrTargetProtocol
	}
	nonce := out.NextPresenceChallenge
	var zero [sha256.Size]byte
	if len(nonce) != 0 && (len(nonce) != len(zero) || bytes.Equal(nonce, zero[:])) {
		return ErrTargetProtocol
	}
	if out.Lease == nil {
		return nil // Rendezvous in progress. Neither endpoint may forward bytes.
	}
	l := out.Lease
	if _, err := limits.Deadline(req.Channel, l, started, now); err != nil {
		return ErrTargetProtocol
	}
	t := l.GetTarget()
	if t == nil || t.AccountId != p.Attempt.AccountID || t.NetworkId != p.Attempt.NetworkID ||
		t.TargetPort == 0 || t.TargetPort > 65535 || t.TargetNodeId == "" || l.SourceNodeId == "" ||
		l.SourceNodeId == t.TargetNodeId || l.TargetServerName == "" ||
		(t.Protocol != wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH && t.Protocol != wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP) {
		return ErrTargetProtocol
	}
	switch p.Attempt.NodeID {
	case l.SourceNodeId:
		if req.Channel.PeerNodeId == t.TargetNodeId && len(nonce) != 0 {
			return nil
		}
	case t.TargetNodeId:
		if req.Channel.PeerNodeId == l.SourceNodeId && len(nonce) == 0 && len(req.PresenceChallenge) == 0 {
			return nil
		}
	}
	return ErrTargetProtocol
}
func (r *RemoteAccess) Stop(ctx context.Context, p state.Profile, req *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
	return remoteDeviceCall(ctx, r, p, rpc.RemoteAccessDeviceServiceReportRemoteAccessStopProcedure, req, rpc.RemoteAccessDeviceServiceClient.ReportRemoteAccessStop)
}
