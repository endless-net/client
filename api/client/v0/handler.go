package clientv0

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/proto"
)

// PendingOffer belongs to one target IPC stream. Never copy or recreate
// it when a peer retries. A denied or withdrawn offer cannot be reopened.
type PendingOffer struct {
	invitation atomic.Pointer[HandlerOffer]
}

// NewPendingOffer creates a fresh challenge from a verified lease.
// The caller sends only the returned copy to the authenticated handler process.
func NewPendingOffer(lease *HandlerOffer, now time.Time) (*PendingOffer, *HandlerOffer, error) {
	if lease == nil {
		return nil, nil, errors.New("missing handler offer")
	}
	i := proto.CloneOf(lease)
	i.Challenge = make([]byte, 32)
	if _, err := rand.Read(i.Challenge); err != nil {
		return nil, nil, err
	}
	if !i.valid(now) {
		return nil, nil, errors.New("invalid handler offer")
	}
	p := new(PendingOffer)
	p.invitation.Store(i)
	return p, proto.CloneOf(i), nil
}

// Consume consumes the first answer, including a denial. Pass nil to withdraw.
// A successful answer does not extend the current device or process lease.
func (p *PendingOffer) Consume(d *HandlerDecision, now time.Time) bool {
	return p != nil && p.invitation.Swap(nil).Accepts(d, now)
}

// Accepts checks one decision against the server's pending invitation.
// The target must consume the invitation once on its original handler IPC stream,
// including on denial, and check its independent lease before enabling any I/O.
func (i *HandlerOffer) Accepts(d *HandlerDecision, now time.Time) bool {
	return i.valid(now) && d != nil && len(d.ProtoReflect().GetUnknown()) == 0 &&
		i.SessionId == d.SessionId && i.ActionId == d.AcceptedActionId && subtle.ConstantTimeCompare(i.Challenge, d.Challenge) == 1
}

func (i *HandlerOffer) valid(now time.Time) bool {
	if i == nil || now.IsZero() || len(i.ProtoReflect().GetUnknown()) != 0 {
		return false
	}
	r := i.Resource
	return r != nil && len(r.ProtoReflect().GetUnknown()) == 0 &&
		r.AccountId != "" && r.NetworkId != "" && r.TargetNodeId != "" && r.TargetRegistrationId != "" &&
		r.ResourceId != "" && r.Revision != 0 && i.HandlerId != "" && i.ActionId != "" &&
		i.SourceRegistrationId != "" && i.SessionId != "" && i.OperatorUserId != "" && i.SourceNodeId != "" &&
		len(i.Challenge) == 32 && subtle.ConstantTimeCompare(i.Challenge, make([]byte, 32)) == 0 &&
		i.AccessUntil.CheckValid() == nil && now.Before(i.AccessUntil.AsTime())
}
