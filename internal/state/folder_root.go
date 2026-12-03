package state

import (
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// A local publication binds one immutable filesystem identity to one user and
// device registration. Separate grants may refer to the same root.
type FolderRoot struct {
	Path, Identity, User, Node, Account, Network, OSOwner string
}
type FolderCommand struct {
	Digest                       [32]byte
	User, Node, Account, Network string
}

func (r FolderRoot) Matches(p Profile, at time.Time) bool {
	o := FileOffer{Account: r.Account, Network: r.Network}
	return p.fileParticipant(o, r.User, r.Node, at)
}
func validFolderRoots(p Profile) bool {
	for id, r := range p.SharedRoots {
		if len(r.OSOwner) > 256 || !utf8.ValidString(r.OSOwner) || strings.ContainsRune(r.OSOwner, 0) || !validID(id) || !filepath.IsAbs(r.Path) || filepath.Clean(r.Path) != r.Path || len(r.Path) > 32767 || !utf8.ValidString(r.Path) || strings.ContainsRune(r.Path, 0) || r.Identity == "" || len(r.Identity) > 1024 || r.User == "" || r.Node == "" || r.Account == "" || r.Network == "" {
			return false
		}
	}
	for id, c := range p.FolderCommands {
		if !validID(id) || c.Digest == [32]byte{} || c.User == "" || c.Node == "" || c.Account == "" || c.Network == "" {
			return false
		}
	}
	return true
}
func validRootUpdate(before, after Profile) bool {
	for id, r := range before.SharedRoots {
		next := after.SharedRoots[id]
		if r.OSOwner == "" {
			r.OSOwner = next.OSOwner
		}
		if next != r {
			return false
		}
	}
	for id, c := range before.FolderCommands {
		if after.FolderCommands[id] != c {
			return false
		}
	}
	return true
}
