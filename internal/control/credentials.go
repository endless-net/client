package control

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	sessionv1 "github.com/endless-net/identity/api/session/v1"
	"github.com/endless-net/identity/api/session/v1/sessionv1connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

var ErrCredentialsLogin = errors.New("current user login required")
var ErrCredentialsProtocol = errors.New("credential renewal response invalid")
var ErrCredentialsUnavailable = errors.New("credential renewal outcome unavailable")

// CredentialRefreshAt fixes the renewal deadline when a credential is accepted.
func CredentialRefreshAt(expires, now time.Time) time.Time {
	return expires.Add(-min(5*time.Minute, max(0, expires.Sub(now)/3)))
}

type Credentials struct {
	mu     sync.Mutex
	store  *state.Store
	remote *Registration
	config RegistrationExecutorConfig
}

func NewCredentials(store *state.Store, client *http.Client, announcements Announcements, remoteConfig RegistrationConfig, c RegistrationExecutorConfig) (*Credentials, error) {
	if store == nil || c.Now == nil || c.MaxCommitRetries < 1 || c.WriteBudget < time.Millisecond || c.WriteBudget > 30*time.Second {
		return nil, ErrCredentialsProtocol
	}
	r, err := NewRegistration(client, announcements, remoteConfig)
	if err != nil {
		return nil, err
	}
	return &Credentials{store: store, remote: r, config: c}, nil
}

func (c *Credentials) load(ctx context.Context, id string, generation uint64) (state.State, state.Profile, error) {
	s, err := c.store.Load(ctx)
	if err != nil {
		return s, state.Profile{}, err
	}
	p, ok := s.Profiles[id]
	if !ok || s.ActiveProfileID != id || p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || p.Attempt.Owner != s.OwnerSID || p.Connection == nil || p.Connection.Generation != generation || p.Connection.Intent != state.IntentConnected {
		return s, p, state.ErrStale
	}
	return s, p, nil
}

func (c *Credentials) save(ctx context.Context, id string, generation uint64, change func(*state.Profile) error) error {
	write, stop := context.WithTimeout(context.WithoutCancel(ctx), c.config.WriteBudget)
	defer stop()
	for range c.config.MaxCommitRetries {
		s, _, err := c.load(write, id, generation)
		if err != nil {
			return err
		}
		err = c.store.Update(write, s.Revision, func(value *state.State) error {
			p := value.Profiles[id]
			if err := change(&p); err != nil {
				return err
			}
			value.Profiles[id] = p
			return nil
		})
		if !errors.Is(err, state.ErrStale) {
			return err
		}
	}
	return state.ErrStale
}

func (c *Credentials) trusted(ctx context.Context, p state.Profile) (Announcement, error) {
	a, err := c.remote.announcements.Fetch(ctx, p.ControlOrigin)
	if errors.Is(err, ErrBootstrapUnavailable) {
		return Announcement{}, ErrCredentialsUnavailable
	}
	if err != nil {
		return Announcement{}, err
	}
	if !a.MatchesProfile(p, c.config.Now()) {
		return Announcement{}, ErrBootstrap
	}
	return a, nil
}

func (c *Credentials) Ensure(ctx context.Context, id string, generation uint64) error {
	return c.refreshSession(ctx, id, generation, false)
}

func (c *Credentials) RefreshSession(ctx context.Context, id string, generation uint64) error {
	return c.refreshSession(ctx, id, generation, true)
}

func (c *Credentials) refreshSession(ctx context.Context, id string, generation uint64, renew bool) error {
	if !c.mu.TryLock() {
		return state.ErrStale
	}
	defer c.mu.Unlock()
	_, p, err := c.load(ctx, id, generation)
	if err != nil || p.JoinReceipt != nil {
		return err
	}
	return c.ensureSession(ctx, id, generation, renew)
}

func (c *Credentials) ensureSession(ctx context.Context, id string, generation uint64, renew bool) error {
	_, p, err := c.load(ctx, id, generation)
	if err != nil {
		return err
	}
	current, err := p.CurrentSession()
	if err != nil {
		return err
	}
	pending := p.SessionRefresh != nil && (p.ActiveSession == nil || p.ActiveSession.RequestID != p.SessionRefresh.RequestID)
	if current.ExpiresAt.After(c.config.Now()) && !pending && !renew {
		return nil
	}
	now := c.config.Now().UTC()
	previous := p.SessionRefresh
	// An expired request can be replaced only if the durable send marker was never recorded.
	expiredUnsent := pending && previous.SentAt.IsZero() && !now.Before(previous.Deadline)
	if !pending || expiredUnsent {
		if !validProof(current.Renewal) || current.SessionID == "" || current.UserID == "" || !current.RenewalExpiresAt.After(now) {
			return ErrCredentialsLogin
		}
		deadline := now.Add(10 * time.Minute)
		if current.RenewalExpiresAt.Before(deadline) {
			deadline = current.RenewalExpiresAt
		}
		proposed := state.SessionRefresh{RequestID: uuid.NewString(), ExpectedSessionID: current.SessionID, UserID: current.UserID, Renewal: current.Renewal, CreatedAt: now, Deadline: deadline}
		if err = c.save(ctx, id, generation, func(p *state.Profile) error {
			latest, err := p.CurrentSession()
			if err != nil || latest != current {
				return state.ErrStale
			}
			if expiredUnsent && (p.SessionRefresh == nil || p.SessionRefresh.RequestID != previous.RequestID || !p.SessionRefresh.SentAt.IsZero()) {
				return state.ErrStale
			}
			p.SessionRefresh = &proposed
			return nil
		}); err != nil {
			return err
		}
	}
	_, p, err = c.load(ctx, id, generation)
	if err != nil {
		return err
	}
	r := *p.SessionRefresh
	if !c.config.Now().Before(r.Deadline) || !r.ReplayUntil.IsZero() && !c.config.Now().Before(r.ReplayUntil) {
		if r.SentAt.IsZero() {
			return context.DeadlineExceeded
		}
		return ErrCredentialsLogin
	}
	call, stop := context.WithTimeout(ctx, min(r.Deadline.Sub(c.config.Now()), 30*time.Second))
	defer stop()
	if _, err = c.trusted(call, p); err != nil {
		return err
	}
	if r.SentAt.IsZero() {
		sent := c.config.Now()
		if !sent.Before(r.Deadline) {
			return context.DeadlineExceeded
		}
		if err = c.save(ctx, id, generation, func(p *state.Profile) error {
			if p.SessionRefresh == nil || p.SessionRefresh.RequestID != r.RequestID {
				return state.ErrStale
			}
			p.SessionRefresh.SentAt = sent
			return nil
		}); err != nil {
			return err
		}
		r.SentAt = sent
	}
	client := sessionv1connect.NewSessionServiceClient(c.remote.http, p.ControlOrigin, RPCDiagnostics(c.remote.http), connect.WithReadMaxBytes(c.remote.config.MaxResponseBytes))
	var operation *sessionv1.SessionRenewal
	poll := r.PollAuthorization
	request := &sessionv1.RenewSessionRequest{RequestId: r.RequestID, ExpectedSessionId: r.ExpectedSessionID}
	if r.OperationID == "" {
		req := bearer(request, r.Renewal)
		response, callErr := client.RenewSession(call, req)
		if callErr != nil {
			return credentialCallError(call, callErr)
		}
		if response == nil || response.Msg == nil || len(response.Msg.ProtoReflect().GetUnknown()) != 0 {
			return ErrCredentialsProtocol
		}
		operation, poll = response.Msg.Operation, response.Msg.PollAuthorization
	} else {
		req := bearer(&sessionv1.GetSessionRenewalRequest{OperationId: r.OperationID}, poll)
		response, callErr := client.GetSessionRenewal(call, req)
		if callErr != nil {
			return credentialCallError(call, callErr)
		}
		if response == nil || response.Msg == nil || len(response.Msg.ProtoReflect().GetUnknown()) != 0 {
			return ErrCredentialsProtocol
		}
		operation = response.Msg.Operation
	}
	now = c.config.Now()
	if sessionv1.ValidateSessionRenewal(operation, request, []string{enrollment.NativeConsentOrigin(p.ControlOrigin)}) != nil || len(operation.ProtoReflect().GetUnknown()) != 0 || !validProof(poll) || !now.Before(operation.ReplayExpiresAt.AsTime()) || r.OperationID != "" && operation.OperationId != r.OperationID || !r.ReplayUntil.IsZero() && !r.ReplayUntil.Equal(operation.ReplayExpiresAt.AsTime()) {
		return ErrCredentialsProtocol
	}
	if result := operation.GetResult(); result != nil {
		if result.Session.UserId != r.UserID || result.Session.ExpiresAt == nil || !now.Before(result.Session.ExpiresAt.AsTime()) || result.RenewalAuthorization == nil || !now.Before(result.RenewalAuthorization.ExpiresAt.AsTime()) || result.AccessBearer == r.Renewal || result.RenewalAuthorization.Bearer == r.Renewal {
			return ErrCredentialsProtocol
		}
	}
	encoded, err := proto.Marshal(operation)
	if err != nil {
		return ErrCredentialsProtocol
	}
	if err = c.save(ctx, id, generation, func(p *state.Profile) error {
		if p.SessionRefresh == nil || p.SessionRefresh.RequestID != r.RequestID || p.SessionRefresh.Renewal != r.Renewal || !p.SessionRefresh.Deadline.Equal(r.Deadline) {
			return state.ErrStale
		}
		latest, err := p.CurrentSession()
		if err != nil || latest.SessionID != r.ExpectedSessionID || latest.Renewal != r.Renewal {
			return state.ErrStale
		}
		next := *p.SessionRefresh
		next.OperationID, next.PollAuthorization, next.ReplayUntil, next.Operation = operation.OperationId, poll, operation.ReplayExpiresAt.AsTime(), encoded
		p.SessionRefresh = &next
		if operation.State == sessionv1.SessionRenewalState_SESSION_RENEWAL_STATE_SUCCEEDED {
			p.ActiveSession = &state.ActiveSession{RequestID: r.RequestID, PreviousSessionID: r.ExpectedSessionID, PreviousRenewalSHA256: state.CredentialDigest(r.Renewal), Operation: encoded}
		}
		return nil
	}); err != nil {
		return err
	}
	if operation.State != sessionv1.SessionRenewalState_SESSION_RENEWAL_STATE_SUCCEEDED {
		return ErrCredentialsLogin
	}
	return nil
}

func credentialCallError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if connect.CodeOf(err) == connect.CodeUnauthenticated || connect.CodeOf(err) == connect.CodePermissionDenied {
		return ErrCredentialsLogin
	}
	switch connect.CodeOf(err) {
	case connect.CodeInvalidArgument, connect.CodeDataLoss, connect.CodeUnimplemented, connect.CodeFailedPrecondition:
		return ErrCredentialsProtocol
	}
	return ErrCredentialsUnavailable
}
