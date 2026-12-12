package fileexchange

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// The unprivileged helper checks the selected root on each lookup. An O_PATH
// handle identifies and checks the object before a regular file is opened.
func reopenLinuxRoot(root *os.File, base string) (*os.File, error) {
	fd, err := openExchangeAt(unix.AT_FDCWD, base, &unix.OpenHow{Flags: unix.O_DIRECTORY | unix.O_RDONLY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS})
	if err != nil {
		return nil, ErrAccess
	}
	reopened := os.NewFile(uintptr(fd), "selected-root")
	id, e := linuxObjectID(reopened)
	want, e2 := linuxObjectID(root)
	if e != nil || e2 != nil || id != want {
		_ = reopened.Close()
		return nil, ErrAccess
	}
	return reopened, nil
}

func linuxChildVersion(fd int) (string, uint64, error) {
	var stat unix.Stat_t
	if unix.Fstat(fd, &stat) != nil || stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Nlink != 1 || stat.Size < 0 {
		return "", 0, ErrAccess
	}
	return fmt.Sprintf("%x:%x:%x:%d:%d", stat.Dev, stat.Ino, stat.Size, stat.Ctim.Sec, stat.Ctim.Nsec), uint64(stat.Size), nil
}

func readLinuxDirectoryPart(ctx context.Context, root *os.File, base, rel string, offset uint64, length uint32) (ReadPart, error) {
	if rel == "." || path.IsAbs(rel) || path.Clean(rel) != rel {
		return ReadPart{}, ErrAccess
	}
	for _, c := range strings.Split(rel, "/") {
		if !ValidName(c) {
			return ReadPart{}, ErrAccess
		}
	}
	verified, err := reopenLinuxRoot(root, base)
	if err != nil {
		return ReadPart{}, err
	}
	defer func() { _ = verified.Close() }()
	how := &unix.OpenHow{Flags: unix.O_PATH | unix.O_CLOEXEC, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_XDEV | unix.RESOLVE_NO_SYMLINKS}
	object, err := openExchangeAt(int(verified.Fd()), rel, how)
	if err != nil {
		return ReadPart{}, ErrAccess
	}
	defer func() { _ = unix.Close(object) }()
	id, size, err := linuxChildVersion(object)
	if err != nil {
		return ReadPart{}, err
	}
	file, err := os.Open("/proc/self/fd/" + strconv.Itoa(object))
	if err != nil {
		return ReadPart{}, ErrAccess
	}
	defer func() { _ = file.Close() }()
	part, err := readRegularPart(file, size, id, offset, length)
	if err != nil {
		return ReadPart{}, err
	}
	again, err := reopenLinuxRoot(root, base)
	if err != nil {
		return ReadPart{}, err
	}
	defer func() { _ = again.Close() }()
	check, err := openExchangeAt(int(again.Fd()), rel, how)
	if err != nil {
		return ReadPart{}, ErrAccess
	}
	defer func() { _ = unix.Close(check) }()
	latest, _, e := linuxChildVersion(check)
	if e != nil || latest != id {
		return ReadPart{}, ErrIntegrity
	}
	return part, ctx.Err()
}

func encodePart(p ReadPart) []byte {
	data := make([]byte, 40, 40+len(p.Data))
	copy(data, p.Version[:])
	binary.BigEndian.PutUint64(data[32:], p.Size)
	return append(data, p.Data...)
}
