package clientv0

import "bytes"

// ValidBinding checks the local application's input before looking up the protected
// attempt. The daemon separately verifies the live OS owner and stored secret.
func (view *StreamAttachment) ValidBinding() bool {
	return validSessionLoginUUID(view.GetAttemptId()) && validSessionLoginUUID(view.GetProfile().GetProfileId()) &&
		len(view.GetAttachSecret()) == 32 && !bytes.Equal(view.GetAttachSecret(), make([]byte, 32)) && len(view.ProtoReflect().GetUnknown()) == 0 &&
		len(view.GetProfile().ProtoReflect().GetUnknown()) == 0
}

// ValidProof checks the phase and revision before forwarding anything to Identity.
// The shell identity, attempt owner, deadlines and one-shot use are enforced by Core.
func (req *ConfirmAccessRequest) ValidProof(current *AccessSnapshot) bool {
	if req == nil || current == nil || req.RequestId == "" || req.AttemptId == "" || req.AttemptId != current.AttemptId ||
		req.ExpectedRevision == 0 || req.ExpectedRevision != current.Revision || len(req.ProtoReflect().GetUnknown()) != 0 {
		return false
	}
	switch current.Phase {
	case AccessPhase_ACCESS_PHASE_AWAITING_START:
		return req.GetApproveStart()
	case AccessPhase_ACCESS_PHASE_AWAITING_STEP_UP:
		code := req.GetTotpCode()
		if len(code) != 6 {
			return false
		}
		for _, c := range code {
			if c < '0' || c > '9' {
				return false
			}
		}
		return true
	default:
		return false
	}
}
