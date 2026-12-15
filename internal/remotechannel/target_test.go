package remotechannel

import (
	"bytes"
	"context"
	"crypto/mldsa"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	peer "github.com/endless-net/client/api/remote/v1"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type testClock struct{ start time.Time }

func (c testClock) Sample() (connectivity.ClockSample, error) {
	now := time.Now()
	up := now.Sub(c.start)
	return connectivity.ClockSample{Wall: now, Uptime: up, UpperUptime: up, Epoch: "test"}, nil
}

// Each side is one isolated object. No listener, socket pair or server runs.
type memorySocket struct {
	net.Conn
	closeOnce     sync.Once
	done          chan struct{}
	reads, writes chan []byte
}

func newMemorySocket() *memorySocket {
	return &memorySocket{done: make(chan struct{}), reads: make(chan []byte, 2), writes: make(chan []byte, 2)}
}
func (s *memorySocket) Close() error                { s.closeOnce.Do(func() { close(s.done) }); return nil }
func (s *memorySocket) SetDeadline(time.Time) error { return nil }
func (s *memorySocket) Read(b []byte) (int, error) {
	select {
	case <-s.done:
		return 0, io.EOF
	case data := <-s.reads:
		return copy(b, data), nil
	}
}
func (s *memorySocket) Write(b []byte) (int, error) {
	select {
	case <-s.done:
		return 0, io.EOF
	case s.writes <- bytes.Clone(b):
		return len(b), nil
	}
}

type memoryFrames struct {
	done <-chan struct{}
	in   chan *peer.ExchangeRemoteAccessRequest
	out  chan *peer.ExchangeRemoteAccessResponse
}

func (f *memoryFrames) Receive() (*peer.ExchangeRemoteAccessRequest, error) {
	select {
	case <-f.done:
		return nil, io.EOF
	case m := <-f.in:
		return m, nil
	}
}
func (f *memoryFrames) Send(m *peer.ExchangeRemoteAccessResponse) error {
	select {
	case <-f.done:
		return io.EOF
	case f.out <- proto.CloneOf(m):
		return nil
	}
}

type targetAuthority struct {
	target *wire.RemoteAccessTarget
	checks atomic.Int32
	stop   chan *wire.ReportRemoteAccessStopRequest
	fail   func(int32, *wire.CheckRemoteAccessChannelResponse) error
}

func (a *targetAuthority) Check(_ context.Context, _ state.Profile, req *wire.CheckRemoteAccessChannelRequest) (*wire.CheckRemoteAccessChannelResponse, error) {
	now := time.Now()
	out := &wire.CheckRemoteAccessChannelResponse{Lease: &wire.RemoteAccessLease{Channel: proto.CloneOf(req.Channel), Target: proto.CloneOf(a.target),
		SourceNodeId: "source", TargetServerName: "node.example", CheckedAt: timestamppb.New(now), ExpiresAt: timestamppb.New(now.Add(10 * time.Second))}}
	n := a.checks.Add(1)
	if a.fail != nil {
		if err := a.fail(n, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}
func (a *targetAuthority) Stop(_ context.Context, _ state.Profile, m *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
	a.stop <- proto.CloneOf(m)
	return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING}, nil
}

type targetFixture struct {
	h                *targetEndpoint
	authority        *targetAuthority
	socket, physical *memorySocket
	frames           *memoryFrames
	binding          *wire.RemoteAccessChannelBinding
	dials            atomic.Int32
}

type targetPermit struct {
	current atomic.Bool
	end     time.Time
}

func (p *targetPermit) Remaining() time.Duration {
	if !p.current.Load() {
		return 0
	}
	if p.end.IsZero() {
		return time.Hour
	}
	return max(0, time.Until(p.end))
}
func (p *targetPermit) Close() { p.current.Store(false) }

func newTargetFixture(t *testing.T, protocol wire.RemoteAccessProtocol) *targetFixture {
	t.Helper()
	f := &targetFixture{socket: newMemorySocket(), physical: newMemorySocket()}
	f.frames = &memoryFrames{done: f.physical.done, in: make(chan *peer.ExchangeRemoteAccessRequest, 3), out: make(chan *peer.ExchangeRemoteAccessResponse, 3)}
	f.binding = &wire.RemoteAccessChannelBinding{SessionId: "59002026-4102-42d2-b28b-33456217630b", StreamId: "df0862c7-e740-4563-8782-03c24b710000",
		PeerNodeId: "source", PeerIdentityPublicKey: bytes.Repeat([]byte{8}, mldsa.MLDSA65PublicKeySize), ChannelBinding: bytes.Repeat([]byte{9}, 32)}
	port := uint32(2222)
	if protocol == wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP {
		port = 3389
	}
	f.authority = &targetAuthority{target: &wire.RemoteAccessTarget{AccountId: "account", NetworkId: "net", TargetNodeId: "target", Protocol: protocol, TargetPort: port}, stop: make(chan *wire.ReportRemoteAccessStopRequest, 2)}
	f.h = &targetEndpoint{profile: state.Profile{Attempt: &enrollment.Attempt{NodeID: "target", NetworkID: "net", AccountID: "account"}},
		physical: f.physical, current: func() bool { return true }, clock: testClock{time.Now()}, authority: f.authority,
		bindTCP: func(port uint16) (connectivity.RemoteTCPPermit, bool) {
			p := new(targetPermit)
			p.current.Store(uint32(port) == f.authority.target.TargetPort)
			return p, p.Remaining() > 0
		},
		bind: func(a *peer.RemoteAccessAttachment) (*wire.RemoteAccessChannelBinding, error) {
			if !a.Matches(f.binding.SessionId, f.binding.StreamId) {
				return nil, errChannel
			}
			return proto.CloneOf(f.binding), nil
		},
		dial: func(_ context.Context, port uint32) (net.Conn, error) {
			if port != f.authority.target.TargetPort {
				return nil, errChannel
			}
			f.dials.Add(1)
			return f.socket, nil
		}}
	f.frames.in <- &peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Attach{Attach: &peer.RemoteAccessAttachment{SessionId: f.binding.SessionId, StreamId: f.binding.StreamId}}}
	return f
}

func TestAssistanceTargetWaitsForConsentAndFencesRevocation(t *testing.T) {
	for _, mode := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL} {
		for _, owner := range []bool{false, true} {
			for _, accept := range []bool{false, true} {
				synctest.Test(t, func(t *testing.T) {
					f := newTargetFixture(t, mode)
					f.authority.target.TargetPort = 0
					deadline := timestamppb.New(time.Now().Add(time.Minute))
					f.authority.fail = func(n int32, out *wire.CheckRemoteAccessChannelResponse) error {
						if n >= 3 {
							return control.ErrTargetDenied
						}
						out.Lease.AccountOwnerAccess = owner
						out.Lease.OperatorUserId = "operator"
						out.Lease.AccessUntil = deadline
						return nil
					}
					bind := func(port uint16) (connectivity.RemoteTCPPermit, bool) {
						p := new(targetPermit)
						p.current.Store(port == connectivity.RemoteCarrierPort)
						return p, p.current.Load()
					}
					if owner {
						f.h.bindOwner = bind
					} else {
						f.h.bindTCP = bind
					}
					decision := make(chan bool, 1)
					f.h.assist = func(context.Context, string, *wire.RemoteAccessLease) (net.Conn, <-chan bool, error) {
						return f.socket, decision, nil
					}
					done := make(chan error, 1)
					go func() { done <- f.h.exchange(t.Context(), f.frames) }()
					synctest.Wait()
					if len(f.frames.out) != 0 || f.dials.Load() != 0 {
						t.Fatal("unauthorized channel")
					}
					decision <- accept
					synctest.Wait()
					if accept {
						if len(f.frames.out) != 1 || (<-f.frames.out).GetReady() == nil {
							t.Fatal("missing consent acknowledgement")
						}
						f.socket.reads <- []byte("RFB 003.008\n")
						synctest.Wait()
						if string((<-f.frames.out).GetData()) != "RFB 003.008\n" {
							t.Fatal("bad RFB handshake")
						}
						time.Sleep(6 * time.Second)
					}
					synctest.Wait()
					if len(done) != 1 || f.dials.Load() != 0 || len(f.frames.out) != 0 {
						t.Fatal("stream not fenced")
					}
					report := <-f.authority.stop
					if accept && report.Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED {
						t.Fatal("revocation not reported")
					}
				})
			}
		}
	}
}

func TestRemoteTargetOneSocketAndRevocation(t *testing.T) {
	for _, p := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		t.Run(p.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newTargetFixture(t, p)
				f.authority.fail = func(n int32, out *wire.CheckRemoteAccessChannelResponse) error {
					switch n {
					case 1:
						out.Lease = nil
					case 3:
						return control.ErrTargetDenied
					}
					return nil
				}
				done := make(chan error, 1)
				go func() { done <- f.h.exchange(t.Context(), f.frames) }()
				synctest.Wait()
				if f.dials.Load() != 0 || len(f.frames.out) != 0 {
					t.Fatal("opened before both peers had a lease")
				}
				time.Sleep(time.Second)
				synctest.Wait()
				if f.dials.Load() != 1 || !(<-f.frames.out).MatchesReady(f.binding.SessionId, f.binding.StreamId) {
					t.Fatal("missing single target readiness")
				}
				if err := f.h.exchange(t.Context(), f.frames); err == nil || f.dials.Load() != 1 {
					t.Fatal("duplicate peer stream")
				}
				f.frames.in <- &peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: []byte{1, 2, 3}}}
				f.socket.reads <- []byte{4, 5}
				synctest.Wait()
				if !bytes.Equal(<-f.socket.writes, []byte{1, 2, 3}) || !bytes.Equal((<-f.frames.out).GetData(), []byte{4, 5}) {
					t.Fatal("framed bytes changed")
				}
				time.Sleep(5 * time.Second)
				if <-done == nil {
					t.Fatal("revocation ignored")
				}
				report := <-f.authority.stop
				if !proto.Equal(report.Channel, f.binding) || report.Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED {
					t.Fatal("wrong stop binding")
				}
				select {
				case <-f.socket.done:
				default:
					t.Fatal("reported before target socket close")
				}
				select {
				case <-f.physical.done:
				default:
					t.Fatal("peer transport still open")
				}
			})
		})
	}
}

// Model an OS write that wakes on Close but has not returned to the caller.
type drainingTargetSocket struct {
	*memorySocket
	writing chan struct{}
	release chan struct{}
}

func (s *drainingTargetSocket) Write([]byte) (int, error) {
	close(s.writing)
	<-s.done
	<-s.release
	return 0, io.ErrClosedPipe
}

func TestRemoteTargetStopWaitsForSocketIO(t *testing.T) {
	for _, p := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		t.Run(p.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newTargetFixture(t, p)
				s := &drainingTargetSocket{f.socket, make(chan struct{}), make(chan struct{})}
				f.h.dial = func(context.Context, uint32) (net.Conn, error) { return s, nil }
				f.authority.fail = func(n int32, _ *wire.CheckRemoteAccessChannelResponse) error {
					if n > 1 {
						return control.ErrTargetDenied
					}
					return nil
				}
				done := make(chan error, 1)
				go func() { done <- f.h.exchange(t.Context(), f.frames) }()
				if !(<-f.frames.out).MatchesReady(f.binding.SessionId, f.binding.StreamId) {
					t.Fatal("missing ready")
				}
				f.frames.in <- &peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: []byte{1}}}
				<-s.writing
				time.Sleep(5 * time.Second)
				synctest.Wait()
				for _, closed := range []<-chan struct{}{s.done, f.physical.done} {
					select {
					case <-closed:
					default:
						t.Fatal("revoked socket still open")
					}
				}
				if len(done) != 0 || len(f.authority.stop) != 0 {
					t.Fatal("confirmed before the target write returned")
				}
				close(s.release)
				if <-done == nil || len(f.authority.stop) != 1 || len(s.writes) != 0 {
					t.Fatal("lost stop or wrote data after revocation")
				}
				r := <-f.authority.stop
				if !proto.Equal(r.Channel, f.binding) || r.Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED {
					t.Fatal("wrong stop after target I/O drained")
				}
			})
		})
	}
}

func TestRemoteTargetLateLeaseAndIndependentSession(t *testing.T) {
	for _, p := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		t.Run(p.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				first := newTargetFixture(t, p)
				second := newTargetFixture(t, p)
				second.binding.SessionId = "b8650863-d130-4eed-9e25-5bf2428df4d8"
				second.binding.StreamId = "427af016-9c5c-429d-bb01-f023a31aa7b5"
				second.binding.ChannelBinding[0]++
				frame := <-second.frames.in
				frame.GetAttach().SessionId, frame.GetAttach().StreamId = second.binding.SessionId, second.binding.StreamId
				second.frames.in <- frame
				first.authority.fail = func(count int32, _ *wire.CheckRemoteAccessChannelResponse) error {
					if count > 1 {
						time.Sleep(5 * time.Second) // refresh arrives at the previous lease boundary
					}
					return nil
				}
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				firstDone, secondDone := make(chan error, 1), make(chan error, 1)
				go func() { firstDone <- first.h.exchange(ctx, first.frames) }()
				go func() { secondDone <- second.h.exchange(ctx, second.frames) }()
				synctest.Wait()
				if !(<-first.frames.out).MatchesReady(first.binding.SessionId, first.binding.StreamId) || !(<-second.frames.out).MatchesReady(second.binding.SessionId, second.binding.StreamId) {
					t.Fatal("missing independent ready")
				}
				time.Sleep(10*time.Second - time.Nanosecond)
				synctest.Wait()
				if len(firstDone) != 0 {
					t.Fatal("first lease expired early")
				}
				time.Sleep(time.Nanosecond)
				synctest.Wait()
				if len(firstDone) != 1 || len(secondDone) != 0 || (<-first.authority.stop).Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_AUTHORITY_UNAVAILABLE {
					t.Fatal("late approval revived a stream or affected another session")
				}
				first.socket.reads <- []byte{1}
				first.frames.in <- &peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: []byte{2}}}
				second.socket.reads <- []byte{3}
				second.frames.in <- &peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: []byte{4}}}
				synctest.Wait()
				if len(first.socket.writes) != 0 || len(first.frames.out) != 0 ||
					!bytes.Equal((<-second.frames.out).GetData(), []byte{3}) || !bytes.Equal(<-second.socket.writes, []byte{4}) {
					t.Fatal("bytes crossed the fence or neighboring session")
				}
				stop()
				<-secondDone
			})
		})
	}
}

func TestRemoteTargetRequiresLocalPortGrant(t *testing.T) {
	for _, protocol := range []wire.RemoteAccessProtocol{wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP} {
		for _, event := range []string{"denied", "revoked", "expired"} {
			t.Run(protocol.String()+"/"+event, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					f := newTargetFixture(t, protocol)
					p := new(targetPermit)
					p.current.Store(event != "denied")
					if event == "expired" {
						p.end = time.Now().Add(2 * time.Second)
					}
					f.h.bindTCP = func(port uint16) (connectivity.RemoteTCPPermit, bool) {
						if uint32(port) != f.authority.target.TargetPort {
							t.Fatal("selected a different service")
						}
						if p.Remaining() <= 0 {
							return nil, false
						}
						return p, true
					}
					done := make(chan error, 1)
					go func() { done <- f.h.exchange(t.Context(), f.frames) }()
					synctest.Wait()
					if event == "denied" {
						if <-done == nil || f.dials.Load() != 0 || len(f.frames.out) != 0 || (<-f.authority.stop).Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_DENIED {
							t.Fatal("Coordinator lease opened a service without its incoming network grant")
						}
						return
					}
					if !(<-f.frames.out).MatchesReady(f.binding.SessionId, f.binding.StreamId) {
						t.Fatal("missing readiness")
					}
					if event == "expired" {
						time.Sleep(2*time.Second - time.Nanosecond)
						synctest.Wait()
						if len(done) != 0 {
							t.Fatal("closed before the network grant expired")
						}
						time.Sleep(time.Nanosecond)
						synctest.Wait()
						if len(done) != 1 {
							t.Fatal("idle socket survived its local grant")
						}
					} else {
						p.Close()
					}
					f.socket.reads <- []byte{1}
					f.frames.in <- &peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: []byte{2}}}
					synctest.Wait()
					if <-done == nil || len(f.frames.out) != 0 || len(f.socket.writes) != 0 || (<-f.authority.stop).Reason != wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED {
						t.Fatal("data or an incorrect stop receipt crossed the local policy fence")
					}
				})
			})
		}
	}
}

func TestRemoteTargetRejectsSubstitution(t *testing.T) {
	for _, bad := range []string{"account", "network", "node", "source", "exporter", "port", "protocol", "late"} {
		t.Run(bad, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newTargetFixture(t, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH)
				f.authority.fail = func(_ int32, o *wire.CheckRemoteAccessChannelResponse) error {
					switch bad {
					case "account":
						o.Lease.Target.AccountId = "elsewhere"
					case "network":
						o.Lease.Target.NetworkId = "other"
					case "node":
						o.Lease.Target.TargetNodeId = "other"
					case "source":
						o.Lease.SourceNodeId = "other"
					case "exporter":
						o.Lease.Channel.ChannelBinding[0]++
					case "port":
						o.Lease.Target.TargetPort = 65536
					case "protocol":
						o.Lease.Target.Protocol = 99
					case "late":
						time.Sleep(10 * time.Second)
					}
					return nil
				}
				if err := f.h.exchange(t.Context(), f.frames); err == nil || f.dials.Load() != 0 || len(f.frames.out) != 0 {
					t.Fatal("foreign or expired proof reached service")
				}
			})
		})
	}
}

func TestRemoteChannelWindowCannotRevive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := testClock{time.Now()}
		start, _ := c.Sample()
		w := window{start, 10 * time.Second}
		g := &channelGuard{clock: c, current: func() bool { return true }, w: w, last: start}
		if g.left() != 10*time.Second {
			t.Fatal("incorrect initial grant")
		}
		late := start
		late.UpperUptime += 10 * time.Second
		if w.remaining(late) != 0 {
			t.Fatal("suspend extended wall grant")
		}
		late = start
		late.Epoch = "restart"
		if w.remaining(late) != 0 {
			t.Fatal("restart reused grant")
		}
		time.Sleep(10*time.Second - time.Nanosecond)
		if g.left() != time.Nanosecond {
			t.Fatal("premature cutoff")
		}
		time.Sleep(time.Nanosecond)
		newStart, _ := c.Sample()
		if g.renew(window{newStart, 10 * time.Second}) || g.left() != 0 {
			t.Fatal("expired stream was resurrected")
		}
	})
}

func TestRemoteRegistrationTLSProof(t *testing.T) {
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	cfg, err := registrationTLS(key.Bytes(), true, now)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	cs := tls.ConnectionState{Version: tls.VersionTLS13, NegotiatedProtocol: "h2", ServerName: peerName, PeerCertificates: []*x509.Certificate{cert}}
	for _, server := range []bool{true, false} {
		if proof, err := registrationKey(cs, now, server); err != nil || !bytes.Equal(proof, key.PublicKey().Bytes()) {
			t.Fatal("valid registration proof rejected")
		}
	}
	for _, change := range []func(*tls.ConnectionState){func(s *tls.ConnectionState) { s.Version = tls.VersionTLS12 }, func(s *tls.ConnectionState) { s.DidResume = true }, func(s *tls.ConnectionState) { s.ServerName = "other.invalid" }, func(s *tls.ConnectionState) { s.PeerCertificates = nil }, func(s *tls.ConnectionState) { s.NegotiatedProtocol = "http/1.1" }} {
		other := cs
		change(&other)
		if _, err := registrationKey(other, now, true); err == nil {
			t.Fatal("accepted invalid peer proof")
		}
	}
	if _, err := registrationKey(cs, cert.NotAfter, true); err == nil {
		t.Fatal("expired proof")
	}
}
