//go:build !android

package fileexchange

import (
	"os"
	"runtime"
	"strconv"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Parent FDs alone do not confine a name mutation if another process moves
// the directory. Landlock checks the hierarchy at the actual filesystem call.
// This short-lived locked thread exits with its restrictions still applied.
func withMutationRoot(root *os.File, fn func() error) error {
	return withRootRights(root, 0, fn)
}

func withRootRights(root *os.File, extra uint64, fn func() error) error {
	result := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		allowed := extra | unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REFER
		handled := allowed | unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_TRUNCATE | unix.LANDLOCK_ACCESS_FS_MAKE_SYM | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK | unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_SOCK
		mask := uint64(handled)
		fd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&mask)), unsafe.Sizeof(mask), 0)
		if errno != 0 {
			result <- ErrAccess
			return
		}
		defer func() { _ = unix.Close(int(fd)) }()
		rule := unix.LandlockPathBeneathAttr{Allowed_access: allowed, Parent_fd: int32(root.Fd())}
		_, _, errno = unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, fd, unix.LANDLOCK_RULE_PATH_BENEATH, uintptr(unsafe.Pointer(&rule)), 0, 0, 0)
		runtime.KeepAlive(root)
		if errno != 0 || unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0) != nil {
			result <- ErrAccess
			return
		}
		_, _, errno = unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, fd, 0, 0)
		if errno != 0 {
			result <- ErrAccess
			return
		}
		result <- fn()
	}()
	return <-result
}

func openExchangeAt(dir int, name string, h *unix.OpenHow) (int, error) {
	return unix.Openat2(dir, name, h)
}

func newCandidate(parent int) (*os.File, error) {
	fd, e := unix.Openat(parent, ".", unix.O_TMPFILE|unix.O_RDWR|unix.O_CLOEXEC, 0600)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(fd), "unpublished-copy"), nil
}
func candidateLinks(flags int, n uint64) bool {
	return n == 0 && flags&unix.O_TMPFILE == unix.O_TMPFILE
}
func closeCandidate(f *os.File) { _ = f.Close() }
func publishCandidate(f *os.File, parent int, name string) error {
	return unix.Linkat(unix.AT_FDCWD, "/proc/self/fd/"+strconv.Itoa(int(f.Fd())), parent, name, unix.AT_SYMLINK_FOLLOW)
}
