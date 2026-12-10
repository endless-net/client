package state

import (
	"bytes"
	"reflect"

	"github.com/endless-net/client/internal/enrollment"
)

// FinishedLogin is a receipt, without native proofs, grants or private keys.
type FinishedLogin struct {
	Attempt  enrollment.Attempt
	Mode     int32
	Hostname string
}

// A new command is safe only when the old login is conclusively over and no
// registration could have been sent. A local timeout of remote work is not proof.
func (p Profile) CanRetryLogin() bool {
	a := p.Attempt
	return a != nil && a.Phase == enrollment.Expired && !a.Uncertain &&
		!p.RemoteInFlight && a.AccountID == "" && a.NetworkID == "" && a.NodeID == "" &&
		!a.BrowserApproval && p.Approval == nil && p.DefaultTarget == nil &&
		p.JoinTokenDigest == "" && p.JoinReceipt == nil && p.ActiveSession == nil &&
		p.Secrets.Access == "" && p.Secrets.Renewal == "" && p.Secrets.SessionID == "" &&
		p.Secrets.UserID == "" && p.Secrets.RegistrationID == "" &&
		p.Secrets.RegistrationProof == "" && p.Secrets.RegistrationRequest == ""
}

func (p Profile) FinishedLoginReceipt() FinishedLogin {
	return FinishedLogin{Attempt: *p.Attempt, Mode: p.Mode, Hostname: p.Hostname}
}

func validateFinishedLogins(p Profile, owner string) error {
	for request, r := range p.FinishedLogins {
		a := r.Attempt
		fingerprint, err := p.Keys.Fingerprint()
		if err != nil || p.Attempt == nil || request != a.RequestID || request == p.Attempt.RequestID ||
			a.Validate() != nil || a.Phase != enrollment.Expired || a.Uncertain || a.BrowserApproval ||
			a.ProfileID != p.ID || a.Owner != owner || a.ControlOrigin != p.ControlOrigin ||
			a.DeviceKeyHash != fingerprint || a.AccountID != "" || a.NetworkID != "" || a.NodeID != "" ||
			r.Mode < 1 || r.Mode > 3 || r.Hostname == "" {
			return ErrCorrupt
		}
	}
	return nil
}

func loginRetryUpdate(before, after Profile) (bool, error) {
	for request, r := range before.FinishedLogins {
		if after.FinishedLogins[request] != r {
			return false, ErrCorrupt
		}
	}
	if len(after.FinishedLogins) == len(before.FinishedLogins) {
		return false, nil
	}
	if !before.CanRetryLogin() || len(after.FinishedLogins) != len(before.FinishedLogins)+1 ||
		after.FinishedLogins[before.Attempt.RequestID] != before.FinishedLoginReceipt() ||
		after.Attempt == nil || after.Attempt.RequestID == before.Attempt.RequestID ||
		after.Attempt.AttemptID == before.Attempt.AttemptID || after.Attempt.Phase != enrollment.AwaitingLogin ||
		after.Attempt.Uncertain || after.Attempt.Revision != 1 ||
		after.Attempt.CreatedAt.Before(before.Attempt.ObservedAt) ||
		after.Secrets.RequestProof == "" || after.Secrets.RequestProof == before.Secrets.RequestProof ||
		after.Secrets != (RemoteSecrets{RequestProof: after.Secrets.RequestProof}) ||
		!bytes.Equal(before.Keys.IdentityPrivate, after.Keys.IdentityPrivate) ||
		!bytes.Equal(before.Keys.WireGuardPrivate, after.Keys.WireGuardPrivate) {
		return false, ErrCorrupt
	}
	// This transition changes only attempt/correlation, login progress and proof.
	expected := before
	expected.FinishedLogins = after.FinishedLogins
	expected.Attempt, expected.Mode, expected.Hostname = after.Attempt, after.Mode, after.Hostname
	expected.Secrets, expected.Login = after.Secrets, LoginProgress{}
	if !reflect.DeepEqual(expected, after) {
		return false, ErrCorrupt
	}
	return true, nil
}
