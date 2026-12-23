package state

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	sessionv1 "github.com/endless-net/identity/api/session/v1"
	identityapi "github.com/endless-net/identity/api/v1"
	"google.golang.org/protobuf/proto"
)

// ActiveSession is an adopted current session, separate from the immutable
// initial login/enrollment secrets. Operation contains private producer bytes.
type ActiveSession struct {
	RequestID, PreviousSessionID, PreviousRenewalSHA256 string
	Operation                                           []byte
	Native                                              *NativeSession `json:",omitempty"`
}

type SessionCredentials struct {
	Access, Renewal, SessionID, UserID string
	ExpiresAt, RenewalExpiresAt        time.Time
}

func (*ActiveSession) String() string       { return "[private active session]" }
func (*ActiveSession) GoString() string     { return "[private active session]" }
func (SessionCredentials) String() string   { return "[private session credentials]" }
func (SessionCredentials) GoString() string { return "[private session credentials]" }

func CredentialDigest(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func (p Profile) CurrentSession() (SessionCredentials, error) {
	if p.ActiveSession == nil {
		return SessionCredentials{Access: p.Secrets.Access, Renewal: p.Secrets.Renewal, SessionID: p.Secrets.SessionID, UserID: p.Secrets.UserID, ExpiresAt: p.Secrets.SessionExpiresAt, RenewalExpiresAt: p.Secrets.RenewalExpiresAt}, nil
	}
	a := p.ActiveSession
	if a.Native != nil {
		if len(a.Operation) != 0 || a.RequestID != a.Native.Binding.RequestID || a.PreviousRenewalSHA256 == "" {
			return SessionCredentials{}, ErrCorrupt
		}
		tx, err := nativeTransaction(p, a.Native.Binding, a.Native.CreatedAt, a.Native.Purpose, a.Native.Transaction, a.Native.LoginPublic)
		if err != nil || tx.State != identityapi.NativeLoginState_NATIVE_LOGIN_STATE_AUTHORIZED {
			return SessionCredentials{}, ErrCorrupt
		}
		r := tx.GetResult()
		deadline := a.Native.CreatedAt.Add(enrollment.LoginTTL)
		if tx.ExpiresAt.AsTime().Before(deadline) {
			deadline = tx.ExpiresAt.AsTime()
		}
		if a.Native.AdoptedAt.Before(a.Native.CreatedAt) || !a.Native.AdoptedAt.Before(deadline) || !a.Native.AdoptedAt.Before(r.Session.ExpiresAt.AsTime()) || !a.Native.AdoptedAt.Before(r.RenewalAuthorization.ExpiresAt.AsTime()) {
			return SessionCredentials{}, ErrCorrupt
		}
		return SessionCredentials{Access: r.AccessBearer, Renewal: r.RenewalAuthorization.Bearer, SessionID: r.Session.SessionId, UserID: r.Session.UserId, ExpiresAt: r.Session.ExpiresAt.AsTime(), RenewalExpiresAt: r.RenewalAuthorization.ExpiresAt.AsTime()}, nil
	}
	var op sessionv1.SessionRenewal
	if len(a.Operation) == 0 || len(a.Operation) > 65536 || proto.Unmarshal(a.Operation, &op) != nil || len(op.ProtoReflect().GetUnknown()) != 0 || sessionv1.ValidateSessionRenewal(&op, &sessionv1.RenewSessionRequest{RequestId: a.RequestID, ExpectedSessionId: a.PreviousSessionID}, nil) != nil || op.State != sessionv1.SessionRenewalState_SESSION_RENEWAL_STATE_SUCCEEDED {
		return SessionCredentials{}, ErrCorrupt
	}
	r := op.GetResult()
	if r == nil || r.Session == nil || r.Session.ExpiresAt == nil || r.RenewalAuthorization == nil || r.RenewalAuthorization.ExpiresAt == nil || r.Session.UserId != p.Secrets.UserID || a.PreviousRenewalSHA256 == "" {
		return SessionCredentials{}, ErrCorrupt
	}
	return SessionCredentials{Access: r.AccessBearer, Renewal: r.RenewalAuthorization.Bearer, SessionID: r.Session.SessionId, UserID: r.Session.UserId, ExpiresAt: r.Session.ExpiresAt.AsTime(), RenewalExpiresAt: r.RenewalAuthorization.ExpiresAt.AsTime()}, nil
}

func validateActiveCredentials(p Profile) error {
	if p.ActiveSession == nil {
		return nil
	}
	if p.Attempt == nil || p.Attempt.Phase != enrollment.Registered || (p.Secrets.UserID == "" && p.JoinReceipt == nil) || (p.ActiveSession != nil && p.JoinReceipt != nil) {
		return ErrCorrupt
	}
	if p.ActiveSession != nil {
		if _, err := p.CurrentSession(); err != nil {
			return err
		}
	}
	return nil
}

// RegistrationIdentity keeps exactly the public inputs needed for the committed registration.
type RegistrationIdentity struct {
	IdentityPublicKey, PublicKey, Hostname, DeviceFingerprint, Binding string
}

func (p Profile) RegistrationIdentity(limit int) (RegistrationIdentity, error) {
	if p.JoinReceipt != nil {
		return *p.JoinReceipt, nil
	}
	r, err := coordinator.DecodeRegisterNodeRequest([]byte(p.Secrets.RegistrationRequest), limit)
	if err != nil {
		return RegistrationIdentity{}, ErrCorrupt
	}
	return RegistrationIdentity{r.IdentityPublicKey, r.PublicKey, r.Hostname, r.DeviceFingerprint, coordinator.RegistrationIdentityProofBinding(r)}, nil
}

func validJoinCommit(before, after Profile) bool {
	if before.JoinTokenDigest == "" || before.JoinReceipt != nil || after.JoinReceipt == nil ||
		after.Secrets.RegistrationRequest != "" || after.Attempt.Phase != enrollment.Registered {
		return false
	}
	expected, err := before.RegistrationIdentity(len(before.Secrets.RegistrationRequest))
	return err == nil && expected == *after.JoinReceipt
}

// Local transitions require an exact predecessor. Fresh server/trust verification
// is performed by the control adapter before this protected-state CAS.
func activeCredentialsUpdate(before, after Profile) error {
	if before.ActiveSession != nil && after.ActiveSession == nil {
		return ErrCorrupt
	}
	if !reflect.DeepEqual(before.ActiveSession, after.ActiveSession) && after.ActiveSession != nil {
		previous, err := before.CurrentSession()
		if err != nil {
			return err
		}
		next := after.ActiveSession
		if next.Native != nil {
			if !nativeSessionAdoption(before, after) {
				return ErrCorrupt
			}
		} else if after.SessionRefresh == nil || after.SessionRefresh.RequestID != next.RequestID || !bytes.Equal(after.SessionRefresh.Operation, next.Operation) {
			return ErrCorrupt
		}
		if next.PreviousSessionID != previous.SessionID || next.PreviousRenewalSHA256 != CredentialDigest(previous.Renewal) || before.ActiveSession != nil && next.RequestID == before.ActiveSession.RequestID {
			return ErrCorrupt
		}
	}
	return nil
}
