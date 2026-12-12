package control

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/mldsa"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	signing "github.com/endless-net/signing/api/contract"
)

var ErrRegistrationProtocol = errors.New("registration response invalid")
var ErrRegistrationUnavailable = errors.New("registration outcome unavailable")
var errEnrollmentTrustAfterCall = errors.New("bootstrap trust no longer confirms the enrollment result")

type enrollmentBootstrapError struct{ cause error }

func (e enrollmentBootstrapError) Error() string {
	return "bootstrap check before enrollment RPC failed"
}
func (e enrollmentBootstrapError) Unwrap() error { return e.cause }

// The second result means this invocation could not have committed. The
// executor must still retain uncertainty from an earlier invocation.
func enrollmentFailureReason(err error) (string, bool) {
	var fetch enrollmentBootstrapError
	switch {
	case errors.Is(err, errEnrollmentTrustAfterCall):
		return "trust_required", false
	case errors.Is(err, ErrBootstrapUnavailable):
		return "control_unavailable", true
	case errors.Is(err, ErrBootstrapState):
		return "checkpoint_unavailable", true
	case errors.Is(err, ErrBootstrapProtocol):
		return "bootstrap_protocol", true
	case errors.Is(err, ErrBootstrap):
		return "trust_required", true
	case errors.As(err, &fetch):
		if errors.Is(err, context.DeadlineExceeded) {
			return "control_unavailable", true
		}
		return "bootstrap_failed", true
	}
	switch connect.CodeOf(err) {
	case connect.CodeUnauthenticated, connect.CodePermissionDenied:
		return "access_denied", true
	case connect.CodeInvalidArgument, connect.CodeAlreadyExists, connect.CodeUnimplemented, connect.CodeFailedPrecondition:
		return "request_rejected", true
	default:
		return "", false
	}
}

func enrollmentFailureStopsCalls(reason string) bool {
	switch reason[strings.LastIndexByte(reason, '.')+1:] {
	case "invalid_response", "access_denied", "request_rejected", "bootstrap_protocol", "checkpoint_unavailable":
		return true
	default:
		return false
	}
}

type RegistrationConfig struct {
	MaxRequestBytes, MaxResponseBytes int
	Now                               func() time.Time
}

type Registration struct {
	http          *http.Client
	announcements Announcements
	config        RegistrationConfig
}

// RegisteredResult is private daemon state, never an IPC response. A verified
// credential does not authorize applying the accompanying map or opening traffic.
type RegisteredResult struct {
	AccountID, NetworkID, NodeID string
	request                      *coordinator.RegisterNodeRequest
	response                     *coordinator.RegisterNodeResponse
}

func (RegisteredResult) String() string   { return "[private registered result]" }
func (RegisteredResult) GoString() string { return "[private registered result]" }

func NewRegistration(client *http.Client, announcements Announcements, config RegistrationConfig) (*Registration, error) {
	if announcements == nil || config.MaxRequestBytes <= 0 || config.MaxResponseBytes <= 0 {
		return nil, ErrRegistrationProtocol
	}
	b, err := NewBootstrap(client, int64(config.MaxResponseBytes), config.Now)
	if err != nil {
		return nil, err
	}
	config.Now = b.now
	return &Registration{http: b.client, announcements: announcements, config: config}, nil
}

// PrepareRegistration builds the exact direct-session request from durable keys,
// selection and registration UUID. The caller must persist these bytes and the
// original session before marking a send in flight. It performs no network IO.
func PrepareRegistration(p state.Profile) ([]byte, error) {
	if p.JoinTokenDigest != "" {
		frozen, err := coordinator.DecodeRegisterNodeRequest([]byte(p.Secrets.RegistrationRequest), len(p.Secrets.RegistrationRequest))
		if err != nil || frozen.JoinToken == "" {
			return nil, ErrRegistrationProtocol
		}
		return PrepareJoinRegistration(p, frozen.JoinToken)
	}
	if !validProof(p.Secrets.Access) {
		return nil, ErrRegistrationProtocol
	}
	return prepareRegistration(p, "")
}

// PrepareJoinRegistration freezes the key in the signed request stored by the daemon.
func PrepareJoinRegistration(p state.Profile, key string) ([]byte, error) {
	if key == "" || state.CredentialDigest(key) != p.JoinTokenDigest || p.Secrets.Access != "" || p.DefaultTarget != nil || !p.Secrets.SessionExpiresAt.IsZero() {
		return nil, ErrRegistrationProtocol
	}
	return prepareRegistration(p, key)
}

func prepareRegistration(p state.Profile, key string) ([]byte, error) {
	if p.Attempt == nil || p.Attempt.BrowserApproval || p.Approval != nil || p.Attempt.Validate() != nil || p.Attempt.Phase != enrollment.Registering || !identifier(p.Secrets.RegistrationID) || p.Attempt.AccountID == "" || p.Attempt.NetworkID == "" || !targetID(p.Hostname) {
		return nil, ErrRegistrationProtocol
	}
	_, _, err := NativeBinding(p)
	if err != nil {
		return nil, ErrRegistrationProtocol
	}
	// NativeBinding validates the persisted identity; the device fingerprint is
	// the key hash, not the native-login attempt digest returned by that helper.
	fingerprint, err := p.Keys.Fingerprint()
	if err != nil {
		return nil, ErrRegistrationProtocol
	}
	wg, err := ecdh.X25519().NewPrivateKey(p.Keys.WireGuardPrivate)
	if err != nil {
		return nil, ErrRegistrationProtocol
	}
	request := coordinator.RegisterNodeRequest{
		SchemaVersion: coordinator.SchemaVersion, IdempotencyID: p.Secrets.RegistrationID,
		AccountID: p.Attempt.AccountID, NetworkID: p.Attempt.NetworkID, Hostname: p.Hostname,
		JoinToken:           key,
		SessionTokenBinding: coordinator.RegistrationSessionTokenBinding(p.Secrets.Access),
		PublicKey:           base64.StdEncoding.EncodeToString(wg.PublicKey().Bytes()), DeviceFingerprint: hex.EncodeToString(fingerprint[:]),
	}
	request, raw, err := signedRegistrationRequest(p, request)
	if err != nil {
		return nil, err
	}
	if p.DefaultTarget != nil {
		original, err := coordinator.DecodeEnsureDefaultEnrollmentTargetRequest([]byte(p.DefaultTarget.Request), coordinator.DefaultTargetRequestMaxBytes)
		receipt, receiptErr := coordinator.DecodeDefaultEnrollmentTarget([]byte(p.DefaultTarget.Receipt), coordinator.DefaultTargetMaxBytes)
		if err != nil || receiptErr != nil || receipt.MatchRegistration(original, request, receipt.ResolvedAt) != nil {
			return nil, ErrRegistrationProtocol
		}
	}
	return raw, nil
}

// signedRegistrationRequest reuses the original signature and exact JSON bytes.
// A fresh randomized ML-DSA signature is never a replay comparison oracle.
func signedRegistrationRequest(p state.Profile, expected coordinator.RegisterNodeRequest) (coordinator.RegisterNodeRequest, []byte, error) {
	fail := func() (coordinator.RegisterNodeRequest, []byte, error) {
		return coordinator.RegisterNodeRequest{}, nil, ErrRegistrationProtocol
	}
	key, err := p.Keys.IdentitySigningKey()
	if err != nil {
		return fail()
	}
	expected.IdentityPublicKey = coordinator.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	if p.Secrets.RegistrationRequest != "" {
		raw := []byte(p.Secrets.RegistrationRequest)
		original, err := coordinator.DecodeRegisterNodeRequest(raw, len(raw))
		if err != nil || coordinator.VerifyRegisterNodeIdentityProof(original) != nil || !bytes.Equal(coordinator.RegistrationIdentityProofPayload(original), coordinator.RegistrationIdentityProofPayload(expected)) {
			return fail()
		}
		return original, raw, nil
	}
	if p.RemoteInFlight {
		return fail()
	}
	if coordinator.SetRegisterNodeIdentityProof(&expected, key) != nil {
		return fail()
	}
	raw, err := json.Marshal(expected)
	if err != nil {
		return fail()
	}
	return expected, raw, nil
}

// Register sends once, using only the original persisted request. Failure after
// dispatch has an unknown outcome; this adapter never retries, changes the UUID,
// interprets an HTTP error body as authority, or persists a success itself.
func (r *Registration) Register(ctx context.Context, p state.Profile, original []byte) (RegisteredResult, error) {
	if err := ctx.Err(); err != nil {
		return RegisteredResult{}, err
	}
	expected, err := PrepareRegistration(p)
	return r.register(ctx, p, original, expected, err)
}

func (r *Registration) register(ctx context.Context, p state.Profile, original, expected []byte, prepareErr error) (RegisteredResult, error) {
	deadline := time.Time{}
	if p.Attempt != nil {
		deadline = p.Attempt.Deadline
	}
	return r.registerBefore(ctx, p, original, expected, prepareErr, deadline)
}

func (r *Registration) registerBefore(ctx context.Context, p state.Profile, original, expected []byte, prepareErr error, deadline time.Time) (RegisteredResult, error) {
	if err := ctx.Err(); err != nil {
		return RegisteredResult{}, err
	}
	if prepareErr != nil || len(original) > r.config.MaxRequestBytes || !bytes.Equal(original, expected) || !p.RemoteInFlight || p.InFlightAt.IsZero() {
		return RegisteredResult{}, ErrRegistrationProtocol
	}
	request, err := coordinator.DecodeRegisterNodeRequest(original, r.config.MaxRequestBytes)
	if err != nil {
		return RegisteredResult{}, ErrRegistrationProtocol
	}
	if p.DefaultTarget != nil {
		resolver, err := coordinator.DecodeEnsureDefaultEnrollmentTargetRequest([]byte(p.DefaultTarget.Request), coordinator.DefaultTargetRequestMaxBytes)
		receipt, receiptErr := coordinator.DecodeDefaultEnrollmentTarget([]byte(p.DefaultTarget.Receipt), coordinator.DefaultTargetMaxBytes)
		if err != nil || receiptErr != nil || receipt.MatchRegistration(resolver, request, defaultTargetCheckTime(resolver, receipt, r.config.Now())) != nil {
			return RegisteredResult{}, ErrRegistrationProtocol
		}
	}
	remaining := deadline.Sub(r.config.Now())
	for _, deadline := range []time.Time{p.Secrets.SessionExpiresAt, p.Attempt.RecoveryUntil} {
		if !deadline.IsZero() && (deadline.Equal(p.Secrets.SessionExpiresAt) || p.Attempt.Uncertain) && deadline.Sub(r.config.Now()) < remaining {
			remaining = deadline.Sub(r.config.Now())
		}
	}
	if (request.JoinToken == "" && p.Secrets.SessionExpiresAt.IsZero()) || remaining <= 0 {
		return RegisteredResult{}, context.DeadlineExceeded
	}
	if remaining > 30*time.Second {
		remaining = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, remaining)
	defer cancel()
	a, err := r.announcements.Fetch(ctx, p.ControlOrigin)
	if err != nil {
		return RegisteredResult{}, enrollmentBootstrapError{err}
	}
	if !a.MatchesProfile(p, r.config.Now()) {
		return RegisteredResult{}, ErrBootstrap
	}
	p.Trust = state.ServerTrust{KeyID: a.KeyID, AnnouncementID: a.ID, Bundle: a.Bundle}
	message := &wire.RegisterNodeRequest{Proof: registrationProof(request)}
	requestRPC := connect.NewRequest(message)
	if request.JoinToken != "" {
		message.Authorization = &wire.RegisterNodeRequest_JoinToken{JoinToken: request.JoinToken}
	} else {
		message.Authorization = &wire.RegisterNodeRequest_NativeSession{NativeSession: &wire.NativeSessionRegistration{
			SessionTokenBinding: request.SessionTokenBinding,
		}}
		requestRPC = bearer(message, p.Secrets.Access)
	}
	sent := time.Now()
	response, err := r.rpc(p.ControlOrigin).RegisterNode(ctx, requestRPC)
	if err != nil || ctx.Err() != nil {
		if request.JoinToken != "" && connect.IsWireError(err) && coordinator.IsDeviceQuotaExhausted(err) {
			return RegisteredResult{}, coordinator.DeviceQuotaExhausted()
		}
		return RegisteredResult{}, registrationCallError(ctx, err)
	}
	if !knownRPC(response.Msg.ProtoReflect()) {
		return RegisteredResult{}, ErrRegistrationProtocol
	}
	result, err := registrationResult(response.Msg.GetRegistration())
	if err != nil {
		return RegisteredResult{}, err
	}
	if !a.MatchesProfile(p, r.config.Now()) {
		return RegisteredResult{}, errEnrollmentTrustAfterCall
	}
	if result.MapSignature == nil {
		return RegisteredResult{}, ErrRegistrationProtocol
	}
	checked, valid := enrollmentResponseTime(response.Header(), result.MapSignature.IssuedAt, r.config.Now(), time.Since(sent))
	if !valid {
		return RegisteredResult{}, ErrRegistrationProtocol
	}
	verified, err := r.verify(p, request, result, checked)
	if ctx.Err() != nil {
		return RegisteredResult{}, ctx.Err()
	}
	return verified, err
}

func registrationCallError(ctx context.Context, err error) error {
	if connect.IsWireError(err) {
		switch code := connect.CodeOf(err); code {
		case connect.CodeUnauthenticated, connect.CodePermissionDenied, connect.CodeInvalidArgument, connect.CodeAlreadyExists,
			connect.CodeUnimplemented, connect.CodeFailedPrecondition:
			return connect.NewError(code, errors.New("enrollment request rejected"))
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrRegistrationUnavailable
}

func (r *Registration) verify(p state.Profile, request coordinator.RegisterNodeRequest, result coordinator.RegisterNodeResponse, now time.Time) (RegisteredResult, error) {
	if !now.Before(p.Attempt.Deadline) || request.JoinToken == "" && !now.Before(p.Secrets.SessionExpiresAt) || p.Attempt.Uncertain && !now.Before(p.Attempt.RecoveryUntil) {
		return RegisteredResult{}, context.DeadlineExceeded
	}
	return r.verifyResult(p, request, result, now)
}

// verifyResult checks the device/result binding and trusted credential purpose.
// Each caller must separately enforce its own credential class and live budgets;
// browser approval must not weaken the native-session checks above.
func (r *Registration) mapKey(p state.Profile, signature *coordinator.MapSignature, now time.Time) (*mldsa.PublicKey, error) {
	// Revalidate the retained, approved announcement at response time too.
	a := Announcement{Origin: p.ControlOrigin, KeyID: p.Trust.KeyID, ID: p.Trust.AnnouncementID, Bundle: p.Trust.Bundle}
	if a.Validate(now) != nil {
		return nil, ErrBootstrap
	}
	var bundles signing.ServerKeyResponse
	if json.Unmarshal(a.Bundle, &bundles) != nil {
		return nil, ErrBootstrap
	}
	if signature == nil {
		return nil, ErrRegistrationProtocol
	}
	key, err := signing.ResolveBootstrapKey(bundles.TrustBundle, signature.KeyID, now)
	if err != nil {
		return nil, ErrRegistrationProtocol
	}
	if key.NotBefore == nil || key.NotAfter == nil || signature.IssuedAt.Before(*key.NotBefore) || !signature.IssuedAt.Before(*key.NotAfter) {
		return nil, ErrRegistrationProtocol
	}
	public, err := base64.RawURLEncoding.Strict().DecodeString(key.PublicKey)
	if err != nil {
		return nil, ErrRegistrationProtocol
	}
	keyValue, err := mldsa.NewPublicKey(mldsa.MLDSA65(), public)
	if err != nil {
		return nil, ErrRegistrationProtocol
	}
	return keyValue, nil
}

func (r *Registration) verifyResult(p state.Profile, request coordinator.RegisterNodeRequest, result coordinator.RegisterNodeResponse, now time.Time) (RegisteredResult, error) {
	public, err := r.mapKey(p, result.MapSignature, now)
	if errors.Is(err, ErrBootstrap) {
		return RegisteredResult{}, errEnrollmentTrustAfterCall
	}
	if err != nil {
		return RegisteredResult{}, err
	}

	// Browser approval has a separate exchange without a RegisterNode response.
	checkTime := now
	issued := result.MapSignature.IssuedAt
	if p.Attempt.BrowserApproval && issued.After(now) && issued.Sub(now) <= maxEnrollmentServerLead {
		checkTime = issued
	}
	err = coordinator.VerifyRegistrationResult(request, result, public, checkTime)
	if err != nil || !targetID(result.Node.ID) {
		return RegisteredResult{}, ErrRegistrationProtocol
	}
	return RegisteredResult{AccountID: result.Network.AccountID, NetworkID: result.Network.ID, NodeID: result.Node.ID, request: &request, response: &result}, nil
}
