package control

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type defaultFixture struct {
	e             *DefaultTargetExecutor
	login         *LoginExecutor
	server        *nativeFixtureServer
	clock         *time.Time
	calls         int
	original      []byte
	result        coordinator.DefaultEnrollmentTarget
	beforeSend    func(*http.Request)
	serverDate    string
	afterResponse func()
}

type failedDefaultBody struct{}

func (failedDefaultBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func defaultTargetFixture(t *testing.T) *defaultFixture {
	t.Helper()
	login, server, clock := loginFixture(t)
	s, err := login.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p := s.Profiles[loginProfile]
	a, err := p.Attempt.LoginSucceeded(*clock)
	if err != nil {
		t.Fatal(err)
	}
	p.Attempt = &a
	p.Secrets.Access = strings.Repeat("a", 43)
	p.Secrets.SessionExpiresAt = clock.Add(time.Hour)
	if err = login.store.Update(t.Context(), s.Revision, func(s *state.State) error { s.Profiles[p.ID] = p; return nil }); err != nil {
		t.Fatal(err)
	}
	return defaultTargetForLogin(t, login, server, clock)
}

func defaultTargetForLogin(t *testing.T, login *LoginExecutor, server *nativeFixtureServer, clock *time.Time) *defaultFixture {
	t.Helper()
	f := &defaultFixture{login: login, server: server, clock: clock}
	remote, err := NewDefaultTarget(&http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		f.calls++
		message := &wire.EnsureDefaultEnrollmentTargetRequest{}
		readRPC(t, req, message)
		current, err := login.store.Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		p := current.Profiles[loginProfile]
		if req.URL.Path != publicqueryv1connect.EnrollmentServiceEnsureDefaultEnrollmentTargetProcedure || req.Method != "POST" || req.Header.Get("Authorization") != "Bearer "+p.Secrets.Access || !p.RemoteInFlight || p.DefaultTarget == nil {
			t.Fatal("resolver send before durable original/marker")
		}
		raw := []byte(p.DefaultTarget.Request)
		if f.original == nil {
			f.original = append([]byte(nil), raw...)
		} else if !bytes.Equal(f.original, raw) {
			t.Fatal("resolver replay changed bytes")
		}
		r, err := coordinator.DecodeEnsureDefaultEnrollmentTargetRequest(raw, coordinator.DefaultTargetRequestMaxBytes)
		if err != nil || coordinator.VerifyDefaultTargetIdentityProof(r) != nil {
			t.Fatal("invalid proof", err)
		}
		if r.SchemaVersion != int(message.Version) || r.RequestID != message.RequestId || r.AttemptBindingSHA256 != message.AttemptBindingSha256 ||
			r.IdentityPublicKey != message.IdentityPublicKey || r.IdentitySignature != message.IdentitySignature ||
			r.SessionTokenBinding != message.SessionTokenBinding || !r.CreatedAt.Equal(message.CreatedAt.AsTime()) || !r.ExpiresAt.Equal(message.ExpiresAt.AsTime()) {
			t.Fatal("resolver RPC changed the durable proof")
		}
		digest, err := coordinator.DefaultTargetRequestSHA256(r)
		if err != nil {
			t.Fatal(err)
		}
		if f.result.RequestID == "" {
			f.result = coordinator.DefaultEnrollmentTarget{SchemaVersion: 1, RequestID: r.RequestID, RequestSHA256: digest, AccountID: "account", NetworkID: "network", Revision: 1, ResolvedAt: *clock, ExpiresAt: r.ExpiresAt}
		}
		if f.beforeSend != nil {
			f.beforeSend(req)
		}

		if f.afterResponse != nil {
			f.afterResponse()
		}
		response := rpcResponse(t, req, &wire.EnsureDefaultEnrollmentTargetResponse{
			RequestId: f.result.RequestID, RequestSha256: f.result.RequestSHA256, AccountId: f.result.AccountID,
			NetworkId: f.result.NetworkID, Revision: f.result.Revision, ResolvedAt: timestamppb.New(f.result.ResolvedAt),
			ExpiresAt: timestamppb.New(f.result.ExpiresAt),
		})
		if f.serverDate != "" {
			response.Header.Set("Date", f.serverDate)
		}
		return response, nil
	})}, login.native.announcements, RegistrationConfig{MaxRequestBytes: 16384, MaxResponseBytes: 65536, Now: func() time.Time { return *clock }})
	if err != nil {
		t.Fatal(err)
	}
	f.e, err = NewDefaultTargetExecutor(login.store, remote, RegistrationExecutorConfig{MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: time.Second, Now: func() time.Time { return *clock }})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *defaultFixture) profile(t *testing.T) state.Profile {
	t.Helper()
	s, err := f.login.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return s.Profiles[loginProfile]
}

func TestDefaultResolverBindsRegistrationAndPreservesReceipt(t *testing.T) {
	f := defaultTargetFixture(t)
	before := f.profile(t)
	due, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p := f.profile(t)
	if err != nil || due.IsZero() || p.Attempt.Phase != enrollment.Registering || p.Attempt.AccountID != "account" || p.Secrets.RegistrationID != before.Attempt.RequestID || p.DefaultTarget.Receipt == "" || p.RemoteInFlight || !bytes.Equal(before.Keys.IdentityPrivate, p.Keys.IdentityPrivate) {
		t.Fatal("default resolution failed", err)
	}
	raw, err := PrepareRegistration(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err := coordinator.DecodeRegisterNodeRequest(raw, len(raw))
	if err != nil {
		t.Fatal(err)
	}
	original, _ := coordinator.DecodeEnsureDefaultEnrollmentTargetRequest(f.original, len(f.original))
	if f.result.MatchRegistration(original, r, *f.clock) != nil {
		t.Fatal("registration lost resolver binding")
	}
	s, err := f.login.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err = f.login.store.Update(t.Context(), s.Revision, func(s *state.State) error {
		p := s.Profiles[loginProfile]
		p.DefaultTarget = nil
		s.Profiles[loginProfile] = p
		return nil
	}); !errors.Is(err, state.ErrCorrupt) {
		t.Fatal("durable binding erased", err)
	}
	_, err = f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	if err != nil || f.calls != 1 {
		t.Fatal("resolved attempt dispatched twice", err)
	}
}

func TestDefaultResolverLostReplyAndRestartReuseExactRequest(t *testing.T) {
	f := defaultTargetFixture(t)
	base := f.e.remote.registration.http.Transport
	f.e.remote.registration.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		response, err := base.RoundTrip(r)
		if f.calls == 1 && err == nil {
			_ = response.Body.Close()
			return nil, errors.New("lost committed resolver reply")
		}
		return response, err
	})
	due, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p := f.profile(t)
	if err != nil || due.IsZero() || !p.Attempt.Uncertain || p.DefaultTarget.Receipt != "" {
		t.Fatal("lost reply became outcome", err)
	}
	recovery := p.Attempt.RecoveryUntil
	identity := p.Keys.IdentityPrivate
	f.e, err = NewDefaultTargetExecutor(f.login.store, f.e.remote, f.e.config)
	if err != nil {
		t.Fatal(err)
	}
	*f.clock = due
	_, err = f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p = f.profile(t)
	if err != nil || p.Attempt.Phase != enrollment.Registering || p.Attempt.Uncertain || !p.Attempt.RecoveryUntil.Equal(recovery) || !bytes.Equal(identity, p.Keys.IdentityPrivate) || f.calls != 2 {
		t.Fatal("original resolver recovery failed", err)
	}
}

func TestDefaultResolverPartialReplyRemainsRecoverable(t *testing.T) {
	f := defaultTargetFixture(t)
	base := f.e.remote.registration.http.Transport
	f.e.remote.registration.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		response, err := base.RoundTrip(r)
		if f.calls == 1 && err == nil {
			_ = response.Body.Close()
			response.Body = io.NopCloser(io.MultiReader(strings.NewReader("{"), failedDefaultBody{}))
		}
		return response, err
	})
	due, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p := f.profile(t)
	if err != nil || due.IsZero() || !p.Attempt.Uncertain || p.DefaultTarget.BlockedReason != "" {
		t.Fatal("transport truncation treated as forged result", err)
	}
	*f.clock = due
	_, err = f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	if err != nil || f.calls != 2 || f.profile(t).Attempt.Phase != enrollment.Registering {
		t.Fatal("truncated receipt could not recover original outcome", err)
	}
}

func TestDefaultResolverLostClaimOrResultACK(t *testing.T) {
	for _, claim := range []bool{true, false} {
		t.Run(map[bool]string{true: "claim", false: "result"}[claim], func(t *testing.T) {
			f := defaultTargetFixture(t)
			if claim {
				f.server.memory.lose = true
			} else {
				f.afterResponse = func() { f.server.memory.lose = true }
			}
			_, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
			if !errors.Is(err, state.ErrUncertain) || claim && f.calls != 0 || !claim && f.calls != 1 {
				t.Fatal("unknown local commit mishandled", err)
			}
			f.afterResponse = nil
			_, err = f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
			if err != nil || f.profile(t).Attempt.Phase != enrollment.Registering || f.calls != 1 {
				t.Fatal("lost ACK repeated result/new request", err)
			}
		})
	}
}

func TestDefaultResolverRefusesChangedReceiptAndCancelledLateResult(t *testing.T) {
	for _, kind := range []string{"binding", "expired", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			f := defaultTargetFixture(t)
			f.beforeSend = func(*http.Request) {
				switch kind {
				case "binding":
					f.result.RequestSHA256 = strings.Repeat("f", 64)
				case "expired":
					f.result.ExpiresAt = *f.clock
				case "cancel":
					s, err := f.login.store.Load(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					err = f.login.store.Update(t.Context(), s.Revision, func(s *state.State) error {
						p := s.Profiles[loginProfile]
						a, err := p.Attempt.Cancel(*f.clock)
						p.Attempt = &a
						s.Profiles[loginProfile] = p
						return err
					})
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			_, err := f.e.Reconcile(context.Background(), loginProfile, loginAttempt)
			p := f.profile(t)
			if err != nil || p.Attempt.Phase == enrollment.Registering || p.DefaultTarget.Receipt != "" || p.Secrets.RegistrationID != "" {
				t.Fatal("invalid/late receipt authorized registration", err)
			}
			if kind != "cancel" && p.DefaultTarget.BlockedReason != "client.default_target.invalid_response" {
				t.Fatal("invalid receipt did not stop retry")
			}
		})
	}
}

func TestDefaultWorkerSchedulesResolverAndNextRegistration(t *testing.T) {
	f := defaultTargetFixture(t)
	register, err := NewRegistrationExecutor(f.login.store, f.e.remote.registration, f.e.config)
	if err != nil {
		t.Fatal(err)
	}
	// The browser executor is deliberately unused by this native worker phase.
	approve := &ApprovalExecutor{store: f.login.store}
	w, err := NewDefaultEnrollmentWorker(f.login, register, approve, f.e, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err = w.Wake(t.Context(), loginProfile, loginAttempt); err != nil {
		t.Fatal(err)
	}
	due, err := w.reconcile(t.Context(), loginJob{profile: loginProfile, attempt: loginAttempt})
	if err != nil || due.IsZero() || f.profile(t).Attempt.Phase != enrollment.Registering || f.calls != 1 {
		t.Fatal("default worker did not advance", err)
	}
	// Existing login-only constructor must not silently gain resolver authority.
	loginOnly, err := NewLoginWorker(f.login, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	if loginOnly.defaultTarget != nil {
		t.Fatal("login-only scope expanded")
	}
}

func TestDefaultWorkerKeepsWakeAfterNativeLoginChangesPhase(t *testing.T) {
	login, server, clock := loginFixture(t)
	server.authorized = true
	remote, err := NewDefaultTarget(&http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		t.Fatal("resolver called during login pass")
		return nil, ErrDefaultTargetProtocol
	})}, login.native.announcements, RegistrationConfig{MaxRequestBytes: 16384, MaxResponseBytes: 65536, Now: func() time.Time { return *clock }})
	if err != nil {
		t.Fatal(err)
	}
	config := RegistrationExecutorConfig{MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: time.Second, Now: func() time.Time { return *clock }}
	target, err := NewDefaultTargetExecutor(login.store, remote, config)
	if err != nil {
		t.Fatal(err)
	}
	register, err := NewRegistrationExecutor(login.store, remote.registration, config)
	if err != nil {
		t.Fatal(err)
	}
	w, err := NewDefaultEnrollmentWorker(login, register, &ApprovalExecutor{store: login.store}, target, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	due, err := w.reconcile(t.Context(), loginJob{profile: loginProfile, attempt: loginAttempt})
	s, readErr := login.store.Load(t.Context())
	if err != nil || readErr != nil || due.IsZero() || s.Profiles[loginProfile].Attempt.Phase != enrollment.ChoosingContext || server.starts != 1 {
		t.Fatal("login phase dropped resolver wake", err, readErr)
	}
}

func TestDefaultResolverFailsClosedBeforeCredentialSend(t *testing.T) {
	f := defaultTargetFixture(t)
	f.e.remote.registration.announcements = staticAnnouncement{}
	due, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p := f.profile(t)
	if err != nil || due.IsZero() || f.calls != 0 || p.Attempt.Uncertain || p.DefaultTarget.BlockedReason != "client.default_target.trust_required" || p.RemoteInFlight {
		t.Fatal("bootstrap failure sent credentials or asserted uncertainty", err)
	}
}

func TestDefaultTargetBootstrapOutageIsVisibleBeforeDispatch(t *testing.T) {
	f := defaultTargetFixture(t)
	f.e.remote.registration.announcements = failedEnrollmentAnnouncement{ErrBootstrapUnavailable}
	due, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p := f.profile(t)
	if err != nil || due.IsZero() || f.calls != 0 || p.RemoteInFlight || p.Attempt.Uncertain || p.DefaultTarget.BlockedReason != "client.default_target.control_unavailable" {
		t.Fatal("bootstrap outage was misclassified", err)
	}
}

func TestDefaultResolverServerClockLead(t *testing.T) {
	for _, lead := range []time.Duration{2 * time.Second, 16 * time.Second, 17 * time.Second} {
		t.Run(lead.String(), func(t *testing.T) {
			f := defaultTargetFixture(t)
			f.serverDate = f.clock.Add(16 * time.Second).UTC().Format(http.TimeFormat)
			f.beforeSend = func(*http.Request) { f.result.ResolvedAt = f.clock.Add(lead) }
			_, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
			progressed := f.profile(t).Attempt.Phase == enrollment.Registering
			if err != nil || progressed != (lead <= 16*time.Second) {
				t.Fatalf("lead %v: registration=%v, err=%v", lead, progressed, err)
			}
		})
	}
}

func TestDefaultTargetFastClientAndFrozenReplay(t *testing.T) {
	f := defaultTargetFixture(t)
	p := f.profile(t)
	server := f.clock.Add(-16 * time.Second)
	p.Login.CreatedAt = server
	raw, err := PrepareDefaultTarget(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err := coordinator.DecodeEnsureDefaultEnrollmentTargetRequest(raw, len(raw))
	if err != nil || r.ValidateAt(server) != nil || r.ExpiresAt.After(server.Add(enrollment.AttemptTTL)) {
		t.Fatal("future or extended resolver window", err)
	}
	p.DefaultTarget = &state.DefaultTargetProgress{Request: string(raw)}
	p.RemoteInFlight = true
	replay, err := PrepareDefaultTarget(p)
	if err != nil || !bytes.Equal(raw, replay) {
		t.Fatal("changed signed replay", err)
	}
}

func TestEnrollmentResponseTimeBounds(t *testing.T) {
	local := time.Date(2026, 12, 12, 19, 23, 7, 0, time.UTC)
	issued := local.Add(16 * time.Second)
	h := http.Header{}
	if _, ok := enrollmentResponseTime(h, issued, local, 0); ok {
		t.Fatal("unconfirmed future timestamp")
	}
	h.Set("Date", issued.Format(http.TimeFormat))
	checked, ok := enrollmentResponseTime(h, issued, local, 2*time.Second)
	if !ok || !checked.Equal(issued.Add(3*time.Second)) {
		t.Fatal("lost response delay")
	}
	fast := issued.Add(16 * time.Second)
	if checked, ok = enrollmentResponseTime(h, issued, fast, 0); !ok || !checked.Equal(fast) {
		t.Fatal("moved expiry backwards")
	}
	h.Add("Date", local.Format(http.TimeFormat))
	if _, ok = enrollmentResponseTime(h, issued, local, 0); ok {
		t.Fatal("ambiguous time")
	}
}

func TestResolverRejectsExpiredServerReceiptEvenWhenLocalClockIsBehind(t *testing.T) {
	f := defaultTargetFixture(t)
	f.beforeSend = func(*http.Request) {
		f.result.ResolvedAt = f.clock.Add(16 * time.Second)
		f.result.ExpiresAt = f.clock.Add(17 * time.Second)
		f.serverDate = f.result.ExpiresAt.UTC().Format(http.TimeFormat)
	}
	_, err := f.e.Reconcile(t.Context(), loginProfile, loginAttempt)
	p := f.profile(t)
	if err != nil || p.DefaultTarget.Receipt != "" || p.Secrets.RegistrationID != "" || p.DefaultTarget.BlockedReason != "client.default_target.invalid_response" {
		t.Fatal("expired server receipt accepted", err)
	}
}

func TestAccountSwitchRegistersFreshNodeAfterBrowserConfirmation(t *testing.T) {
	session, server, clock := sessionWorkerFixture(t)
	registration := newRegistrationFixture(t)
	session.native.announcements = staticAnnouncement{registration.announcement}
	err := session.store.UpdateCurrent(t.Context(), func(s *state.State) error {
		p := s.Profiles[loginProfile]
		p.Trust = registration.p.Trust
		s.Profiles[loginProfile] = p
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	login, err := NewLoginExecutor(session.store, session.native, session.config)
	if err != nil {
		t.Fatal(err)
	}
	resolver := defaultTargetForLogin(t, login, server, clock)
	registration.store = session.store
	calls := 0
	adapter := registration.adapter(t, func(req *http.Request) (*http.Response, error) {
		calls++
		p := resolver.profile(t)
		if p.Secrets.UserID != "foreign-user" || p.Secrets.RegistrationID != sessionLoginRequest || p.Connection != nil {
			t.Fatal("registration used old credentials")
		}
		raw := []byte(p.Secrets.RegistrationRequest)
		r, err := coordinator.DecodeRegisterNodeRequest(raw, len(raw))
		if err != nil {
			t.Fatal(err)
		}
		registration.request, registration.original = r, raw
		registration.result.IdempotencyID = r.IdempotencyID
		registration.result.RegistrationBinding = coordinator.RegistrationIdentityProofBinding(r)
		node := &registration.result.Node
		node.ID, node.IdentityPublicKey, node.PublicKey, node.DeviceFingerprint = "new-node", r.IdentityPublicKey, r.PublicKey, r.DeviceFingerprint
		registration.sign(t, registration.announcement.KeyID, clock.Add(-time.Second))
		return registration.response(req, t), nil
	})
	register, err := NewRegistrationExecutor(session.store, adapter, resolver.e.config)
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewDefaultEnrollmentWorker(login, register, &ApprovalExecutor{store: session.store}, resolver.e, workerTracer(), workerMeter(), workerLogger())
	if err != nil {
		t.Fatal(err)
	}
	session.SetAccountSwitch(nil, worker.Wake)
	server.authorized, server.foreignUser = true, true
	if _, err = session.Reconcile(t.Context(), loginProfile, sessionLoginAttempt); err != nil {
		t.Fatal(err)
	}
	job, queued := worker.jobs[loginProfile]
	if !queued || job.attempt != sessionLoginAttempt {
		t.Fatal("registration was not queued")
	}
	for range 2 {
		if _, err = worker.reconcile(t.Context(), job); err != nil {
			t.Fatal(err)
		}
	}
	p := resolver.profile(t)
	if p.Attempt.Phase != enrollment.Registered || p.Attempt.NodeID != "new-node" || calls != 1 || resolver.calls != 1 || server.starts != 1 {
		t.Fatal("expected one login, one resolution and one new node", p.Attempt.Phase, p.Registration.BlockedReason, calls, resolver.calls, server.starts)
	}
}
