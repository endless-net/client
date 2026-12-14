package localapi

import (
	"context"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/remotechannel"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *Controller) remoteDevice() (remotechannel.DeviceAuthority, bool) {
	a, ok := c.config.RemoteAccess.(remotechannel.DeviceAuthority)
	return a, ok && c.config.RemotePeerDial != nil && c.config.RemotePaths != nil && c.config.ConnectionClock != nil && (c.config.Build.GetPlatform() == api.Platform_PLATFORM_WINDOWS || c.config.Build.GetPlatform() == api.Platform_PLATFORM_ANDROID)
}

// Check the OS owner and live native session before and after a device check.
// The immutable original registration remains usable solely to report a stop.
type viewDevice struct {
	remotechannel.DeviceAuthority
	checkView func(context.Context) error
}

func (d viewDevice) Check(ctx context.Context, p state.Profile, r *wire.CheckRemoteAccessChannelRequest) (*wire.CheckRemoteAccessChannelResponse, error) {
	if err := d.checkView(ctx); err != nil {
		return nil, err
	}
	out, err := d.DeviceAuthority.Check(ctx, p, r)
	if err == nil {
		if err := d.checkView(ctx); err != nil {
			return nil, err
		}
	}
	return out, err
}

// After the stream handler returns its profile keys have been cleared. Reopen
// the original device registration for a stop without requiring a live login.
func (c *Controller) remoteStopSender(a remotechannel.DeviceAuthority, sid, profileID, origin string, view state.RemoteView) remotechannel.StopSender {
	return func(ctx context.Context, req *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
		s, err := c.store.Load(ctx)
		defer clearProfileKeys(s)
		if err != nil {
			return nil, control.ErrRemoteUnavailable
		}
		p, ok := s.Profiles[profileID]
		if s.OwnerSID != sid || !ok || p.ControlOrigin != origin || p.Attempt == nil ||
			p.Secrets.RegistrationID != view.Registration || p.Attempt.NodeID != view.Source ||
			p.Attempt.AccountID != view.Account || p.Attempt.NetworkID != view.Network {
			return nil, control.ErrTargetDenied
		}
		return a.Stop(ctx, p, req)
	}
}

func (c *Controller) currentRemoteView(ctx context.Context, os localipc.Principal, view *api.RemoteAccessView, original state.RemoteView) error {
	latest, err := c.store.Load(ctx)
	defer clearProfileKeys(latest)
	if err != nil {
		return control.ErrRemoteUnavailable
	}
	_, receipt, err := c.checkView(&latest, os, view)
	if err == nil && receipt == original {
		return nil
	}
	if latest.OwnerSID != os.SID {
		return control.ErrTargetDenied
	}
	p, ok := latest.Profiles[view.Profile.ProfileId]
	if !ok || latest.ActiveProfileID != p.ID {
		return remotechannel.ErrSignedOut
	}
	live, err := p.CurrentSession()
	if err != nil {
		return control.ErrRemoteUnavailable
	}
	if live.Access == "" || original.Session != live.SessionID || original.User != live.UserID {
		return remotechannel.ErrSignedOut
	}
	return control.ErrTargetDenied
}

func (c *Controller) beginRemoteStream(id string, until time.Time, cancel context.CancelFunc) bool {
	c.remoteMu.Lock()
	defer c.remoteMu.Unlock()
	now := c.config.Now()
	c.pruneRemoteStreams(now)
	if _, exists := c.remoteStreams[id]; exists || !now.Before(until) {
		return false
	}
	c.remoteStreams[id] = localRemoteStream{phase: api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED, retainUntil: until, cancel: cancel}
	return true
}

func (c *Controller) advanceRemote(id, session string, phase api.RemoteAccessPhase) bool {
	c.remoteMu.Lock()
	defer c.remoteMu.Unlock()
	v, ok := c.remoteStreams[id]
	if !ok || session == "" || v.cancel == nil || v.session != "" && v.session != session || !c.config.Now().Before(v.retainUntil) {
		return false
	}
	v.session, v.phase = session, phase
	c.remoteStreams[id] = v
	return true
}

func (c *Controller) OpenRemoteAccessStream(stream grpc.BidiStreamingServer[api.OpenRemoteAccessStreamRequest, api.OpenRemoteAccessStreamResponse]) error {
	os, err := localipc.Caller(stream.Context())
	if err != nil {
		return err
	}
	return c.openRemoteStream(stream, os)
}

// Activation and the signed map arrive on independent streams. Wait only
// for the exact owner carrier, never substitute an application ACL.
func (c *Controller) awaitRemotePath(ctx context.Context, p state.Profile, target string, port uint16, owner bool) (connectivity.RemotePeerPath, connectivity.RemoteTCPPermit) {
	for ctx.Err() == nil {
		path, ok := c.config.RemotePaths.RemotePeer(p, connectivity.RemotePeerSelector{TargetNode: target})
		if owner {
			path.BindTCP = path.BindOwner
		}
		if ok && path.Node == target && path.BindTCP != nil {
			if permit, allowed := path.BindTCP(port); allowed && permit != nil {
				return path, permit
			}
		}
		if !owner {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
	return connectivity.RemotePeerPath{}, nil
}

func (c *Controller) openRemoteStream(stream grpc.BidiStreamingServer[api.OpenRemoteAccessStreamRequest, api.OpenRemoteAccessStreamResponse], os localipc.Principal) error {
	a, ok := c.remoteDevice()
	if !ok {
		return status.Error(codes.Unimplemented, "client.remote.unavailable")
	}
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	if !knownRemote(first) || !remoteViewValid(first.GetAttach()) {
		return remoteInput()
	}
	view := first.GetAttach()
	ctx, cancel := context.WithCancelCause(stream.Context())
	defer cancel(nil)
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return rpcError(err)
	}
	p, b, err := c.checkView(&s, os, view)
	if err != nil {
		return err
	}
	if !c.beginRemoteStream(view.AttemptId, b.RetainUntil(), func() { cancel(remotechannel.ErrOperatorClosed) }) {
		return remoteDenied()
	}
	defer c.fenceRemoteAttempt(view.AttemptId, b.RetainUntil())
	current := func(ctx context.Context) error { return c.currentRemoteView(ctx, os, view, b) }
	start, err := c.config.ConnectionClock.Sample()
	if err != nil {
		return remoteDenied()
	}
	activated, err := c.config.RemoteAccess.Activate(ctx, p, view.AttemptId)
	if err != nil {
		return remoteRPCError(err)
	}
	m := activated.GetAttempt()
	local, err := projectRemote(b, view.AttemptId, m)
	if err != nil || local.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED || current(ctx) != nil ||
		!c.advanceRemote(view.AttemptId, m.SessionId, local.Phase) {
		return remoteDenied()
	}
	if !c.config.Now().Before(local.AccessUntil.AsTime()) {
		return remoteDenied()
	}
	port := uint16(b.Port)
	if port == 0 {
		port = connectivity.RemoteCarrierPort
	}
	if m.AccountOwnerAccess && !state.OwnerRemoteEndpoint(b.Protocol, b.Port) {
		return remoteDenied()
	}
	wait, stopWait := context.WithTimeout(ctx, min(limits.PresenceLifetime, local.AccessUntil.AsTime().Sub(c.config.Now())))
	path, permit := c.awaitRemotePath(wait, p, b.Target, port, m.AccountOwnerAccess)
	stopWait()
	if permit == nil {
		return remoteDenied()
	}
	defer permit.Close()
	dialCtx, done := context.WithTimeout(ctx, min(limits.PresenceLifetime, local.AccessUntil.AsTime().Sub(c.config.Now()), permit.Remaining()))
	conn, err := c.config.RemotePeerDial(dialCtx, path, port)
	expired := dialCtx.Err() != nil
	done()
	if err != nil || expired || conn == nil {
		if conn != nil {
			_ = conn.Close()
		}
		return remoteRPCError(control.ErrRemoteUnavailable)
	}
	if !path.Matches(conn) || permit.Remaining() <= 0 || current(ctx) != nil {
		_ = conn.Close()
		return remoteDenied()
	}
	source := remotechannel.SourceSession{Activated: activated, Local: local, Profile: p, Started: start, Clock: c.config.ConnectionClock,
		Authority: viewDevice{DeviceAuthority: a, checkView: current}, Stop: c.remoteStopSender(a, os.SID, p.ID, p.ControlOrigin, b),
		Permit: permit, Current: func() bool {
			return ctx.Err() == nil && c.config.Now().Before(local.AccessUntil.AsTime())
		},
		Publish: func(phase api.RemoteAccessPhase) bool { return c.advanceRemote(view.AttemptId, m.SessionId, phase) }}
	return remoteRPCError(source.Serve(ctx, conn, stream))
}
