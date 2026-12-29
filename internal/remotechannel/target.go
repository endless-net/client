package remotechannel

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
	api "github.com/endless-net/client/api/client/v0"
	peer "github.com/endless-net/client/api/remote/v1"
	rpc "github.com/endless-net/client/api/remote/v1/remotev1connect"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
	"google.golang.org/protobuf/proto"
)

type DeviceAuthority interface {
	Check(context.Context, state.Profile, *wire.CheckRemoteAccessChannelRequest) (*wire.CheckRemoteAccessChannelResponse, error)
	Stop(context.Context, state.Profile, *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error)
}

type targetFrames interface {
	Receive() (*peer.ExchangeRemoteAccessRequest, error)
	Send(*peer.ExchangeRemoteAccessResponse) error
}

// ServeTarget owns exactly one connection accepted by the active overlay.
// Resolve the source identity from its applied overlay address assignment.
// No application payload or target address is taken from the handshake.
func ServeTarget(ctx context.Context, raw net.Conn, p state.Profile, paths connectivity.RemotePaths, clock connectivity.Clock, current func() bool, authority DeviceAuthority, assist Assistance) (retErr error) {
	steps := diagnostics.Start(ctx, "remote.target", "serve")
	defer func() { steps.End(retErr) }()
	if raw == nil {
		return errChannel
	}
	defer func() { _ = raw.Close() }()
	if authority == nil || clock == nil || current == nil || !current() || p.Attempt == nil || paths == nil {
		return errChannel
	}
	path, ok := paths.RemotePeer(p, connectivity.RemotePeerSelector{SourceIP: connectivity.SocketIP(raw.RemoteAddr())})
	if !ok || path.Node == p.Attempt.NodeID || !path.Matches(raw) || path.BindTCP == nil {
		return errChannel
	}
	config, err := registrationTLS(p.Keys.IdentityPrivate, true, time.Now())
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	defer stop()
	attachmentDeadline := time.AfterFunc(limits.PresenceLifetime, func() { _ = raw.Close() })
	defer attachmentDeadline.Stop()
	if err = raw.SetDeadline(time.Now().Add(limits.PresenceLifetime)); err != nil {
		return err
	}
	conn := tls.Server(raw, config)
	if err = conn.HandshakeContext(ctx); err != nil {
		return errChannel
	}
	cs := conn.ConnectionState()
	if !current() {
		return errChannel
	}
	h := &targetEndpoint{assist: assist, profile: p, authority: authority, clock: clock, current: current, physical: raw, bindTCP: path.BindTCP, bindOwner: path.BindOwner,
		bind: func(a *peer.RemoteAccessAttachment) (*wire.RemoteAccessChannelBinding, error) {
			binding, err := boundChannel(cs, a.SessionId, a.StreamId, path.Node, true)
			if err != nil || !attachmentDeadline.Stop() {
				return nil, errChannel
			}
			return binding, nil
		},
		dial: func(ctx context.Context, port uint32) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "tcp4", net.JoinHostPort("127.0.0.1", strconv.FormatUint(uint64(port), 10)))
		}}
	_, handler := rpc.NewRemoteAccessPeerServiceHandler(h, connect.WithReadMaxBytes(peer.MaxDataBytes+1024), connect.WithSendMaxBytes(peer.MaxDataBytes+1024))
	// A pending stop report still uses the original registration. Wait for
	// its handler before the caller releases its protected profile material.
	var workers sync.WaitGroup
	var mu sync.Mutex
	serving := true
	tracked := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if !serving {
			mu.Unlock()
			return
		}
		workers.Add(1)
		mu.Unlock()
		defer workers.Done()
		handler.ServeHTTP(w, r)
	})
	protocols := new(http.Protocols)
	protocols.SetHTTP2(true)
	closed := make(chan struct{})
	listener := &peerListener{conn: conn}
	server := &http.Server{Handler: tracked, Protocols: protocols, TLSConfig: config, ReadHeaderTimeout: limits.PresenceLifetime,
		BaseContext: func(net.Listener) context.Context { return ctx }, ErrorLog: diagnostics.HTTPErrorLog(ctx, "remote.server"),
		HTTP2: &http.HTTP2Config{MaxConcurrentStreams: 1, MaxReceiveBufferPerStream: 2 * peer.MaxDataBytes, MaxReceiveBufferPerConnection: 2 * peer.MaxDataBytes},
		ConnState: func(_ net.Conn, state http.ConnState) {
			if state == http.StateClosed {
				close(closed)
			}
		}}
	err = server.Serve(listener)
	if listener.accepted {
		<-closed
	}
	mu.Lock()
	serving = false
	mu.Unlock()
	_ = raw.Close()
	workers.Wait()
	if !errors.Is(err, net.ErrClosed) {
		return err
	}
	return nil
}

// net/http receives only the already authenticated connection. There is no
// listening socket and ServeTarget retains ownership through handler shutdown.
type peerListener struct {
	conn     net.Conn
	accepted bool
}

func (l *peerListener) Addr() net.Addr { return l.conn.LocalAddr() }
func (l *peerListener) Close() error   { return nil }
func (l *peerListener) Accept() (net.Conn, error) {
	if l.accepted {
		return nil, net.ErrClosed
	}
	l.accepted = true
	return l.conn, nil
}

type Assistance func(context.Context, string, *wire.RemoteAccessLease) (net.Conn, <-chan bool, error)

type targetEndpoint struct {
	assist    Assistance
	used      atomic.Bool
	profile   state.Profile
	authority DeviceAuthority
	clock     connectivity.Clock
	current   func() bool
	bindOwner func(uint16) (connectivity.RemoteTCPPermit, bool)
	bindTCP   func(uint16) (connectivity.RemoteTCPPermit, bool)
	physical  net.Conn
	bind      func(*peer.RemoteAccessAttachment) (*wire.RemoteAccessChannelBinding, error)
	dial      func(context.Context, uint32) (net.Conn, error)
}

func (h *targetEndpoint) ExchangeRemoteAccess(ctx context.Context, stream *connect.BidiStream[peer.ExchangeRemoteAccessRequest, peer.ExchangeRemoteAccessResponse]) error {
	if err := h.exchange(ctx, stream); err != nil {
		return connect.NewError(connect.CodePermissionDenied, errChannel)
	}
	return nil
}

func (h *targetEndpoint) exchange(parent context.Context, stream targetFrames) (result error) {
	if !h.used.CompareAndSwap(false, true) {
		return errChannel
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer func() { _ = h.physical.Close() }()
	first, err := stream.Receive()
	a := first.GetAttach()
	if err != nil || !first.MatchesAttach(a.GetSessionId(), a.GetStreamId()) || !h.current() {
		return errChannel
	}
	ch, err := h.bind(a)
	if err != nil {
		return errChannel
	}
	var target net.Conn
	var permit connectivity.RemoteTCPPermit
	var workers sync.WaitGroup
	reason := wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_AUTHORITY_UNAVAILABLE
	defer func() {
		cancel()
		_ = h.physical.Close()
		if target != nil {
			_ = target.Close()
		}
		workers.Wait()
		reason = stoppedForPermit(reason, permit)
		if permit != nil {
			permit.Close()
		}
		result = errors.Join(result, reportStopped(parent, h.authority, h.profile, ch, reason))
	}()
	base, err := h.clock.Sample()
	if err != nil {
		return err
	}
	guard := channelGuard{clock: h.clock, current: func() bool {
		return ctx.Err() == nil && h.current()
	}, w: window{base, limits.PresenceLifetime}, last: base}
	remaining := func() time.Duration {
		left := guard.left()
		if permit != nil {
			left = min(left, permit.Remaining())
		}
		return left
	}
	check := func() (*wire.RemoteAccessLease, window, error) {
		start, err := h.clock.Sample()
		if err != nil {
			return nil, window{}, errChannel
		}
		left := remaining()
		if left <= 0 {
			return nil, window{}, errChannel
		}
		bounded, done := context.WithTimeout(ctx, left)
		defer done()
		out, err := h.authority.Check(bounded, h.profile, &wire.CheckRemoteAccessChannelRequest{Channel: ch})
		if err != nil {
			return nil, window{}, err
		}
		if bounded.Err() != nil || remaining() <= 0 || out == nil || len(out.NextPresenceChallenge) != 0 {
			return nil, window{}, errChannel
		}
		if out.Lease == nil {
			return nil, window{}, nil
		}
		now, err := h.clock.Sample()
		if err != nil {
			return nil, window{}, err
		}
		w, err := leaseWindow(start, now, ch, out.Lease)
		return out.Lease, w, err
	}
	var approved *wire.RemoteAccessLease
	for approved == nil {
		lease, w, err := check()
		if err != nil {
			reason = checkStopReason(err)
			return err
		}
		if lease != nil {
			t := lease.Target
			if t == nil || h.profile.Attempt == nil || t.TargetNodeId != h.profile.Attempt.NodeID || lease.SourceNodeId != ch.PeerNodeId ||
				t.AccountId != h.profile.Attempt.AccountID || t.NetworkId != h.profile.Attempt.NetworkID || lease.TargetServerName == "" ||
				!state.ValidRemoteEndpoint(api.RemoteAccessProtocol(t.Protocol), t.TargetPort) {
				return errChannel
			}
			bind := h.bindTCP
			if lease.AccountOwnerAccess {
				if !state.OwnerRemoteEndpoint(api.RemoteAccessProtocol(t.Protocol), t.TargetPort) {
					return errChannel
				}
				bind = h.bindOwner
			}
			if bind == nil {
				return errChannel
			}
			port := uint16(t.TargetPort)
			if port == 0 {
				port = connectivity.RemoteCarrierPort
			}
			pinned, allowed := bind(port)
			if !allowed || pinned == nil {
				reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_DENIED
				return errChannel
			}
			permit = pinned
			approved = lease
			if !guard.renew(w) {
				return errChannel
			}
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(time.Second, remaining())):
		}
	}
	var consent <-chan bool
	if approved.Target.TargetPort == 0 {
		if h.assist == nil {
			return errChannel
		}
		target, consent, err = h.assist(ctx, h.profile.ID, approved)
		if consent == nil {
			return errChannel
		}
	} else {
		dialCtx, done := context.WithTimeout(ctx, remaining())
		if dialCtx.Err() != nil {
			done()
			return errChannel
		}
		target, err = h.dial(dialCtx, approved.Target.TargetPort)
		if err == nil {
			err = dialCtx.Err()
		}
		done()
	}
	if err != nil || target == nil {
		reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SERVICE_UNAVAILABLE
		return errChannel
	}
	applyDeadline := func() error {
		left := remaining()
		if left <= 0 {
			return errChannel
		}
		end := time.Now().Add(left)
		if err := target.SetDeadline(end); err != nil {
			return err
		}
		return h.physical.SetDeadline(end)
	}
	if err = applyDeadline(); err != nil {
		return err
	}
	renew := func() error {
		lease, w, err := check()
		if err != nil {
			reason = checkStopReason(err)
			return err
		}
		if lease == nil || lease.AccountOwnerAccess != approved.AccountOwnerAccess || !proto.Equal(approved.Target, lease.Target) || lease.SourceNodeId != approved.SourceNodeId ||
			lease.TargetServerName != approved.TargetServerName || lease.OperatorUserId != approved.OperatorUserId ||
			!proto.Equal(lease.AccessUntil, approved.AccessUntil) || !guard.renew(w) {
			return errChannel
		}
		return applyDeadline()
	}
	for consent != nil {
		left := remaining()
		if left <= 0 {
			return errChannel
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case accepted := <-consent:
			if !accepted {
				reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_DENIED
				return errChannel
			}
			consent = nil
		case <-time.After(renewalDelay(left)):
		}
		if err = renew(); err != nil {
			return err
		}
	}
	if err = stream.Send(&peer.ExchangeRemoteAccessResponse{Frame: &peer.ExchangeRemoteAccessResponse_Ready{Ready: a}}); err != nil {
		return err
	}
	ended := make(chan error, 2)
	workers.Add(2)
	go func() {
		defer workers.Done()
		ended <- writeTarget(stream, target, remaining)
	}()
	go func() {
		defer workers.Done()
		ended <- readTarget(stream, target, remaining)
	}()
	for {
		left := remaining()
		if left <= 0 {
			return errChannel
		}
		select {
		case <-ctx.Done():
			reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SERVICE_UNAVAILABLE
			return ctx.Err()
		case err := <-ended:
			reason = wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SERVICE_UNAVAILABLE
			return err
		case <-time.After(renewalDelay(left)):
		}
		if err = renew(); err != nil {
			return err
		}
	}
}

func checkStopReason(err error) wire.RemoteAccessStopReason {
	if errors.Is(err, ErrSignedOut) {
		return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SIGNED_OUT
	}
	if errors.Is(err, control.ErrTargetDenied) || errors.Is(err, control.ErrSessionDenied) {
		return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED
	}
	return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_AUTHORITY_UNAVAILABLE
}

func writeTarget(stream targetFrames, target net.Conn, remaining func() time.Duration) error {
	for remaining() > 0 {
		frame, err := stream.Receive()
		if err != nil || !frame.ValidDataFrame() || remaining() <= 0 {
			return errChannel
		}
		data := frame.GetData()
		n, err := target.Write(data)
		clear(data)
		if err != nil || n != len(data) {
			return errChannel
		}
	}
	return errChannel
}

func readTarget(stream targetFrames, target net.Conn, remaining func() time.Duration) error {
	buf := make([]byte, peer.MaxDataBytes)
	defer clear(buf)
	for remaining() > 0 {
		n, err := target.Read(buf)
		if n < 0 || n > len(buf) || remaining() <= 0 {
			return errChannel
		}
		if n > 0 {
			if err := stream.Send(&peer.ExchangeRemoteAccessResponse{Frame: &peer.ExchangeRemoteAccessResponse_Data{Data: buf[:n]}}); err != nil {
				return err
			}
		}
		if err != nil || n == 0 {
			return errChannel
		}
	}
	return errChannel
}
