package control

import (
	"context"
	"crypto/mldsa"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/identity/api/useraccess"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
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
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			s.t.Fatal(err)
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: useraccess.Algorithm, Key: key}, new(jose.SignerOptions).WithType(useraccess.TokenType).WithHeader("kid", "fixture"))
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

func TestSessionRefreshPreservesRegistrationAndReplaysLostResponse(t *testing.T) {
	for _, mode := range []string{"valid", "lost-session", "foreign-session", "lost-session-save", "expired-unsent", "expired-session-renewal"} {
		t.Run(mode, func(t *testing.T) {
			f := newRegistrationFixture(t)
			f.p.Attempt.Phase = enrollment.Registered
			f.p.Attempt.NodeID = "node"
			f.p.RemoteInFlight = false
			f.p.InFlightAt = time.Time{}
			f.p.Secrets.RegistrationRequest = string(f.original)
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
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != sessionv1connect.SessionServiceRenewSessionProcedure {
					t.Fatalf("unexpected request %s", r.URL.Path)
				}
				w := httptest.NewRecorder()
				sessionHandler.ServeHTTP(w, r)
				return w.Result(), nil
			})}
			now := func() time.Time { return f.now }
			executor, err := NewCredentials(f.store, client, staticAnnouncement{f.announcement}, RegistrationConfig{MaxRequestBytes: 16384, MaxResponseBytes: 65536, Now: now}, RegistrationExecutorConfig{MaxCommitRetries: 3, WriteBudget: time.Second, Now: now})
			if err != nil {
				t.Fatal(err)
			}
			if mode == "expired-unsent" {
				executor.remote.announcements = failedEnrollmentAnnouncement{ErrBootstrapUnavailable}
			}
			err = executor.Ensure(t.Context(), loginProfile, 1)
			if mode == "expired-unsent" || mode == "expired-session-renewal" {
				if !errors.Is(err, ErrCredentialsUnavailable) {
					t.Fatal("expected temporary failure", err)
				}
				value, loadErr := f.store.Load(t.Context())
				if loadErr != nil {
					t.Fatal(loadErr)
				}
				old := value.Profiles[loginProfile].SessionRefresh
				if old == nil || old.SentAt.IsZero() != (mode == "expired-unsent") {
					t.Fatal("unexpected persisted send marker")
				}
				f.now = old.Deadline
				executor.remote.announcements = staticAnnouncement{f.announcement}
				err = executor.Ensure(t.Context(), loginProfile, 1)
				if mode == "expired-session-renewal" {
					if !errors.Is(err, ErrCredentialsLogin) || actor.calls != 1 {
						t.Fatal("expired request with unknown outcome was retried", err)
					}
					after, loadErr := f.store.Load(t.Context())
					if loadErr != nil || !reflect.DeepEqual(old, after.Profiles[loginProfile].SessionRefresh) {
						t.Fatal("expired request with unknown outcome was changed", loadErr)
					}
					return
				}
				if err != nil || actor.calls != 1 || actor.request.RequestId == old.RequestID {
					t.Fatal("expired unsent request did not recover with a new request", err)
				}
			}
			if strings.HasPrefix(mode, "lost-") {
				if err == nil {
					t.Fatal("lost response reported success")
				}
				err = executor.Ensure(t.Context(), loginProfile, 1)
			}
			if mode == "foreign-session" {
				if !errors.Is(err, ErrCredentialsProtocol) {
					t.Fatal("accepted foreign session", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			value, err := f.store.Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			before, after := baseline.Profiles[loginProfile], value.Profiles[loginProfile]
			if after.ActiveSession == nil || !reflect.DeepEqual(before.Attempt, after.Attempt) || !reflect.DeepEqual(before.Keys, after.Keys) || before.Secrets != after.Secrets {
				t.Fatal("registration changed on refresh")
			}
			calls := actor.calls
			if err = executor.Ensure(t.Context(), loginProfile, 1); err != nil || actor.calls != calls {
				t.Fatal("unexpected second refresh", err)
			}
		})
	}
}
