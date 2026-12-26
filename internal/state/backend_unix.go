//go:build darwin || linux

package state

import (
	"context"
	"crypto/cipher"
	"errors"
	"os"
	"time"

	guuid "github.com/google/uuid"
	"golang.org/x/sys/unix"
)

type linuxProtector struct {
	aead cipher.AEAD
	id   string
}

func (p linuxProtector) Seal(plain []byte) ([]byte, error) {
	return p.aead.Seal(nil, nil, plain, []byte(p.id)), nil
}

func (p linuxProtector) Open(sealed []byte) ([]byte, error) {
	return p.aead.Open(nil, nil, sealed, []byte(p.id))
}

const linuxStateFile = "state.sealed"

type LinuxBackend struct{ directory string }
type linuxSlot struct{ directory *os.File }

func (b LinuxBackend) Exclusive(ctx context.Context, operation func(Slot) error) error {
	dir, err := openLinuxDirectory(b.directory)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return operation(linuxSlot{directory: dir})
		}
		if err != unix.EWOULDBLOCK && err != unix.EINTR {
			return ErrCorrupt
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func openLinuxDirectory(directory string) (*os.File, error) {
	fd, err := openStateDirFD(directory)
	if err != nil {
		return nil, ErrCorrupt
	}
	var info unix.Stat_t
	if unix.Fstat(fd, &info) != nil || info.Uid != 0 || info.Mode&07777 != 0700 {
		_ = unix.Close(fd)
		return nil, ErrCorrupt
	}
	return os.NewFile(uintptr(fd), directory), nil
}

// LockLinuxRuntime serializes the service's native effects for its entire
// lifetime. State transactions continue using a separate directory lock.
func LockLinuxRuntime(directory string) (*os.File, error) {
	dir, err := openLinuxDirectory(directory)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()
	fd, err := unix.Openat(int(dir.Fd()), "runtime.lock",
		unix.O_RDWR|unix.O_CREAT|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0600)
	if err != nil {
		return nil, ErrCorrupt
	}
	var info unix.Stat_t
	if unix.Fstat(fd, &info) != nil || info.Uid != 0 || info.Nlink != 1 ||
		info.Mode&unix.S_IFMT != unix.S_IFREG || info.Mode&07777 != 0600 {
		_ = unix.Close(fd)
		return nil, ErrCorrupt
	}
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = unix.Close(fd)
		return nil, ErrStale
	}
	return os.NewFile(uintptr(fd), "runtime.lock"), nil
}

func (s linuxSlot) Read(limit int64) ([]byte, error) { return s.read(linuxStateFile, limit) }

func (s linuxSlot) read(name string, limit int64) ([]byte, error) {
	fd, err := unix.Openat(int(s.directory.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err == unix.ENOENT {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, ErrCorrupt
	}
	f := os.NewFile(uintptr(fd), name)
	defer func() { _ = f.Close() }()
	var info unix.Stat_t
	if unix.Fstat(fd, &info) != nil || info.Uid != 0 || info.Mode&unix.S_IFMT != unix.S_IFREG || info.Mode&07777 != 0600 || info.Nlink != 1 || info.Size <= 0 || info.Size > limit {
		return nil, ErrCorrupt
	}
	data, err := readSlotData(f, limit)
	if err != nil || int64(len(data)) != info.Size {
		clear(data)
		return nil, ErrCorrupt
	}
	return data, nil
}

func (s linuxSlot) Replace(data []byte) error { return s.replace(linuxStateFile, data) }

func (s linuxSlot) replace(name string, data []byte) error {
	id, err := guuid.NewRandom()
	if err != nil {
		return err
	}
	tmp := ".state-" + id.String()
	dir := int(s.directory.Fd())
	fd, err := unix.Openat(dir, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = unix.Unlinkat(dir, tmp, 0) }()
	f := os.NewFile(uintptr(fd), tmp)
	_, writeErr := f.Write(data)
	var syncErr error
	if writeErr == nil {
		syncErr = f.Sync()
	}
	if err := errors.Join(writeErr, syncErr, f.Close()); err != nil {
		return err
	}
	if err := unix.Renameat(dir, tmp, dir, name); err != nil {
		return err
	}
	return s.directory.Sync()
}
