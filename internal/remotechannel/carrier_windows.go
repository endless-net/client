package remotechannel

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

func protectCarrierSocket(_, _ string, raw syscall.RawConn) error {
	var socketErr error
	err := raw.Control(func(fd uintptr) {
		socketErr = windows.SetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, ^windows.SO_REUSEADDR, 1)
	})
	return errors.Join(err, socketErr)
}
