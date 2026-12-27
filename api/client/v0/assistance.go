package clientv0

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/proto"
)

// PendingAssistance belongs to one target IPC stream. Never copy or recreate
// it when a peer retries. A denied or withdrawn offer cannot be reopened.
type PendingAssistance struct {
	invitation atomic.Pointer[RemoteAssistanceInvitation]
}

// NewPendingAssistance creates a fresh challenge from a verified lease.
// The caller sends only the returned copy to the active console user.
func NewPendingAssistance(lease *RemoteAssistanceInvitation, now time.Time) (*PendingAssistance, *RemoteAssistanceInvitation, error) {
	if lease == nil {
		return nil, nil, errors.New("missing assistance invitation")
	}
	i := proto.CloneOf(lease)
	i.Challenge = make([]byte, 32)
	if _, err := rand.Read(i.Challenge); err != nil {
		return nil, nil, err
	}
	if !i.valid(now) {
		return nil, nil, errors.New("invalid assistance invitation")
	}
	p := new(PendingAssistance)
	p.invitation.Store(i)
	return p, proto.CloneOf(i), nil
}

// Consume consumes the first answer, including a denial. Pass nil to withdraw.
// A successful answer does not extend the current device or UI lease.
func (p *PendingAssistance) Consume(d *RemoteAssistanceDecision, now time.Time) bool {
	return p != nil && p.invitation.Swap(nil).Accepts(d, now)
}

// Accepts checks one decision against the server's pending invitation.
// The target must consume the invitation once on its original console IPC stream,
// including on denial, and check its independent lease before enabling any I/O.
func (i *RemoteAssistanceInvitation) Accepts(d *RemoteAssistanceDecision, now time.Time) bool {
	return i.valid(now) && d != nil && len(d.ProtoReflect().GetUnknown()) == 0 &&
		i.SessionId == d.SessionId && i.Protocol == d.AcceptedProtocol && subtle.ConstantTimeCompare(i.Challenge, d.Challenge) == 1
}

func (i *RemoteAssistanceInvitation) valid(now time.Time) bool {
	if i == nil || now.IsZero() || len(i.ProtoReflect().GetUnknown()) != 0 {
		return false
	}
	switch i.Protocol {
	case RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL:
	default:
		return false
	}
	return i.SessionId != "" && i.OperatorUserId != "" && i.SourceNodeId != "" &&
		len(i.Challenge) == 32 && subtle.ConstantTimeCompare(i.Challenge, make([]byte, 32)) == 0 &&
		i.AccessUntil.CheckValid() == nil && now.Before(i.AccessUntil.AsTime())
}
