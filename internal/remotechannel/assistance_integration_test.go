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
	bind := func(port uint16) (connectivity.RemoteTCPPermit, bool) {
		p := new(targetPermit)
		p.current.Store(port == connectivity.RemoteCarrierPort)
		return p, p.current.Load()
	}
	return connectivity.RemotePeerPath{Node: "source", Local: connectivity.SocketIP(c.LocalAddr()), Remote: sel.SourceIP, BindTCP: bind, BindOwner: bind}, true
}

type testScreen struct{ input chan byte }

func (testScreen) Row(_ context.Context, _, _ uint16, b []byte) error {
	copy(b, []byte{1, 2, 3, 0})
	return nil
}
func (s testScreen) Key(_ context.Context, down bool, key uint32) error {
	if !down || key != 65 {
		return errChannel
	}
	s.input <- 'K'
	return nil
}

func (s testScreen) Pointer(_ context.Context, mask byte, x, y uint16) error {
	if mask != 1 || x != 0 || y != 0 {
		return errChannel
	}
	s.input <- 'P'
	return nil
}

// Both ends run the real TLS and HTTP/2 stack. Overlay addresses, lease
// authority, local approval and one desktop pixel are deterministic fixtures.
func TestAssistancePeerRFB(t *testing.T) {
	for _, mode := range []wire.RemoteAccessProtocol{
		wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW,
		wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL,
	} {
		t.Run(mode.String(), func(t *testing.T) { exercisePeerRFB(t, mode, false) })
		t.Run("owner/"+mode.String(), func(t *testing.T) { exercisePeerRFB(t, mode, true) })
	}
}

func exercisePeerRFB(t *testing.T, mode wire.RemoteAccessProtocol, owner bool) {
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	f := newTargetFixture(t, mode)
	f.authority.target.TargetPort = 0
	until := timestamppb.New(time.Now().Add(time.Minute))
	f.authority.fail = func(_ int32, r *wire.CheckRemoteAccessChannelResponse) error {
		r.Lease.AccountOwnerAccess = owner
		r.Lease.OperatorUserId = "operator"
		r.Lease.AccessUntil = until
		return nil
	}
	f.h.profile.Keys.IdentityPrivate = bytes.Repeat([]byte{22}, 32)
	approve := make(chan bool, 1)
	screen := testScreen{input: make(chan byte, 4)}
	assist := func(ctx context.Context, _ string, lease *wire.RemoteAccessLease) (net.Conn, <-chan bool, error) {
		if lease.AccountOwnerAccess != owner || lease.GetTarget().GetProtocol() != mode || lease.GetOperatorUserId() != "operator" {
			return nil, nil, errChannel
		}
		control := lease.Target.Protocol == wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL
		a, b := net.Pipe()
		go func() { _ = rfb.Serve(ctx, b, screen, 1, 1, control) }()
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
	// The following framebuffer response fences both input messages, even
	// when the server must discard them for a view-only lease.
	send([]byte{4, 1, 0, 0, 0, 0, 0, 65})
	send([]byte{5, 1, 0, 0, 0, 0})
	send([]byte{3, 0, 0, 0, 0, 0, 0, 1, 0, 1})
	if !bytes.Equal(read(20)[16:], []byte{1, 2, 3, 0}) {
		t.Fatal("pixel")
	}
	if mode == wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL {
		if len(screen.input) != 2 || <-screen.input != 'K' || <-screen.input != 'P' {
			t.Fatal("control did not deliver keyboard and pointer in order")
		}
	} else if len(screen.input) != 0 {
		t.Fatal("view-only lease delivered input")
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
