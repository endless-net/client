package remotechannel

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	peer "github.com/endless-net/client/api/remote/v1"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
	"google.golang.org/protobuf/proto"
)

type SourceView interface {
	Recv() (*api.OpenRemoteAccessStreamRequest, error)
	Send(*api.OpenRemoteAccessStreamResponse) error
}

var ErrOperatorClosed = errors.New("operator closed remote access")
var ErrSignedOut = errors.New("remote access login ended")

// Serve closes the overlay connection before returning. Returning also releases
// outstanding gRPC view I/O; the receipt waits for those calls to finish.
func (s SourceSession) Serve(ctx context.Context, raw net.Conn, v SourceView) (retErr error) {
	steps := diagnostics.Start(ctx, "remote.source", "validate")
	defer func() { steps.End(retErr) }()
	if s.Authority == nil || s.Stop == nil || s.Clock == nil || s.Permit == nil || s.Permit.Remaining() <= 0 || s.Activated.GetAttempt() == nil {
		if raw != nil {
			_ = raw.Close()
		}
		return errChannel
	}
	m := s.Activated.GetAttempt()
	steps.Next("open_peer")
	p, err := OpenSourcePeer(ctx, raw, s.Profile.Keys.IdentityPrivate, m.GetSessionId(), m.GetStreamId(), m.GetTarget().GetTargetNodeId())
	if err != nil {
		return err
	}
	steps.Next("stream")
	return s.runAndReport(ctx, p, v)
}

func (s SourceSession) runAndReport(ctx context.Context, p *SourcePeer, v SourceView) error {
	var frames sync.WaitGroup
	reason, err := s.run(ctx, p, v, &frames)
	reason = stoppedForPermit(reason, s.Permit)
	if errors.Is(context.Cause(ctx), ErrOperatorClosed) {
		reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_OPERATOR_CLOSED
	}
	// A gRPC Send or Recv can need the handler to return before it unblocks.
	// Keep only the device reporter and public channel binding for the receipt.
	stop, binding := s.Stop, p.binding
	receiptCtx := diagnostics.DetachedContext(ctx)
	go func() {
		frames.Wait()
		_ = sendStopReceipt(receiptCtx, stop, binding, reason)
	}()
	return err
}

type SourceSession struct {
	Profile   state.Profile
	Activated *wire.ActivateRemoteAccessResponse
	Local     *api.RemoteAccessSnapshot
	Started   connectivity.ClockSample
	Clock     connectivity.Clock
	Authority DeviceAuthority
	Stop      StopSender
	Permit    connectivity.RemoteTCPPermit
	Current   func() bool
	// Publish updates the receipt of this same widget only, and fails after a fence.
	Publish func(api.RemoteAccessPhase) bool
}

type received[T any] struct {
	frame T
	err   error
}

// At most one frame per direction waits for the consumer. The underlying
// local RPC is canceled by returning from its handler; the peer connection is
// private to this session and can be interrupted immediately.
func receiveFrames[T any](ctx context.Context, workers *sync.WaitGroup, read func() (T, error)) <-chan received[T] {
	ch := make(chan received[T])
	workers.Go(func() {
		for ctx.Err() == nil {
			frame, err := read()
			select {
			case ch <- received[T]{frame, err}:
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	})
	return ch
}

type sourceCheck struct {
	start  connectivity.ClockSample
	sent   []byte
	result *wire.CheckRemoteAccessChannelResponse
	err    error
}

func (s SourceSession) run(parent context.Context, p *SourcePeer, v SourceView, frames *sync.WaitGroup) (wire.RemoteAccessStopReason, error) {
	ctx, cancel := context.WithCancel(parent)
	var checks sync.WaitGroup
	defer func() { cancel(); p.Close(); checks.Wait() }()
	denied := wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_DENIED
	unavailable := wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_AUTHORITY_UNAVAILABLE
	lost := wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_UI_LOST
	serviceLost := wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SERVICE_UNAVAILABLE
	m := s.Activated.GetAttempt()
	if m == nil || p.binding == nil || m.SessionId != p.binding.SessionId || m.StreamId != p.binding.StreamId ||
		s.Profile.Attempt == nil || m.SourceNodeId != s.Profile.Attempt.NodeID || m.Target.GetTargetNodeId() != p.binding.PeerNodeId ||
		m.AccessUntil.CheckValid() != nil || s.Local.GetSessionId() != m.SessionId || s.Local.GetPhase() != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED ||
		s.Clock == nil || s.Current == nil || s.Permit == nil || s.Publish == nil || s.Authority == nil {
		return denied, errChannel
	}
	session := window{s.Started, min(limits.SessionLifetime, m.AccessUntil.AsTime().Sub(s.Started.Wall))}
	guard := channelGuard{clock: s.Clock, current: func() bool {
		return ctx.Err() == nil && s.Current()
	}, w: window{s.Started, limits.PresenceLifetime}, last: s.Started}
	ui := new(presence)
	if err := ui.rotate(s.Activated.PresenceChallenge, s.Started); err != nil {
		return denied, err
	}
	left := func() time.Duration {
		now, err := s.Clock.Sample()
		if err != nil {
			return 0
		}
		pw := ui.witnessed
		if pw.lifetime == 0 {
			pw = ui.issued
		}
		return min(guard.left(), session.remaining(now), pw.remaining(now), s.Permit.Remaining())
	}
	send := func(frame *api.OpenRemoteAccessStreamResponse) error {
		remaining := left()
		if remaining <= 0 {
			return errChannel
		}
		// A stalled widget occupies at most this frame. The main handler
		// must remain able to close its peer even while IPC Send is blocked.
		done := make(chan error, 1)
		frames.Go(func() {
			if err := ctx.Err(); err != nil {
				done <- err
				return
			}
			done <- v.Send(frame)
		})
		timer := time.NewTimer(remaining)
		defer timer.Stop()
		select {
		case err := <-done:
			return err
		case <-timer.C:
			return errChannel
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	probe := func() error {
		return send(&api.OpenRemoteAccessStreamResponse{Frame: &api.OpenRemoteAccessStreamResponse_PresenceProbe{PresenceProbe: ui.probe}})
	}
	phase := func(phase api.RemoteAccessPhase) error {
		if !s.Publish(phase) {
			return errChannel
		}
		local := proto.CloneOf(s.Local)
		local.Phase = phase
		return send(&api.OpenRemoteAccessStreamResponse{Frame: &api.OpenRemoteAccessStreamResponse_State{State: local}})
	}
	if m.Target.GetTargetPort() == 0 {
		if err := phase(api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_CONSENT); err != nil {
			return lost, err
		}
	}
	if err := probe(); err != nil {
		return lost, err
	}
	local := receiveFrames(ctx, frames, v.Recv)
	remote := receiveFrames(ctx, frames, p.frames.Receive)
	checked := make(chan sourceCheck, 1)
	checking, authorized, ready, login, active := false, false, false, false, false
	nextCheck := time.Now()
	for {
		remaining := left()
		if remaining <= 0 {
			now, err := s.Clock.Sample()
			if err == nil && session.remaining(now) <= 0 {
				return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_EXPIRED, errChannel
			}
			if err == nil && (ui.issued.remaining(now) <= 0 || ui.witnessed.lifetime > 0 && ui.witnessed.remaining(now) <= 0) {
				return lost, errChannel
			}
			return unavailable, errChannel
		}
		if err := p.raw.SetDeadline(time.Now().Add(remaining)); err != nil {
			return serviceLost, err
		}
		if !checking && !time.Now().Before(nextCheck) {
			start, err := s.Clock.Sample()
			if err != nil {
				return unavailable, err
			}
			sent := ui.echo()
			checking = true
			checks.Add(1)
			go func() {
				defer checks.Done()
				bounded, done := context.WithTimeout(ctx, remaining)
				defer done()
				out, err := s.Authority.Check(bounded, s.Profile, &wire.CheckRemoteAccessChannelRequest{Channel: p.binding, PresenceChallenge: sent})
				if err == nil {
					err = bounded.Err()
				}
				checked <- sourceCheck{start, sent, out, err}
			}()
		}
		// Keep early target service bytes under transport backpressure until
		// the local endpoint independently receives a matching lease.
		peerIn := remote
		if ready && !login {
			peerIn = nil
		}
		delay := remaining
		if !checking {
			delay = min(delay, time.Until(nextCheck))
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return lost, ctx.Err()
		case <-timer.C:
			continue
		case r := <-checked:
			timer.Stop()
			checking = false
			if r.err != nil {
				return checkStopReason(r.err), r.err
			}
			now, err := s.Clock.Sample()
			if err != nil || left() <= 0 || r.result == nil {
				return unavailable, errChannel
			}
			rotated, err := ui.checked(r.sent, r.result.NextPresenceChallenge, r.start, now)
			if err != nil {
				return denied, err
			}
			l := r.result.Lease
			if l != nil {
				if ui.witnessed.lifetime == 0 || m.AccountOwnerAccess != l.AccountOwnerAccess || !proto.Equal(m.Target, l.Target) || l.SourceNodeId != m.SourceNodeId || l.TargetServerName != m.TargetServerName {
					return denied, errChannel
				}
				w, err := leaseWindow(r.start, now, p.binding, l)
				if err != nil || !guard.renew(w) {
					return unavailable, errChannel
				}
				authorized = true
			} else if authorized {
				return denied, errChannel
			}
			nextCheck = time.Now().Add(renewalDelay(left()))
			if !authorized {
				nextCheck = time.Now().Add(time.Second)
			}
			if ui.answered {
				nextCheck = time.Now()
			}
			if rotated {
				if err = probe(); err != nil {
					return lost, err
				}
			}
		case r := <-peerIn:
			timer.Stop()
			if r.err != nil || r.frame == nil {
				return serviceLost, errChannel
			}
			if !ready {
				if !r.frame.MatchesReady(m.SessionId, m.StreamId) {
					return denied, errChannel
				}
				ready = true
			} else {
				if !login || !r.frame.ValidDataFrame() || left() <= 0 {
					return denied, errChannel
				}
				if err := send(&api.OpenRemoteAccessStreamResponse{Frame: &api.OpenRemoteAccessStreamResponse_Data{Data: r.frame.GetData()}}); err != nil {
					return lost, err
				}
			}
		case r := <-local:
			timer.Stop()
			if r.err != nil || r.frame == nil {
				return lost, errChannel
			}
			if len(r.frame.ProtoReflect().GetUnknown()) != 0 || left() <= 0 {
				return denied, errChannel
			}
			switch f := r.frame.Frame.(type) {
			case *api.OpenRemoteAccessStreamRequest_PresenceReply:
				now, err := s.Clock.Sample()
				if err != nil || !ui.reply(f.PresenceReply, now) {
					return lost, errChannel
				}
				nextCheck = time.Now()
			case *api.OpenRemoteAccessStreamRequest_Data:
				if !login || !peer.ValidData(f.Data) {
					return denied, errChannel
				}
				err := p.frames.Send(&peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: f.Data}})
				clear(f.Data)
				if err != nil {
					return serviceLost, err
				}
			case *api.OpenRemoteAccessStreamRequest_LoginResult:
				if !login || active {
					return denied, errChannel
				}
				switch f.LoginResult {
				case api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_AUTHENTICATED:
					active = true
					if err := phase(api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_ACTIVE); err != nil {
						return lost, err
					}
				case api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_TARGET_AUTH_FAILED:
					return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_TARGET_AUTH_FAILED, errChannel
				case api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_TARGET_IDENTITY_REJECTED:
					return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_TARGET_IDENTITY_REJECTED, errChannel
				case api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_SERVICE_UNAVAILABLE:
					return serviceLost, errChannel
				default:
					return denied, errChannel
				}
			default:
				return denied, errChannel
			}
		}
		if authorized && ready && !login {
			login = true
			nextPhase := api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_TARGET_LOGIN
			if m.Target.GetTargetPort() == 0 {
				active = true
				nextPhase = api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_ACTIVE
			}
			if err := phase(nextPhase); err != nil {
				return lost, err
			}
		}
	}
}
