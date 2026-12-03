package state

import (
	"time"

	ipc "github.com/endless-net/client/api/client/v0"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

// SharedFileCommand records the selected destination and authenticated actor.
// A prepared candidate allows recovery when the file was published before
// the final state write. No file name or path is sent to the control plane.
type SharedFileCommand struct {
	Request                                    [32]byte
	Grant, Resource, OwnerNode                 string
	Revision                                   uint64
	Account, Network, User, Node, Registration string
	Destination, Parent, Candidate             string
	Confirmed, Completed, Reported             bool
	Error                                      ipc.ErrorCode
	Action                                     wire.FileOperationAction
	Dispatched                                 bool
}

func (r SharedFileCommand) Matches(p Profile, at time.Time) bool {
	return r.Registration != "" && p.Secrets.RegistrationID == r.Registration &&
		p.fileParticipant(FileOffer{Account: r.Account, Network: r.Network}, r.User, r.Node, at)
}
func (r SharedFileCommand) Result(id string) *ipc.SharedFileResult {
	return &ipc.SharedFileResult{OperationId: id, Completed: r.Completed, OutcomeConfirmed: r.Confirmed, ErrorCode: r.Error}
}
func (r SharedFileCommand) valid() bool {
	if r.Request == [32]byte{} || !validID(r.Grant) || r.Revision == 0 || r.Account == "" || r.Network == "" || r.User == "" || r.Node == "" || r.Registration == "" {
		return false
	}
	switch r.Action {
	case wire.FileOperationAction_FILE_OPERATION_ACTION_UNSPECIFIED: // local read record
		if !validDestination(r.Destination) || r.Dispatched || r.Completed && r.Candidate == "" {
			return false
		}
	case wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME, wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE, wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE, wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE:
		if r.Destination != "" || r.Candidate != "" || r.Reported || r.Dispatched && r.Resource == "" || r.Completed && !r.Dispatched {
			return false
		}
	default:
		return false
	}
	if (r.Resource == "") != (r.OwnerNode == "") || r.Resource != "" && (!validID(r.Resource) || r.OwnerNode == r.Node) {
		return false
	}
	if (r.Parent == "") != (r.Candidate == "") || len(r.Parent) > 1024 || len(r.Candidate) > 1024 || r.Candidate != "" && r.Resource == "" {
		return false
	}
	if r.Reported && (!r.Confirmed || r.Resource == "") || r.Completed && !r.Confirmed {
		return false
	}
	return (r.Confirmed && !r.Completed) == (r.Error != ipc.ErrorCode_ERROR_CODE_UNSPECIFIED)
}
func validSharedFiles(p Profile) bool {
	for id, r := range p.SharedFiles {
		if !validID(id) || !r.valid() {
			return false
		}
		if _, ok := p.IncomingFiles[id]; ok {
			return false
		}
		if _, ok := p.OutgoingFiles[id]; ok {
			return false
		}
	}
	return true
}
func validSharedFileUpdate(before, after Profile) bool {
	for id, r := range before.SharedFiles {
		next, ok := after.SharedFiles[id]
		if !ok {
			return false
		}
		if r.Reported != next.Reported {
			if r.Reported || !r.Confirmed {
				return false
			}
			r.Reported = next.Reported
		}
		if r != next && r.Confirmed {
			return false
		}
		if r.Resource == "" {
			r.Resource, r.OwnerNode = next.Resource, next.OwnerNode
		}
		if r.Dispatched != next.Dispatched {
			if r.Dispatched || before.SharedFiles[id].Resource == "" || next.Confirmed {
				return false
			}
			r.Dispatched = true
		}
		if r.Candidate == "" {
			if next.Candidate != "" && (next.Confirmed || before.SharedFiles[id].Resource == "") {
				return false
			}
			r.Parent, r.Candidate = next.Parent, next.Candidate
		}
		r.Completed, r.Confirmed, r.Error = next.Completed, next.Confirmed, next.Error
		if r != next {
			return false
		}
	}
	for id, r := range after.SharedFiles {
		if _, known := before.SharedFiles[id]; !known && (r.Resource != "" || r.Candidate != "" || r.Dispatched || r.Confirmed) {
			return false
		}
	}
	return true
}
