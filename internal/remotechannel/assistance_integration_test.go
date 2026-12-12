//go:build integration

package remotechannel

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	peer "github.com/endless-net/client/api/remote/v1"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/rfb"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type testOverlay struct{ net.Conn }

func (testOverlay) LocalAddr() net.Addr  { return &net.TCPAddr{IP: net.IPv4(10, 0, 0, 2)} }
func (testOverlay) RemoteAddr() net.Addr { return &net.TCPAddr{IP: net.IPv4(10, 0, 0, 1)} }
func (c testOverlay) RemotePeer(_ state.Profile, sel connectivity.RemotePeerSelector) (connectivity.RemotePeerPath, bool) {
	return connectivity.RemotePeerPath{Node: "source", Local: connectivity.SocketIP(c.LocalAddr()), Remote: sel.SourceIP, BindTCP: func(port uint16) (connectivity.RemoteTCPPermit, bool) {
		p := new(targetPermit)
		p.current.Store(port == connectivity.RemoteCarrierPort)
		return p, p.current.Load()
	}}, true
}

type testScreen struct{}

func (testScreen) Row(_ context.Context, _, _ uint16, b []byte) error {
	copy(b, []byte{1, 2, 3, 0})
	return nil
}
func (testScreen) Key(context.Context, bool, uint32) error             { return errChannel }
func (testScreen) Pointer(context.Context, byte, uint16, uint16) error { return errChannel }

// Both ends run the real TLS and HTTP/2 stack. Overlay addresses, lease
// authority, local approval and one desktop pixel are deterministic fixtures.
func TestAssistancePeerRFB(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	f := newTargetFixture(t, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW)
	f.authority.target.TargetPort = 0
	until := timestamppb.New(time.Now().Add(time.Minute))
	f.authority.fail = func(_ int32, r *wire.CheckRemoteAccessChannelResponse) error {
		r.Lease.OperatorUserId = "operator"
		r.Lease.AccessUntil = until
		return nil
	}
	f.h.profile.Keys.IdentityPrivate = bytes.Repeat([]byte{22}, 32)
	approve := make(chan bool, 1)
	assist := func(ctx context.Context, _ string, _ *wire.RemoteAccessLease) (net.Conn, <-chan bool, error) {
		a, b := net.Pipe()
		go func() { _ = rfb.Serve(ctx, b, testScreen{}, 1, 1, false) }()
		return a, approve, nil
	}
	a, b := net.Pipe()
	server := testOverlay{b}
	finished := make(chan error, 1)
	go func() {
		finished <- ServeTarget(ctx, server, f.h.profile, server, f.h.clock, f.h.current, f.authority, assist)
	}()
	p, err := OpenSourcePeer(ctx, a, bytes.Repeat([]byte{33}, 32), f.binding.SessionId, f.binding.StreamId, "target")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	approve <- true
	ready, err := p.frames.Receive()
	if err != nil || ready.GetReady() == nil {
		t.Fatalf("approval: %v", err)
	}
	send := func(data []byte) {
		t.Helper()
		if err := p.frames.Send(&peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Data{Data: data}}); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	read := func(n int) []byte {
		t.Helper()
		for buf.Len() < n {
			m, err := p.frames.Receive()
			if err != nil || len(m.GetData()) == 0 {
				t.Fatalf("frame: %v", err)
			}
			buf.Write(m.GetData())
		}
		return buf.Next(n)
	}
	version := read(12)
	if string(version) != "RFB 003.008\n" {
		t.Fatal("version")
	}
	send(bytes.Clone(version))
	if !bytes.Equal(read(2), []byte{1, 1}) {
		t.Fatal("security types")
	}
	send([]byte{1})
	if !bytes.Equal(read(4), make([]byte, 4)) {
		t.Fatal("security result")
	}
	send([]byte{1})
	header := read(24)
	if !bytes.Equal(header[:4], []byte{0, 1, 0, 1}) {
		t.Fatal("dimensions")
	}
	read(int(header[23]))
	send([]byte{3, 0, 0, 0, 0, 0, 0, 1, 0, 1})
	if !bytes.Equal(read(20)[16:], []byte{1, 2, 3, 0}) {
		t.Fatal("pixel")
	}
	p.Close()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("target did not stop")
	}
}
