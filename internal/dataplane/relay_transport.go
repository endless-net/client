package dataplane

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/endless-net/client/internal/underlay"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	relay "github.com/endless-net/relay/api/wire"
)

var ErrRelay = errors.New("relay transport unavailable")
var ErrRelayPeer = errors.New("relay peer is not currently admitted")

type RelayConfig struct {
	DialTimeout, IOTimeout, HeartbeatInterval time.Duration
	Now                                       func() time.Time
	Roots                                     *x509.CertPool
}

func (c RelayConfig) Validate() error {
	if c.Now == nil || c.DialTimeout <= 0 || c.DialTimeout > 30*time.Second || c.IOTimeout <= 0 || c.IOTimeout > 30*time.Second || c.HeartbeatInterval%time.Millisecond != 0 || c.HeartbeatInterval < time.Duration(relay.MinHeartbeatIntervalMS)*time.Millisecond || c.HeartbeatInterval > time.Duration(relay.MaxHeartbeatIntervalMS)*time.Millisecond || c.IOTimeout <= c.HeartbeatInterval {
		return ErrConfiguration
	}
	return nil
}

type relaySocket interface {
	net.Conn
	ConnectionState() tls.ConnectionState
}

type relayGrant interface {
	WatchRelayCredential() (relay.Credential, <-chan struct{}, bool)
	RelayProof(relay.Credential, string, []byte, uint32) (relay.DeviceProof, error)
}

// RelayTransport carries encrypted engine frames on an authenticated Relay socket.
type RelayTransport struct {
	grant                  relayGrant
	sequence               uint32
	exporter               []byte
	pending                *relay.UpdateCredential
	acknowledged           chan struct{}
	mu                     sync.Mutex
	config                 RelayConfig
	edge                   relay.Endpoint
	credential             relay.Credential
	network, node          string
	peers                  map[string]bool
	permission             permissionCheck
	scope                  func(connectivity.Map) bool
	lease                  *connectivity.Lease
	originalExpiryCurrent  func(time.Time) bool
	handshakeMap           func() connectivity.Map
	mapValue               connectivity.Map
	lifetime               context.Context
	cancel                 context.CancelFunc
	done                   chan struct{}
	once                   sync.Once
	writeGate, readGate    chan struct{}
	socket                 relaySocket
	decoder                *relay.Decoder
	lastHeartbeat          time.Time
	started, ready, closed bool
	dial                   func(context.Context, string, *tls.Config) (relaySocket, error)
}

func (*RelayTransport) String() string   { return "[encrypted Relay transport]" }
func (*RelayTransport) GoString() string { return "[encrypted Relay transport]" }

func (t *RelayTransport) remoteIP() netip.Addr {
	if t == nil {
		return netip.Addr{}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.ready && !t.closed && t.socket != nil {
		if addr, ok := t.socket.RemoteAddr().(*net.TCPAddr); ok && addr != nil {
			return addr.AddrPort().Addr().Unmap()
		}
	}
	return netip.Addr{}
}

func (t *RelayTransport) permitsProbeRoute(local, peer string) bool {
	addr := t.remoteIP()
	return addr.IsValid() && addr.String() != local && addr.String() != peer
}

func NewRelayTransport(parent context.Context, m connectivity.Map, lease *connectivity.Lease, edgeID string, c RelayConfig) (*RelayTransport, error) {
	return scopedRelayTransport(parent, m, lease, edgeID, c, m)
}

func scopedRelayTransport(parent context.Context, m connectivity.Map, lease *connectivity.Lease, edgeID string, c RelayConfig, grant relayGrant) (*RelayTransport, error) {

	if parent == nil || parent.Err() != nil || lease == nil || !lease.MatchesMap(m) || m.Denied() || c.Validate() != nil {
		return nil, ErrConfiguration
	}
	snapshot, err := m.Snapshot()
	if err != nil {
		return nil, ErrConfiguration
	}
	transport, err := newRelayTransport(parent, snapshot, grant, lease.Permissions, edgeID, c)
	if err != nil {
		return nil, err
	}
	transport.lease = lease
	transport.scope = lease.MatchesMap
	transport.originalExpiryCurrent = func(wall time.Time) bool {
		return lease.OriginalExpiryCurrent(m, transport.acceptedExpiry(), wall)
	}
	transport.handshakeMap = lease.CurrentMap
	transport.mapValue = m
	return transport, nil
}

func newRelayTransport(parent context.Context, snapshot coordinator.NetworkMapSnapshot, grant relayGrant, permissions permissionCheck, edgeID string, c RelayConfig) (*RelayTransport, error) {
	token, _, ok := grant.WatchRelayCredential()
	if !ok {
		return nil, ErrConfiguration
	}

	if parent == nil || parent.Err() != nil || permissions == nil || c.Validate() != nil || snapshot.Network.ID == "" || snapshot.Node.ID == "" || token.NetworkID != snapshot.Network.ID || token.NodeID != snapshot.Node.ID {
		return nil, ErrConfiguration
	}
	var edge relay.Endpoint
	for _, value := range snapshot.Relays {
		if value.ID == edgeID {
			edge = value
		}
	}
	host, _, err := net.SplitHostPort(edge.Addr)
	if edge.ID == "" || edge.Protocol != relay.EndpointProtocolTLS || err != nil || host == "" {
		return nil, ErrConfiguration
	}
	peers, err := permittedTransportPeers(snapshot)
	if err != nil {
		return nil, err
	}
	lifetime, cancel := context.WithCancel(parent)
	if c.Roots != nil {
		c.Roots = c.Roots.Clone()
	}
	t := &RelayTransport{grant: grant, acknowledged: make(chan struct{}, 1), config: c, edge: edge, credential: token, network: snapshot.Network.ID, node: snapshot.Node.ID,
		peers: peers, permission: permissions, lifetime: lifetime, cancel: cancel, done: make(chan struct{}), writeGate: make(chan struct{}, 1), readGate: make(chan struct{}, 1)}
	t.dial = func(ctx context.Context, address string, config *tls.Config) (relaySocket, error) {
		dialer := tls.Dialer{NetDialer: underlay.Dialer(c.DialTimeout), Config: config}
		connection, err := dialer.DialContext(ctx, "tcp", address)
		if err != nil {
			return nil, ErrRelay
		}
		secure, ok := connection.(*tls.Conn)
		if !ok {
			_ = connection.Close()
			return nil, ErrRelay
		}
		return secure, nil
	}
	context.AfterFunc(lifetime, func() { t.Close() })
	return t, nil
}

func permittedTransportPeers(snapshot coordinator.NetworkMapSnapshot) (map[string]bool, error) {
	_, routers, err := recipientPacketRules(snapshot)
	if err != nil {
		return nil, err
	}
	_, sources, err := routerPacketPolicy(snapshot)
	if err != nil {
		return nil, err
	}
	peers := make(map[string]bool, len(snapshot.Peers))
	for _, peer := range snapshot.Peers {
		if peer.NetworkID == snapshot.Network.ID && peer.ID != snapshot.Node.ID && peer.Status != "revoked" && (pairGranted(peer) || routers[peer.ID] || sources[peer.ID]) {
			peers[peer.ID] = true
		}
	}
	return peers, nil
}

func (t *RelayTransport) permitted(newFlow bool) bool {
	t.mu.Lock()
	scope, m := t.scope, t.mapValue
	t.mu.Unlock()
	if !newFlow && t.lease != nil {
		scope = t.lease.AllowsPathMap
	}
	if scope != nil && !scope(m) {
		return false
	}
	p := t.permission()
	return !p.ClockUnsafe && !p.Revoked && p.ExistingFlows && (!newFlow || p.NewFlows) && t.credentialCurrent(t.config.Now())
}

func (t *RelayTransport) authorityGone() bool {
	p := t.permission()
	now := t.config.Now()
	return p.Revoked || p.ClockUnsafe || p.Inactive || !p.ExpiresAt.IsZero() && !now.Before(p.ExpiresAt) || !t.credentialCurrent(now)
}

func (t *RelayTransport) credentialCurrent(now time.Time) bool {
	if t.originalExpiryCurrent == nil {
		return now.Before(t.acceptedExpiry())
	}
	return t.originalExpiryCurrent(now)
}

func (t *RelayTransport) deadline(ctx context.Context) time.Time {
	expires := t.config.Now().Add(t.config.IOTimeout)
	if cap := t.acceptedExpiry(); cap.Before(expires) {
		expires = cap
	}
	p := t.permission()
	if !p.ExpiresAt.IsZero() && p.ExpiresAt.Before(expires) {
		expires = p.ExpiresAt
	}
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(expires) {
		expires = deadline
	}
	return expires
}

func (t *RelayTransport) Open(parent context.Context) (result error) {
	defer func() {
		if result != nil {
			t.Close()
		}
	}()
	t.mu.Lock()
	if t.started || t.closed {
		t.mu.Unlock()
		return ErrClosed
	}
	t.started = true
	t.mu.Unlock()
	if parent.Err() != nil {
		return parent.Err()
	}
	if !t.permitted(true) {
		return ErrNoAuthority
	}
	deadline := t.config.Now().Add(t.config.DialTimeout)
	if t.credential.ExpiresAt.Before(deadline) {
		deadline = t.credential.ExpiresAt
	}
	permission := t.permission()
	if !permission.ExpiresAt.IsZero() && permission.ExpiresAt.Before(deadline) {
		deadline = permission.ExpiresAt
	}
	ctx, cancel := context.WithDeadline(parent, deadline)
	stop := context.AfterFunc(t.lifetime, cancel)
	defer func() { stop(); cancel() }()
	host, _, err := net.SplitHostPort(t.edge.Addr)
	if err != nil {
		return ErrRelay
	}
	socket, err := t.dial(ctx, t.edge.Addr, &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, ServerName: host, RootCAs: t.config.Roots})
	if err != nil || socket == nil {
		return ErrRelay
	}
	state := socket.ConnectionState()
	if ctx.Err() != nil || t.adoptHandshakeMap() != nil || !t.permitted(true) || !state.HandshakeComplete || state.Version != tls.VersionTLS13 || len(state.VerifiedChains) == 0 {
		_ = socket.Close()
		return ErrRelay
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		_ = socket.Close()
		return ErrClosed
	}
	t.socket = socket
	t.decoder = relay.NewDecoder(socket)
	t.mu.Unlock()
	exporter, err := state.ExportKeyingMaterial(relay.DeviceProofExporterLabel, nil, 32)
	if err != nil {
		t.Close()
		return ErrRelay
	}
	proof, err := t.grant.RelayProof(t.credential, t.edge.Addr, exporter, 1)
	if err != nil {
		t.Close()
		return ErrRelay
	}
	if err := t.write(ctx, &relay.ClientHello{Type: relay.MessageClientHello, ProtocolVersion: relay.Version, Credential: t.credential, Proof: proof, HeartbeatIntervalMS: int(t.config.HeartbeatInterval / time.Millisecond)}, true); err != nil {
		t.Close()
		return err
	}
	message, err := t.read(ctx, true)
	ready, ok := message.(*relay.Ready)
	if err != nil || !ok || !ready.Ready || !t.permitted(true) {
		t.Close()
		return ErrRelay
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return ErrClosed
	}
	t.sequence = 1
	t.exporter = exporter
	t.ready = true
	t.mu.Unlock()
	go t.heartbeats()
	return nil
}

// Handshake I/O may span unrelated global revisions. Reauthorize this exact
// Relay endpoint from the latest confirmed sealed map without changing the
// original socket credential or dial context. Peer frame I/O never uses this
// adoption path and continues to wait for the native/supervisor map handoff.
func (t *RelayTransport) adoptHandshakeMap() error {
	if t.handshakeMap == nil {
		return nil
	}
	return t.Update(t.handshakeMap())
}

func (t *RelayTransport) acquire(ctx context.Context, gate chan struct{}) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.done:
		return ErrClosed
	case gate <- struct{}{}:
		return nil
	}
}

func (t *RelayTransport) write(ctx context.Context, message relay.Message, newFlow bool) error {
	permitted := func() bool {
		if newFlow && t.adoptHandshakeMap() != nil {
			return false
		}
		if _, heartbeat := message.(*relay.Heartbeat); heartbeat {
			// A keepalive grants no peer traffic. Preserve the owned TLS socket
			// through temporary map/source pauses, under its original hard expiry.
			return !t.authorityGone()
		}
		return t.permitted(newFlow)
	}
	if err := t.acquire(ctx, t.writeGate); err != nil {
		return err
	}
	defer func() { <-t.writeGate }()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !permitted() {
		return ErrNoAuthority
	}
	if frame, ok := message.(*relay.ClientFrame); ok {
		t.mu.Lock()
		allowed := t.peerAllowedLocked(frame.PeerID) && frame.PeerNetworkID == t.network
		t.mu.Unlock()
		if !allowed {
			return ErrRelayPeer
		}
	}
	raw, err := relay.MarshalMessage(message)
	if err != nil {
		return ErrRelay
	}
	t.mu.Lock()
	socket, closed := t.socket, t.closed
	t.mu.Unlock()
	if closed || socket == nil {
		return ErrClosed
	}
	if socket.SetWriteDeadline(t.deadline(ctx)) != nil {
		return ErrRelay
	}
	// A peer bind owns its frame, not this shared TLS connection. Once a
	// frame write starts, finish it under the socket deadline. Interrupting
	// a TLS write on peer teardown would also disconnect unrelated peers.
	if _, peerFrame := message.(*relay.ClientFrame); !peerFrame {
		stop := context.AfterFunc(ctx, func() { t.Close() })
		defer stop()
	}
	// Recheck after waiting for the writer and immediately before encrypted I/O.
	if !permitted() || ctx.Err() != nil {
		return ErrNoAuthority
	}
	if frame, ok := message.(*relay.ClientFrame); ok {
		t.mu.Lock()
		allowed := t.peerAllowedLocked(frame.PeerID) && frame.PeerNetworkID == t.network
		t.mu.Unlock()
		if !allowed {
			return ErrRelayPeer
		}
	}
	n, err := socket.Write(raw)
	if err != nil || n != len(raw) {
		t.Close()
		return ErrRelay
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !permitted() {
		if t.authorityGone() {
			t.Close()
		}
		return ErrNoAuthority
	}
	return nil
}

func (t *RelayTransport) read(ctx context.Context, newFlow bool) (relay.Message, error) {
	if err := t.acquire(ctx, t.readGate); err != nil {
		return nil, err
	}
	defer func() { <-t.readGate }()
	if newFlow && t.adoptHandshakeMap() != nil {
		return nil, ErrNoAuthority
	}
	if !t.permitted(newFlow) {
		return nil, ErrNoAuthority
	}
	t.mu.Lock()
	socket, decoder, closed := t.socket, t.decoder, t.closed
	t.mu.Unlock()
	if closed || socket == nil || decoder == nil {
		return nil, ErrClosed
	}
	if socket.SetReadDeadline(t.deadline(ctx)) != nil {
		return nil, ErrRelay
	}
	stop := context.AfterFunc(ctx, func() { t.Close() })
	defer stop()
	message, err := decoder.Read()
	if err != nil || ctx.Err() != nil {
		t.Close()
		return nil, ErrRelay
	}
	if newFlow && t.adoptHandshakeMap() != nil {
		return nil, ErrNoAuthority
	}
	if !t.permitted(newFlow) {
		if t.authorityGone() {
			t.Close()
		}
		return nil, ErrNoAuthority
	}
	return message, nil
}

func (t *RelayTransport) peerAllowedLocked(peer string) bool {
	return t.peers[peer] && (t.lease == nil || t.lease.AllowsPeerPath(t.mapValue, peer))
}

func (t *RelayTransport) Send(ctx context.Context, peer string, encrypted []byte) error {
	if len(encrypted) == 0 || len(encrypted) > relay.MaxFramePayloadBytes {
		return ErrPacketIO
	}
	t.mu.Lock()
	allowed, ready := t.peerAllowedLocked(peer), t.ready && !t.closed
	t.mu.Unlock()
	if !allowed {
		return ErrRelayPeer
	}
	if !ready {
		return ErrRelay
	}
	return t.write(ctx, &relay.ClientFrame{Type: relay.MessageClientFrame, ProtocolVersion: relay.Version, PeerID: peer, PeerNetworkID: t.network, Payload: encrypted}, false)
}

func (t *RelayTransport) Receive(ctx context.Context) (string, []byte, error) {
	t.mu.Lock()
	ready := t.ready && !t.closed
	t.mu.Unlock()
	if !ready {
		return "", nil, ErrRelay
	}
	// Every frame has an idle deadline. Valid heartbeats keep an idle socket
	// alive; the caller deadline and original credential/lease expiry never move.
	for {
		message, err := t.read(ctx, false)
		if err != nil {
			return "", nil, err
		}
		switch value := message.(type) {
		case *relay.CredentialUpdated:
			if !t.acceptCredential(value) {
				t.Close()
				return "", nil, ErrRelay
			}
			continue
		case *relay.Heartbeat:
			t.mu.Lock()
			t.lastHeartbeat = t.config.Now()
			t.mu.Unlock()
			continue
		case *relay.Error:
			// These responses reject one outbound frame. Relay keeps the
			// session open, and the response identifies no peer to invalidate.
			switch value.Error {
			case "pair_denied", "mesh_unavailable", "peer_unavailable", "peer_fenced", "peer_queue_full":
				continue
			}
			t.Close()
			return "", nil, ErrRelay
		case *relay.ServerFrame:
			t.mu.Lock()
			allowed := t.peerAllowedLocked(value.FromNodeID)
			t.mu.Unlock()
			if value.FromNetworkID != t.network {
				t.Close()
				return "", nil, ErrRelayPeer
			}
			if !allowed {
				continue
			} // An in-flight frame can outlive its peer grant.
			return value.FromNodeID, value.Payload, nil
		default:
			t.Close()
			return "", nil, ErrRelay
		}
	}
}

func (t *RelayTransport) Update(m connectivity.Map) error {
	if m.Denied() {
		t.Close()
		return ErrNoAuthority
	}
	if t.scope == nil || !t.scope(m) {
		return ErrNoAuthority
	}
	value, err := m.Snapshot()
	if err != nil || value.Network.ID != t.network || value.Node.ID != t.node {
		t.Close()
		return ErrNoAuthority
	}
	found := false
	for _, edge := range value.Relays {
		if edge.ID == t.edge.ID && edge.Addr == t.edge.Addr && edge.Protocol == t.edge.Protocol {
			found = true
		}
	}
	if !found {
		t.Close()
		return ErrRelay
	}
	peers, err := permittedTransportPeers(value)
	if err != nil {
		t.Close()
		return err
	}
	t.mu.Lock()
	t.peers = peers
	t.mapValue = m
	t.mu.Unlock()
	// Updating a map never renews this socket's original bearer credential.
	return nil
}

func (t *RelayTransport) Ready() bool {
	return t.connected() && t.permitted(false)
}

func (t *RelayTransport) connected() bool {
	t.mu.Lock()
	ready := t.ready && !t.closed
	t.mu.Unlock()
	return ready
}

func (t *RelayTransport) heartbeats() {
	ticker := time.NewTicker(t.config.HeartbeatInterval)
	defer ticker.Stop()
	expiry := time.NewTimer(t.acceptedExpiry().Sub(t.config.Now()))
	defer expiry.Stop()
	for {
		token, changed, ok := t.grant.WatchRelayCredential()
		if !ok {
			t.Close()
			return
		}
		if err := t.refreshCredential(token); err != nil {
			if errors.Is(err, connectivity.ErrRelayGrantChanged) {
				continue
			}
			if !errors.Is(err, ErrNoAuthority) || t.authorityGone() {
				t.Close()
				return
			}
			// Map adoption may momentarily fence writes. Keep the same signed
			// update queued until the lease permits traffic or its deadline passes.
		}
		select {
		case <-t.lifetime.Done():
			return
		case <-t.acknowledged:
			expiry.Reset(max(time.Duration(0), t.acceptedExpiry().Sub(t.config.Now())))
			continue
		case <-changed:
			continue
		case <-expiry.C:
			remaining := t.acceptedExpiry().Sub(t.config.Now())
			if remaining <= 0 {
				t.Close()
				return
			}
			expiry.Reset(remaining)
			continue
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(t.lifetime, t.config.IOTimeout)
			err := t.write(ctx, &relay.Heartbeat{Type: relay.MessageHeartbeat, ProtocolVersion: relay.Version, Time: t.config.Now().UTC().Format(time.RFC3339Nano)}, false)
			cancel()
			if err != nil {
				if errors.Is(err, ErrNoAuthority) && !t.authorityGone() {
					continue
				}
				t.Close()
				return
			}
		}
	}
}

func (t *RelayTransport) Close() {
	t.once.Do(func() {
		t.mu.Lock()
		t.closed = true
		t.ready = false
		socket := t.socket
		t.mu.Unlock()

		t.cancel()
		if socket != nil {
			_ = socket.Close()
		}
		close(t.done)
	})
}

func (t *RelayTransport) acceptedExpiry() time.Time {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.credential.ExpiresAt
}

func (t *RelayTransport) refreshCredential(token relay.Credential) error {
	t.mu.Lock()
	update := t.pending
	if update == nil && token != t.credential {
		if token.SessionID != t.credential.SessionID || t.sequence == ^uint32(0) {
			t.mu.Unlock()
			return ErrRelay
		}
		proof, err := t.grant.RelayProof(token, t.edge.Addr, t.exporter, t.sequence+1)
		if err != nil {
			t.mu.Unlock()
			return err
		}
		update = &relay.UpdateCredential{Type: relay.MessageUpdateCredential, ProtocolVersion: relay.Version, Credential: token, Proof: proof}
		t.pending = update
	}
	t.mu.Unlock()
	if update == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(t.lifetime, t.config.IOTimeout)
	defer cancel()
	return t.write(ctx, update, false)
}

func (t *RelayTransport) acceptCredential(ack *relay.CredentialUpdated) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ack.Sequence == t.sequence {
		return ack.ExpiresAt.Equal(t.credential.ExpiresAt)
	}
	pending := t.pending
	if pending == nil || ack.Sequence != pending.Proof.Sequence || !ack.ExpiresAt.Equal(pending.Credential.ExpiresAt) {
		return false
	}
	t.credential = pending.Credential
	t.sequence = ack.Sequence
	t.pending = nil
	select {
	case t.acknowledged <- struct{}{}:
	default:
	}
	return true
}
