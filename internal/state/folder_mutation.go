package state

import (
	"strings"
	"time"
	"unicode/utf8"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

// FolderObject names the filesystem identities checked during preparation.
// Both parents may be the same. Paths and identities stay on the owner.
type FolderObject struct{ Object, Parent, DestinationParent, Stash, Previous, Proof string }
type FolderMutation struct {
	Grant, Resource                                           string
	Revision                                                  uint64
	Action                                                    wire.FileOperationAction
	User, Node, Account, Network, Registration, RecipientNode string
	Source, Destination                                       string
	Object                                                    FolderObject
	Attempted, Confirmed, Completed, Cleaned, Reported        bool
}

func (m FolderMutation) IsWrite() bool {
	return m.Action == wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE || m.Action == wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE
}
func (m FolderMutation) Matches(p Profile, at time.Time) bool {
	return m.Registration != "" && p.Secrets.RegistrationID == m.Registration && p.fileParticipant(FileOffer{Account: m.Account, Network: m.Network}, m.User, m.Node, at)
}
func safeRelative(s string) bool {
	if s == "" || len(s) > 4095 || !utf8.ValidString(s) || strings.ContainsAny(s, "\\:\x00") {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}
func validFolderMutations(p Profile) bool {
	for id, m := range p.FolderMutations {
		if !validID(id) || !validID(m.Grant) || !validID(m.Resource) || m.Revision == 0 || m.User == "" || m.Node == "" || m.Account == "" || m.Network == "" || m.Registration == "" || m.RecipientNode == "" || m.RecipientNode == m.Node {
			return false
		}
		if !safeRelative(m.Source) || m.Action == wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME && (!safeRelative(m.Destination) || m.Source == m.Destination) || m.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME && m.Destination != "" {
			return false
		}
		if !m.IsWrite() && m.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME && m.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE {
			return false
		}
		o := m.Object
		if m.Attempted && (o.Object == "" || o.Parent == "" || m.Destination != "" && o.DestinationParent == "") || !m.Attempted && o != (FolderObject{}) || len(o.Object) > 1024 || len(o.Parent) > 1024 || len(o.DestinationParent) > 1024 || len(o.Stash) > 32 || len(o.Previous) > 1024 || len(o.Proof) > 1024 || m.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE && o.Previous != "" {
			return false
		}
		if m.Cleaned && !m.Completed || m.Reported && !m.Confirmed || m.Completed && (!m.Confirmed || !m.Attempted) {
			return false
		}
	}
	return true
}
func validFolderMutationUpdate(before, after Profile) bool {
	for id, m := range before.FolderMutations {
		n, ok := after.FolderMutations[id]
		if !ok {
			return false
		}
		if n.Cleaned != m.Cleaned {
			if m.Cleaned || !m.Completed {
				return false
			}
			m.Cleaned = n.Cleaned
		}
		if n.Reported != m.Reported {
			if m.Reported || !m.Confirmed {
				return false
			}
			m.Reported = n.Reported
		}
		if m.Confirmed && m != n {
			return false
		}
		if !m.Attempted && n.Attempted {
			if n.Confirmed {
				return false
			}
			m.Attempted = true
			m.Object = n.Object
		}
		m.Confirmed, m.Completed = n.Confirmed, n.Completed
		if m != n {
			return false
		}
	}
	for id, m := range after.FolderMutations {
		if _, ok := before.FolderMutations[id]; !ok && (m.Attempted || m.Confirmed) {
			return false
		}
	}
	return true
}
