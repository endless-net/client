package connectivity

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/control"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	relay "github.com/endless-net/relay/api/wire"
	signing "github.com/endless-net/signing/api/contract"
)

var ErrRelayGrantChanged = errors.New("device relay grant superseded")

// DeviceLoginFailure distinguishes a rejected RPC from a locally rejected reply.
type DeviceLoginFailure struct {
	RPC, Step, RPCCode string
	cause              error
}

func (e *DeviceLoginFailure) Error() string { return e.RPC + ": " + e.Step + ": " + e.cause.Error() }
func (e *DeviceLoginFailure) Unwrap() error { return e.cause }

type deviceBinding struct {
	origin, network, node, wireGuard, identity, profile string
	generation                                          uint64
}

type deviceSession struct {
	nextStream, relayStream uint64
	mu                      sync.RWMutex
	blocked                 bool
	key                     ed25519.PrivateKey
	binding                 deviceBinding
	bearer, id              string
	expires, refreshAt      time.Time
	relay                   relay.Credential
}

func (t *Transport) deviceSession(ctx context.Context, v *Verifier) (*deviceSession, error) {
	trust, err := v.currentTrust(ctx)
	if err != nil {
		return nil, err
	}
	if len(v.identityPrivate) != ed25519.PrivateKeySize {
		return nil, ErrConfig
	}
	b := deviceBinding{origin: v.origin, network: v.network, node: v.node, wireGuard: v.public, identity: coordinator.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(v.identityPrivate[ed25519.SeedSize:]), profile: v.profileID, generation: v.generation}
	// Endpoint announcements and WatchMaps can start concurrently. Only one
	// caller may consume a given Coordinator challenge.
	select {
	case t.deviceLogin <- struct{}{}:
		defer func() { <-t.deviceLogin }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if s := t.session; s != nil && s.binding == b && v.config.Now().Before(s.expires) {
		s.mu.RLock()
		blocked := s.blocked
		s.mu.RUnlock()
		if blocked {
			return nil, ErrRevoked
		}
		if v.config.Now().Before(s.refreshAt) {
			return s, nil
		}
	}
	ctx, cancel := context.WithTimeout(ctx, t.config.CallTimeout)
	defer cancel()
	api := t.client(t.calls, b.origin)
	challenge, err := api.BeginDeviceLogin(ctx, connect.NewRequest(&wire.BeginDeviceLoginRequest{NetworkId: b.network, NodeId: b.node}))
	if err != nil {
		return nil, &DeviceLoginFailure{RPC: "BeginDeviceLogin", Step: "call", RPCCode: connect.CodeOf(err).String(), cause: connectivityCallError(err, false)}
	}
	ch := challenge.Msg
	if ch.ExpiresAt.CheckValid() != nil || !v.config.Now().Before(ch.ExpiresAt.AsTime()) {
		return nil, &DeviceLoginFailure{RPC: "BeginDeviceLogin", Step: "validate_challenge", cause: ErrProtocol}
	}
	payload, err := coordinator.DeviceLoginPayload(b.origin, b.network, b.node, b.wireGuard, b.identity, ch.Challenge)
	if err != nil {
		return nil, &DeviceLoginFailure{RPC: "CompleteDeviceLogin", Step: "validate_session", cause: ErrProtocol}
	}
	reply, err := api.CompleteDeviceLogin(ctx, connect.NewRequest(&wire.CompleteDeviceLoginRequest{NetworkId: b.network, NodeId: b.node, Challenge: ch.Challenge, Signature: ed25519.Sign(v.identityPrivate, payload)}))
	if err != nil {
		return nil, &DeviceLoginFailure{RPC: "CompleteDeviceLogin", Step: "call", RPCCode: connect.CodeOf(err).String(), cause: connectivityCallError(err, false)}
	}
	msg := reply.Msg
	raw, ok := strings.CutPrefix(msg.ControlSession, "encs_")
	secret, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if !ok || err != nil || len(secret) != 32 || base64.RawURLEncoding.EncodeToString(secret) != raw || msg.ControlExpiresAt.CheckValid() != nil || !v.config.Now().Before(msg.ControlExpiresAt.AsTime()) {
		return nil, ErrProtocol
	}
	digest := sha256.Sum256([]byte(msg.ControlSession))
	s := &deviceSession{key: v.identityPrivate, binding: b, bearer: msg.ControlSession, id: hex.EncodeToString(digest[:]), expires: msg.ControlExpiresAt.AsTime()}
	s.refreshAt = control.CredentialRefreshAt(s.expires, v.config.Now())
	s.relay, err = s.verifyRelay(msg.RelayAccess, trust.ServerKeyResponse, v.config.Now())
	if err != nil {
		return nil, &DeviceLoginFailure{RPC: "CompleteDeviceLogin", Step: "verify_relay_grant", cause: err}
	}
	t.session = s
	return s, nil
}

func (s *deviceSession) verifyRelay(access *wire.DeviceRelayAccess, trust signing.ServerKeyResponse, now time.Time) (relay.Credential, error) {
	var token, empty relay.Credential
	if access.GetRevision() == 0 {
		return empty, ErrProtocol
	}
	d := json.NewDecoder(bytes.NewReader(access.SignedCredentialJson))
	d.DisallowUnknownFields()
	if d.Decode(&token) != nil || d.Decode(new(any)) != io.EOF {
		return empty, ErrProtocol
	}
	b := s.binding
	if token.SessionID != s.id || token.AccessRevision != access.Revision || token.NetworkID != b.network || token.NodeID != b.node || token.IdentityPublicKey != b.identity || token.WireGuardPublicKey != b.wireGuard || token.ExpiresAt.After(s.expires) {
		return empty, ErrDenied
	}
	key, err := signing.ResolveBootstrapKey(trust.RelayTrustBundle, token.KeyID, now)
	if err != nil || key.NotAfter != nil && token.ExpiresAt.After(*key.NotAfter) {
		return empty, ErrTrust
	}
	public, err := base64.RawURLEncoding.Strict().DecodeString(key.PublicKey)
	if err != nil || !relay.VerifyCredential(token, b.origin, public, now) {
		return empty, ErrTrust
	}
	return token, nil
}

// RelayProof binds the current device grant to the negotiated TLS connection.
func (m Map) RelayProof(token relay.Credential, endpoint string, exporter []byte, sequence uint32) (relay.DeviceProof, error) {
	s := m.access
	if s == nil {
		return relay.DeviceProof{}, ErrDenied
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if token != s.relay {
		return relay.DeviceProof{}, ErrRelayGrantChanged
	}
	if s.blocked {
		return relay.DeviceProof{}, ErrDenied
	}
	payload, err := relay.DeviceProofPayload(token, endpoint, exporter, sequence)
	if err != nil {
		return relay.DeviceProof{}, err
	}
	return relay.DeviceProof{Sequence: sequence, Signature: base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.key, payload))}, nil
}

// Streams may briefly overlap during a handoff. Only a newer stream may
// supersede its predecessor, even when authority shortens the new token.
func (s *deviceSession) beginRelayStream() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextStream++
	return s.nextStream
}

func (s *deviceSession) streamAccess(ctx context.Context, v *Verifier, stream uint64, msg *wire.WatchMapsResponse) error {
	if msg.TimeProof != nil || !pathID(msg.EventId) {
		return ErrProtocol
	}
	if block := msg.GetAccessBlocked(); block != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		if block.NetworkId != s.binding.network || block.NodeId != s.binding.node || block.SessionId != "" && block.SessionId != s.id || block.Revision < s.relay.AccessRevision {
			return ErrProtocol
		}
		s.blocked = true
		return ErrRevoked
	}
	trust, err := v.currentTrust(ctx)
	if err != nil {
		return err
	}
	token, err := s.verifyRelay(msg.GetRelayAccess(), trust.ServerKeyResponse, v.config.Now())
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.blocked {
		return ErrRevoked
	}
	if stream < s.relayStream || token.AccessRevision < s.relay.AccessRevision {
		return nil
	}
	s.relayStream = stream
	s.relay = token
	return nil
}

func (m Map) CurrentRelayCredential() (relay.Credential, bool) {
	if m.access == nil {
		return relay.Credential{}, false
	}
	s := m.access
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.relay, !s.blocked
}
