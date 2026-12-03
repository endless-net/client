package remotechannel

import (
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
)

// A request is charged from the lower time bound of its start. The upper
// uptime bound includes suspend on both supported operating systems.
type window struct {
	start    connectivity.ClockSample
	lifetime time.Duration
}

// Once below the normal rendezvous polling interval, the existing lease
// simply expires. Avoid repeatedly halving a nearly exhausted authorization.
func renewalDelay(left time.Duration) time.Duration {
	if left <= time.Second {
		return left
	}
	return min(limits.HeartbeatInterval, left/2)
}

type channelGuard struct {
	mu      sync.Mutex
	clock   connectivity.Clock
	current func() bool
	w       window
	last    connectivity.ClockSample
	fenced  bool
}

func (g *channelGuard) left() time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.leftLocked()
}

func (g *channelGuard) leftLocked() time.Duration {
	if g.fenced {
		return 0
	}
	s, err := g.clock.Sample()
	if err != nil || !g.current() || s.Wall.Before(g.last.Wall) || s.Uptime < g.last.Uptime {
		g.fenced = true
		return 0
	}
	g.last = s
	left := g.w.remaining(s)
	if left <= 0 {
		g.fenced = true
	}
	return left
}

// A delayed refresh cannot restore a channel once either clock reached the
// old cutoff, even if a later response carries a longer authorization.
func (g *channelGuard) renew(next window) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.leftLocked() <= 0 || next.remaining(g.last) <= 0 {
		g.fenced = true
		return false
	}
	g.w = next
	return true
}

func (w window) remaining(s connectivity.ClockSample) time.Duration {
	if w.start.Epoch == "" || s.Epoch != w.start.Epoch || w.start.Wall.IsZero() || w.start.Uptime < 0 ||
		w.start.UpperUptime < w.start.Uptime || s.Uptime < w.start.Uptime || s.UpperUptime < s.Uptime || s.Wall.Before(w.start.Wall) {
		return 0
	}
	elapsed := max(s.UpperUptime-w.start.Uptime, s.Wall.Sub(w.start.Wall))
	return max(0, w.lifetime-elapsed)
}

func leaseWindow(start, received connectivity.ClockSample, binding *wire.RemoteAccessChannelBinding, lease *wire.RemoteAccessLease) (window, error) {
	deadline, err := limits.Deadline(binding, lease, start.Wall, received.Wall)
	if err != nil {
		return window{}, errChannel
	}
	w := window{start: start, lifetime: deadline.Sub(start.Wall)}
	if w.remaining(received) <= 0 {
		return window{}, errChannel
	}
	return w, nil
}
