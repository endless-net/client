package control

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	identityapi "github.com/endless-net/identity/api/v1"
)

const sessionLoginRequest = "01235942-1452-427f-bcd7-5cec8a211f47"
const sessionLoginAttempt = "2800c45a-10e6-483c-b0bf-ea31c686a228"

func TestLoginWorkersRecoverStorageWithoutUIWake(t *testing.T) {
	for _, name := range []string{"enrollment", "session_login"} {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			var run func(context.Context) error
			var server *nativeFixtureServer
			if name == "enrollment" {
				e, s, _ := loginFixture(t)
				server = s
				e.config.RetryInterval = time.Millisecond
				w, err := NewLoginWorker(e, workerTracer(), workerMeter(), logger)
				if err != nil {
					t.Fatal(err)
				}
				run = w.Run
			} else {
				w, s, _ := sessionWorkerFixture(t)
				server = s
				w.config.RetryInterval = time.Millisecond
				w.telemetry.logger = logger
				run = w.Run
			}
			// Fail the scan, then the second read inside wake.
			server.memory.readErrors = []error{context.DeadlineExceeded, nil, state.ErrBusy}
			server.started = make(chan struct{}, 1)
			ctx, cancel := context.WithTimeout(state.WithWorker(t.Context(), name), 2*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- run(ctx) }()
			select {
			case err := <-done:
				t.Fatal("worker exited before recovery", err)
			case <-server.started:
				cancel()
			case <-ctx.Done():
				t.Fatal("did not recover")
			}
			select {
			case err := <-done:
				if err != context.Canceled {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("shutdown stalled")
			}
			for _, want := range []string{name + ".recover", "deadline", "busy", "recovered", `"attempt":3`} {
				if !strings.Contains(logs.String(), want) {
					t.Fatalf("missing %s: %s", want, logs.String())
				}
			}
			if strings.Contains(logs.String(), loginProfile) || server.starts != 1 {
				t.Fatal("identity leak or duplicate start")
			}
		})
	}
}

func TestSessionLoginRecoveryCorruptionIsFatal(t *testing.T) {
	w, server, _ := sessionWorkerFixture(t)
	server.memory.readErrors = []error{state.ErrCorrupt}
	err := w.Run(t.Context())
	if !errors.Is(err, ErrSessionRecovery) || !errors.Is(err, state.ErrCorrupt) {
		t.Fatalf("fatal recovery failure lost its origin: %v", err)
	}
}

func TestSessionLoginIdleRecoveryKeepsPolling(t *testing.T) {
	e, server, _ := loginFixture(t)
	e.config.RetryInterval = time.Millisecond
	w, err := NewSessionLoginWorker(e.store, e.native, e.config, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	// No session login or UI wake. A successful idle pass must be followed
	// by a new scan after the timeout, and the next fatal error must surface.
	server.memory.readErrors = []error{nil, context.DeadlineExceeded, nil, state.ErrCorrupt}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	err = w.Run(ctx)
	if !errors.Is(err, state.ErrCorrupt) || len(server.memory.readErrors) != 0 || server.starts != 0 {
		t.Fatal("idle scan stopped on contention or started login", err)
	}
}

func sessionWorkerFixture(t *testing.T) (*SessionLoginWorker, *nativeFixtureServer, *time.Time) {
	t.Helper()
	e, server, clock := loginFixture(t)
	server.authorized = true
	if _, err := e.Reconcile(t.Context(), loginProfile, loginAttempt); err != nil {
		t.Fatal(err)
	}
	s, err := e.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.store.Update(t.Context(), s.Revision, func(s *state.State) error {
		p := s.Profiles[loginProfile]
		p.Attempt.Phase = enrollment.Registered
		p.Attempt.AccountID = "account"
		p.Attempt.NetworkID = "network"
		p.Attempt.NodeID = "same-node"
		p.Secrets.RegistrationID = "f58fd7b4-38e2-48bb-8734-fcf7ff23cd48"
		p.Secrets.RegistrationRequest = "original-request"
		p.SessionRefresh = &state.SessionRefresh{RequestID: "13266c15-5293-49d6-b205-e52966fec374", ExpectedSessionID: p.Secrets.SessionID, UserID: p.Secrets.UserID, Renewal: p.Secrets.Renewal, CreatedAt: *clock, Deadline: clock.Add(10 * time.Minute)}
		s.Profiles[loginProfile] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s, err = e.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.store.Update(t.Context(), s.Revision, func(s *state.State) error {
		p := s.Profiles[loginProfile]
		p.SessionRefresh.SentAt = *clock
		var err error
		p.SessionLogin, err = state.NewSessionLogin(p, sessionLoginRequest, sessionLoginAttempt, strings.Repeat("q", 43), state.SessionLoginUserSession, *clock)
		if err != nil {
			return err
		}
		s.Profiles[loginProfile] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	server.relogin = true
	server.authorized = false
	server.tx = nil
	server.created = 0
	server.starts = 0
	server.gets = 0
	w, err := NewSessionLoginWorker(e.store, e.native, e.config, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	return w, server, clock
}

func TestSessionLoginWorkerLostStartRestartAndUnknownRefresh(t *testing.T) {
	w, server, clock := sessionWorkerFixture(t)
	s, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	original := s.Profiles[loginProfile]
	server.lostStart = true
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	s, err = w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if s.Profiles[loginProfile].SessionLogin.Phase != state.SessionLoginUncertain {
		t.Fatal("lost Start became known denial")
	}
	*clock = clock.Add(time.Second)
	restarted, err := NewSessionLoginWorker(w.store, w.native, w.config, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restarted.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	if server.starts != 2 || server.created != 1 {
		t.Fatal("restart created another native transaction")
	}
	server.authorized = true
	*clock = clock.Add(2 * time.Second)
	if _, err := restarted.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	s, err = w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p := s.Profiles[loginProfile]
	current, err := p.CurrentSession()
	if err != nil || current.SessionID != "relogin-session" || current.UserID != "native-user" || p.SessionLogin.Phase != state.SessionLoginSucceeded {
		t.Fatal("fresh matching session was not adopted", err)
	}
	if !reflect.DeepEqual(p.Secrets, original.Secrets) || !reflect.DeepEqual(p.Attempt, original.Attempt) || !bytes.Equal(p.Keys.IdentityPrivate, original.Keys.IdentityPrivate) || !bytes.Equal(p.Keys.WireGuardPrivate, original.Keys.WireGuardPrivate) || !reflect.DeepEqual(p.SessionRefreshHistory[original.SessionRefresh.RequestID], original.SessionRefresh) || p.SessionRefresh != nil {
		t.Fatal("registration/keys/unknown operation changed")
	}
	count := server.starts + server.gets
	if _, err := restarted.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil || server.starts+server.gets != count {
		t.Fatal("completed replay dispatched again", err)
	}
}

func TestSessionLoginWithoutAccountSwitchKeepsRegistration(t *testing.T) {
	w, server, clock := sessionWorkerFixture(t)
	w.RestrictToRegisteredUser()
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	before, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	server.authorized, server.foreignUser = true, true
	*clock = clock.Add(2 * time.Second)
	if _, err = w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	after, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	old, p := before.Profiles[loginProfile], after.Profiles[loginProfile]
	if p.SessionLogin == nil || p.SessionLogin.Phase != state.SessionLoginFailed ||
		!reflect.DeepEqual(old.Keys, p.Keys) || !reflect.DeepEqual(old.Attempt, p.Attempt) ||
		old.Secrets != p.Secrets || !reflect.DeepEqual(old.SessionRefresh, p.SessionRefresh) {
		t.Fatal("foreign login must fail without replacing the registered user")
	}
}

func TestSessionLoginWorkerSwitchesAccount(t *testing.T) {
	w, server, clock := sessionWorkerFixture(t)
	wakes := 0
	w.SetAccountSwitch(nil, func(_ context.Context, id, attempt string) error {
		if id != loginProfile || attempt != sessionLoginAttempt {
			t.Fatal("wrong enrollment binding")
		}
		wakes++
		return nil
	})
	before, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	old := before.Profiles[loginProfile]
	if _, err = w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	server.authorized, server.foreignUser = true, true
	*clock = clock.Add(2 * time.Second)
	if _, err = w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	s, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p := s.Profiles[loginProfile]
	if p.Secrets.UserID != "foreign-user" || p.Secrets.SessionID != "relogin-session" || p.Attempt.Phase != enrollment.ChoosingContext || p.Attempt.RequestID != sessionLoginRequest || p.Attempt.AttemptID != sessionLoginAttempt {
		t.Fatal("confirmed new user did not advance to automatic enrollment", p.Attempt.Phase)
	}
	if p.SessionLogin != nil || p.Connection != nil || p.SessionRefresh != nil || p.Secrets.RegistrationID != "" || p.Secrets.RegistrationRequest != "" || p.Attempt.NodeID != "" || p.Attempt.AccountID != "" || p.Attempt.NetworkID != "" || bytes.Equal(p.Keys.IdentityPrivate, old.Keys.IdentityPrivate) || bytes.Equal(p.Keys.WireGuardPrivate, old.Keys.WireGuardPrivate) {
		t.Fatal("previous account state survived")
	}
	if wakes != 1 {
		t.Fatal("registration worker was not woken")
	}
	if _, err := PrepareDefaultTarget(p); err != nil {
		t.Fatal(err)
	}
	if _, err = w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil || server.starts != 1 || server.gets != 1 {
		t.Fatal("switch repeated browser login", err)
	}
}

func TestSessionLoginWorkerLostAdoptionACK(t *testing.T) {
	w, server, clock := sessionWorkerFixture(t)
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	server.authorized, server.loseResult = true, true
	*clock = clock.Add(2 * time.Second)
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); !errors.Is(err, state.ErrUncertain) {
		t.Fatal("lost adoption ACK returned success", err)
	}
	s, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	current, err := s.Profiles[loginProfile].CurrentSession()
	if err != nil {
		t.Fatal(err)
	}
	count := server.starts + server.gets
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil || server.starts+server.gets != count || current.SessionID != "relogin-session" {
		t.Fatal("lost ACK generated new authority", err)
	}
}

func TestSessionLoginRunRecoversPersistedAttemptWithoutUIWake(t *testing.T) {
	w, server, _ := sessionWorkerFixture(t)
	server.authorized = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s, err := w.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if s.Profiles[loginProfile].SessionLogin.Phase == state.SessionLoginSucceeded {
			cancel()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("worker did not stop")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("startup did not recover durable attempt")
}

func TestSessionLoginUnknownOutcomeStopsAtOriginalRecoveryBudget(t *testing.T) {
	w, server, clock := sessionWorkerFixture(t)
	original := *clock
	server.lostStart = true
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	*clock = clock.Add(121 * time.Second)
	if due, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil || !due.IsZero() {
		t.Fatal("exhausted recovery rescheduled", err)
	}
	s, err := w.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	l := s.Profiles[loginProfile].SessionLogin
	if server.starts != 1 || server.created != 1 || l.Phase != state.SessionLoginUncertain || l.Reason != state.SessionLoginOutcomeUnknown || !l.Deadline.Equal(original.Add(10*time.Minute)) || !l.RecoveryUntil.Equal(original.Add(2*time.Minute)) {
		t.Fatal("unknown outcome retried, promoted or extended")
	}
	if err := w.recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(w.jobs) != 0 {
		t.Fatal("paused unknown operation queued again")
	}
	*clock = original.Add(11 * time.Minute)
	if err := w.recover(t.Context()); err != nil || len(w.jobs) != 0 {
		t.Fatal("expired unknown outcome entered a busy loop", err)
	}
}

func TestAccountSwitchLostCommitAckResumesEnrollment(t *testing.T) {
	w, server, clock := sessionWorkerFixture(t)
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	server.authorized, server.foreignUser, server.loseResult = true, true, true
	*clock = clock.Add(2 * time.Second)
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); !errors.Is(err, state.ErrUncertain) {
		t.Fatal(err)
	}
	resumed := false
	w.SetAccountSwitch(nil, func(_ context.Context, id, attempt string) error {
		resumed = id == loginProfile && attempt == sessionLoginAttempt
		return nil
	})
	if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil || !resumed || server.starts != 1 || server.gets != 1 {
		t.Fatal("lost switch ACK repeated login or lost enrollment", err)
	}
}

func TestAccountSwitchInvalidOrCancelledLoginPreservesRegistration(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		w, server, clock := sessionWorkerFixture(t)
		if _, err := w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
			t.Fatal(err)
		}
		before, err := w.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		old := before.Profiles[loginProfile]
		if cancel {
			server.tx.State = identityapi.NativeLoginState_NATIVE_LOGIN_STATE_CANCELLED
			server.tx.Outcome = nil
			server.tx.PollAfterSeconds = 0
		} else {
			server.authorized, server.foreignUser, server.badBinding = true, true, true
		}
		*clock = clock.Add(2 * time.Second)
		if _, err = w.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
			t.Fatal(err)
		}
		after, err := w.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		p := after.Profiles[loginProfile]
		if !reflect.DeepEqual(old.Keys, p.Keys) || !reflect.DeepEqual(old.Attempt, p.Attempt) || old.Secrets != p.Secrets || !reflect.DeepEqual(old.SessionRefresh, p.SessionRefresh) {
			t.Fatal("unconfirmed user replaced original registration")
		}
		if cancel && p.SessionLogin.Phase != state.SessionLoginDenied || !cancel && p.SessionLogin.Phase != state.SessionLoginFailed {
			t.Fatal("unexpected login outcome", p.SessionLogin.Phase)
		}
	}
}
