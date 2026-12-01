package androidvpn

import (
	"net"
	"syscall"
	"time"
)

func (b *Bridge) control(_, _ string, raw syscall.RawConn) error {
	var protectionErr error
	if err := raw.Control(func(fd uintptr) {
		protectionErr = b.Protect(int(fd))
	}); err != nil {
		return err
	}
	return protectionErr
}

// Dialer protects the transport socket before it is connected.
func (b *Bridge) Dialer(timeout time.Duration) *net.Dialer {
	// VpnService leaves DNS on Android's underlying network. The platform
	// resolver knows that network; the Go resolv.conf resolver does not.
	return &net.Dialer{Timeout: timeout, Control: b.control}
}

// ListenConfig protects datagram sockets before binding their local address.
func (b *Bridge) ListenConfig() net.ListenConfig {
	return net.ListenConfig{Control: b.control}
}
