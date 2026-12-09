package control

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	device "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	id "github.com/endless-net/identity/api/v1"
	idrpc "github.com/endless-net/identity/api/v1/identityapiconnect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestRemoteAccessDeviceLease(t *testing.T) {
	start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	for _, protocol := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		for _, source := range []bool{false, true} {
			p := state.Profile{Attempt: &enrollment.Attempt{AccountID: "account", NetworkID: "network", NodeID: "target"}}
			ch := &wire.RemoteAccessChannelBinding{SessionId: "session", StreamId: "stream", PeerNodeId: "source", ChannelBinding: bytes.Repeat([]byte{2}, 32), PeerIdentityPublicKey: bytes.Repeat([]byte{3}, device.IdentityPublicKeySize)}
			nonce := []byte(nil)
			if source {
				p.Attempt.NodeID = "source"
				ch.PeerNodeId = "target"
				nonce = bytes.Repeat([]byte{4}, 32)
			}
			req := &wire.CheckRemoteAccessChannelRequest{Channel: ch}
			out := &wire.CheckRemoteAccessChannelResponse{NextPresenceChallenge: nonce, Lease: &wire.RemoteAccessLease{Channel: proto.CloneOf(ch), SourceNodeId: "source", TargetServerName: "machine",
				Target:    &wire.RemoteAccessTarget{AccountId: "account", NetworkId: "network", TargetNodeId: "target", Protocol: protocol, TargetPort: 22},
				CheckedAt: timestamppb.New(start), ExpiresAt: timestamppb.New(start.Add(10 * time.Second))}}
			if protocol == wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP {
				out.Lease.Target.TargetPort = 3389
			}
			if validateRemoteCheck(p, req, out, start, start.Add(10*time.Second-time.Nanosecond)) != nil {
				t.Fatal("valid lease", protocol, source)
			}
			if validateRemoteCheck(p, req, out, start, start.Add(10*time.Second)) == nil {
				t.Fatal("late response", protocol, source)
			}
			for _, change := range []func(*wire.CheckRemoteAccessChannelResponse){
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.Target.AccountId = "other" },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.Target.NetworkId = "other" },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.SourceNodeId = "other" },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.Target.TargetPort = 0 },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.Channel.ChannelBinding[0]++ },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.Channel.StreamId = "another" },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.Lease.Channel.PeerIdentityPublicKey[0]++ },
				func(r *wire.CheckRemoteAccessChannelResponse) { r.NextPresenceChallenge = make([]byte, 32) },
			} {
				other := proto.CloneOf(out)
				change(other)
				if validateRemoteCheck(p, req, other, start, start) == nil {
					t.Fatal("accepted changed lease", protocol, source)
				}
			}
		}
	}
}

// The transport is a function over decoded requests. No sockets or service
// processes are involved. Only this Client adapter makes decisions.
func TestRemoteAccessCredentials(t *testing.T) {
	f := newRegistrationFixture(t)
	p := f.p
	p.Attempt.Phase = enrollment.Registered
	p.Attempt.NodeID = "src"
	p.Secrets.SessionID, p.Secrets.UserID = "sid", "user"
	p.Secrets.RegistrationRequest = string(f.original)
	challenge := bytes.Repeat([]byte{7}, 32)
	reg := device.DeviceRegistration{Origin: p.ControlOrigin, Network: p.Attempt.NetworkID, Node: "src", RegistrationID: p.Secrets.RegistrationID, WireGuardKey: f.request.PublicKey, IdentityKey: f.request.IdentityPublicKey}
	verifyProof := func(header, procedure string, body proto.Message) error {
		return reg.VerifyAndConsume(t.Context(), header, procedure, body, func(_ context.Context, bound device.DeviceRegistration, got []byte) error {
			if bound != reg || !bytes.Equal(got, challenge) {
				return errors.New("wrong fixture challenge")
			}
			return nil
		})
	}
	wrongRegistration := false
	var calls, issued int
	roundTrip := transport(func(q *http.Request) (*http.Response, error) {
		calls++
		auth, proof := q.Header.Get("Authorization"), q.Header.Get("Endlessnet-Device-Proof")
		switch q.URL.Path {
		case rpc.ConnectivityServiceGetDeviceChallengeProcedure:
			if auth != "" || proof != "" {
				t.Fatal("credential on challenge request")
			}
			m := new(wire.GetDeviceChallengeRequest)
			readRPC(t, q, m)
			if m.NetworkId != reg.Network || m.NodeId != reg.Node {
				t.Fatal("challenge scope")
			}
			issued++
			challenge[0] = byte(issued)
			registration := reg.RegistrationID
			if wrongRegistration {
				registration = "replacement"
			}
			return rpcResponse(t, q, &wire.GetDeviceChallengeResponse{Challenge: challenge, RegistrationId: registration, ExpiresAt: timestamppb.New(f.now.Add(time.Minute))}), nil
		case rpc.RemoteAccessSessionServicePrepareRemoteAccessProcedure:
			m := new(wire.PrepareRemoteAccessRequest)
			body := readRPC(t, q, m)
			hash := sha256.Sum256([]byte(p.Secrets.Access))
			err := verifyProof(proof, q.URL.Path, m)
			if err != nil || auth != "Bearer "+p.Secrets.Access || bytes.Contains(body, []byte(p.Secrets.Access)) || m.Caller.SourceNodeId != reg.Node ||
				!bytes.Equal(m.Caller.BearerSha256, hash[:]) || m.AttemptId != "attempt" || m.Target.TargetNodeId != "dst" {
				t.Fatal("detached proof must cover bearer identity and exact request")
			}
			return rpcResponse(t, q, new(wire.PrepareRemoteAccessResponse)), nil
		case idrpc.NativeRemoteAccessMFAServiceVerifyRemoteAccessStepUpProcedure:
			m := new(id.VerifyRemoteAccessStepUpRequest)
			readRPC(t, q, m)
			if auth != "Bearer "+p.Secrets.Access || proof != "" || m.ChallengeId != "challenge" || m.AttemptId != "attempt" || m.TotpCode != "123456" {
				t.Fatal("wrong factor destination")
			}
			return rpcResponse(t, q, new(id.VerifyRemoteAccessStepUpResponse)), nil
		case rpc.RemoteAccessDeviceServiceReportRemoteAccessStopProcedure:
			m := new(wire.ReportRemoteAccessStopRequest)
			readRPC(t, q, m)
			err := verifyProof(auth, q.URL.Path, m)
			if err != nil || proof != "" {
				t.Fatal("terminal report must use original device only")
			}
			return rpcResponse(t, q, new(wire.ReportRemoteAccessStopResponse)), nil
		default:
			t.Fatalf("unexpected procedure %s", q.URL.Path)
			return nil, nil
		}
	})
	r, err := NewRemoteAccess(&http.Client{Transport: roundTrip}, staticAnnouncement{f.announcement}, 65536, func() time.Time { return f.now })
	if err != nil {
		t.Fatal(err)
	}
	target := &wire.RemoteAccessTarget{AccountId: "account", NetworkId: "network", TargetNodeId: "dst", Protocol: wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, TargetPort: 22}
	if _, err := r.Prepare(t.Context(), p, "attempt", target, nil); err != nil {
		t.Fatal(err)
	}
	if err := r.Verify(t.Context(), p, "attempt", "challenge", "123456"); err != nil {
		t.Fatal(err)
	}
	wrongRegistration = true
	if _, err := r.Prepare(t.Context(), p, "attempt", target, nil); err == nil || calls != 4 {
		t.Fatal("used replacement registration", err, calls)
	}
	wrongRegistration = false
	p.Secrets.SessionExpiresAt = f.now
	if _, err := r.Prepare(t.Context(), p, "attempt", target, nil); err == nil || calls != 4 {
		t.Fatal("expired user session", err)
	}
	if _, err := r.Stop(t.Context(), p, &wire.ReportRemoteAccessStopRequest{Channel: &wire.RemoteAccessChannelBinding{SessionId: "session", StreamId: "stream"}, Reason: wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SIGNED_OUT}); err != nil || calls != 6 {
		t.Fatal("device stop after logout", err)
	}
}
