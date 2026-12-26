//go:build android || darwin

package androidvpn

import (
	"sync"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/tunnel-go/wireguard/tun"
)

// FilteredTunnel applies the userspace permissions at the OS boundary.
type FilteredTunnel struct {
	tun.Device
	mu      sync.Mutex
	filter  *DatagramFilter
	managed *InboundPolicy
	clock   connectivity.Clock
}

var _ tun.Device = (*FilteredTunnel)(nil)

func NewFilteredTunnel(device tun.Device, value connectivity.Map, lease *connectivity.Lease, clock connectivity.Clock) (*FilteredTunnel, error) {
	if device == nil || clock == nil {
		return nil, connectivity.ErrConfig
	}
	filter, err := NewDatagramFilter(value, lease)
	if err != nil {
		return nil, err
	}
	return &FilteredTunnel{Device: device, filter: filter, clock: clock}, nil
}

// UpdateMap drops reply state from the previous policy before the next packet.
func (t *FilteredTunnel) UpdateMap(value connectivity.Map, lease *connectivity.Lease) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	filter, err := NewDatagramFilter(value, lease)
	if err == nil {
		err = t.managed.Attach(filter, value)
	}
	if err != nil {
		t.managed.Detach(t.filter)
		t.filter = nil
		return err
	}
	t.filter = filter
	return err
}

func (t *FilteredTunnel) BindPolicy(policy *InboundPolicy, value connectivity.Map) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.managed = policy
	return policy.Attach(t.filter, value)
}

func (t *FilteredTunnel) DropPolicy() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.managed.Detach(t.filter)
}

func (t *FilteredTunnel) allowed(payload []byte, outbound bool) bool {
	sample, err := t.clock.Sample()
	return err == nil && t.filter != nil && t.filter.Allow(payload, outbound, sample.Wall)
}

func (t *FilteredTunnel) Read(slab []byte, packets []tun.ReadPacket) (int, error) {
	for {
		n, err := t.Device.Read(slab, packets)
		if n == 0 {
			return n, err
		}
		p := packets[0]
		payload := slab[p.Offset : p.Offset+p.Size]
		t.mu.Lock()
		allowed := t.allowed(payload, true)
		t.mu.Unlock()
		if allowed {
			return 1, err
		}
		clear(payload)
		if err != nil {
			return 0, err
		}
	}
}

func (t *FilteredTunnel) Write(packets [][]byte, offset int) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for index, packet := range packets {
		if offset < 0 || offset >= len(packet) {
			return index, connectivity.ErrConfig
		}
		if t.allowed(packet[offset:], false) {
			if _, err := t.Device.Write(packets[index:index+1], offset); err != nil {
				return index, err
			}
		}
	}
	return len(packets), nil
}
