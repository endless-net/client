package state

import (
	"errors"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
)

var ErrFileConflict = errors.New("file command conflicts with the recorded decision")
var ErrFileRestricted = errors.New("file operation restricted")

// FileOffer is the immutable result of pairing a verified grant with metadata
// received on the authorized peer connection. The control service sees no name.
type FileOffer struct {
	Operation, Grant, Resource                           string
	Revision                                             uint64
	Account, Network                                     string
	SenderUser, SenderNode, RecipientUser, RecipientNode string
	Name                                                 string
	Size                                                 uint64
}

type FileReceipt struct {
	Offer                        FileOffer
	State                        client.FileDeliveryState
	AcceptCommand, CancelCommand string
	Destination                  string
	Reported                     bool `json:",omitempty"`
	// Private OS identity of the selected parent, captured under the caller's
	// rights. The publisher must match it again before making the copy visible.
	DestinationParent string
	// Identity of the complete target-volume candidate, recorded before the
	// exclusive publish. Recovery can recognize a save whose IPC reply was lost.
	Publication string `json:",omitempty"`
}

const (
	FilePending    = client.FileDeliveryState_FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE
	FileAccepted   = client.FileDeliveryState_FILE_DELIVERY_STATE_ACCEPTED
	FileCancelled  = client.FileDeliveryState_FILE_DELIVERY_STATE_CANCELLED
	FileDelivered  = client.FileDeliveryState_FILE_DELIVERY_STATE_DELIVERED
	FileRestricted = client.FileDeliveryState_FILE_DELIVERY_STATE_RESTRICTED
	FileFailed     = client.FileDeliveryState_FILE_DELIVERY_STATE_FAILED
)

func (o FileOffer) valid() bool {
	return validID(o.Operation) && validID(o.Grant) && validID(o.Resource) && o.Revision != 0 &&
		o.Account != "" && o.Network != "" && o.SenderUser != "" && o.RecipientUser != "" &&
		o.SenderNode != "" && o.RecipientNode != "" && o.SenderNode != o.RecipientNode &&
		o.Name != "" && len(o.Name) <= 255 && utf8.ValidString(o.Name) && o.Size <= 1<<30
}

// FileRecipient requires the current human and device registration. Reusing a
// profile after account, network or registration changes must not expose history.
func (p Profile) FileRecipient(o FileOffer, now time.Time) bool {
	return p.fileParticipant(o, o.RecipientUser, o.RecipientNode, now)
}

func (p Profile) fileParticipant(o FileOffer, user, node string, now time.Time) bool {
	s, err := p.CurrentSession()
	return err == nil && s.Access != "" && now.Before(s.ExpiresAt) && s.UserID == user &&
		p.Attempt != nil && p.Attempt.NodeID == node && p.Attempt.AccountID == o.Account && p.Attempt.NetworkID == o.Network &&
		p.Attempt.Phase == enrollment.Registered
}

func (p *Profile) ReceiveOffer(o FileOffer) (FileReceipt, bool, error) {
	if !o.valid() {
		return FileReceipt{}, false, ErrCorrupt
	}
	if previous, ok := p.IncomingFiles[o.Operation]; ok {
		if previous.Offer != o {
			return FileReceipt{}, false, ErrFileConflict
		}
		return previous, false, nil
	}
	if p.IncomingFiles == nil {
		p.IncomingFiles = make(map[string]FileReceipt)
	}
	r := FileReceipt{Offer: o, State: FilePending}
	p.IncomingFiles[o.Operation] = r
	return r, true, nil
}

func validDestination(path string) bool {
	return filepath.IsAbs(path) && filepath.Clean(path) == path && filepath.Dir(path) != path && len(path) <= 32767 &&
		utf8.ValidString(path) && !strings.ContainsRune(path, 0)
}

// DecideFile returns changed=false for an identical retry, even if the transfer
// subsequently completed. A reused command cannot select a different path.
func (r *FileReceipt) DecideFile(command, destination string, accept bool) (bool, error) {
	if !validID(command) || (accept && !validDestination(destination)) || (!accept && destination != "") {
		return false, ErrFileConflict
	}
	if command == r.AcceptCommand || command == r.CancelCommand {
		if accept && command == r.AcceptCommand && r.Destination == destination || !accept && command == r.CancelCommand {
			return false, nil
		}
		return false, ErrFileConflict
	}
	if r.Publication != "" {
		return false, ErrFileRestricted
	}
	if r.State != FilePending && (accept || r.State != FileAccepted) {
		return false, ErrFileRestricted
	}
	if accept {
		r.AcceptCommand, r.Destination, r.State = command, destination, FileAccepted
	} else {
		r.CancelCommand, r.State = command, FileCancelled
	}
	return true, nil
}

func (r FileReceipt) Projection() *client.FileDelivery {
	o := r.Offer
	d := &client.FileDelivery{OperationId: o.Operation, State: r.State, Sender: &client.FileRecipient{UserId: o.SenderUser, NodeId: o.SenderNode},
		Recipient: &client.FileRecipient{UserId: o.RecipientUser, NodeId: o.RecipientNode}, DisplayName: o.Name, SizeBytes: o.Size}
	if r.State == FileAccepted && r.Publication != "" {
		d.State = client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED
	}
	if r.State == FileDelivered {
		d.ReceivedLocalPath = r.Destination
	}
	return d
}

func validFileReceipts(p Profile) bool {
	for id, r := range p.IncomingFiles {
		if r.Reported && !r.Reportable() {
			return false
		}
		if r.Publication != "" && (r.AcceptCommand == "" || len(r.Publication) > 1024) {
			return false
		}
		if r.Offer.Operation != id || !r.Offer.valid() || (r.CancelCommand != "" && !validID(r.CancelCommand)) ||
			(r.AcceptCommand != "" && (!validID(r.AcceptCommand) || !validDestination(r.Destination))) ||
			(r.Destination != "") != (r.AcceptCommand != "") ||
			(r.DestinationParent != "") != (r.AcceptCommand != "") || len(r.DestinationParent) > 1024 {
			return false
		}
		switch r.State {
		case FilePending:
			if r.AcceptCommand != "" || r.CancelCommand != "" {
				return false
			}
		case FileAccepted, FileDelivered:
			if r.AcceptCommand == "" || r.CancelCommand != "" {
				return false
			}
		case FileCancelled:
			if r.CancelCommand == "" || r.CancelCommand == r.AcceptCommand {
				return false
			}
		case FileRestricted, FileFailed:
			if r.CancelCommand != "" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func validFileUpdate(before, after Profile) bool {
	for id, previous := range before.IncomingFiles {
		next, ok := after.IncomingFiles[id]
		if previous.Publication != next.Publication && (previous.Publication != "" || previous.State != FileAccepted || next.State != FileAccepted) {
			return false
		}
		if previous.Reported != next.Reported {
			if previous.Reported || !previous.Reportable() {
				return false
			}
			// The acknowledgment may only advance an existing terminal record.
			previous.Reported = true
		}
		if !ok || next.Offer != previous.Offer ||
			previous.AcceptCommand != "" && (next.AcceptCommand != previous.AcceptCommand || next.Destination != previous.Destination || next.DestinationParent != previous.DestinationParent) {
			return false
		}
		switch previous.State {
		case FilePending:
			if next.State == FileDelivered {
				return false
			}
		case FileAccepted:
			if next.State == FilePending {
				return false
			}
		default:
			if next != previous {
				return false
			}
		}
	}
	for id, r := range after.IncomingFiles {
		if _, exists := before.IncomingFiles[id]; !exists && r.State != FilePending {
			return false
		}
	}
	return true
}

func (r FileReceipt) Reportable() bool {
	return r.State == FileDelivered || r.State == FileCancelled || r.State == FileFailed
}
