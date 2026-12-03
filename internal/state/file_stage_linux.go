//go:build linux && !android

package state

import (
	"os"

	"golang.org/x/sys/unix"
)

func (b LinuxBackend) newFileStage() (*os.File, error) {
	dir, err := openLinuxDirectory(b.directory)
	if err != nil {
		return nil, ErrCorrupt
	}
	defer func() { _ = dir.Close() }()
	// O_EXCL with O_TMPFILE prohibits anyone from linking this inode by handle.
	fd, err := unix.Openat(int(dir.Fd()), ".", unix.O_TMPFILE|unix.O_EXCL|unix.O_RDWR|unix.O_CLOEXEC, 0600)
	if err != nil {
		return nil, ErrCorrupt
	}
	return os.NewFile(uintptr(fd), "file-stage"), nil
}
