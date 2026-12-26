package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Only the remote authorities are simulated. Exercise the app UID, vault,
// actual listener, generated clients, interceptors and controller together.
type phoneAuthority struct {
	localapi.RemoteAccessControl
	calls atomic.Int32
}

func (*phoneAuthority) Fetch(context.Context, string) (control.Announcement, error) {
	return control.Announcement{}, control.ErrBootstrap
}

func (*phoneAuthority) Wake(context.Context, string, string) error { return nil }

func (a *phoneAuthority) List(_ context.Context, _ state.Profile, node, page string) (*wire.ListRemoteAccessOptionsResponse, error) {
	a.calls.Add(1)
	switch node {
	case "denied":
		return nil, control.ErrTargetDenied
	case "offline":
		return nil, control.ErrRemoteUnavailable
	}
	return &wire.ListRemoteAccessOptionsResponse{Targets: []*wire.RemoteAccessTarget{
		{AccountId: "account", NetworkId: "network", TargetNodeId: node, Protocol: wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, TargetPort: 22},
		{AccountId: "account", NetworkId: "network", TargetNodeId: node, Protocol: wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP, TargetPort: 3389},
	}}, nil
}

func (*phoneAuthority) Prepare(_ context.Context, p state.Profile, id string, target *wire.RemoteAccessTarget, until *timestamppb.Timestamp) (*wire.PrepareRemoteAccessResponse, error) {
	return &wire.PrepareRemoteAccessResponse{Attempt: &wire.RemoteAccessSnapshot{
		AttemptId: id, SourceNodeId: p.Attempt.NodeID, Target: target, TargetServerName: "pc.example",
		AccessUntil: until, ChallengeExpiresAt: until, State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_AWAITING_START,
	}}, nil
}

func TestAndroidRemoteSocket(t *testing.T) {
	if testing.Short() {
		t.Skip("requires Android Unix socket")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	dir := t.TempDir()
	block, err := aes.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	g, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		t.Fatal(err)
	}
	disk := &vault{dir: dir, id: uuid.NewString(), aead: g}
	store, err := state.New(disk, disk, disk.id, state.MaxPlainBytes, state.MaxCipherBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	var expired atomic.Bool
	auth := new(phoneAuthority)
	instance := uuid.NewString()
	c, err := localapi.New(store, auth, localapi.Config{
		WatchInterval: time.Second, Announcements: auth, RemoteAccess: auth,
		SessionLogins: auth, MaxSessionLogins: 4, RuntimeID: instance,
		DefaultControlOrigin: "https://control.example", ContractDigest: [32]byte{7},
		Build:                &api.BuildIdentity{Platform: api.Platform_PLATFORM_ANDROID, Version: "fixture", Commit: "fixture", Architecture: "amd64"},
		MaxRegistrationBytes: 65536, MaxHostnameBytes: 128, MaxDisplayNameBytes: 128, DefaultProfileDisplayName: "phone",
		Now: func() time.Time {
			if expired.Load() {
				return now.Add(time.Hour)
			}
			return now
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mutation := func(rev uint64) *api.MutationContext {
		return &api.MutationContext{ExpectedInstanceId: instance, ExpectedRevision: rev}
	}
	if _, err = c.Enroll(localipc.AndroidAppContext(ctx), &api.EnrollRequest{
		Mutation: mutation(1), RequestId: uuid.NewString(),
		Mode: api.EnrollmentMode_ENROLLMENT_MODE_WORKSTATION, Hostname: "phone",
	}); err != nil {
		t.Fatal(err)
	}
	ref := new(api.ProfileRef)
	if err = store.Update(ctx, 2, func(s *state.State) error {
		p := s.Profiles[s.ActiveProfileID]
		ref.ProfileId = p.ID
		p.Attempt.Phase = enrollment.Registered
		p.Attempt.AccountID, p.Attempt.NetworkID, p.Attempt.NodeID = "account", "network", "phone"
		p.Secrets.RegistrationID, p.Secrets.RegistrationRequest = uuid.NewString(), "fixture"
		p.Secrets.Access, p.Secrets.UserID, p.Secrets.SessionID = "fixture", "user", "session"
		p.Secrets.SessionExpiresAt = now.Add(time.Hour)
		s.Profiles[p.ID] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	stop, err := serveRemote(dir, store, c)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	conn, err := grpc.NewClient("unix://"+filepath.Join(dir, "rdp.sock"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	rpc := api.NewClientServiceClient(conn)
	list := func(node string) (*api.ListRemoteAccessOptionsResponse, error) {
		return rpc.ListRemoteAccessOptions(ctx, &api.ListRemoteAccessOptionsRequest{Profile: ref, TargetNodeId: node})
	}
	if _, err = rpc.Enroll(ctx, &api.EnrollRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("enrollment exposed", err)
	}
	info, err := rpc.GetRuntimeInfo(ctx, &api.GetRuntimeInfoRequest{})
	if err != nil || info.GetRuntime().GetCallerAccess() != api.Access_ACCESS_OWNER {
		t.Fatal("owner not authenticated", err)
	}
	for node, code := range map[string]codes.Code{"denied": codes.PermissionDenied, "offline": codes.Unavailable} {
		if _, err = list(node); status.Code(err) != code {
			t.Fatal(node, err)
		}
	}
	if _, err = list("phone"); status.Code(err) != codes.Unavailable {
		t.Fatal("self target accepted", err)
	}
	options, err := list("pc")
	if err != nil || len(options.Options) != 1 || options.Options[0].Port != 3389 {
		t.Fatal("unexpected options", err)
	}
	view := &api.RemoteAccessView{Profile: ref, AttemptId: uuid.NewString(), ViewSecret: bytes.Repeat([]byte{9}, 32)}
	ssh := &api.RemoteAccessTarget{AccountId: "account", NetworkId: "network", NodeId: "pc",
		Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, Port: 22}
	if _, err = rpc.PrepareRemoteAccess(ctx, &api.PrepareRemoteAccessRequest{
		Mutation: mutation(3), View: view, Target: ssh,
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("Android allowed SSH", err)
	}
	result, err := rpc.PrepareRemoteAccess(ctx, &api.PrepareRemoteAccessRequest{Mutation: mutation(3), View: view, Target: options.Options[0]})
	if err != nil || result.GetAttempt().GetPhase() != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_START {
		t.Fatal("prepare", err)
	}
	calls := auth.calls.Load()
	expired.Store(true)
	if _, err = list("pc"); status.Code(err) != codes.Unauthenticated || auth.calls.Load() != calls {
		t.Fatal("expired session reached authority", err)
	}
	session, err := rpc.GetSession(ctx, &api.GetSessionRequest{Profile: ref})
	if err != nil || session.GetSession().GetState() != api.SessionState_SESSION_STATE_EXPIRED {
		t.Fatal("session recovery unavailable", err)
	}
	request := &api.StartSessionLoginRequest{Profile: ref, RequestId: uuid.NewString(),
		Purpose: state.SessionLoginUserSession, Mutation: mutation(session.Metadata.Revision)}
	started, err := rpc.StartSessionLogin(ctx, request)
	if err != nil || started.GetAttempt().GetPhase() != api.SessionLoginPhase_SESSION_LOGIN_PHASE_PREPARING {
		t.Fatal("login not started", err)
	}
	found, err := rpc.GetSessionLogin(ctx, &api.GetSessionLoginRequest{Profile: ref,
		Selector: &api.GetSessionLoginRequest_RequestId{RequestId: request.RequestId}})
	if err != nil || found.GetAttempt().GetAttemptId() != started.Attempt.AttemptId {
		t.Fatal("request not recovered", err)
	}
	fresh, err := rpc.GetStatus(ctx, &api.GetStatusRequest{})
	if err != nil || fresh.GetStatus().GetActiveProfileId() != ref.ProfileId || fresh.GetStatus().GetNodeId() != "phone" {
		t.Fatal("registration changed", err)
	}
}
