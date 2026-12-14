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

// A resolver can create a network, but cannot register a node. A rejected
// response stops its worker. Only the durable pre-registration state proves
// that the device registration itself has no outstanding side effect.
func (p Profile) ExpiredBeforeRegistration() bool {
	a := p.Attempt
	return a != nil && a.Phase == enrollment.Expired &&
		!a.RecoveryUntil.IsZero() && !a.ObservedAt.Before(a.RecoveryUntil) &&
		p.DefaultTarget != nil && p.DefaultTarget.Request != "" && p.DefaultTarget.Receipt == "" &&
		p.DefaultTarget.BlockedReason == "client.default_target.invalid_response" &&
		!a.BrowserApproval && a.AccountID == "" && a.NetworkID == "" && a.NodeID == "" &&
		p.Approval == nil && p.JoinTokenDigest == "" && p.JoinReceipt == nil && p.ActiveSession == nil &&
		p.Registration == (RegistrationProgress{}) && p.Secrets.RegistrationID == "" &&
		p.Secrets.RegistrationProof == "" && p.Secrets.RegistrationRequest == ""
}

// A bound quota refusal is definitive even after a lost registration reply.
func (p Profile) SessionQuotaDenied() bool {
	a := p.Attempt
	return a != nil && a.Phase == enrollment.Denied && !a.BrowserApproval &&
		!a.Uncertain && !p.RemoteInFlight && a.AccountID != "" && a.NetworkID != "" && a.NodeID == "" &&
		p.JoinTokenDigest == "" && p.JoinReceipt == nil && p.ActiveSession == nil && p.Approval == nil &&
		p.Registration.BlockedReason == QuotaDeniedReason && p.Secrets.RegistrationRequest == ""
}

// A local timeout of remote work is not proof of failure.
func (p Profile) CanRetryLogin() bool {
	a := p.Attempt
	if p.SessionQuotaDenied() {
		return true
	}
	if p.ExpiredBeforeRegistration() {
		return !a.Uncertain && !p.RemoteInFlight
	}
	return a != nil && (a.Phase == enrollment.Expired || a.Phase == enrollment.Cancelled) && !a.Uncertain &&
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
		quota := a.Phase == enrollment.Denied && a.AccountID != "" && a.NetworkID != ""
		ended := (a.Phase == enrollment.Expired || a.Phase == enrollment.Cancelled) && a.AccountID == "" && a.NetworkID == ""
		fingerprint, err := p.Keys.Fingerprint()
		if err != nil || p.Attempt == nil || request != a.RequestID || request == p.Attempt.RequestID ||
			a.Validate() != nil || (!quota && !ended) || a.Uncertain || a.BrowserApproval ||
			a.ProfileID != p.ID || a.Owner != owner || a.ControlOrigin != p.ControlOrigin ||
			a.DeviceKeyHash != fingerprint || a.NodeID != "" ||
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
	// A fresh login also clears the failed resolver and its session grants.
	expected := before
	expected.FinishedLogins = after.FinishedLogins
	expected.Attempt, expected.Mode, expected.Hostname = after.Attempt, after.Mode, after.Hostname
	expected.DefaultTarget = nil
	expected.Registration = RegistrationProgress{}
	expected.Secrets, expected.Login = after.Secrets, LoginProgress{}
	if !reflect.DeepEqual(expected, after) {
		return false, ErrCorrupt
	}
	return true, nil
}
