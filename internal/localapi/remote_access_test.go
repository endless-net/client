package localapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/remotechannel"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type unusedRemoteControl struct{ RemoteAccessControl }

func TestRemoteViewOwnerAndReplay(t *testing.T) {
	for _, protocol := range []api.RemoteAccessProtocol{api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		t.Run(protocol.String(), func(t *testing.T) {
			c, _, _, owner := revocationFixture(t)
			c.config.RemoteAccess = unusedRemoteControl{}
			s, err := c.store.Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			view := &api.RemoteAccessView{Profile: &api.ProfileRef{ProfileId: s.ActiveProfileID}, AttemptId: requestID, ViewSecret: bytes.Repeat([]byte{9}, 32)}
			port := uint32(22)
			if protocol == api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP {
				port = 3389
			}
			req := &api.PrepareRemoteAccessRequest{View: view, Mutation: connectionMutation(s.Revision), Target: &api.RemoteAccessTarget{AccountId: "account", NetworkId: "network", NodeId: "target", Protocol: protocol, Port: port}}
			if err := c.reserveRemoteView(t.Context(), localipc.Principal{SID: "foreign"}, req); status.Code(err) != codes.PermissionDenied {
				t.Fatal("foreign reservation", err)
			}
			if err := c.reserveRemoteView(t.Context(), owner, req); err != nil {
				t.Fatal(err)
			}
			if err := c.reserveRemoteView(t.Context(), owner, req); err != nil {
				t.Fatal("lost response", err)
			}
			s, err = c.store.Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			p, b, err := c.checkView(&s, owner, view)
			if err != nil || b.SecretHash != sha256.Sum256(view.ViewSecret) || b.Port != port || len(p.RemoteViews) != 1 {
				t.Fatal("receipt", err)
			}
			for _, change := range []func(*api.PrepareRemoteAccessRequest){
				func(m *api.PrepareRemoteAccessRequest) { m.View.ViewSecret[0]++ },
				func(m *api.PrepareRemoteAccessRequest) { m.Target.Port++ },
				func(m *api.PrepareRemoteAccessRequest) { m.Target.NodeId = "another" },
				func(m *api.PrepareRemoteAccessRequest) {
					m.RequestedAccessUntil = timestamppb.New(c.config.Now().Add(time.Minute))
				},
			} {
				changed := proto.CloneOf(req)
				change(changed)
				if err := c.reserveRemoteView(t.Context(), owner, changed); status.Code(err) != codes.PermissionDenied {
					t.Fatal("rebound attempt", err)
				}
			}
			view.ViewSecret[0]++
			if _, _, err := c.checkView(&s, owner, view); status.Code(err) != codes.PermissionDenied {
				t.Fatal("wrong view", err)
			}
			view.ViewSecret[0]--
			p.Secrets.SessionID = "replacement"
			s.Profiles[s.ActiveProfileID] = p
			if _, _, err := c.checkView(&s, owner, view); status.Code(err) != codes.PermissionDenied {
				t.Fatal("new login inherited stream", err)
			}
			p.Secrets.SessionID = b.Session
			s.Profiles[s.ActiveProfileID] = p
			c.config.RuntimeID = installationID
			if _, _, err := c.checkView(&s, owner, view); status.Code(err) != codes.PermissionDenied {
				t.Fatal("service restart inherited stream", err)
			}
		})
	}
}

func TestRemoteViewTargetLoginAndClosure(t *testing.T) {
	now := time.Unix(1800000000, 0)
	b := state.RemoteView{Source: "src", Account: "account", Network: "network", Target: "dst", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP, Port: 3389}
	m := &wire.RemoteAccessSnapshot{AttemptId: requestID, SessionId: "session", StreamId: "stream", SourceNodeId: "src", TargetServerName: "target.example", Target: &wire.RemoteAccessTarget{
		AccountId: b.Account, NetworkId: b.Network, TargetNodeId: b.Target, Protocol: wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP, TargetPort: b.Port}, AccessUntil: timestamppb.New(now.Add(time.Hour)), State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_ACTIVE}
	pending := proto.CloneOf(m)
	pending.SessionId, pending.StreamId = "", ""
	pending.State = wire.RemoteAccessState_REMOTE_ACCESS_STATE_AWAITING_START
	if _, err := projectRemote(b, requestID, pending); err == nil {
		t.Fatal("missing deadline")
	}
	pending.ChallengeExpiresAt = timestamppb.New(now.Add(time.Minute))
	if view, err := projectRemote(b, requestID, pending); err != nil || view.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_START {
		t.Fatal("prepare without code", err)
	}
	pending.ChallengeId = "unexpected"
	if _, err := projectRemote(b, requestID, pending); err == nil {
		t.Fatal("unexpected challenge")
	}
	s, err := projectRemote(b, requestID, m)
	if err != nil || s.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED {
		t.Fatal("premature target authentication", err)
	}
	c := &Controller{config: Config{Now: func() time.Time { return now }}, remoteStreams: map[string]localRemoteStream{requestID: {session: m.SessionId, phase: api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_TARGET_LOGIN, retainUntil: now.Add(time.Hour)}}}
	c.projectLocalStream(s)
	if s.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_TARGET_LOGIN {
		t.Fatal("missing target login")
	}
	c.fenceRemoteAttempt(requestID, now.Add(time.Hour))
	s, _ = projectRemote(b, requestID, m)
	c.projectLocalStream(s)
	if s.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_CLOSING || s.StopConfirmedAt != nil {
		t.Fatal("local close implied verified stop")
	}
	m.State = wire.RemoteAccessState_REMOTE_ACCESS_STATE_STOPPED
	m.CloseAcceptedAt = timestamppb.New(now)
	m.Reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_OPERATOR_CLOSED
	if _, err := projectRemote(b, requestID, m); err == nil {
		t.Fatal("missing stop evidence")
	}
	m.StopConfirmedAt = timestamppb.New(now)
	s, err = projectRemote(b, requestID, m)
	if err != nil || s.Phase != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_STOPPED {
		t.Fatal("verified stop", err)
	}
	m.Target.TargetPort = 22
	if _, err := projectRemote(b, requestID, m); err == nil {
		t.Fatal("target changed")
	}
}

func TestRemoteStreamRegistryIsolation(t *testing.T) {
	now := time.Unix(1800000000, 0)
	c := &Controller{config: Config{Now: func() time.Time { return now }}}
	until := now.Add(time.Hour)
	stops := map[string]int{}
	for _, id := range []string{"ssh", "rdp"} {
		if !c.beginRemoteStream(id, until, func() { stops[id]++ }) ||
			!c.advanceRemote(id, "session-"+id, api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_TARGET_LOGIN) {
			t.Fatal("failed to bind", id)
		}
	}
	active := api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_ACTIVE
	if c.beginRemoteStream("ssh", until, func() {}) || c.advanceRemote("ssh", "session-rdp", active) {
		t.Fatal("replaced or shared a live stream")
	}
	c.fenceRemoteAttempt("ssh", until)
	c.fenceRemoteAttempt("ssh", until)
	if stops["ssh"] != 1 || stops["rdp"] != 0 || !c.advanceRemote("rdp", "session-rdp", active) ||
		c.advanceRemote("ssh", "session-ssh", active) || c.beginRemoteStream("ssh", until, func() {}) {
		t.Fatal("close was not isolated or resurrected a closed attempt", stops)
	}
	for _, tc := range []struct {
		id, session string
		want        api.RemoteAccessPhase
	}{
		{"ssh", "session-ssh", api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_CLOSING},
		{"ssh", "session-rdp", api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED},
		{"rdp", "session-rdp", active},
	} {
		s := &api.RemoteAccessSnapshot{AttemptId: tc.id, SessionId: tc.session, Phase: api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED}
		c.projectLocalStream(s)
		if s.Phase != tc.want || s.StopConfirmedAt != nil {
			t.Fatal("projected a phase for the wrong session or confirmed the stop", s)
		}
	}
	now = until
	if c.advanceRemote("rdp", "session-rdp", active) || c.beginRemoteStream("rdp", until, func() {}) || stops["rdp"] != 1 {
		t.Fatal("late receipt reused at cutoff")
	}
}

type remoteLeaseCheck struct {
	remotechannel.DeviceAuthority
	onCheck func()
}

func (r remoteLeaseCheck) Check(context.Context, state.Profile, *wire.CheckRemoteAccessChannelRequest) (*wire.CheckRemoteAccessChannelResponse, error) {
	r.onCheck()
	return new(wire.CheckRemoteAccessChannelResponse), nil
}

func TestRemoteViewSignOutFencesEveryWindow(t *testing.T) {
	c, _, _, operator := revocationFixture(t)
	c.config.RemoteAccess = unusedRemoteControl{}
	views := make([]viewDevice, 0, 2)
	calls := 0
	authority := remoteLeaseCheck{onCheck: func() {
		calls++
		latest, err := c.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := c.store.Update(t.Context(), latest.Revision, func(s *state.State) error {
			p := s.Profiles[s.ActiveProfileID]
			p.Secrets.SessionID = "different-login"
			s.Profiles[p.ID] = p
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}}
	for i, id := range []string{requestID, installationID} {
		s, err := c.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		v := &api.RemoteAccessView{Profile: &api.ProfileRef{ProfileId: s.ActiveProfileID}, AttemptId: id, ViewSecret: bytes.Repeat([]byte{byte(i + 1)}, 32)}
		target := &api.RemoteAccessTarget{AccountId: "account", NetworkId: "network", NodeId: "target", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, Port: 22}
		if i == 1 {
			target.Protocol, target.Port = api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP, 3389
		}
		if err := c.reserveRemoteView(t.Context(), operator, &api.PrepareRemoteAccessRequest{View: v, Mutation: connectionMutation(s.Revision), Target: target}); err != nil {
			t.Fatal(err)
		}
		latest, err := c.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		b := latest.Profiles[s.ActiveProfileID].RemoteViews[v.AttemptId]
		if err := c.currentRemoteView(t.Context(), localipc.Principal{SID: "another"}, v, b); !errors.Is(err, control.ErrTargetDenied) {
			t.Fatalf("foreign OS user accepted: %v", err)
		}
		views = append(views, viewDevice{authority, func(ctx context.Context) error { return c.currentRemoteView(ctx, operator, v, b) }})
	}
	for _, d := range views {
		out, err := d.Check(t.Context(), state.Profile{}, nil)
		if out != nil || !errors.Is(err, remotechannel.ErrSignedOut) {
			t.Fatal("lease survived sign-out", out, err)
		}
	}
	if calls != 1 {
		t.Fatal("second session called authority after sign-out", calls)
	}
}

type remoteOpenAuthority struct {
	RemoteAccessControl
	remotechannel.DeviceAuthority
	result *wire.ActivateRemoteAccessResponse
	calls  int
}

type remoteStopAuthority struct {
	remotechannel.DeviceAuthority
	calls int
}

func (a *remoteStopAuthority) Stop(_ context.Context, p state.Profile, req *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
	a.calls++
	if p.Secrets.SessionID != "different-login" || p.Secrets.RegistrationID != requestID || len(bytes.Trim(p.Keys.IdentityPrivate, "\x00")) == 0 || req.GetChannel().GetSessionId() != runtimeID {
		return nil, errors.New("wrong device material after login change")
	}
	return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING}, nil
}

func TestRemoteViewStopUsesOriginalRegistration(t *testing.T) {
	c, _, _, os := revocationFixture(t)
	s, err := c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p := s.Profiles[s.ActiveProfileID]
	view := state.RemoteView{Registration: p.Secrets.RegistrationID, Source: p.Attempt.NodeID, Network: p.Attempt.NetworkID, Account: p.Attempt.AccountID, Session: p.Secrets.SessionID}
	auth := new(remoteStopAuthority)
	send := c.remoteStopSender(auth, os.SID, p.ID, p.ControlOrigin, view)
	clearProfileKeys(s)
	if err := c.store.Update(t.Context(), s.Revision, func(s *state.State) error {
		p := s.Profiles[s.ActiveProfileID]
		p.Secrets.SessionID = "different-login"
		s.Profiles[p.ID] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	req := &wire.ReportRemoteAccessStopRequest{Channel: &wire.RemoteAccessChannelBinding{SessionId: runtimeID}}
	if _, err := send(t.Context(), req); err != nil || auth.calls != 1 {
		t.Fatal("lost original device receipt after login change", err, auth.calls)
	}
	rebound := view
	rebound.Registration = installationID
	for _, denied := range []remotechannel.StopSender{
		c.remoteStopSender(auth, "another-owner", p.ID, p.ControlOrigin, view),
		c.remoteStopSender(auth, os.SID, installationID, p.ControlOrigin, view),
		c.remoteStopSender(auth, os.SID, p.ID, "https://different.example", view),
		c.remoteStopSender(auth, os.SID, p.ID, p.ControlOrigin, rebound),
	} {
		if _, err := denied(t.Context(), req); !errors.Is(err, control.ErrTargetDenied) || auth.calls != 1 {
			t.Fatal("receipt reached another registration", err, auth.calls)
		}
	}
}

func (a *remoteOpenAuthority) Activate(context.Context, state.Profile, string) (*wire.ActivateRemoteAccessResponse, error) {
	a.calls++
	return a.result, nil
}

type remoteOpenStream struct {
	grpc.BidiStreamingServer[api.OpenRemoteAccessStreamRequest, api.OpenRemoteAccessStreamResponse]
	ctx   context.Context
	view  *api.RemoteAccessView
	reads int
}

type openRemotePaths struct {
	profile string
	path    connectivity.RemotePeerPath
}

func (s openRemotePaths) RemotePeer(p state.Profile, ref connectivity.RemotePeerSelector) (connectivity.RemotePeerPath, bool) {
	return s.path, s.profile == p.ID && ref.TargetNode == s.path.Node && !ref.SourceIP.IsValid()
}

type openRemotePermit struct{ allowed bool }

func (p *openRemotePermit) Remaining() time.Duration {
	if p.allowed {
		return time.Hour
	}
	return 0
}
func (p *openRemotePermit) Close() { p.allowed = false }

func (s *remoteOpenStream) Context() context.Context { return s.ctx }
func (s *remoteOpenStream) Recv() (*api.OpenRemoteAccessStreamRequest, error) {
	s.reads++
	return &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_Attach{Attach: s.view}}, nil
}

func TestRemoteViewOpenRequiresOwnerAndCarrier(t *testing.T) {
	c, _, _, owner := revocationFixture(t)
	c.config.Build.Platform = api.Platform_PLATFORM_WINDOWS
	setConnectionFixtureClock(c)
	auth := new(remoteOpenAuthority)
	c.config.RemoteAccess = auth
	s, err := c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	v := &api.RemoteAccessView{Profile: &api.ProfileRef{ProfileId: s.ActiveProfileID}, AttemptId: requestID, ViewSecret: bytes.Repeat([]byte{1}, 32)}
	target := &api.RemoteAccessTarget{AccountId: "account", NetworkId: "network", NodeId: "target", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, Port: 2222}
	if err := c.reserveRemoteView(t.Context(), owner, &api.PrepareRemoteAccessRequest{View: v, Mutation: connectionMutation(s.Revision), Target: target}); err != nil {
		t.Fatal(err)
	}
	destination := &wire.RemoteAccessTarget{AccountId: target.AccountId, NetworkId: target.NetworkId, TargetNodeId: target.NodeId, Protocol: wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, TargetPort: target.Port}
	auth.result = &wire.ActivateRemoteAccessResponse{Attempt: &wire.RemoteAccessSnapshot{AttemptId: requestID, SessionId: installationID, StreamId: runtimeID, SourceNodeId: "available",
		Target: destination, TargetServerName: "target.example", AccessUntil: timestamppb.New(c.config.Now().Add(time.Minute)), State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_AUTHORIZED}}
	stream := &remoteOpenStream{ctx: t.Context(), view: v}
	if err := c.OpenRemoteAccessStream(stream); status.Code(err) != codes.Unauthenticated || stream.reads != 0 {
		t.Fatal("public RPC read a frame without an authenticated OS caller", err)
	}
	if err := c.openRemoteStream(stream, owner); status.Code(err) != codes.Unimplemented || stream.reads != 0 {
		t.Fatal("unconfigured carrier accepted a frame", err)
	}
	dials := 0
	permit := &openRemotePermit{allowed: true}
	path := connectivity.RemotePeerPath{Node: target.NodeId, Local: netip.MustParseAddr("100.70.0.1"), Remote: netip.MustParseAddr("100.70.0.2"),
		BindTCP: func(port uint16) (connectivity.RemoteTCPPermit, bool) { return permit, uint32(port) == target.Port }}
	c.config.RemotePaths = openRemotePaths{s.ActiveProfileID, path}
	c.config.RemotePeerDial = func(_ context.Context, got connectivity.RemotePeerPath, port uint16) (net.Conn, error) {
		dials++
		if got.Node != target.NodeId || got.Local != path.Local || got.Remote != path.Remote || uint32(port) != target.Port {
			t.Fatal("dial selected a different profile or service")
		}
		return nil, control.ErrRemoteUnavailable
	}
	if err := c.openRemoteStream(stream, localipc.Principal{SID: "foreign"}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("foreign OS caller passed", err)
	}
	stream.view = proto.CloneOf(v)
	stream.view.ViewSecret[0]++
	if err := c.openRemoteStream(stream, owner); status.Code(err) != codes.PermissionDenied || dials != 0 || auth.calls != 0 {
		t.Fatal("different widget contacted authority or carrier", err, dials, auth.calls)
	}
	stream.view = v
	if err := c.openRemoteStream(stream, owner); status.Code(err) != codes.Unavailable || dials != 1 || auth.calls != 1 || permit.Remaining() > 0 {
		t.Fatal("owner did not reach its single assigned carrier", err, dials, auth.calls)
	}
	if err := c.openRemoteStream(stream, owner); status.Code(err) != codes.PermissionDenied || dials != 1 || auth.calls != 1 {
		t.Fatal("duplicate attachment dialed again", err)
	}
}
