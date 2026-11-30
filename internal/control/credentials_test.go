package control

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/endless-net/identity/api/useraccess"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	sessionv1 "github.com/endless-net/identity/api/session/v1"
	"github.com/endless-net/identity/api/session/v1/sessionv1connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type sessionRotationFixture struct {
	sessionv1connect.UnimplementedSessionServiceHandler
	t       *testing.T
	f       *registrationFixture
	mode    string
	calls   int
	access  string
	request *sessionv1.RenewSessionRequest
}

func (s *sessionRotationFixture) RenewSession(ctx context.Context, r *connect.Request[sessionv1.RenewSessionRequest]) (*connect.Response[sessionv1.RenewSessionResponse], error) {
	s.t.Helper()
	s.calls++
	current, err := s.f.store.Load(ctx)
	if err != nil {
		s.t.Fatal(err)
	}
	p := current.Profiles[loginProfile]
	if p.SessionRefresh == nil || p.SessionRefresh.SentAt.IsZero() || p.SessionRefresh.RequestID != r.Msg.RequestId || r.Header().Get("Authorization") != "Bearer "+s.f.p.Secrets.Renewal {
		s.t.Fatal("session RPC before frozen send marker")
	}
	if s.request == nil {
		s.request = proto.Clone(r.Msg).(*sessionv1.RenewSessionRequest)
	} else if !proto.Equal(s.request, r.Msg) {
		s.t.Fatal("session retry changed input")
	}
	if (s.mode == "lost-session" || s.mode == "expired-session-renewal") && s.calls == 1 {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("secret lost session result"))
	}
	user := "native-user"
	if s.mode == "foreign-session" {
		user = "foreign-user"
	}
	if s.access == "" {
		_, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			s.t.Fatal(err)
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: key}, new(jose.SignerOptions).WithType(useraccess.TokenType).WithHeader("kid", "fixture"))
		if err != nil {
			s.t.Fatal(err)
		}
		s.access, err = jwt.Signed(signer).Claims(useraccess.Claims{Claims: jwt.Claims{Issuer: p.ControlOrigin, Audience: jwt.Audience{useraccess.Audience}, Subject: user, IssuedAt: jwt.NewNumericDate(s.f.now), Expiry: jwt.NewNumericDate(s.f.now.Add(time.Hour))}, SessionID: "rotated-session", Scope: "coordinator.public.RegisterNode"}).Serialize()
		if err != nil {
			s.t.Fatal(err)
		}
	}
	op := &sessionv1.SessionRenewal{OperationId: "renewal-operation", RequestId: r.Msg.RequestId, PreviousSessionId: r.Msg.ExpectedSessionId, State: sessionv1.SessionRenewalState_SESSION_RENEWAL_STATE_SUCCEEDED, ReplayExpiresAt: timestamppb.New(s.f.now.Add(12 * time.Minute)), Outcome: &sessionv1.SessionRenewal_Result{Result: &sessionv1.SessionRenewalResult{Session: &sessionv1.UserSession{SessionId: "rotated-session", UserId: user, State: sessionv1.UserSessionState_USER_SESSION_STATE_ACTIVE, ExpiresAt: timestamppb.New(s.f.now.Add(time.Hour)), RenewalSupported: true}, AccessBearer: s.access, RenewalAuthorization: &sessionv1.SessionRenewalAuthorization{Bearer: strings.Repeat("g", 43), ExpiresAt: timestamppb.New(s.f.now.Add(24 * time.Hour))}}}}
	if s.mode == "lost-session-save" {
		s.f.memory.lose = true
	}
	return connect.NewResponse(&sessionv1.RenewSessionResponse{Operation: op, PollAuthorization: strings.Repeat("q", 43)}), nil
}

func TestCredentialsRefreshUsesOriginalDeviceAndRecoversUnknownResults(t *testing.T) {
	for _, mode := range []string{"valid", "lost-session", "expired-session-renewal", "lost-node", "expired-node", "recover-node", "lost-recovery", "lost-session-save", "lost-node-save", "foreign-session", "foreign-node", "signature", "future-issued", "future-issued-timeout"} {
		run := func(t *testing.T) {
			f := newRegistrationFixture(t)
			var responseTime time.Time
			clock := func() time.Time {
				if !responseTime.IsZero() {
					return f.now.Add(time.Since(responseTime))
				}
				return f.now
			}
			f.sign(t, f.announcementNodeKey(t), "node:register", f.now.Add(-time.Minute))
			f.p.Attempt.Phase = enrollment.Registered
			f.p.Attempt.NodeID = "node"
			f.p.Attempt.CredentialEnds = f.now.Add(-time.Minute)
			f.p.RemoteInFlight = false
			f.p.InFlightAt = time.Time{}
			f.p.Secrets.RegistrationRequest = string(f.original)
			f.p.Secrets.NodeCredential = f.result.NodeCredential
			f.p.Secrets.UserID = "native-user"
			f.p.Secrets.SessionID = "previous-session"
			f.p.Secrets.Renewal = strings.Repeat("z", 43)
			f.p.Secrets.SessionExpiresAt = f.now.Add(-time.Minute)
			f.p.Secrets.RenewalExpiresAt = f.now.Add(24 * time.Hour)
			f.p.Connection = &state.ConnectionState{}
			if _, err := f.p.Connection.AcceptIntent(state.IntentConnected, f.now); err != nil {
				t.Fatal(err)
			}
			initial, err := f.store.Load(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if err = f.store.Update(context.Background(), initial.Revision, func(s *state.State) error { s.Profiles[loginProfile] = f.p; return nil }); err != nil {
				t.Fatal("registered fixture", err)
			}
			baseline, err := f.store.Load(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			actor := &sessionRotationFixture{t: t, f: &f, mode: mode}
			_, sessionHandler := sessionv1connect.NewSessionServiceHandler(actor)
			nodeCalls := 0
			var originalNode []byte
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != publicqueryv1connect.EnrollmentServiceRegisterNodeProcedure {
					w := httptest.NewRecorder()
					sessionHandler.ServeHTTP(w, r)
					response := w.Result()
					response.Request = r
					return response, nil
				}
				nodeCalls++
				message := &wire.RegisterNodeRequest{}
				raw := readRPC(t, r, message)
				stored, err := f.store.Load(r.Context())
				if err != nil {
					t.Fatal(err)
				}
				pending := stored.Profiles[loginProfile].NodeRenewal
				if pending == nil || pending.SentAt.IsZero() || r.Header.Get("Authorization") != "Bearer "+actor.access || r.Header.Get("Cookie") != "" {
					t.Fatal("node RPC before frozen marker/current session")
				}
				request, err := coordinator.DecodeRegisterNodeRequest([]byte(pending.Request), 65536)
				if err != nil {
					t.Fatal(err)
				}
				renewal := message.GetRenewal()
				if !proto.Equal(message.Proof, registrationProof(request)) || renewal == nil ||
					renewal.NodeCredential != request.NodeCredential || renewal.RegistrationBinding != request.RegistrationBinding ||
					renewal.SessionTokenBinding != request.SessionTokenBinding {
					t.Fatal("renewal RPC changed the durable proof")
				}
				recovering := mode == "expired-node" || mode == "recover-node" || mode == "lost-recovery"
				if originalNode == nil {
					originalNode = bytes.Clone(raw)
				} else if recovering {
					source := &wire.RegisterNodeRequest{}
					if err := proto.Unmarshal(originalNode, source); err != nil || request.IdempotencyID != coordinator.NodeRenewalRecoveryID(source.GetProof().GetIdempotencyId()) {
						t.Fatal("recovery does not link the lost operation", err)
					}
					originalNode = bytes.Clone(raw)
				} else if !bytes.Equal(raw, originalNode) {
					t.Fatal("node retry changed original bytes")
				}
				if (recovering || mode == "lost-node") && nodeCalls == 1 || mode == "lost-recovery" && nodeCalls == 2 {
					return nil, errors.New("secret lost node result")
				}
				if mode == "expired-node" {
					return &http.Response{StatusCode: 409, Header: http.Header{"Content-Type": {"application/json"}},
						Body: io.NopCloser(strings.NewReader(`{"code":"aborted"}`)), Request: r}, nil
				}
				if request.IdempotencyID == f.p.Secrets.RegistrationID || request.NodeCredential != f.p.Secrets.NodeCredential || request.RegistrationBinding != f.result.RegistrationBinding {
					t.Fatal("renewal changed registration/predecessor")
				}
				f.sign(t, f.announcementNodeKey(t), "node:register", f.now.Add(time.Hour))
				response := coordinator.NodeCredentialRenewalResponse{SchemaVersion: 1, IdempotencyID: request.IdempotencyID, RenewalBinding: coordinator.RegistrationIdentityProofBinding(request), RegistrationBinding: request.RegistrationBinding, PreviousCredentialSHA256: coordinator.NodeCredentialSHA256(request.NodeCredential), NetworkID: "network", NodeID: "node", NodeCredential: f.result.NodeCredential, IssuedAt: f.now, ExpiresAt: f.now.Add(time.Hour)}
				if strings.HasPrefix(mode, "future-issued") {
					responseTime = time.Now()
					response.IssuedAt = f.now.Add(time.Second)
				}
				if mode == "foreign-node" {
					response.NodeID = "foreign"
				}
				if mode == "signature" {
					response.NodeCredential = strings.Replace(response.NodeCredential, "enc_", "enc_A", 1)
				}
				if mode == "lost-node-save" {
					f.memory.lose = true
				}
				return rpcResponse(t, r, &wire.RegisterNodeResponse{Result: &wire.RegisterNodeResponse_Renewal{
					Renewal: &wire.NodeCredentialRenewalReceipt{IdempotencyId: response.IdempotencyID, RenewalBinding: response.RenewalBinding,
						RegistrationBinding: response.RegistrationBinding, PreviousCredentialSha256: response.PreviousCredentialSHA256,
						NetworkId: response.NetworkID, NodeId: response.NodeID, NodeCredential: response.NodeCredential,
						IssuedAt: timestamppb.New(response.IssuedAt), ExpiresAt: timestamppb.New(response.ExpiresAt)},
				}}), nil
			})}
			makeExecutor := func() *Credentials {
				e, err := NewCredentials(f.store, client, staticAnnouncement{f.announcement}, RegistrationConfig{MaxRequestBytes: 16384, MaxResponseBytes: 65536, MaxCredentialBytes: 8192, Now: clock}, RegistrationExecutorConfig{MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: time.Second, Now: clock})
				if err != nil {
					t.Fatal(err)
				}
				return e
			}
			ctx := t.Context()
			if mode == "future-issued-timeout" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 500*time.Millisecond)
				defer cancel()
			}
			err = makeExecutor().Ensure(ctx, loginProfile, 1)
			if mode == "future-issued-timeout" {
				after, loadErr := f.store.Load(t.Context())
				if !errors.Is(err, context.DeadlineExceeded) || loadErr != nil || after.Profiles[loginProfile].ActiveNodeCredential != nil || nodeCalls != 1 {
					t.Fatal("future credential exceeded its budget or was adopted", err, loadErr, nodeCalls)
				}
				return
			}
			if mode == "expired-session-renewal" {
				if !errors.Is(err, ErrCredentialsUnavailable) {
					t.Fatal("lost renewal result was not initially retryable", err)
				}
				f.now = f.now.Add(11 * time.Minute)
				err = makeExecutor().Ensure(t.Context(), loginProfile, 1)
				if !errors.Is(err, ErrCredentialsLogin) || actor.calls != 1 || nodeCalls != 0 {
					t.Fatal("expired session renewal did not require a fresh login", err)
				}
				return
			}
			recovering := mode == "expired-node" || mode == "recover-node" || mode == "lost-recovery"
			if recovering {
				if err == nil {
					t.Fatal("lost node result reported success")
				}
				f.now = f.now.Add(11 * time.Minute)
				err = makeExecutor().Ensure(t.Context(), loginProfile, 1)
				if mode == "expired-node" {
					if !errors.Is(err, ErrNodeRenewalUnresolved) || nodeCalls != 2 || actor.calls != 1 {
						t.Fatal("unconfirmed recovery did not fail closed", err)
					}
					after, loadErr := f.store.Load(t.Context())
					profile := after.Profiles[loginProfile]
					if loadErr != nil || profile.ActiveNodeCredential != nil || profile.NodeRenewal == nil ||
						profile.Secrets != baseline.Profiles[loginProfile].Secrets {
						t.Fatal("unknown outcome granted authority or changed enrollment", loadErr)
					}
					return
				}
				if mode == "lost-recovery" {
					if err == nil {
						t.Fatal("lost recovery reported success")
					}
					f.now = f.now.Add(11 * time.Minute)
					err = makeExecutor().Ensure(t.Context(), loginProfile, 1)
				}
			}
			if strings.HasPrefix(mode, "lost-") && !recovering {
				if err == nil {
					t.Fatal("unknown result reported success")
				}
				err = makeExecutor().Ensure(context.Background(), loginProfile, 1)
			}
			if mode == "foreign-session" || mode == "foreign-node" || mode == "signature" {
				if !errors.Is(err, ErrCredentialsProtocol) {
					t.Fatal("foreign/unverified authority accepted", err)
				}
				return
			}
			if err != nil {
				t.Fatal("renewal failed", err)
			}
			current, err := f.store.Load(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			before, after := baseline.Profiles[loginProfile], current.Profiles[loginProfile]
			if !reflect.DeepEqual(before.Attempt, after.Attempt) || !reflect.DeepEqual(before.Keys, after.Keys) || before.Secrets != after.Secrets || after.ActiveSession == nil || after.ActiveNodeCredential == nil {
				t.Fatal("renewal changed immutable enrollment state")
			}
			wantSessions, wantNodes := 1, 1
			if mode == "lost-session" {
				wantSessions = 2
			}
			switch mode {
			case "lost-node", "recover-node":
				wantNodes = 2
			case "lost-recovery":
				wantNodes = 3
			}
			if actor.calls != wantSessions || nodeCalls != wantNodes {
				t.Fatal("hidden remote retry/duplicate", actor.calls, nodeCalls)
			}
			if err = makeExecutor().Ensure(context.Background(), loginProfile, 1); err != nil || actor.calls != wantSessions || nodeCalls != wantNodes {
				t.Fatal("healthy credential caused another renewal", err)
			}
			if mode == "valid" {
				assertRenewedEndpointReceipt(t, f.store, after, f.now)
			}
		}
		t.Run(mode, func(t *testing.T) {
			if strings.HasPrefix(mode, "future-issued") {
				synctest.Test(t, run)
			} else {
				run(t)
			}
		})
	}
}

func (f *registrationFixture) announcementNodeKey(t *testing.T) string {
	t.Helper()
	var trust struct {
		NodeCredentialTrustBundle struct {
			ActiveKeyID string `json:"active_key_id"`
		} `json:"node_credential_trust_bundle"`
	}
	if json.Unmarshal(f.announcement.Bundle, &trust) != nil || trust.NodeCredentialTrustBundle.ActiveKeyID == "" {
		t.Fatal("fixture trust missing")
	}
	return trust.NodeCredentialTrustBundle.ActiveKeyID
}

func assertRenewedEndpointReceipt(t *testing.T, store *state.Store, original state.Profile, now time.Time) {
	t.Helper()
	change := func(fn func(*state.Profile)) error {
		current, e := store.Load(t.Context())
		if e != nil {
			return e
		}
		return store.Update(t.Context(), current.Revision, func(s *state.State) error {
			p := s.Profiles[loginProfile]
			fn(&p)
			s.Profiles[loginProfile] = p
			return nil
		})
	}
	request := coordinator.UpdateNodeEndpointRequest{Endpoint: "192.0.2.1:51820", Generation: 1, TTL: "30s", Status: "online"}
	raw, e := json.Marshal(request)
	if e != nil {
		t.Fatal(e)
	}
	if e = change(func(p *state.Profile) {
		_, _ = p.Connection.NextEndpointGeneration()
		p.Connection.EndpointRequest = &state.EndpointRequest{IntentGeneration: p.Connection.Generation, Request: raw}
	}); e != nil {
		t.Fatal(e)
	}
	if e = change(func(p *state.Profile) { p.Connection.EndpointRequest.Sent = true }); e != nil {
		t.Fatal(e)
	}
	ack := coordinator.UpdateNodeEndpointResponse{SchemaVersion: 2, NodeID: original.Attempt.NodeID, NetworkID: original.Attempt.NetworkID, Endpoint: request.Endpoint, Generation: 1, Online: true, UpdatedAt: now, ExpiresAt: now.Add(30 * time.Second), Revision: coordinator.MapRevision{Network: 2}}
	if !ack.ExpiresAt.After(original.Attempt.CredentialEnds) {
		t.Fatal("fixture does not exercise renewed lifetime")
	}
	if e = change(func(p *state.Profile) { p.Connection.EndpointRequest.Receipt = &ack }); e != nil {
		t.Fatal("valid current credential endpoint ACK rejected", e)
	}
	current, e := store.Load(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	p := current.Profiles[loginProfile]
	if !reflect.DeepEqual(p.Attempt, original.Attempt) || p.Secrets != original.Secrets || !reflect.DeepEqual(p.ActiveNodeCredential, original.ActiveNodeCredential) || !reflect.DeepEqual(p.Connection.EndpointRequest.Receipt, &ack) {
		t.Fatal("endpoint adoption rewrote original history or current authority")
	}
}
