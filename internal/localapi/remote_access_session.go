package localapi

import (
	"context"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func projectRemote(b state.RemoteView, id string, m *wire.RemoteAccessSnapshot) (*api.RemoteAccessSnapshot, error) {
	if !knownRemote(m) || m.AttemptId != id || m.SourceNodeId != b.Source || !knownRemote(m.Target) ||
		m.Target.AccountId != b.Account || m.Target.NetworkId != b.Network || m.Target.TargetNodeId != b.Target || m.Target.TargetPort != b.Port || int32(m.Target.Protocol) != int32(b.Protocol) {
		return nil, control.ErrTargetProtocol
	}
	for _, t := range []*timestamppb.Timestamp{m.AccessUntil, m.ChallengeExpiresAt, m.CloseAcceptedAt, m.StopConfirmedAt} {
		if t != nil && (!knownRemote(t) || t.CheckValid() != nil) {
			return nil, control.ErrTargetProtocol
		}
	}
	var phase api.RemoteAccessPhase
	switch m.State {
	case wire.RemoteAccessState_REMOTE_ACCESS_STATE_AWAITING_START:
		if m.ChallengeId != "" || m.ChallengeExpiresAt == nil || m.SessionId != "" || m.StreamId != "" || m.CloseAcceptedAt != nil {
			return nil, control.ErrTargetProtocol
		}
		phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_START
	case wire.RemoteAccessState_REMOTE_ACCESS_STATE_AWAITING_STEP_UP:
		if m.ChallengeId == "" || m.ChallengeExpiresAt == nil || m.SessionId != "" || m.StreamId != "" {
			return nil, control.ErrTargetProtocol
		}
		phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_STEP_UP
	case wire.RemoteAccessState_REMOTE_ACCESS_STATE_AUTHORIZED, wire.RemoteAccessState_REMOTE_ACCESS_STATE_ACTIVE:
		if m.SessionId == "" || m.StreamId == "" || m.ChallengeId != "" || m.CloseAcceptedAt != nil {
			return nil, control.ErrTargetProtocol
		}
		// Target login belongs to the protocol engine in the operator's widget.
		phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED
	case wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING:
		if m.CloseAcceptedAt == nil || m.StopConfirmedAt != nil {
			return nil, control.ErrTargetProtocol
		}
		phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_CLOSING
	case wire.RemoteAccessState_REMOTE_ACCESS_STATE_STOPPED:
		if m.CloseAcceptedAt == nil || m.StopConfirmedAt == nil || m.StopConfirmedAt.AsTime().Before(m.CloseAcceptedAt.AsTime()) {
			return nil, control.ErrTargetProtocol
		}
		phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_STOPPED
	case wire.RemoteAccessState_REMOTE_ACCESS_STATE_DENIED:
		phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_DENIED
	default:
		return nil, control.ErrTargetProtocol
	}
	if _, ok := api.RemoteAccessReason_name[int32(m.Reason)]; !ok {
		return nil, control.ErrTargetProtocol
	}
	if phase == api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_START || phase == api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_STEP_UP || phase == api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED {
		if m.AccessUntil == nil || m.TargetServerName == "" || m.Reason != 0 || m.StopConfirmedAt != nil {
			return nil, control.ErrTargetProtocol
		}
	} else if m.Reason == 0 {
		return nil, control.ErrTargetProtocol
	}
	return &api.RemoteAccessSnapshot{AttemptId: id, SessionId: m.SessionId, Target: remoteTarget(m.Target), TargetServerName: m.TargetServerName, Phase: phase, Reason: api.RemoteAccessReason(m.Reason),
		ChallengeExpiresAt: proto.CloneOf(m.ChallengeExpiresAt), AccessUntil: proto.CloneOf(m.AccessUntil), CloseAcceptedAt: proto.CloneOf(m.CloseAcceptedAt), StopConfirmedAt: proto.CloneOf(m.StopConfirmedAt)}, nil
}

func (c *Controller) SubmitRemoteAccessCode(ctx context.Context, req *api.SubmitRemoteAccessCodeRequest) (*api.SubmitRemoteAccessCodeResponse, error) {
	os, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if !knownRemote(req) || len(req.TotpCode) != 6 {
		return nil, remoteInput()
	}
	for _, d := range req.TotpCode {
		if d < '0' || d > '9' {
			return nil, remoteInput()
		}
	}
	return withRemoteView(ctx, c, os, req.View, func(p state.Profile, b state.RemoteView) (*api.SubmitRemoteAccessCodeResponse, error) {
		out, err := c.config.RemoteAccess.Get(ctx, p, req.View.AttemptId)
		if err != nil {
			return nil, err
		}
		m := out.GetAttempt()
		local, err := projectRemote(b, req.View.AttemptId, m)
		if err != nil {
			return nil, err
		}
		if local.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_STEP_UP || !c.config.Now().Before(local.ChallengeExpiresAt.AsTime()) {
			return nil, control.ErrRemoteStepUp
		}
		err = c.config.RemoteAccess.Verify(ctx, p, req.View.AttemptId, m.ChallengeId, req.TotpCode)
		return new(api.SubmitRemoteAccessCodeResponse), err
	})
}

func (c *Controller) ActivateRemoteAccess(ctx context.Context, req *api.ActivateRemoteAccessRequest) (*api.ActivateRemoteAccessResponse, error) {
	os, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if !knownRemote(req) {
		return nil, remoteInput()
	}
	return withRemoteView(ctx, c, os, req.View, func(p state.Profile, b state.RemoteView) (*api.ActivateRemoteAccessResponse, error) {
		out, err := c.config.RemoteAccess.Activate(ctx, p, req.View.AttemptId)
		if err != nil {
			return nil, err
		}
		local, err := projectRemote(b, req.View.AttemptId, out.GetAttempt())
		return &api.ActivateRemoteAccessResponse{Attempt: local}, err
	})
}

func (c *Controller) GetRemoteAccessState(ctx context.Context, req *api.GetRemoteAccessStateRequest) (*api.GetRemoteAccessStateResponse, error) {
	os, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if !knownRemote(req) {
		return nil, remoteInput()
	}
	return withRemoteView(ctx, c, os, req.View, func(p state.Profile, b state.RemoteView) (*api.GetRemoteAccessStateResponse, error) {
		out, err := c.config.RemoteAccess.Get(ctx, p, req.View.AttemptId)
		if err != nil {
			return nil, err
		}
		local, err := projectRemote(b, req.View.AttemptId, out.GetAttempt())
		if err != nil {
			return nil, err
		}
		c.projectLocalStream(local)
		return &api.GetRemoteAccessStateResponse{Attempt: local}, nil
	})
}

func (c *Controller) CloseRemoteAccess(ctx context.Context, req *api.CloseRemoteAccessRequest) (*api.CloseRemoteAccessResponse, error) {
	os, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if !knownRemote(req) {
		return nil, remoteInput()
	}
	return withRemoteView(ctx, c, os, req.View, func(p state.Profile, b state.RemoteView) (*api.CloseRemoteAccessResponse, error) {
		c.fenceRemoteAttempt(req.View.AttemptId, b.RetainUntil())
		out, err := c.config.RemoteAccess.Close(ctx, p, req.View.AttemptId)
		if err != nil {
			return nil, err
		}
		local, err := projectRemote(b, req.View.AttemptId, out.GetAttempt())
		return &api.CloseRemoteAccessResponse{Attempt: local}, err
	})
}

type localRemoteStream struct {
	session     string
	phase       api.RemoteAccessPhase
	cancel      context.CancelFunc
	retainUntil time.Time
}

func (c *Controller) projectLocalStream(s *api.RemoteAccessSnapshot) {
	c.remoteMu.Lock()
	defer c.remoteMu.Unlock()
	live, ok := c.remoteStreams[s.AttemptId]
	if ok && s.Phase == api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED && (live.session == s.SessionId || live.session == "" && live.phase == api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_CLOSING) {
		s.Phase = live.phase
	}
}

// Called with remoteMu held. A closed attempt keeps its tombstone for the
// lifetime of the original protected view receipt.
func (c *Controller) pruneRemoteStreams(now time.Time) {
	if c.remoteStreams == nil {
		c.remoteStreams = map[string]localRemoteStream{}
	}
	for k, v := range c.remoteStreams {
		if !now.Before(v.retainUntil) {
			if v.cancel != nil {
				v.cancel()
			}
			delete(c.remoteStreams, k)
		}
	}
}

func (c *Controller) fenceRemoteAttempt(id string, until time.Time) {
	c.remoteMu.Lock()
	defer c.remoteMu.Unlock()
	now := c.config.Now()
	c.pruneRemoteStreams(now)
	if !now.Before(until) {
		return
	}
	live := c.remoteStreams[id]
	if live.cancel != nil {
		live.cancel()
	}
	live.cancel = nil
	live.retainUntil = until
	live.phase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_CLOSING
	c.remoteStreams[id] = live
}
