package remotechannel

import (
	"bytes"
	"context"
	"crypto/mldsa"
	"io"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	peer "github.com/endless-net/client/api/remote/v1"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type sourcePipe struct {
	done <-chan struct{}
	in   chan *api.OpenRemoteAccessStreamRequest
	out  chan *api.OpenRemoteAccessStreamResponse
}

func (p *sourcePipe) Recv() (*api.OpenRemoteAccessStreamRequest, error) {
	select {
	case f := <-p.in:
		return f, nil
	case <-p.done:
		return nil, io.EOF
	}
}
func (p *sourcePipe) Send(f *api.OpenRemoteAccessStreamResponse) error {
	select {
	case p.out <- proto.CloneOf(f):
		return nil
	case <-p.done:
		return io.EOF
	}
}

type memoryPeer struct {
	done <-chan struct{}
	in   chan *peer.ExchangeRemoteAccessResponse
	out  chan *peer.ExchangeRemoteAccessRequest
}

func (p *memoryPeer) Receive() (*peer.ExchangeRemoteAccessResponse, error) {
	select {
	case f := <-p.in:
		return f, nil
	case <-p.done:
		return nil, io.EOF
	}
}
func (p *memoryPeer) Send(f *peer.ExchangeRemoteAccessRequest) error {
	select {
	case p.out <- proto.CloneOf(f):
		return nil
	case <-p.done:
		return io.EOF
	}
}

type sourceAuthority struct {
	snap      *wire.RemoteAccessSnapshot
	next      []byte
	fresh     bool
	revoked   atomic.Bool
	offline   atomic.Bool
	signedOut atomic.Bool
	stop      chan *wire.ReportRemoteAccessStopRequest
}

func (a *sourceAuthority) Check(ctx context.Context, _ state.Profile, r *wire.CheckRemoteAccessChannelRequest) (*wire.CheckRemoteAccessChannelResponse, error) {
	if a.offline.Load() {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if a.revoked.Load() {
		return nil, control.ErrTargetDenied
	}
	if a.signedOut.Load() {
		return nil, ErrSignedOut
	}
	if len(r.PresenceChallenge) != 0 {
		if !bytes.Equal(a.next, r.PresenceChallenge) {
			return nil, control.ErrTargetDenied
		}
		a.fresh = true
		a.next = bytes.Clone(a.next)
		a.next[0]++
	}
	out := &wire.CheckRemoteAccessChannelResponse{NextPresenceChallenge: bytes.Clone(a.next)}
	if a.fresh {
		now := time.Now()
		out.Lease = &wire.RemoteAccessLease{Channel: proto.CloneOf(r.Channel), Target: proto.CloneOf(a.snap.Target), SourceNodeId: a.snap.SourceNodeId,
			TargetServerName: a.snap.TargetServerName, CheckedAt: timestamppb.New(now), ExpiresAt: timestamppb.New(now.Add(10 * time.Second))}
		if a.snap.Target.TargetPort == 0 {
			out.Lease.OperatorUserId = "operator"
			out.Lease.AccessUntil = a.snap.AccessUntil
		}
	}
	return out, nil
}
func (a *sourceAuthority) Stop(_ context.Context, _ state.Profile, r *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
	a.stop <- proto.CloneOf(r)
	return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING}, nil
}

type sourceFixture struct {
	session SourceSession
	peer    *SourcePeer
	wire    *memoryPeer
	view    *sourcePipe
	auth    *sourceAuthority
	done    chan error
	cancel  context.CancelCauseFunc
}

func newSourceFixture(t *testing.T, protocol wire.RemoteAccessProtocol, life, portLifetime time.Duration) *sourceFixture {
	t.Helper()
	f := prepareSourceFixture(t, protocol, life, portLifetime)
	f.start(t, f.view)
	return f
}

func prepareSourceFixture(t *testing.T, protocol wire.RemoteAccessProtocol, life, portLifetime time.Duration) *sourceFixture {
	t.Helper()
	socket := newMemorySocket()
	f := &sourceFixture{
		wire: &memoryPeer{socket.done, make(chan *peer.ExchangeRemoteAccessResponse, 2), make(chan *peer.ExchangeRemoteAccessRequest, 2)},
		view: &sourcePipe{socket.done, make(chan *api.OpenRemoteAccessStreamRequest, 2), make(chan *api.OpenRemoteAccessStreamResponse, 8)},
		done: make(chan error, 1)}
	f.peer = &SourcePeer{raw: socket, frames: f.wire, cancel: func() {}, stop: func() bool { return true }, binding: &wire.RemoteAccessChannelBinding{SessionId: "s", StreamId: "b", PeerNodeId: "dst", ChannelBinding: bytes.Repeat([]byte{2}, 32), PeerIdentityPublicKey: bytes.Repeat([]byte{3}, mldsa.MLDSA65PublicKeySize)}}
	port := uint32(22)
	if protocol == wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP {
		port = 3389
	}
	a := &wire.RemoteAccessSnapshot{SourceNodeId: "src", AttemptId: "attempt", SessionId: "s", StreamId: "b", TargetServerName: "remote", AccessUntil: timestamppb.New(time.Now().Add(life)),
		Target: &wire.RemoteAccessTarget{AccountId: "account", NetworkId: "net", TargetNodeId: "dst", Protocol: protocol, TargetPort: port}}
	f.auth = &sourceAuthority{snap: a, next: bytes.Repeat([]byte{5}, 32), stop: make(chan *wire.ReportRemoteAccessStopRequest, 1)}
	clock := testClock{time.Now()}
	started, _ := clock.Sample()
	permit := new(targetPermit)
	permit.current.Store(true)
	if portLifetime > 0 {
		permit.end = time.Now().Add(portLifetime)
	}
	f.session = SourceSession{Profile: state.Profile{Attempt: &enrollment.Attempt{NodeID: "src"}}, Activated: &wire.ActivateRemoteAccessResponse{Attempt: a, PresenceChallenge: bytes.Clone(f.auth.next)},
		Local: &api.RemoteAccessSnapshot{AttemptId: "attempt", SessionId: "s", Phase: api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AUTHORIZED}, Started: started, Clock: clock, Authority: f.auth, Permit: permit, Current: func() bool { return true }, Publish: func(api.RemoteAccessPhase) bool { return true }}
	f.session.Stop = func(ctx context.Context, req *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
		return f.auth.Stop(ctx, state.Profile{}, req)
	}
	return f
}

func (f *sourceFixture) start(t *testing.T, view SourceView) {
	ctx, cancel := context.WithCancelCause(t.Context())
	f.cancel = cancel
	go func() { f.done <- f.session.runAndReport(ctx, f.peer, view) }()
}

func (f *sourceFixture) login(t *testing.T) {
	t.Helper()
	synctest.Wait()
	probe := (<-f.view.out).GetPresenceProbe()
	if !freshNonce(probe) || bytes.Equal(probe, f.auth.next) {
		t.Fatal("invalid widget probe")
	}
	f.wire.in <- &peer.ExchangeRemoteAccessResponse{Frame: &peer.ExchangeRemoteAccessResponse_Ready{Ready: &peer.RemoteAccessAttachment{SessionId: "s", StreamId: "b"}}}
	f.wire.in <- &peer.ExchangeRemoteAccessResponse{Frame: &peer.ExchangeRemoteAccessResponse_Data{Data: []byte{2}}}
	synctest.Wait()
	if len(f.view.out) != 0 || f.auth.fresh {
		t.Fatal("peer readiness bypassed UI presence")
	}
	f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_PresenceReply{PresenceReply: probe}}
	synctest.Wait()
	if len(f.view.out) != 3 {
		t.Fatalf("expected probe, login state and peer bytes, got %d", len(f.view.out))
	}
	if !freshNonce((<-f.view.out).GetPresenceProbe()) || (<-f.view.out).GetState().GetPhase() != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_TARGET_LOGIN || !bytes.Equal((<-f.view.out).GetData(), []byte{2}) {
		t.Fatal("incorrect publish order")
	}
}

func TestAssistanceSourceRequiresConsentAndSkipsLogin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := prepareSourceFixture(t, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, time.Minute, 0)
		f.auth.snap.Target.TargetPort = 0
		f.start(t, f.view)
		synctest.Wait()
		if (<-f.view.out).GetState().GetPhase() != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_AWAITING_CONSENT {
			t.Fatal("no pending consent")
		}
		probe := (<-f.view.out).GetPresenceProbe()
		f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_PresenceReply{PresenceReply: probe}}
		synctest.Wait()
		if !freshNonce((<-f.view.out).GetPresenceProbe()) || len(f.view.out) != 0 {
			t.Fatal("active before consent")
		}
		f.wire.in <- &peer.ExchangeRemoteAccessResponse{Frame: &peer.ExchangeRemoteAccessResponse_Ready{Ready: &peer.RemoteAccessAttachment{SessionId: "s", StreamId: "b"}}}
		synctest.Wait()
		if (<-f.view.out).GetState().GetPhase() != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_ACTIVE {
			t.Fatal("unexpected target login")
		}
		f.cancel(ErrOperatorClosed)
		<-f.done
	})
}

func TestRemoteSourceLoginAndTypedStop(t *testing.T) {
	for _, p := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		t.Run(p.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newSourceFixture(t, p, time.Hour, 0)
				f.login(t)
				f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_Data{Data: []byte{3, 4}}}
				f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_LoginResult{LoginResult: api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_AUTHENTICATED}}
				synctest.Wait()
				if !bytes.Equal((<-f.wire.out).GetData(), []byte{3, 4}) || (<-f.view.out).GetState().GetPhase() != api.RemoteAccessPhase_REMOTE_ACCESS_PHASE_ACTIVE {
					t.Fatal("lost data or login state")
				}
				f.cancel(ErrOperatorClosed)
				<-f.done
				if (<-f.auth.stop).Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_OPERATOR_CLOSED {
					t.Fatal("lost explicit close")
				}
			})
		})
	}
}

type stalledSourceView struct {
	*sourcePipe
	writing chan struct{}
	release chan struct{}
}

func (v *stalledSourceView) Send(frame *api.OpenRemoteAccessStreamResponse) error {
	if !bytes.Equal(frame.GetData(), []byte{91}) {
		return v.sourcePipe.Send(frame)
	}
	close(v.writing)
	<-v.release
	return io.ErrClosedPipe
}

func TestRemoteSourceStopWaitsForViewIO(t *testing.T) {
	for _, protocol := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		for _, first := range []string{"read", "write"} {
			t.Run(protocol.String()+"/"+first, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					f := prepareSourceFixture(t, protocol, time.Hour, 0)
					readDone := make(chan struct{})
					f.view.done = readDone
					v := &stalledSourceView{f.view, make(chan struct{}), make(chan struct{})}
					f.start(t, v)
					f.login(t)
					f.wire.in <- &peer.ExchangeRemoteAccessResponse{Frame: &peer.ExchangeRemoteAccessResponse_Data{Data: []byte{91}}}
					<-v.writing
					f.cancel(ErrOperatorClosed)
					<-f.done
					synctest.Wait()
					select {
					case <-f.wire.done:
					default:
						t.Fatal("handler returned with its peer socket open")
					}
					if len(f.auth.stop) != 0 {
						t.Fatal("reported while the view still had pending I/O")
					}
					released, pending := readDone, v.release
					if first == "write" {
						released, pending = pending, released
					}
					close(released)
					synctest.Wait()
					if len(f.auth.stop) != 0 {
						t.Fatal("reported while one direction was still in flight")
					}
					close(pending)
					synctest.Wait()
					if len(f.auth.stop) != 1 {
						t.Fatal("missing stop after both directions completed")
					}
					r := <-f.auth.stop
					if r.Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_OPERATOR_CLOSED || !proto.Equal(r.Channel, f.peer.binding) {
						t.Fatal("reported another channel or reason")
					}
				})
			})
		}
	}
}

func TestRemoteSourceGuards(t *testing.T) {
	for _, p := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		for _, event := range []string{"expired", "ui-loss", "authority-offline", "revoked", "network-rule-removed", "network-rule-expired", "signed-out", "host-rejected", "login-failed", "service-unavailable"} {
			t.Run(p.String()+"/"+event, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					life := time.Hour
					if event == "expired" {
						life = 7 * time.Second
					}
					var portLifetime time.Duration
					if event == "network-rule-expired" {
						portLifetime = 2 * time.Second
					}
					f := newSourceFixture(t, p, life, portLifetime)
					f.login(t)
					var want wire.RemoteAccessStopReason
					switch event {
					case "expired":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_EXPIRED
						time.Sleep(7 * time.Second)
					case "ui-loss":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_UI_LOST
						time.Sleep(15 * time.Second)
					case "authority-offline":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_AUTHORITY_UNAVAILABLE
						f.auth.offline.Store(true)
						time.Sleep(10*time.Second - time.Nanosecond)
						synctest.Wait()
						if len(f.done) != 0 {
							t.Fatal("premature authority cutoff")
						}
						time.Sleep(time.Nanosecond)
					case "revoked":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED
						f.auth.revoked.Store(true)
						time.Sleep(5 * time.Second)
					case "network-rule-removed":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED
						f.session.Permit.Close()
						f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_Data{Data: []byte{7}}}
					case "network-rule-expired":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED
						time.Sleep(portLifetime - time.Nanosecond)
						synctest.Wait()
						if len(f.done) != 0 {
							t.Fatal("local TCP grant expired early")
						}
						time.Sleep(time.Nanosecond)
					case "signed-out":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SIGNED_OUT
						f.auth.signedOut.Store(true)
						time.Sleep(5 * time.Second)
					case "host-rejected":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_TARGET_IDENTITY_REJECTED
						f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_LoginResult{LoginResult: api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_TARGET_IDENTITY_REJECTED}}
					case "login-failed":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_TARGET_AUTH_FAILED
						f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_LoginResult{LoginResult: api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_TARGET_AUTH_FAILED}}
					case "service-unavailable":
						want = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SERVICE_UNAVAILABLE
						f.view.in <- &api.OpenRemoteAccessStreamRequest{Frame: &api.OpenRemoteAccessStreamRequest_LoginResult{LoginResult: api.RemoteAccessLoginResult_REMOTE_ACCESS_LOGIN_RESULT_SERVICE_UNAVAILABLE}}
					}
					synctest.Wait()
					if len(f.done) == 0 {
						t.Fatal("source kept running", event)
					}
					report := <-f.auth.stop
					if report.Reason != want || !proto.Equal(report.Channel, f.peer.binding) || len(f.wire.out) != 0 {
						t.Fatal("wrong terminal outcome", report.Reason, want)
					}
				})
			})
		}
	}
}
