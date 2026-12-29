package app

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/diagnostics"
)

// Native readers never call the data plane. One wake represents all changes
// up to take(); arrivals during a snapshot always leave another wake pending.
type networkEvents struct {
	mu     sync.Mutex
	wake   chan struct{}
	failed chan error
	count  uint64
	lost   bool
}

func newNetworkEvents() *networkEvents {
	return &networkEvents{wake: make(chan struct{}, 1), failed: make(chan error, 1)}
}
func (e *networkEvents) signal(lost bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.count++
	e.lost = e.lost || lost
	select {
	case e.wake <- struct{}{}:
	default:
	}
}
func (e *networkEvents) fail(err error) {
	select {
	case e.failed <- err:
	default:
	}
}
func (e *networkEvents) take() (uint64, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// A second signal may have arrived after select received the first.
	select {
	case <-e.wake:
	default:
	}
	n, lost := e.count, e.lost
	e.count, e.lost = 0, false
	return n, lost
}

type networkSource struct {
	subscribe func(*networkEvents) (func() error, error)
	snapshot  func(context.Context) (string, error)
}
type networkMonitor struct {
	*networkEvents
	source      networkSource
	closeSource func() error
	previous    string
	known       bool
	backoff     time.Duration
	retry       *time.Timer
}

func (d *connectionDriver) monitorNetwork() (*networkMonitor, error) {
	m := &networkMonitor{networkEvents: newNetworkEvents(), source: d.factory.network}
	if m.source.subscribe == nil || m.source.snapshot == nil {
		return nil, ErrConnectionWorker
	}
	closeSource, err := m.source.subscribe(m.networkEvents)
	if err != nil {
		d.event("network.watch", "failed", err)
		return nil, err
	}
	m.closeSource = closeSource
	d.event("network.watch", "subscribed", nil)
	ctx, cancel := context.WithTimeout(d.lifetime, d.factory.config.WriteBudget)
	defer cancel()
	m.previous, err = m.source.snapshot(ctx)
	m.known = err == nil
	if err != nil {
		d.event("network.snapshot", "unavailable", err)
	}
	return m, nil
}
func (m *networkMonitor) stop(d *connectionDriver) {
	if m.retry != nil {
		m.retry.Stop()
	}
	if m.closeSource != nil {
		err := m.closeSource()
		d.event("network.watch", "stopped", err)
	}
}
func (m *networkMonitor) reconcile(d *connectionDriver, native nativeConnectionSession) error {
	if m.retry != nil {
		m.retry.Stop()
		m.retry = nil
	}
	count, lost := m.take()
	if lost {
		d.event("network.watch", "overflow", diagnostics.Code("events_lost"))
	}
	d.event("network.change", "checking", nil, "notifications", count, "lost", lost)
	ctx, cancel := context.WithTimeout(d.lifetime, d.factory.config.WriteBudget)
	defer cancel()
	d.invalidateUnderlay()
	err := native.CheckNetwork(ctx)
	if err != nil && !errors.Is(err, dataplane.ErrNetworkInventory) && !errors.Is(err, context.DeadlineExceeded) {
		return nativeConnectionFailure(err, connectivity.FailurePath)
	}
	if err == nil {
		var now string
		now, err = m.source.snapshot(ctx)
		if err == nil {
			changed := !m.known || m.previous != now
			m.known, m.previous = true, now
			m.backoff = 0
			if changed {
				d.event("network.change", "route_changed", nil)
				d.requestRedial()
			} else {
				d.event("network.change", "route_unchanged", nil)
			}
			return nil
		}
	}
	if d.lifetime.Err() != nil {
		return d.lifetime.Err()
	}
	var delay time.Duration
	m.backoff, delay = retryBackoff(m.backoff, d.factory.config.RetryInterval)
	d.event("network.change", "retry", err, "retry_ms", delay.Milliseconds())
	m.retry = time.NewTimer(delay)
	return nil
}

// Endpoint renewals share a successful source selection until the next
// network event. Never publish a stale lookup into a newer epoch.
func (d *connectionDriver) invalidateUnderlay() {
	d.mu.Lock()
	d.routeEpoch++
	d.underlay = netip.AddrPort{}
	d.mu.Unlock()
}

func (d *connectionDriver) underlayEndpoint() (netip.AddrPort, error) {
	d.mu.Lock()
	epoch, cached := d.routeEpoch, d.underlay
	d.mu.Unlock()
	if cached.IsValid() {
		return cached, nil
	}
	addr, err := d.factory.endpoint()
	if err != nil {
		return netip.AddrPort{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.routeEpoch != epoch {
		return netip.AddrPort{}, errUnderlayPending
	}
	d.underlay = addr
	return addr, nil
}
