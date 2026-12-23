package state

import (
	"context"
	"slices"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	identityapi "github.com/endless-net/identity/api/v1"
	"google.golang.org/protobuf/proto"
)

// SwitchedProfile validates the original in-flight login before discarding any
// local access. Rebuild from an allowlist so old grants and files cannot cross users.
func (p Profile) SwitchedProfile(raw []byte, poll string, now time.Time) (Profile, error) {
	l := p.SessionLogin
	if !p.CanStartSessionLogin(SessionLoginUserSession) || l == nil || l.Candidate == nil || l.Terminal() || l.InFlightAt.IsZero() {
		return Profile{}, ErrCorrupt
	}
	if now.Before(l.ObservedAt) || !now.Before(l.EffectiveDeadline()) ||
		!l.RecoveryUntil.IsZero() && !now.Before(l.RecoveryUntil) {
		return Profile{}, ErrCorrupt
	}
	if !sessionLoginProof(poll) || l.PollProof != "" && poll != l.PollProof {
		return Profile{}, ErrCorrupt
	}
	tx, err := boundLoginTransaction(p, l.Binding, l.CreatedAt, l.Purpose, raw, l.LoginPublic())
	if err != nil || tx.State != identityapi.NativeLoginState_NATIVE_LOGIN_STATE_AUTHORIZED || !now.Before(tx.ExpiresAt.AsTime()) {
		return Profile{}, ErrCorrupt
	}
	current, err := p.CurrentSession()
	if err != nil || tx.GetResult().Session.UserId == current.UserID {
		return Profile{}, ErrCorrupt
	}
	if len(l.Transaction) > 0 {
		var previous identityapi.NativeLoginTransaction
		if proto.Unmarshal(l.Transaction, &previous) != nil || previous.TransactionId != tx.TransactionId ||
			!proto.Equal(previous.CreatedAt, tx.CreatedAt) || !proto.Equal(previous.ReplayExpiresAt, tx.ReplayExpiresAt) {
			return Profile{}, ErrCorrupt
		}
	}
	r := tx.GetResult()
	if !now.Before(r.Session.ExpiresAt.AsTime()) || !now.Before(r.RenewalAuthorization.ExpiresAt.AsTime()) {
		return Profile{}, ErrCorrupt
	}
	if r.Session.SessionId == current.SessionID || r.AccessBearer == current.Access || r.RenewalAuthorization.Bearer == current.Renewal ||
		r.AccessBearer == poll || r.AccessBearer == l.RequestProof || r.RenewalAuthorization.Bearer == poll || r.RenewalAuthorization.Bearer == l.RequestProof {
		return Profile{}, ErrCorrupt
	}
	shadow, err := p.SessionLoginShadow()
	if err != nil {
		return Profile{}, err
	}
	a, err := enrollment.New(shadow.Attempt.Binding, l.CreatedAt)
	if err != nil {
		return Profile{}, err
	}
	a, err = a.LoginSucceeded(now)
	if err != nil {
		return Profile{}, err
	}
	return Profile{
		ID: p.ID, DisplayName: p.DisplayName, ControlOrigin: p.ControlOrigin, Trust: p.Trust,
		Hostname: p.Hostname, Mode: p.Mode, Keys: shadow.Keys, Attempt: &a,
		Login: LoginProgress{
			CreatedAt: tx.CreatedAt.AsTime(), ExpiresAt: tx.ExpiresAt.AsTime(),
			ReplayUntil: tx.ReplayExpiresAt.AsTime(),
		},
		Secrets: RemoteSecrets{
			RequestProof: l.RequestProof, PollProof: poll, TransactionID: tx.TransactionId,
			Access: r.AccessBearer, Renewal: r.RenewalAuthorization.Bearer,
			SessionID: r.Session.SessionId, UserID: r.Session.UserId,
			SessionExpiresAt: r.Session.ExpiresAt.AsTime(),
			RenewalExpiresAt: r.RenewalAuthorization.ExpiresAt.AsTime(),
		},
	}, nil
}

func (s *Store) SwitchLoginUser(ctx context.Context, revision uint64, id string, raw []byte, poll string, now time.Time) error {
	return s.update(ctx, &revision, id, func(v *State) error {
		p := v.Profiles[id]
		if p.Connection != nil && (p.Connection.Intent != IntentDisconnected || p.Connection.Journal != nil) {
			return ErrStale
		}
		next, err := p.SwitchedProfile(raw, poll, now)
		if err != nil {
			return err
		}
		v.Profiles[id] = next
		v.TransportHints = slices.DeleteFunc(v.TransportHints, func(h TransportHint) bool { return h.Key.LocalProfileID == id })
		return nil
	})
}
