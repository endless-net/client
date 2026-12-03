package app

import (
	"context"
	"crypto/ed25519"
	"io"

	files "github.com/endless-net/client/api/client/files/v1"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

type directoryKey struct {
	profile, resource string
	root              state.FolderRoot
}

func (f *fileTransfers) publishDirectory(profile, resource string, root state.FolderRoot, dir *fileexchange.Directory) {
	_ = f.attachDirectory(directoryKey{profile: profile, resource: resource, root: root}, dir, true)
}

func (f *fileTransfers) attachDirectory(k directoryKey, dir *fileexchange.Directory, replace bool) error {
	f.mu.Lock()
	if !replace && (f.lifetime == nil || f.lifetime.Err() != nil) {
		f.mu.Unlock()
		dir.Close()
		return fileexchange.ErrAccess
	}
	if f.directories == nil {
		f.directories = make(map[directoryKey]*fileexchange.Directory)
	}
	old := f.directories[k]
	if old != nil && !replace {
		f.mu.Unlock()
		dir.Close()
		return nil
	}
	f.directories[k] = dir
	f.mu.Unlock()
	if old != nil {
		old.Close()
	}
	f.notify()
	return nil
}

// restoreDirectory accepts a fresh handle from the selecting OS user. Replays
// keep the first live handle and leave the durable grant command unchanged.
func (f *fileTransfers) restoreDirectory(ctx context.Context, p state.Profile, resource string, open func() (*fileexchange.Directory, error)) error {
	root, ok := p.SharedRoots[resource]
	if !ok || root.OSOwner == "" || !root.Matches(p, f.now()) || ctx.Err() != nil {
		return fileexchange.ErrAccess
	}
	if f.directory(p, resource) != nil {
		return nil
	}
	dir, err := open()
	if dir == nil {
		return fileexchange.ErrAccess
	}
	if err != nil || dir.Identity != root.Identity || dir.OSOwner != root.OSOwner {
		dir.Close()
		return fileexchange.ErrAccess
	}
	current, release, err := f.folderProfile(ctx, p)
	if err != nil {
		dir.Close()
		return err
	}
	defer release()
	if current.SharedRoots[resource] != root || !root.Matches(current, f.now()) {
		dir.Close()
		return fileexchange.ErrAccess
	}
	return f.attachDirectory(directoryKey{profile: p.ID, resource: resource, root: root}, dir, false)
}

func (f *fileTransfers) dropDirectories(active string) {
	var closed []*fileexchange.Directory
	f.mu.Lock()
	for k, d := range f.directories {
		if k.profile != active {
			closed = append(closed, d)
			delete(f.directories, k)
		}
	}
	f.mu.Unlock()
	for _, d := range closed {
		d.Close()
	}
}

func (f *fileTransfers) directory(p state.Profile, resource string) *fileexchange.Directory {
	root, ok := p.SharedRoots[resource]
	if !ok || !root.Matches(p, f.now()) {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.directories[directoryKey{profile: p.ID, resource: resource, root: root}]
}

func (f *fileTransfers) folderAuthority(ctx context.Context, p state.Profile, a control.FileAccess) (ed25519.PrivateKey, fileexchange.PeerLease, error) {
	dir := f.directory(p, a.Resource)
	if dir == nil || !f.peerAvailable(p, a.RecipientNode) {
		return nil, fileexchange.PeerLease{}, fileexchange.ErrAccess
	}
	switch a.Action {
	case wire.FileOperationAction_FILE_OPERATION_ACTION_LIST, wire.FileOperationAction_FILE_OPERATION_ACTION_READ:
	case wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE, wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE:
		if dir.PrepareWrite == nil {
			return nil, fileexchange.PeerLease{}, fileexchange.ErrAccess
		}
	case wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME, wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE:
		if dir.Change == nil {
			return nil, fileexchange.PeerLease{}, fileexchange.ErrAccess
		}
	default:
		return nil, fileexchange.PeerLease{}, fileexchange.ErrAccess
	}
	key, err := p.FileEndpointKey(a.Operation)
	if err != nil {
		return nil, fileexchange.PeerLease{}, err
	}
	lease, ready, err := f.folderDecision(ctx, p, a, key)
	if err != nil || !ready {
		clear(key)
		if err == nil {
			err = errPeerPending
		}
		return nil, fileexchange.PeerLease{}, err
	}
	return key, lease, nil
}

func (f *fileTransfers) folderForRPC(ctx context.Context, b *files.FileOperationBinding, action wire.FileOperationAction) (state.Profile, *fileexchange.Directory, func(), error) {
	if b == nil {
		return state.Profile{}, nil, nil, fileexchange.ErrAccess
	}
	f.mu.Lock()
	a, found := f.folderOps[b.OperationId]
	profile := f.incomingProfile
	f.mu.Unlock()
	if !found || a.Grant != b.GrantId || a.Resource != b.ResourceId || a.Revision != b.GrantRevision || a.Action != action {
		return state.Profile{}, nil, nil, fileexchange.ErrAccess
	}
	s, err := f.store.Load(ctx)
	p := s.Profiles[profile]
	release := func() { clearConnectionKeys(s) }
	if err != nil || s.ActiveProfileID != profile {
		release()
		return state.Profile{}, nil, nil, fileexchange.ErrAccess
	}
	key, lease, err := f.folderAuthority(ctx, p, a)
	clear(key)
	d := f.directory(p, a.Resource)
	if err != nil || d == nil || fileexchange.VerifyChannel(ctx, lease, f.now()) != nil {
		release()
		return state.Profile{}, nil, nil, fileexchange.ErrAccess
	}
	return p, d, release, nil
}

func (f *fileTransfers) CheckRead(ctx context.Context, b *files.FileOperationBinding) error {
	return f.checkFolderStream(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_READ)
}

func (f *fileTransfers) checkFolderStream(ctx context.Context, b *files.FileOperationBinding, action wire.FileOperationAction) error {
	// The signed work poll cancels active streams when the grant changes or
	// the control path fails. Enforce this fence, expiry and the local route
	// on every chunk. Open and EOF also require a fresh signed decision.
	f.mu.Lock()
	a, ok := f.folderOps[b.GetOperationId()]
	profile := f.incomingProfile
	f.mu.Unlock()
	if !ok || a.Action != action || a.Resource != b.GetResourceId() || a.Grant != b.GetGrantId() || a.Revision != b.GetGrantRevision() || ctx.Err() != nil {
		return fileexchange.ErrAccess
	}
	s, e := f.store.Load(ctx)
	defer clearConnectionKeys(s)
	p := s.Profiles[profile]
	if e != nil || s.ActiveProfileID != profile || f.directory(p, a.Resource) == nil || !f.peerAvailable(p, a.RecipientNode) {
		return fileexchange.ErrAccess
	}
	return nil
}

func (f *fileTransfers) ConfirmRead(ctx context.Context, b *files.FileOperationBinding) error {
	_, _, release, err := f.folderForRPC(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_READ)
	if err == nil {
		release()
	}
	return err
}

func (f *fileTransfers) OpenRead(ctx context.Context, b *files.FileOperationBinding, path string) (io.ReadCloser, uint64, error) {
	_, d, release, err := f.folderForRPC(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_READ)
	if err != nil {
		return nil, 0, err
	}
	defer release()
	return d.OpenRead(ctx, path)
}

func (f *fileTransfers) listDirectory(ctx context.Context, b *files.FileOperationBinding, path string, size uint32, token string) ([]*ipc.SharedFolderEntry, string, error) {
	access := func() (state.Profile, *fileexchange.Directory, func(), error) {
		return f.folderForRPC(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_LIST)
	}
	p, d, release, err := access()
	if err != nil {
		return nil, "", err
	}
	defer release()
	entries, next, err := fileexchange.FolderPage(ctx, d, p.FileTLSSeed, b, path, size, token)
	if err != nil {
		return nil, "", err
	}
	_, latest, releaseLatest, err := access()
	if err != nil {
		return nil, "", err
	}
	releaseLatest()
	if latest != d {
		return nil, "", fileexchange.ErrAccess
	}
	return entries, next, nil
}
