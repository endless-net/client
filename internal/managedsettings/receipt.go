package managedsettings

import (
	"errors"
	"maps"
	"time"
)

// Receipt records the last trusted observation. LastApplied is retained when a
// newer read fails or after removal, so the owner can correlate the operation.
type Receipt struct {
	Observed      *Assignment `json:",omitempty"`
	LastApplied   *Assignment `json:",omitempty"`
	ObservedAt    time.Time
	LastAppliedAt time.Time
	State         ObservationState
	Reason        string `json:",omitempty"`
	// Retain the actual lock across a failed read, separately from the receipt
	// of a previous assignment that has already been authoritatively removed.
	Active *Assignment `json:",omitempty"`
	// A versioned withdrawal must also fence replay of its previous assignment.
	Withdrawal *Assignment `json:",omitempty"`
}

type ObservationState string

const (
	Unconfirmed ObservationState = "unconfirmed"
	Applied     ObservationState = "applied"
	Removed     ObservationState = "removed"
	Failed      ObservationState = "failed"
	Unsupported ObservationState = "unsupported"
	Unassigned  ObservationState = "unassigned"
)

var ErrPending = errors.New("device policy delivery pending")
var ErrNoSession = errors.New("managed packet filter has no active session")
var ErrStale = errors.New("device policy revision was replaced")

func sameAssignment(a, b *Assignment) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ID == b.ID && a.Revision == b.Revision && maps.Equal(a.Fields, b.Fields)
}

func (r *Receipt) Valid() bool {
	if r == nil {
		return true
	}
	if !r.Withdrawal.valid() || r.Withdrawal != nil && len(r.Withdrawal.Fields) != 0 || !r.Active.valid() || !r.LastApplied.valid() || !r.Observed.valid() || r.ObservedAt.IsZero() ||
		(r.LastApplied == nil) != r.LastAppliedAt.IsZero() || r.Active != nil && !sameAssignment(r.Active, r.LastApplied) {
		return false
	}
	switch r.State {
	case Applied:
		return r.Reason == "" && r.Active != nil && sameAssignment(r.Active, r.Observed)
	case Removed:
		return r.Reason == "" && r.Active == nil && (r.Observed == nil || len(r.Observed.Fields) == 0) && r.LastApplied != nil
	case Unassigned:
		return r.Reason == "" && r.Active == nil && (r.Observed == nil || len(r.Observed.Fields) == 0) && r.LastApplied == nil
	case Unconfirmed, Failed, Unsupported:
		return r.Reason != "" && len(r.Reason) <= 128
	default:
		return false
	}
}

// Observe is called under the reconciliation lock. Caller persists the returned
// receipt after apply has reached the enforcement boundary. An OS read and an
// apply failure both preserve the previously confirmed restriction.
func (prior Receipt) Observe(next *Assignment, readErr error, at time.Time, apply func(*Assignment) error) (Receipt, error) {
	prior.ObservedAt = at.UTC()
	prior.Observed = next
	watermark := prior.LastApplied
	if prior.Withdrawal != nil && next != nil && prior.Withdrawal.ID == next.ID {
		watermark = prior.Withdrawal
	}
	switch {
	case errors.Is(readErr, ErrUnsupported):
		prior.State, prior.Reason = Unsupported, "client.policy.unsupported"
	case errors.Is(readErr, ErrPending):
		prior.State, prior.Reason = Unconfirmed, "client.policy.pending"
	case readErr != nil:
		prior.State, prior.Reason = Failed, "client.policy.read_failed"
	case next != nil && watermark != nil && next.ID == watermark.ID &&
		(next.Revision < watermark.Revision || next.Revision == watermark.Revision && !sameAssignment(next, watermark)):
		prior.State, prior.Reason = Failed, "client.policy.stale_revision"
		readErr = ErrStale
	default:
		// Reconcile even an identical snapshot; the live network map or session
		// may have changed since the last observation.
		active := next
		if next != nil && len(next.Fields) == 0 {
			active = nil
		}
		if err := apply(active); err != nil {
			prior.State, prior.Reason = Failed, "client.policy.apply_failed"
			if errors.Is(err, ErrPending) || errors.Is(err, ErrNoSession) {
				prior.State, prior.Reason = Unconfirmed, "client.policy.pending"
			}
			return prior, err
		}
		if next != nil {
			prior.Withdrawal = nil
			if active == nil {
				prior.Withdrawal = next
			}
		}
		prior.Active = active
		prior.Reason = ""
		switch {
		case active != nil:
			prior.State, prior.LastApplied, prior.LastAppliedAt = Applied, next, at.UTC()
		case prior.LastApplied != nil:
			prior.State = Removed
		default:
			prior.State = Unassigned
		}
	}
	return prior, readErr
}
