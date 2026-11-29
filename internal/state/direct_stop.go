package state

import "time"

// DirectStopReadback is a local observation of the entire stopped adapter.
// Its timestamp is fixed before contacting the control plane. A challenge
// fenced after this observation requires a new readback.
type DirectStopReadback struct {
	Account, Network, Node, Registration string
	DeviceKeyHash                        [32]byte
	Generation                           uint64
	VerifiedAt                           time.Time
}

func (r DirectStopReadback) Matches(p Profile) bool {
	return p.Connection != nil && p.Attempt != nil && r.Account != "" && r.Network != "" && r.Node != "" &&
		r.Registration != "" && r.Generation > 0 && r.Generation <= p.Connection.Generation && !r.VerifiedAt.IsZero() &&
		r.Account == p.Attempt.AccountID && r.Network == p.Attempt.NetworkID && r.Node == p.Attempt.NodeID &&
		r.Registration == p.Secrets.RegistrationID && r.DeviceKeyHash == p.Attempt.DeviceKeyHash && r.DeviceKeyHash != ([32]byte{})
}
