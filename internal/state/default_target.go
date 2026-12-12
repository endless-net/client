package state

import (
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// DefaultTargetProgress retains original private resolver bytes, not a grant.
type DefaultTargetProgress struct {
	Request, Receipt string
	NextCallAt       time.Time
	BlockedReason    string
}

// DefaultTargetWindow never starts after the authenticated native login.
// The earlier start also moves the end earlier, preserving the original TTL.
func (p Profile) DefaultTargetWindow() (time.Time, time.Time) {
	start := p.Attempt.CreatedAt
	if created := p.Login.CreatedAt; !created.IsZero() && created.Before(start) {
		start = created
	}
	end := start.Add(p.Attempt.Deadline.Sub(p.Attempt.CreatedAt))
	if p.Secrets.SessionExpiresAt.Before(end) {
		end = p.Secrets.SessionExpiresAt
	}
	return start, end
}

func validateDefaultTarget(p Profile) error {
	d := p.DefaultTarget
	if d == nil {
		return nil
	}
	if p.Attempt == nil || p.Attempt.BrowserApproval {
		return ErrCorrupt
	}
	public, err := p.Keys.IdentityPublicKey()
	if err != nil {
		return ErrCorrupt
	}
	r, err := coordinator.DecodeEnsureDefaultEnrollmentTargetRequest([]byte(d.Request), coordinator.DefaultTargetRequestMaxBytes)
	start, end := p.DefaultTargetWindow()
	// Frozen requests may have been signed before observing the server offset.
	if r.CreatedAt.Equal(p.Attempt.CreatedAt) {
		start, end = p.Attempt.CreatedAt, p.Attempt.Deadline
	}
	if err != nil || coordinator.VerifyDefaultTargetIdentityProof(r) != nil || r.RequestID != p.Attempt.RequestID || !r.CreatedAt.Equal(start) || r.ExpiresAt.After(end) || r.ExpiresAt.After(p.Secrets.SessionExpiresAt) || r.SessionTokenBinding != coordinator.RegistrationSessionTokenBinding(p.Secrets.Access) || r.IdentityPublicKey != public {
		return ErrCorrupt
	}
	if d.Receipt != "" {
		receipt, err := coordinator.DecodeDefaultEnrollmentTarget([]byte(d.Receipt), coordinator.DefaultTargetMaxBytes)
		if err != nil || receipt.Match(r, receipt.ResolvedAt) != nil || receipt.AccountID != p.Attempt.AccountID || receipt.NetworkID != p.Attempt.NetworkID || p.Secrets.RegistrationID != r.RequestID {
			return ErrCorrupt
		}
	}
	return nil
}

func defaultTargetUpdate(before, after Profile) error {
	if before.DefaultTarget == nil {
		return nil
	}
	if after.DefaultTarget == nil || before.DefaultTarget.Request != after.DefaultTarget.Request || before.DefaultTarget.Receipt != "" && before.DefaultTarget.Receipt != after.DefaultTarget.Receipt || before.Secrets.Access != after.Secrets.Access || before.Secrets.SessionID != after.Secrets.SessionID || before.Secrets.UserID != after.Secrets.UserID || !before.Secrets.SessionExpiresAt.Equal(after.Secrets.SessionExpiresAt) {
		return ErrCorrupt
	}
	return nil
}
