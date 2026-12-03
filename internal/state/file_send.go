package state

import (
	"time"

	client "github.com/endless-net/client/api/client/v0"
)

// FileSource binds the caller's chosen file to its OS identity. None of its
// fields, apart from the peer's display name and size, leave this installation.
type FileSource struct {
	Path, Identity string
}

type FileSend struct {
	Offer         FileOffer
	Source        FileSource
	ExpiresAt     time.Time
	State         client.FileDeliveryState
	CancelCommand string
	Dispatched    bool `json:",omitempty"`
}

func (p Profile) FileSender(o FileOffer, now time.Time) bool {
	return p.fileParticipant(o, o.SenderUser, o.SenderNode, now)
}

func (s FileSend) Projection() *client.FileDelivery {
	return FileReceipt{Offer: s.Offer, State: s.State}.Projection()
}

func (p Profile) FileDelivery(id string, now time.Time) *client.FileDelivery {
	if r, ok := p.IncomingFiles[id]; ok && p.FileRecipient(r.Offer, now) {
		return r.Projection()
	}
	if s, ok := p.OutgoingFiles[id]; ok && p.FileSender(s.Offer, now) {
		return s.Projection()
	}
	return nil
}

func (s FileSend) Terminal() bool {
	return s.State == FileDelivered || s.State == FileFailed || s.State == FileCancelled || s.State == FileRestricted
}

func validFileSends(p Profile) bool {
	for id, s := range p.OutgoingFiles {
		if _, both := p.IncomingFiles[id]; both || id != s.Offer.Operation || !s.Offer.valid() || !validDestination(s.Source.Path) ||
			s.Source.Identity == "" || len(s.Source.Identity) > 1024 || s.CancelCommand != "" && !validID(s.CancelCommand) {
			return false
		}
		switch s.State {
		case client.FileDeliveryState_FILE_DELIVERY_STATE_PENDING, FilePending, FileAccepted, client.FileDeliveryState_FILE_DELIVERY_STATE_TRANSFERRING,
			client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED, FileDelivered, FileFailed, FileCancelled, FileRestricted:
		default:
			return false
		}
	}
	return true
}

func validSendUpdate(before, after Profile) bool {
	for id, previous := range before.OutgoingFiles {
		next, ok := after.OutgoingFiles[id]
		if !ok || previous.Offer != next.Offer || previous.Source != next.Source || !previous.ExpiresAt.Equal(next.ExpiresAt) ||
			(previous.CancelCommand != "" && previous.CancelCommand != next.CancelCommand) || (previous.Terminal() && previous != next) || previous.Dispatched && !next.Dispatched {
			return false
		}
	}
	for id, s := range after.OutgoingFiles {
		if _, ok := before.OutgoingFiles[id]; !ok && (s.State != client.FileDeliveryState_FILE_DELIVERY_STATE_PENDING || s.CancelCommand != "" || s.Dispatched) {
			return false
		}
	}
	return true
}
