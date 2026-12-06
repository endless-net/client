package androidvpn

import (
	"fmt"
	"sync"

	"github.com/endless-net/tunnel-go/wireguard/conn"
)

type wireGuardBind struct {
	conn.Bind
	socketFDs conn.PeekLookAtSocketFd
	bridge    *Bridge
	mu        sync.Mutex
}

// WireGuardBind protects the real UDP transport sockets before the WireGuard
// engine receives any read callbacks, including on an engine-driven reopen.
func (b *Bridge) WireGuardBind() conn.Bind {
	// StdNetBind implements descriptor access on Android and defaults to one
	// socket per address family.
	bind := conn.NewStdNetBind().(*conn.StdNetBind)
	return &wireGuardBind{Bind: bind, socketFDs: bind, bridge: b}
}

func (b *wireGuardBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	receive, actualPort, err := b.Bind.Open(port)
	if err != nil {
		return nil, 0, err
	}
	protected := 0
	for _, peek := range []func() (int, error){b.socketFDs.PeekLookAtSocketFd4, b.socketFDs.PeekLookAtSocketFd6} {
		fd, err := peek()
		if err != nil {
			continue
		}
		if err := b.bridge.Protect(fd); err != nil {
			_ = b.Bind.Close()
			return nil, 0, fmt.Errorf("protect WireGuard socket: %w", err)
		}
		protected++
	}
	if protected != len(receive) {
		_ = b.Bind.Close()
		return nil, 0, errBridge
	}
	return receive, actualPort, nil
}

func (b *wireGuardBind) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Bind.Close()
}
