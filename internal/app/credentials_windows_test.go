//go:build windows

package app

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/client/internal/testwire"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	sessionv1 "github.com/endless-net/identity/api/session/v1"
	"github.com/endless-net/identity/api/session/v1/sessionv1connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type onlineRenewalFixture struct {
	sessionv1connect.UnimplementedSessionServiceHandler
	t                       *testing.T
	f                       *connectionBackendFixture
	credentials             *control.Credentials
	base                    time.Time
	offset                  atomic.Int64
	mu                      sync.Mutex
	access, grant           string
	sessions                map[string]*sessionv1.RenewSessionResponse
	nodeCalls, sessionCalls int
	mode                    string
	entered, release        chan struct{}
}

func (f *onlineRenewalFixture) now() time.Time { return f.base.Add(time.Duration(f.offset.Load())) }

func newOnlineRenewalBackend(t *testing.T, mode string) *onlineRenewalFixture {
	t.Helper()
	f := &onlineRenewalFixture{t: t, base: time.Now().UTC(), access: strings.Repeat("a", 43), grant: strings.Repeat("r", 43), sessions: map[string]*sessionv1.RenewSessionResponse{}, mode: mode, entered: make(chan struct{}, 1), release: make(chan struct{})}
	f.f = newConnectionBackendFixturePrepared(t, func(p *state.Profile) {
		p.Hostname = "fixture-device"
		p.Secrets.Access, p.Secrets.Renewal, p.Secrets.UserID = f.access, f.grant, "fixture-user"
		p.Secrets.SessionID = uuid.NewString()
		p.Secrets.SessionExpiresAt, p.Secrets.RenewalExpiresAt = f.base.Add(time.Hour), f.base.Add(24*time.Hour)
		if mode == "session-only" {
			p.Secrets.SessionExpiresAt = f.base.Add(10 * time.Minute)
		}
		wg, err := ecdh.X25519().NewPrivateKey(p.Keys.WireGuardPrivate)
		if err != nil {
			t.Fatal(err)
		}
		fingerprint, err := p.Keys.Fingerprint()
		if err != nil {
			t.Fatal(err)
		}
		r := coordinator.RegisterNodeRequest{SchemaVersion: coordinator.SchemaVersion, IdempotencyID: p.Secrets.RegistrationID, AccountID: p.Attempt.AccountID, NetworkID: p.Attempt.NetworkID, Hostname: p.Hostname, PublicKey: base64.StdEncoding.EncodeToString(wg.PublicKey().Bytes()), DeviceFingerprint: hex.EncodeToString(fingerprint[:]), SessionTokenBinding: coordinator.RegistrationSessionTokenBinding(f.access)}
		if mode == "account-device" {
			r.SessionTokenBinding = ""
			r.JoinToken = "fixture-enrollment-key"
			p.JoinTokenDigest = state.CredentialDigest(r.JoinToken)
			p.Secrets.Access, p.Secrets.Renewal, p.Secrets.UserID, p.Secrets.SessionID = "", "", "", ""
			p.Secrets.SessionExpiresAt, p.Secrets.RenewalExpiresAt = time.Time{}, time.Time{}
		}
		identityKey, err := p.Keys.IdentitySigningKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := coordinator.SetRegisterNodeIdentityProof(&r, identityKey); err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		p.Secrets.RegistrationRequest = string(raw)
		if mode == "account-device" {
			initial, err := p.RegistrationIdentity(len(raw))
			if err != nil {
				t.Fatal(err)
			}
			p.JoinReceipt = &initial
			p.Secrets.RegistrationRequest = ""
		}
	}, 30*time.Second)
	// Long-running renewal scenarios do not consume the endpoint-observation
	// channel used by the shorter backend tests. Keep it from stalling the RPC.
	f.f.patches = make(chan uint64, 4096)
	f.f.now = f.now
	f.f.factory.config.Verifier.Now = f.now
	f.f.factory.config.Verifier.Clock = endpointClockFunc(func() (connectivity.ClockSample, error) {
		at := f.now()
		return connectivity.ClockSample{Wall: at, Epoch: workerRuntime, Uptime: time.Duration(at.UnixNano()), UpperUptime: time.Duration(at.UnixNano())}, nil
	})
	f.f.checkRequest = func(r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("X-EndlessNet-Node-Credential") != "" || !testwire.HasDeviceProof(r.Header) {
			t.Error("map/endpoint did not use the device control session")
		}
	}
	_, handler := sessionv1connect.NewSessionServiceHandler(f)
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == publicqueryv1connect.EnrollmentServiceRegisterNodeProcedure {
			t.Fatal("unexpected registration during session refresh")
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		response := w.Result()
		response.Request = r
		return response, nil
	})}
	c, err := control.NewCredentials(f.f.store, client, f.f.factory.config.Verifier.Announcements, control.RegistrationConfig{MaxRequestBytes: 16384, MaxResponseBytes: 65536, Now: f.now}, control.RegistrationExecutorConfig{MaxCommitRetries: 5, RetryInterval: 20 * time.Millisecond, WriteBudget: time.Second, Now: f.now})
	if err != nil {
		t.Fatal(err)
	}
	f.f.factory.config.PrepareCredentials = c.Ensure
	f.credentials = c
	return f
}

func (f *onlineRenewalFixture) RenewSession(_ context.Context, r *connect.Request[sessionv1.RenewSessionRequest]) (*connect.Response[sessionv1.RenewSessionResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessionCalls++
	if known := f.sessions[r.Msg.RequestId]; known != nil {
		return connect.NewResponse(known), nil
	}
	if r.Header().Get("Authorization") != "Bearer "+f.grant {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("fixture grant"))
	}
	f.access, f.grant = uuid.NewString()+"aaaaaaaa", uuid.NewString()+"rrrrrrrr"
	op := &sessionv1.SessionRenewal{OperationId: uuid.NewString(), RequestId: r.Msg.RequestId, PreviousSessionId: r.Msg.ExpectedSessionId, State: sessionv1.SessionRenewalState_SESSION_RENEWAL_STATE_SUCCEEDED, ReplayExpiresAt: timestamppb.New(f.now().Add(12 * time.Minute)), Outcome: &sessionv1.SessionRenewal_Result{Result: &sessionv1.SessionRenewalResult{Session: &sessionv1.UserSession{SessionId: uuid.NewString(), UserId: "fixture-user", State: sessionv1.UserSessionState_USER_SESSION_STATE_ACTIVE, ExpiresAt: timestamppb.New(f.now().Add(time.Hour)), RenewalSupported: true}, AccessBearer: f.access, RenewalAuthorization: &sessionv1.SessionRenewalAuthorization{Bearer: f.grant, ExpiresAt: timestamppb.New(f.now().Add(24 * time.Hour))}}}}
	response := &sessionv1.RenewSessionResponse{Operation: op, PollAuthorization: strings.Repeat("p", 43)}
	f.sessions[r.Msg.RequestId] = response
	if f.mode == "lost-session" && f.sessionCalls == 1 {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("fixture lost response"))
	}
	return connect.NewResponse(response), nil
}

func awaitCredentialCondition(t *testing.T, condition func() bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for !condition() {
		select {
		case <-ctx.Done():
			t.Fatal("credential transition did not finish")
		case <-tick.C:
		}
	}
}

type unconfirmedCleanupConnection struct {
	*connectionDriver
	started chan struct{}
	fail    <-chan struct{}
	called  bool
}

func (d *unconfirmedCleanupConnection) Disconnect(ctx context.Context) error {
	if d.called {
		return d.connectionDriver.Disconnect(ctx)
	}
	d.called = true
	close(d.started)
	select {
	case <-d.fail:
		return connectivity.FailureCleanup
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestConnectedIntentRenewsSessionDuringAndAfterUnconfirmedCleanup(t *testing.T) {
	f := newOnlineRenewalBackend(t, "valid")
	f.offset.Store(int64(time.Since(f.base)))
	owners := make(chan *connectionDriver, 4)
	cleanupStarted, cleanupFails := make(chan struct{}), make(chan struct{})
	w, err := NewConnectionWorker(f.f.store, func(ctx context.Context, profile string, generation uint64) (ConnectionSession, error) {
		session, err := f.f.factory.newOwner(ctx, profile, generation)
		if err != nil {
			return nil, err
		}
		owner := session.(*connectionDriver)
		owners <- owner
		if generation == 1 {
			return &unconfirmedCleanupConnection{connectionDriver: owner, started: cleanupStarted, fail: cleanupFails}, nil
		}
		return owner, nil
	}, ConnectionWorkerConfig{
		Clock: f.f.factory.config.Verifier.Clock, RuntimeID: workerRuntime,
		ReadTimeout: time.Second, PollInterval: 5 * time.Millisecond, CleanupTimeout: 2 * time.Second,
		RefreshSession: f.credentials.RefreshSession, SessionRetryInterval: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	startConnectionWorker(t, w)
	awaitWorkerView(t, w, func(v ConnectionObservation) bool { return v.Phase == ConnectionConnected })
	owner := <-owners
	owner.failSource(f.f.native, connectivity.FailureControl)
	select {
	case <-cleanupStarted:
	case <-time.After(time.Second):
		t.Fatal("cleanup did not start")
	}

	checkRenewal := func(offset time.Duration, want int) {
		t.Helper()
		f.offset.Store(int64(offset))
		awaitCredentialCondition(t, func() bool {
			value, err := f.f.store.Load(t.Context())
			if err != nil {
				return false
			}
			defer clearConnectionKeys(value)
			p := value.Profiles[workerProfile]
			current, err := p.CurrentSession()
			return err == nil && current.RenewalExpiresAt.Equal(f.now().Add(24*time.Hour)) &&
				p.Connection.Intent == state.IntentConnected && p.Connection.Generation == 1
		})
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.sessionCalls != want || f.nodeCalls != 0 || f.f.native.starts.Load() != 1 || !f.f.native.revoked.Load() || len(owners) != 0 {
			t.Fatal("unexpected credential traffic or tunnel restart", f.sessionCalls, f.nodeCalls)
		}
	}
	checkRenewal(61*time.Minute, 1)
	close(cleanupFails)
	awaitWorkerView(t, w, func(v ConnectionObservation) bool {
		return v.Phase == ConnectionFailed && v.CleanupPending && v.CleanupFailure != nil
	})
	checkRenewal(122*time.Minute, 2)

	if err := workerIntent(t, f.f.store, state.IntentDisconnected, f.now(), workerRuntime); err != nil {
		t.Fatal(err)
	}
	awaitWorkerView(t, w, func(v ConnectionObservation) bool { return v.Phase == ConnectionDisconnected })
	f.offset.Store(int64(183 * time.Minute))
	select {
	case <-time.After(50 * time.Millisecond):
	case <-t.Context().Done():
		t.Fatal(t.Context().Err())
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sessionCalls != 2 || f.nodeCalls != 0 {
		t.Fatal("credentials renewed after Disconnect", f.sessionCalls, f.nodeCalls)
	}
}

func TestConnectedWorkerRecoversExpiredUnsentSessionRefresh(t *testing.T) {
	f := newOnlineRenewalBackend(t, "valid")
	f.offset.Store(int64(time.Since(f.base)))
	f.f.factory.config.PrepareCredentials = nil // Device-key connection, as in the installed service.
	w, err := NewConnectionWorker(f.f.store, f.f.factory.newOwner, ConnectionWorkerConfig{
		Clock: f.f.factory.config.Verifier.Clock, RuntimeID: workerRuntime,
		ReadTimeout: time.Second, PollInterval: 5 * time.Millisecond, CleanupTimeout: 2 * time.Second,
		RefreshSession: f.credentials.RefreshSession, SessionRetryInterval: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	startConnectionWorker(t, w)
	awaitWorkerView(t, w, func(v ConnectionObservation) bool { return v.Phase == ConnectionConnected })
	request := uuid.NewString()
	if err := f.f.store.UpdateCurrent(t.Context(), func(s *state.State) error {
		p := s.Profiles[workerProfile]
		current, err := p.CurrentSession()
		if err != nil {
			return err
		}
		p.SessionRefresh = &state.SessionRefresh{
			RequestID: request, ExpectedSessionID: current.SessionID, UserID: current.UserID,
			Renewal: current.Renewal, CreatedAt: f.base.Add(-11 * time.Minute), Deadline: f.base.Add(-time.Minute),
		}
		s.Profiles[workerProfile] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	awaitCredentialCondition(t, func() bool {
		value, err := f.f.store.Load(t.Context())
		if err != nil {
			return false
		}
		defer clearConnectionKeys(value)
		p := value.Profiles[workerProfile]
		return p.ActiveSession != nil && p.ActiveSession.RequestID != request && p.Connection.Generation == 1
	})
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sessionCalls != 1 || f.f.native.starts.Load() != 1 || w.Observe().Phase != ConnectionConnected {
		t.Fatal("renewal did not preserve the connected device")
	}
}

func TestDeniedUserRefreshDoesNotFenceDeviceReconnect(t *testing.T) {
	f := newOnlineRenewalBackend(t, "valid")
	// Exercise the same device-key driver wiring used by the installed client.
	f.f.factory.config.PrepareCredentials = nil
	var calls atomic.Int32
	rejected := make(chan struct{})
	w, err := NewConnectionWorker(f.f.store, f.f.factory.newOwner, ConnectionWorkerConfig{
		Clock: f.f.factory.config.Verifier.Clock, RuntimeID: workerRuntime, ReadTimeout: time.Second, PollInterval: 5 * time.Millisecond, CleanupTimeout: 2 * time.Second, SessionRetryInterval: 5 * time.Millisecond,
		RefreshSession: func(context.Context, string, uint64) error {
			if calls.Add(1) == 1 {
				close(rejected)
			}
			return control.ErrCredentialsLogin
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	startConnectionWorker(t, w)
	awaitWorkerView(t, w, func(v ConnectionObservation) bool { return v.Phase == ConnectionConnected })
	f.offset.Store(int64(58 * time.Minute))
	select {
	case <-rejected:
	case <-time.After(time.Second):
		t.Fatal("user session did not attempt scheduled refresh")
	}
	w.Recover(workerProfile, 1)
	awaitWorkerView(t, w, func(v ConnectionObservation) bool {
		return v.Phase == ConnectionConnected && f.f.native.starts.Load() >= 2
	})
	if calls.Load() != 1 {
		t.Fatal("repeated denied refresh of same user credential")
	}
}
