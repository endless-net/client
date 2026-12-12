package localapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RemoteAccessControl interface {
	List(context.Context, state.Profile, string, string) (*wire.ListRemoteAccessOptionsResponse, error)
	Prepare(context.Context, state.Profile, string, *wire.RemoteAccessTarget, *timestamppb.Timestamp) (*wire.PrepareRemoteAccessResponse, error)
	Verify(context.Context, state.Profile, string, string, string) error
	Activate(context.Context, state.Profile, string) (*wire.ActivateRemoteAccessResponse, error)
	Get(context.Context, state.Profile, string) (*wire.GetRemoteAccessStateResponse, error)
	Close(context.Context, state.Profile, string) (*wire.CloseRemoteAccessResponse, error)
}

func remoteRPCError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, control.ErrSessionDenied):
		return status.Error(codes.Unauthenticated, "client.remote.session_required")
	case errors.Is(err, control.ErrTargetDenied):
		return status.Error(codes.PermissionDenied, "client.remote.denied")
	case errors.Is(err, control.ErrRemoteStepUp):
		return status.Error(codes.FailedPrecondition, "client.remote.confirmation_required")
	case errors.Is(err, control.ErrRemoteConflict):
		return status.Error(codes.AlreadyExists, "client.remote.conflict")
	default:
		return status.Error(codes.Unavailable, "client.remote.unavailable")
	}
}

func remoteInput() error  { return status.Error(codes.InvalidArgument, "client.remote.invalid_request") }
func remoteDenied() error { return status.Error(codes.PermissionDenied, "client.remote.denied") }
func knownRemote(m proto.Message) bool {
	return m != nil && m.ProtoReflect().IsValid() && len(m.ProtoReflect().GetUnknown()) == 0
}
func validRemoteTarget(t *api.RemoteAccessTarget) bool {
	return knownRemote(t) && t.AccountId != "" && t.NetworkId != "" && t.NodeId != "" && t.Port > 0 && t.Port <= 65535 &&
		(t.Protocol == api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH || t.Protocol == api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP)
}
func remoteTarget(t *wire.RemoteAccessTarget) *api.RemoteAccessTarget {
	return &api.RemoteAccessTarget{AccountId: t.GetAccountId(), NetworkId: t.GetNetworkId(), NodeId: t.GetTargetNodeId(), Protocol: api.RemoteAccessProtocol(t.GetProtocol()), Port: t.GetTargetPort()}
}

func (c *Controller) remoteProfile(s *state.State, os localipc.Principal, ref *api.ProfileRef) (state.Profile, state.SessionCredentials, error) {
	var none state.SessionCredentials
	if err := owner(s, os, false); err != nil {
		return state.Profile{}, none, err
	}
	if c.config.RemoteAccess == nil {
		return state.Profile{}, none, status.Error(codes.Unimplemented, "client.remote.unavailable")
	}
	if !knownRemote(ref) || !validID(ref.ProfileId) {
		return state.Profile{}, none, remoteInput()
	}
	p, ok := s.Profiles[ref.ProfileId]
	if !ok || p.ID != s.ActiveProfileID || p.JoinReceipt != nil || p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || p.Attempt.Owner != os.SID {
		return state.Profile{}, none, remoteDenied()
	}
	session, err := p.CurrentSession()
	if err != nil || session.UserID == "" || session.SessionID == "" || session.Access == "" || !c.config.Now().Before(session.ExpiresAt) {
		return state.Profile{}, none, remoteRPCError(control.ErrSessionDenied)
	}
	return p, session, nil
}

func (c *Controller) ListRemoteAccessOptions(ctx context.Context, req *api.ListRemoteAccessOptionsRequest) (*api.ListRemoteAccessOptionsResponse, error) {
	os, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if !knownRemote(req) || req.TargetNodeId == "" || len(req.PageToken) > 4096 {
		return nil, remoteInput()
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, session, err := c.remoteProfile(&s, os, req.Profile)
	if err != nil {
		return nil, err
	}
	page, err := c.config.RemoteAccess.List(ctx, p, req.TargetNodeId, req.PageToken)
	if err != nil {
		return nil, remoteRPCError(err)
	}
	if page == nil || len(page.Targets) > 32 || len(page.NextPageToken) > 4096 || page.NextPageToken != "" && page.NextPageToken == req.PageToken {
		return nil, remoteRPCError(control.ErrTargetProtocol)
	}
	out := &api.ListRemoteAccessOptionsResponse{NextPageToken: page.NextPageToken}
	for _, raw := range page.Targets {
		target := remoteTarget(raw)
		if !validRemoteTarget(target) || target.AccountId != p.Attempt.AccountID || target.NetworkId != p.Attempt.NetworkID || target.NodeId != req.TargetNodeId || target.NodeId == p.Attempt.NodeID {
			return nil, remoteRPCError(control.ErrTargetProtocol)
		}
		if c.config.Build.Platform == api.Platform_PLATFORM_ANDROID && target.Protocol != api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP {
			continue
		}
		out.Options = append(out.Options, target)
	}
	current, err := c.store.Load(ctx)
	defer clearProfileKeys(current)
	if err != nil {
		return nil, rpcError(err)
	}
	latest, user, err := c.remoteProfile(&current, os, req.Profile)
	if err != nil {
		return nil, err
	}
	if user.UserID != session.UserID || user.SessionID != session.SessionID || latest.Secrets.RegistrationID != p.Secrets.RegistrationID {
		return nil, remoteDenied()
	}
	return out, nil
}

func remoteViewValid(v *api.RemoteAccessView) bool {
	var zero [32]byte
	return knownRemote(v) && knownRemote(v.Profile) && validID(v.Profile.ProfileId) && validID(v.AttemptId) && len(v.ViewSecret) == len(zero) && !bytes.Equal(v.ViewSecret, zero[:])
}

func (c *Controller) checkView(s *state.State, os localipc.Principal, v *api.RemoteAccessView) (state.Profile, state.RemoteView, error) {
	var zero state.RemoteView
	if !remoteViewValid(v) {
		return state.Profile{}, zero, remoteInput()
	}
	p, session, err := c.remoteProfile(s, os, v.Profile)
	if err != nil {
		return state.Profile{}, zero, err
	}
	old, ok := p.RemoteViews[v.AttemptId]
	if !ok || !old.Matches(v.ViewSecret) || old.Runtime != c.config.RuntimeID || old.User != session.UserID || old.Session != session.SessionID || old.Registration != p.Secrets.RegistrationID ||
		old.Source != p.Attempt.NodeID || old.Account != p.Attempt.AccountID || old.Network != p.Attempt.NetworkID {
		return state.Profile{}, zero, remoteDenied()
	}
	return p, old, nil
}

func (c *Controller) reserveRemoteView(ctx context.Context, os localipc.Principal, req *api.PrepareRemoteAccessRequest) error {
	if !knownRemote(req) || !remoteViewValid(req.View) || !validRemoteTarget(req.Target) || !knownRemote(req.Mutation) {
		return remoteInput()
	}
	if err := c.mutation(req.Mutation); err != nil {
		return err
	}
	var until time.Time
	if ts := req.RequestedAccessUntil; ts != nil {
		if !knownRemote(ts) || ts.CheckValid() != nil {
			return remoteInput()
		}
		until = ts.AsTime()
	}
	v, t := req.View, req.Target
	err := c.store.UpdateCurrent(ctx, func(s *state.State) error {
		p, user, err := c.remoteProfile(s, os, v.Profile)
		if err != nil {
			return err
		}
		if t.AccountId != p.Attempt.AccountID || t.NetworkId != p.Attempt.NetworkID || t.NodeId == p.Attempt.NodeID {
			return remoteDenied()
		}
		now := c.config.Now()
		receipt := state.RemoteView{Runtime: c.config.RuntimeID, User: user.UserID, Session: user.SessionID, Registration: p.Secrets.RegistrationID, Source: p.Attempt.NodeID,
			Account: t.AccountId, Network: t.NetworkId, Target: t.NodeId, Protocol: t.Protocol, Port: t.Port, SecretHash: sha256.Sum256(v.ViewSecret), PreparedAt: now.UTC(), RequestedUntil: until}
		if old, ok := p.RemoteViews[v.AttemptId]; ok {
			receipt.PreparedAt = old.PreparedAt
			if old != receipt || !now.Before(old.RetainUntil()) {
				return remoteDenied()
			}
			return errReplay
		}
		if s.Revision != req.Mutation.ExpectedRevision {
			return state.ErrStale
		}
		if !until.IsZero() && !now.Before(until) {
			return remoteInput()
		}
		if p.RemoteViews == nil {
			p.RemoteViews = map[string]state.RemoteView{}
		}
		for id, old := range p.RemoteViews {
			if !now.Before(old.RetainUntil()) {
				delete(p.RemoteViews, id)
			}
		}
		p.RemoteViews[v.AttemptId] = receipt
		s.Profiles[p.ID] = p
		return nil
	})
	if errors.Is(err, errReplay) || err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	return rpcError(err)
}

// Check the current protected profile again after each potentially blocking
// authority call. A different local owner or native login never inherits it.
func withRemoteView[T any](ctx context.Context, c *Controller, os localipc.Principal, v *api.RemoteAccessView, run func(state.Profile, state.RemoteView) (*T, error)) (*T, error) {
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, receipt, err := c.checkView(&s, os, v)
	if err != nil {
		return nil, err
	}
	out, err := run(p, receipt)
	if err != nil {
		return nil, remoteRPCError(err)
	}
	latest, err := c.store.Load(ctx)
	defer clearProfileKeys(latest)
	if err != nil {
		return nil, rpcError(err)
	}
	if _, _, err = c.checkView(&latest, os, v); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Controller) PrepareRemoteAccess(ctx context.Context, req *api.PrepareRemoteAccessRequest) (*api.PrepareRemoteAccessResponse, error) {
	os, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if c.config.Build.Platform == api.Platform_PLATFORM_ANDROID && req.GetTarget().GetProtocol() != api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP {
		return nil, remoteDenied()
	}
	if err = c.reserveRemoteView(ctx, os, req); err != nil {
		return nil, err
	}
	return withRemoteView(ctx, c, os, req.View, func(p state.Profile, b state.RemoteView) (*api.PrepareRemoteAccessResponse, error) {
		target := &wire.RemoteAccessTarget{AccountId: b.Account, NetworkId: b.Network, TargetNodeId: b.Target, Protocol: wire.RemoteAccessProtocol(b.Protocol), TargetPort: b.Port}
		until := b.RetainUntil()
		if !b.RequestedUntil.IsZero() && b.RequestedUntil.Before(until) {
			until = b.RequestedUntil
		}
		response, err := c.config.RemoteAccess.Prepare(ctx, p, req.View.AttemptId, target, timestamppb.New(until))
		if err != nil {
			return nil, err
		}
		snap, err := projectRemote(b, req.View.AttemptId, response.GetAttempt())
		return &api.PrepareRemoteAccessResponse{Attempt: snap}, err
	})
}
