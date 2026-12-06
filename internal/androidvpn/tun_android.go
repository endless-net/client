package androidvpn

import (
	"errors"
	"io"
	"os"
	"sync"

	"github.com/endless-net/tunnel-go/wireguard/tun"
)

// Tunnel adapts the already configured VpnService packet descriptor. Android
// owns interface settings, so the engine never changes MTU or queries TUN flags.
type Tunnel struct {
	file      *os.File
	mtu       int
	events    chan tun.Event
	closeOnce sync.Once
	closeErr  error
}

var _ tun.Device = (*Tunnel)(nil)

func NewTunnel(file *os.File, mtu int) (*Tunnel, error) {
	if file == nil || mtu < 576 || mtu > 65535 {
		return nil, errors.New("invalid Android VPN tunnel configuration")
	}
	return &Tunnel{file: file, mtu: mtu, events: make(chan tun.Event)}, nil
}

func (t *Tunnel) Read(slab []byte, packets []tun.ReadPacket) (int, error) {
	const offset = tun.ReadPacketSpacing
	if len(slab) < t.mtu+2*offset || len(packets) == 0 {
		return 0, tun.ErrTooManySegments
	}
	n, err := t.file.Read(slab[offset : offset+t.mtu])
	if n == 0 {
		return 0, err
	}
	packets[0] = tun.ReadPacket{Offset: offset, Size: n}
	return 1, err
}

func (t *Tunnel) Write(packets [][]byte, offset int) (int, error) {
	for index, packet := range packets {
		if offset < 0 || offset >= len(packet) || len(packet)-offset > t.mtu {
			return index, errors.New("invalid Android VPN packet")
		}
		payload := packet[offset:]
		n, err := t.file.Write(payload)
		if err != nil {
			return index, err
		}
		if n != len(payload) {
			return index, io.ErrShortWrite
		}
	}
	return len(packets), nil
}

func (t *Tunnel) File() *os.File           { return t.file }
func (t *Tunnel) MTU() (int, error)        { return t.mtu, nil }
func (*Tunnel) Name() (string, error)      { return "endlessnet-android", nil }
func (t *Tunnel) Events() <-chan tun.Event { return t.events }
func (*Tunnel) BatchSize() int             { return 1 }

func (t *Tunnel) Close() error {
	t.closeOnce.Do(func() {
		t.closeErr = t.file.Close()
		close(t.events)
	})
	return t.closeErr
}
