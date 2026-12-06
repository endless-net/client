package dataplane

import (
	"net/netip"
	"sync"
	"time"

	"github.com/endless-net/tunnel-go/wireguard/conn"
)

type windowsInterfaceBind interface {
	conn.Bind
	BindSocketToInterface4(uint32, bool) error
}

// A primary WireGuard socket is shared by peers on potentially different
// interfaces. Keep interface selection and the corresponding send together.
type windowsOuterBind struct {
	conn.Bind
	mu         sync.Mutex
	interfaces map[netip.Addr]uint32
	checked    time.Time
	pinned     windowsInterfaceBind
	index      func(netip.Addr) (uint32, error)
}

func (b *windowsOuterBind) pin() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	outer, ok := b.Bind.(windowsInterfaceBind)
	if !ok {
		return ErrConfiguration
	}
	b.pinned = outer
	return nil
}

func (b *windowsOuterBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Bind.Open(port)
}

func (b *windowsOuterBind) Send(bufs [][]byte, peer conn.Endpoint, offset int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pinned == nil {
		return b.Bind.Send(bufs, peer, offset)
	}
	if peer == nil {
		return ErrNoAuthority
	}
	index, err := b.index(peer.DstIP())
	if err != nil || index == 0 {
		return ErrIPConflict
	}
	if err := b.pinned.BindSocketToInterface4(index, false); err != nil {
		return ErrIPConflict
	}
	return b.Bind.Send(bufs, peer, offset)
}

func (b *windowsOuterBind) writeFrom(buf []byte, peer netip.AddrPort, source netip.Addr, _ uint32, deadline time.Time) (uint32, error) {
	w, ok := b.Bind.(sourceWriter)
	if !ok {
		return 0, ErrConfiguration
	}
	b.mu.Lock()
	if time.Since(b.checked) >= 3*time.Second || b.interfaces == nil {
		interfaces, err := LANIPv4Interfaces()
		if err != nil {
			b.mu.Unlock()
			return 0, err
		}
		b.interfaces, b.checked = interfaces, time.Now()
	}
	index := b.interfaces[source]
	b.mu.Unlock()
	if index == 0 {
		return 0, ErrNoAuthority
	}
	return w.writeFrom(buf, peer, source, index, deadline)
}
