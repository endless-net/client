package localapi

import (
	"context"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type testConsoleStream struct {
	assistanceStream
	ctx context.Context
	in  chan *api.WatchRemoteAssistanceRequest
	out chan *api.WatchRemoteAssistanceResponse
}

func (s *testConsoleStream) Context() context.Context { return s.ctx }
func (s *testConsoleStream) Recv() (*api.WatchRemoteAssistanceRequest, error) {
	select {
	case <-s.ctx.Done():
		return nil, io.EOF
	case msg := <-s.in:
		return msg, nil
	}
}
func (s *testConsoleStream) Send(msg *api.WatchRemoteAssistanceResponse) error {
	select {
	case s.out <- msg:
		return nil
	case <-s.ctx.Done():
		return io.EOF
	}
}

func TestConsoleBindingAndStop(t *testing.T) {
	for _, test := range []string{"accept", "escalate", "expired", "stop", "early-data", "duplicate"} {
		t.Run(test, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			stream := &testConsoleStream{ctx: ctx, in: make(chan *api.WatchRemoteAssistanceRequest, 3), out: make(chan *api.WatchRemoteAssistanceResponse, 3)}
			local, remote := net.Pipe()
			defer func() { _ = local.Close(); _ = remote.Close() }()
			if err := remote.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			until := time.Now().Add(time.Minute)
			if test == "expired" {
				until = time.Now().Add(200 * time.Millisecond)
			}
			pending, invite, err := api.NewPendingAssistance(&api.RemoteAssistanceInvitation{SessionId: "s", OperatorUserId: "owner", SourceNodeId: "src", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, AccessUntil: timestamppb.New(until)}, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			offer := assistanceOffer{ctx, local, invite, pending, make(chan bool, 1)}
			done := make(chan error, 1)
			go func() { done <- serveAssistance(stream, offer, func() bool { return true }, time.Now) }()
			next := func() *api.WatchRemoteAssistanceResponse {
				select {
				case m := <-stream.out:
					return m
				case <-ctx.Done():
					t.Fatal("no frame")
					return nil
				}
			}
			if next().GetInvitation() != invite {
				t.Fatal("wrong invitation")
			}
			msg := &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Decision{Decision: &api.RemoteAssistanceDecision{SessionId: invite.SessionId, Challenge: invite.Challenge, AcceptedProtocol: invite.Protocol}}}
			data := &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Data{Data: []byte("RFB")}}
			switch test {
			case "expired":
			case "stop":
				stream.in <- &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Stop{Stop: true}}
			case "early-data":
				stream.in <- data
			case "escalate":
				msg.GetDecision().AcceptedProtocol = api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL
				stream.in <- msg
			default:
				stream.in <- msg
				if !next().GetActive() || len(offer.accepted) != 1 || !<-offer.accepted {
					t.Fatal("missing confirmation")
				}
				if test == "duplicate" {
					stream.in <- msg
					break
				}
				stream.in <- data
				buf := make([]byte, 3)
				if _, err := io.ReadFull(remote, buf); err != nil || string(buf) != "RFB" {
					t.Fatal("server bytes", err)
				}
				if _, err := remote.Write([]byte("viewer")); err != nil {
					t.Fatal(err)
				}
				if string(next().GetData()) != "viewer" {
					t.Fatal("client bytes")
				}
				stream.in <- &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Stop{Stop: true}}
			}
			select {
			case <-done:
				if len(offer.accepted) > 0 || len(stream.out) > 0 {
					t.Fatal("unexpected data or consent")
				}
			case <-ctx.Done():
				t.Fatal("stop timeout")
			}
		})
	}
}

// Block both the operator's read and the console's receive queue. A stop
// must wake the writer without consuming the two-second write deadline.
func TestAssistanceBackpressureStop(t *testing.T) {
	for _, reason := range []string{"revoke", "close", "lost", "expiry"} {
		t.Run(reason, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ui, lost := context.WithCancel(t.Context())
				defer lost()
				peer, revoke := context.WithCancel(t.Context())
				defer revoke()
				stream := &testConsoleStream{ctx: ui, in: make(chan *api.WatchRemoteAssistanceRequest, 1), out: make(chan *api.WatchRemoteAssistanceResponse)}
				local, remote := net.Pipe()
				defer func() { _ = remote.Close() }()
				expiry := time.Now().Add(time.Second)
				pending, invite, err := api.NewPendingAssistance(&api.RemoteAssistanceInvitation{SessionId: "s", OperatorUserId: "owner", SourceNodeId: "src", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL, AccessUntil: timestamppb.New(expiry)}, time.Now())
				if err != nil {
					t.Fatal(err)
				}
				offer := assistanceOffer{peer, local, invite, pending, make(chan bool, 1)}
				done := make(chan struct{})
				go func() {
					defer close(done)
					defer func() { _ = local.Close() }()
					_ = serveAssistance(stream, offer, func() bool { return true }, time.Now)
				}()
				if (<-stream.out).GetInvitation() != invite {
					t.Fatal("invitation")
				}
				stream.in <- &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Decision{Decision: &api.RemoteAssistanceDecision{SessionId: invite.SessionId, Challenge: invite.Challenge, AcceptedProtocol: invite.Protocol}}}
				if !(<-stream.out).GetActive() {
					t.Fatal("approval")
				}
				if _, err := remote.Write([]byte("input")); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				stream.in <- &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Data{Data: []byte("pixels")}}
				synctest.Wait()
				start := time.Now()
				select {
				case <-done:
					t.Fatal("premature stop")
				default:
				}
				switch reason {
				case "revoke":
					revoke()
				case "close":
					stream.in <- &api.WatchRemoteAssistanceRequest{Frame: &api.WatchRemoteAssistanceRequest_Stop{Stop: true}}
				case "lost":
					lost()
				case "expiry":
					time.Sleep(time.Until(expiry))
				}
				synctest.Wait()
				select {
				case <-done:
				default:
					t.Fatal("stop blocked by queued bytes")
				}
				if reason != "expiry" && time.Since(start) != 0 {
					t.Fatal("stop stalled")
				}
				if n, err := remote.Read(make([]byte, 16)); n != 0 || err == nil {
					t.Fatal("pixels delivered after stop")
				}
				lost()
				synctest.Wait()
			})
		})
	}
}
