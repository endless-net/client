package fileexchange

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"sort"

	"github.com/endless-net/client/internal/state"

	files "github.com/endless-net/client/api/client/files/v1"
	ipc "github.com/endless-net/client/api/client/v0"
)

// Directory is a capability obtained from the selecting OS principal. List
// returns the smallest limit children after an exclusive UTF-8 name.
type Directory struct {
	// PrepareWrite creates an unpublished object with the sharing user's
	// authority. Publish checks the original root and parent again.
	Drain        func(context.Context, string) error
	PrepareWrite func(context.Context, string, string, bool) (*Destination, error)
	CleanWrite   func(context.Context, string, state.FolderObject) error
	DiscardWrite func(context.Context, string, state.FolderObject) (bool, error)
	RecoverWrite func(context.Context, string, state.FolderObject) (bool, error)

	RecoverChange func(context.Context, string, string, state.FolderObject, bool) (completed, known bool, err error)
	// A nil expectation inspects both endpoints. A commit checks those
	// exact objects again in the scoped OS provider before changing names.
	Change   func(context.Context, string, string, *state.FolderObject) (state.FolderObject, error)
	Identity string
	OSOwner  string
	Alive    func() bool // Optional liveness check for a user-session helper.
	List     func(context.Context, string, string, int) ([]*ipc.SharedFolderEntry, error)
	Read     ReadDirectoryPart
	Close    func()
}

// collectChildren keeps at most one page, even in a very large directory.
// inspect obtains metadata relative to the selected root under the user's
// identity and excludes entries not representable by this protocol.
func collectChildren(ctx context.Context, dir *os.File, after string, limit int, inspect func(string) (*ipc.SharedFolderEntry, error)) ([]*ipc.SharedFolderEntry, error) {
	if limit < 1 || limit > 101 || after != "" && !ValidName(after) {
		return nil, ErrProtocol
	}
	var page []*ipc.SharedFolderEntry
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		names, err := dir.Readdirnames(64)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, ErrStorage
		}
		for _, name := range names {
			if !ValidName(name) || name <= after || len(page) == limit && name >= page[limit-1].Name {
				continue
			}
			i := sort.Search(len(page), func(i int) bool { return page[i].Name >= name })
			if i < len(page) && page[i].Name == name {
				continue
			}
			entry, e := inspect(name)
			if e != nil {
				return nil, e
			}
			if entry == nil {
				continue
			}
			if len(page) < limit {
				page = append(page, nil)
			}
			copy(page[i+1:], page[i:])
			page[i] = entry
		}
		if errors.Is(err, io.EOF) {
			return page, nil
		}
	}
}

// The continuation belongs to the human grant, its revision and this
// directory. Each page has a separate operation ID and peer authorization.
func FolderPage(ctx context.Context, d *Directory, seed []byte, b *files.FileOperationBinding, path string, size uint32, token string) ([]*ipc.SharedFolderEntry, string, error) {
	if d == nil || len(seed) != 32 || !validBinding(b) || size == 0 || size > 100 {
		return nil, "", ErrAccess
	}
	mac := func(name string) []byte {
		h := hmac.New(sha256.New, seed)
		_, _ = io.WriteString(h, "endlessnet.folder.page.v1\x00"+b.GrantId+"\x00"+b.ResourceId+"\x00"+path+"\x00")
		var n [12]byte
		binary.BigEndian.PutUint64(n[:8], b.GrantRevision)
		binary.BigEndian.PutUint32(n[8:], size)
		_, _ = h.Write(n[:])
		_, _ = io.WriteString(h, name)
		return h.Sum(nil)
	}
	after := ""
	if token != "" {
		if len(token) > 4096 {
			return nil, "", ErrProtocol
		}
		raw, e := base64.RawURLEncoding.DecodeString(token)
		if e != nil || len(raw) <= sha256.Size {
			return nil, "", ErrProtocol
		}
		after = string(raw[sha256.Size:])
		if !ValidName(after) || !hmac.Equal(raw[:sha256.Size], mac(after)) {
			return nil, "", ErrAccess
		}
	}
	entries, err := d.List(ctx, path, after, int(size)+1)
	if err != nil {
		return nil, "", err
	}
	if len(entries) > int(size)+1 {
		return nil, "", ErrProtocol
	}
	for _, e := range entries {
		if e == nil || !ValidName(e.Name) || e.Name <= after {
			return nil, "", ErrProtocol
		}
		after = e.Name
	}
	next := ""
	if len(entries) > int(size) {
		entries = entries[:size]
		name := entries[len(entries)-1].Name
		next = base64.RawURLEncoding.EncodeToString(append(mac(name), name...))
	}
	return entries, next, ctx.Err()
}
