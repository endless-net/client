//go:build linux

package fileexchange

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/endless-net/client/internal/localipc"
	"golang.org/x/sys/unix"
)

func OpenLinuxSource(ctx context.Context, owner localipc.Principal, _ string) (*os.File, string, uint64, error) {
	f, err := localipc.SelectedLinuxFile(ctx, owner)
	if err != nil {
		return nil, "", 0, ErrAccess
	}
	var stat unix.Stat_t
	flags, err := unix.FcntlInt(f.Fd(), unix.F_GETFL, 0)
	if err != nil || flags&unix.O_PATH != 0 || flags&unix.O_ACCMODE != unix.O_RDONLY || unix.Fstat(int(f.Fd()), &stat) != nil || stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Size < 0 {
		_ = f.Close()
		return nil, "", 0, ErrAccess
	}
	return f, fmt.Sprintf("%x:%x:%d:%d", stat.Dev, stat.Ino, stat.Ctim.Sec, stat.Ctim.Nsec), uint64(stat.Size), nil
}

func selectedDirectoryID(f *os.File, path string) (string, error) {
	var stat unix.Stat_t
	actual, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", f.Fd()))
	if err != nil || !filepath.IsAbs(path) || actual != path || unix.Fstat(int(f.Fd()), &stat) != nil || stat.Mode&unix.S_IFMT != unix.S_IFDIR {
		return "", ErrAccess
	}
	return linuxObjectID(f)
}
