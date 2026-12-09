package connectivity

import (
	"bytes"
	"context"
	"crypto/mldsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"google.golang.org/protobuf/proto"

	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"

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
	key                     *mldsa.PrivateKey
	binding                 deviceBinding
	id                      string
	now                     func() time.Time
	relay                   relay.Credential
}

func (t *Transport) deviceSession(ctx context.Context, v *Verifier) (*deviceSession, error) {
	if v.identityPrivate == nil || v.identityPrivate.PublicKey().Parameters() != mldsa.MLDSA65() {
		return nil, ErrConfig
	}
	b := deviceBinding{origin: v.origin, network: v.network, node: v.node, wireGuard: v.public, identity: coordinator.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(v.identityPrivate.PublicKey().Bytes()), profile: v.profileID, generation: v.generation}
	select {
	case t.deviceLogin <- struct{}{}:
		defer func() { <-t.deviceLogin }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if t.session == nil || t.session.binding != b {
		t.session = &deviceSession{binding: b, key: v.identityPrivate, now: v.config.Now}
	}
	t.session.mu.RLock()
	defer t.session.mu.RUnlock()
	if t.session.blocked {
		return nil, ErrRevoked
	}
	return t.session, nil
}

func (t *Transport) authorizeDeviceRequest(parent context.Context, s *deviceSession, procedure string, req proto.Message, header http.Header) error {
	ctx, cancel := context.WithTimeout(parent, t.config.CallTimeout)
	defer cancel()
	b := s.binding
	client := t.client(t.calls, b.origin)
	challenge, err := client.GetDeviceChallenge(ctx, connect.NewRequest(&wire.GetDeviceChallengeRequest{NetworkId: b.network, NodeId: b.node}))
	if err != nil {
		cause := connectivityCallError(err, false)
		step := "call"
		// An HTTP-layer 403 on the unsigned challenge carries no device
		// decision. Retry through normal control recovery, without a grant.
		if errors.Is(cause, ErrDenied) && connect.CodeOf(err) == connect.CodePermissionDenied && !connect.IsWireError(err) {
			step = "http_access_denied"
			cause = ErrUnavailable
		}
		return &DeviceLoginFailure{RPC: "GetDeviceChallenge", Step: step, RPCCode: connect.CodeOf(err).String(), cause: cause}
	}
	if challenge == nil || challenge.Msg == nil {
		return ErrProtocol
	}
	ch := challenge.Msg
	if !pathID(ch.RegistrationId) || ch.ExpiresAt.CheckValid() != nil {
		return ErrProtocol
	}
	reg := coordinator.DeviceRegistration{Origin: b.origin, Network: b.network, Node: b.node, WireGuardKey: b.wireGuard, IdentityKey: b.identity, RegistrationID: ch.RegistrationId}
	auth, err := reg.Authorization(s.key, procedure, ch.Challenge, req)
	if err != nil {
		return ErrProtocol
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.blocked || s.id != "" && s.id != ch.RegistrationId {
		return ErrRevoked
	}
	if s.id == "" {
		s.id = ch.RegistrationId
	}
	header.Set("Authorization", auth)
	return nil
}

func (t *Transport) getDeviceRelayAccess(parent context.Context, v *Verifier, s *deviceSession) (relay.Credential, error) {
	var empty relay.Credential
	ctx, cancel := context.WithTimeout(parent, t.config.CallTimeout)
	defer cancel()
	req := connect.NewRequest(&wire.GetDeviceRelayAccessRequest{NetworkId: s.binding.network, NodeId: s.binding.node})
	if err := t.authorizeDeviceRequest(ctx, s, publicqueryv1connect.ConnectivityServiceGetDeviceRelayAccessProcedure, req.Msg, req.Header()); err != nil {
		return empty, err
	}
	resp, err := t.client(t.calls, s.binding.origin).GetDeviceRelayAccess(ctx, req)
	if err != nil {
		return empty, connectivityCallError(err, false)
	}
	trust, err := v.currentTrust(ctx)
	if err != nil {
		return empty, err
	}
	return s.verifyRelay(resp.Msg.GetRelayAccess(), trust.ServerKeyResponse, v.config.Now())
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
	if token.SessionID != s.id || token.AccessRevision != access.Revision || token.NetworkID != b.network || token.NodeID != b.node || token.IdentityPublicKey != b.identity || token.WireGuardPublicKey != b.wireGuard {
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
	if s.key == nil || s.key.PublicKey().Parameters() != mldsa.MLDSA65() {
		return relay.DeviceProof{}, ErrDenied
	}
	signature, err := s.key.Sign(nil, payload, nil)
	if err != nil {
		return relay.DeviceProof{}, ErrProtocol
	}
	return relay.DeviceProof{Sequence: sequence, Signature: base64.RawURLEncoding.EncodeToString(signature)}, nil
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
	return s.relay, !s.blocked && s.now().Before(s.relay.ExpiresAt)
}
