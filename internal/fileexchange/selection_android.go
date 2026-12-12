package fileexchange

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"
)

// AndroidSelections only accepts paths from the dedicated exchange area.
// The enrollment vault is outside the root, including for folder recovery.
type AndroidSelections struct{ Base string }

func (a AndroidSelections) valid(path, kind string) bool {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !ValidName(filepath.Base(path)) {
		return false
	}
	parent := filepath.Dir(path)
	if kind != "folders" {
		if !ValidName(filepath.Base(parent)) {
			return false
		}
		parent = filepath.Dir(parent)
	}
	return parent == filepath.Join(a.Base, kind)
}

func androidOwner(p localipc.Principal) bool {
	return os.Getuid() != 0 && p.SID == "uid:"+strconv.Itoa(os.Getuid())
}

func (a AndroidSelections) Source(ctx context.Context, p localipc.Principal, path string) (*os.File, string, uint64, error) {
	if ctx.Err() != nil || !androidOwner(p) || !a.valid(path, "outbox") {
		return nil, "", 0, ErrAccess
	}
	fd, err := openExchangeAt(unix.AT_FDCWD, path, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NONBLOCK, Resolve: unix.RESOLVE_NO_SYMLINKS})
	if err != nil {
		return nil, "", 0, ErrAccess
	}
	f := os.NewFile(uintptr(fd), "document")
	id, n, err := linuxChildVersion(fd)
	if err != nil {
		_ = f.Close()
		return nil, "", 0, err
	}
	return f, id, n, nil
}

func selectionPair() (*os.File, *net.UnixConn, error) {
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, nil, err
	}
	server := os.NewFile(uintptr(pair[0]), "selection")
	client := os.NewFile(uintptr(pair[1]), "owner")
	c, err := packetSocket(client)
	_ = client.Close()
	if err != nil {
		_ = server.Close()
		return nil, nil, err
	}
	return server, c, nil
}

func (a AndroidSelections) Destination(ctx context.Context, p localipc.Principal, path string) (*Destination, error) {
	if !androidOwner(p) || !a.valid(path, "inbox") {
		return nil, ErrAccess
	}
	parent, tmp, err := LinuxCandidate(path)
	if err != nil {
		return nil, err
	}
	server, c, err := selectionPair()
	if err != nil {
		_ = parent.Close()
		closeCandidate(tmp)
		return nil, err
	}
	go func() {
		defer func() { _ = server.Close() }()
		defer func() { _ = parent.Close() }()
		defer func() { closeCandidate(tmp) }()
		_ = ServeLinuxCandidate(server, parent, tmp, path)
	}()
	return linuxDestinationSocket(ctx, path, c)
}

func (a AndroidSelections) Recover(r state.FileReceipt) (bool, error) {
	if !a.valid(r.Destination, "inbox") {
		return false, ErrAccess
	}
	return RecoverLinuxDestination(r)
}

func (a AndroidSelections) Folder(ctx context.Context, p localipc.Principal, path string) (*Directory, error) {
	if !androidOwner(p) {
		return nil, ErrAccess
	}
	return a.openFolder(ctx, path)
}

func (a AndroidSelections) Restore(ctx context.Context, r state.FolderRoot) (*Directory, error) {
	if r.OSOwner != strconv.Itoa(os.Getuid()) {
		return nil, ErrAccess
	}
	return a.openFolder(ctx, r.Path)
}

func (a AndroidSelections) openFolder(ctx context.Context, path string) (*Directory, error) {
	if !a.valid(path, "folders") {
		return nil, ErrAccess
	}
	fd, err := openExchangeAt(unix.AT_FDCWD, path, &unix.OpenHow{Flags: unix.O_DIRECTORY | unix.O_RDONLY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS})
	if err != nil {
		return nil, ErrAccess
	}
	root := os.NewFile(uintptr(fd), "shared")
	server, c, err := selectionPair()
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	go func() {
		defer func() { _ = server.Close() }()
		defer func() { _ = root.Close() }()
		_ = ServeLinuxDirectory(server, root, path)
	}()
	return openLinuxDirectorySocket(ctx, c, path, "")
}
