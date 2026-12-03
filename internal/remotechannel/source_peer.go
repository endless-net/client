package remotechannel

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
	peer "github.com/endless-net/client/api/remote/v1"
	rpc "github.com/endless-net/client/api/remote/v1/remotev1connect"
	"github.com/endless-net/client/internal/connectivity"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
)

// PeerDial resolves a registered node through the current overlay assignment.
// A user-supplied hostname, IP address or port cannot select the peer socket.
type PeerDial func(context.Context, connectivity.RemotePeerPath, uint16) (net.Conn, error)

type sourceFrames interface {
	Send(*peer.ExchangeRemoteAccessRequest) error
	Receive() (*peer.ExchangeRemoteAccessResponse, error)
}

// SourcePeer owns a single HTTP/2 transport, with no pool, redirect or redial.
// The provided connection comes exclusively from the selected overlay peer.
type SourcePeer struct {
	raw       net.Conn
	frames    sourceFrames
	binding   *wire.RemoteAccessChannelBinding
	http      *http.ClientConn
	closeOnce sync.Once
	stop      func() bool
	cancel    context.CancelFunc
}

func OpenSourcePeer(ctx context.Context, raw net.Conn, key ed25519.PrivateKey, session, stream, targetNode string) (*SourcePeer, error) {
	if raw == nil {
		return nil, errChannel
	}
	lifetime, cancel := context.WithCancel(ctx)
	p := &SourcePeer{raw: raw, cancel: cancel}
	p.stop = context.AfterFunc(lifetime, func() { _ = raw.Close() })
	ok := false
	defer func() {
		if !ok {
			p.Close()
		}
	}()
	cfg, err := registrationTLS(key, false, time.Now())
	if err != nil {
		return nil, err
	}
	if err := raw.SetDeadline(time.Now().Add(limits.PresenceLifetime)); err != nil {
		return nil, err
	}
	conn := tls.Client(raw, cfg)
	if err := conn.HandshakeContext(lifetime); err != nil {
		return nil, errChannel
	}
	p.binding, err = boundChannel(conn.ConnectionState(), session, stream, targetNode, false)
	if err != nil {
		return nil, err
	}
	protocols := new(http.Protocols)
	protocols.SetHTTP2(true)
	var handedOff atomic.Bool
	address := net.JoinHostPort(peerName, "443")
	transport := &http.Transport{DisableCompression: true, Protocols: protocols,
		DialTLSContext: func(_ context.Context, network, addr string) (net.Conn, error) {
			if network != "tcp" || addr != address || !handedOff.CompareAndSwap(false, true) {
				return nil, errChannel
			}
			return conn, nil
		}}
	h2, err := transport.NewClientConn(lifetime, "https", address)
	if err != nil {
		return nil, errChannel
	}
	p.http = h2
	client := &http.Client{Transport: h2, CheckRedirect: func(*http.Request, []*http.Request) error { return errChannel }}
	api := rpc.NewRemoteAccessPeerServiceClient(client, "https://"+peerName, connect.WithGRPC(), connect.WithReadMaxBytes(peer.MaxDataBytes+1024), connect.WithSendMaxBytes(peer.MaxDataBytes+1024))
	p.frames = api.ExchangeRemoteAccess(lifetime)
	if err = p.frames.Send(&peer.ExchangeRemoteAccessRequest{Frame: &peer.ExchangeRemoteAccessRequest_Attach{Attach: &peer.RemoteAccessAttachment{SessionId: session, StreamId: stream}}}); err != nil {
		return nil, errChannel
	}
	ok = true
	return p, nil
}

func (p *SourcePeer) Close() {
	p.closeOnce.Do(func() {
		p.cancel()
		_ = p.raw.Close()
		if p.http != nil {
			_ = p.http.Close()
		}
		p.stop()
	})
}
