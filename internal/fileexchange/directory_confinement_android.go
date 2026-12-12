package fileexchange

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Android app processes cannot use openat2. Walk private storage one
// component at a time with pinned parents. O_PATH can open a symlink
// itself even with O_NOFOLLOW, so check the final handle too.
func openExchangeAt(dir int, name string, h *unix.OpenHow) (int, error) {
	if h.Mode != 0 || h.Resolve&unix.RESOLVE_NO_SYMLINKS == 0 || h.Resolve&^uint64(beneath) != 0 || h.Flags&(unix.O_CREAT|unix.O_TRUNC|unix.O_WRONLY|unix.O_RDWR) != 0 {
		return -1, unix.EINVAL
	}
	owned := -1
	defer func() {
		if owned >= 0 {
			_ = unix.Close(owned)
		}
	}()
	if filepath.IsAbs(name) {
		if dir != unix.AT_FDCWD || h.Resolve != unix.RESOLVE_NO_SYMLINKS {
			return -1, unix.EXDEV
		}
		fd, e := unix.Open("/", unix.O_DIRECTORY|unix.O_PATH|unix.O_CLOEXEC, 0)
		if e != nil {
			return -1, e
		}
		owned, dir = fd, fd
		name = name[1:]
	} else if dir < 0 {
		return -1, unix.EINVAL
	}
	var parent unix.Stat_t
	if h.Resolve&unix.RESOLVE_NO_XDEV != 0 {
		if e := unix.Fstat(dir, &parent); e != nil {
			return -1, e
		}
	}
	for {
		part, rest, more := strings.Cut(name, "/")
		if part == "" || part == ".." {
			return -1, unix.EINVAL
		}
		flags := int(h.Flags)
		if more {
			flags = unix.O_PATH | unix.O_DIRECTORY
		}
		fd, e := unix.Openat(dir, part, flags|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		if e != nil {
			return -1, e
		}
		if owned >= 0 {
			_ = unix.Close(owned)
		}
		owned = fd
		var st unix.Stat_t
		if e = unix.Fstat(fd, &st); e != nil {
			return -1, e
		}
		if st.Mode&unix.S_IFMT == unix.S_IFLNK {
			return -1, unix.ELOOP
		}
		if h.Resolve&unix.RESOLVE_NO_XDEV != 0 && parent.Dev != st.Dev {
			return -1, unix.EXDEV
		}
		if !more {
			owned = -1
			return fd, nil
		}
		dir, name = fd, rest
	}
}

// Only app-owned private shares qualify. No external storage, SAF trees
// or other local users can move directories across this boundary.
func withMutationRoot(root *os.File, fn func() error) error {
	fd := int(root.Fd())
	var st unix.Stat_t
	path, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil || unix.Fstat(fd, &st) != nil || int(st.Uid) != os.Getuid() || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&0022 != 0 || !privateDataPath(path) || !strings.HasSuffix(filepath.Dir(path), "/no_backup/exchange/folders") || !ValidName(filepath.Base(path)) {
		return ErrAccess
	}
	return fn()
}

func withRootRights(root *os.File, _ uint64, fn func() error) error {
	return withMutationRoot(root, fn)
}

// Android denies hard-link publication. Stage outside every shared root,
// then publish the same inode atomically without replacing an existing name.
func newCandidate(parent int) (*os.File, error) {
	path, e := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", parent))
	base, rel, ok := strings.Cut(path, "/no_backup/exchange/")
	if e != nil || !ok || !privateDataPath(base) || (!strings.HasPrefix(rel, "inbox/") && !strings.HasPrefix(rel, "folders/")) {
		return nil, ErrAccess
	}
	stage := filepath.Join(base, "no_backup", "exchange", ".staging")
	if err := os.MkdirAll(stage, 0700); err != nil {
		return nil, err
	}
	return os.CreateTemp(stage, "incoming-")
}
func candidateLinks(_ int, n uint64) bool { return n == 1 }
func closeCandidate(f *os.File)           { _ = os.Remove(f.Name()); _ = f.Close() }
func publishCandidate(f *os.File, parent int, name string) error {
	info, e := f.Stat()
	src, err := os.Lstat(f.Name())
	if e != nil || err != nil || !os.SameFile(info, src) {
		return ErrAccess
	}
	return unix.Renameat2(unix.AT_FDCWD, f.Name(), parent, name, unix.RENAME_NOREPLACE)
}

func privateDataPath(path string) bool {
	return strings.HasPrefix(path, "/data/user/") || strings.HasPrefix(path, "/data/data/")
}
