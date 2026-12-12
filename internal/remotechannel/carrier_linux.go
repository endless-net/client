//go:build !android

package remotechannel

import (
	"errors"
	"syscall"

	"github.com/endless-net/client/internal/connectivity"
	"golang.org/x/sys/unix"
)

func protectCarrierSocket(_, _ string, raw syscall.RawConn) error {
	var socketErr error
	err := raw.Control(func(fd uintptr) {
		socketErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_MARK, connectivity.RemoteSocketMark)
	})
	return errors.Join(err, socketErr)
}
