package app

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/endless-net/client/internal/dataplane"
)

type testNetworkSession struct {
	nativeConnectionSession
	check   func() error
	revoked bool
}

func (s *testNetworkSession) CheckNetwork(context.Context) error { return s.check() }
func (s *testNetworkSession) RevokeSource()                      { s.revoked = true }

func TestNetworkEventsCoalesceWithoutLosingChanges(t *testing.T) {
	events := newNetworkEvents()
	for i := range 1000 {
		events.signal(i == 11)
	}
	<-events.wake
	events.signal(false)
	if n, lost := events.take(); n != 1001 || !lost || len(events.wake) != 0 {
		t.Fatal(n, lost)
	}
	events.signal(false)
	if n, lost := events.take(); n != 1 || lost {
		t.Fatal(n, lost)
	}
}

func TestNetworkMonitorReconcilesCurrentRoute(t *testing.T) {
	var subscribed *networkEvents
	route := "gateway-a"
	closed := false
	d := &connectionDriver{factory: &connectionFactory{config: connectionConfig{WriteBudget: time.Second, RetryInterval: time.Millisecond}}, lifetime: t.Context(), redial: make(chan struct{}, 1)}
	d.factory.network = networkSource{subscribe: func(e *networkEvents) (func() error, error) {
		subscribed = e
		return func() error { closed = true; return nil }, nil
	}, snapshot: func(context.Context) (string, error) {
		if subscribed == nil {
			t.Fatal("snapshot before subscription")
		}
		return route, nil
	}}
	m, err := d.monitorNetwork()
	if err != nil {
		t.Fatal(err)
	}
	checks := 0
	native := &testNetworkSession{check: func() error {
		checks++
		if checks == 1 {
			subscribed.signal(true)
		}
		if checks == 3 {
			return dataplane.ErrNetworkInventory
		}
		return nil
	}}
	reconcile := func() {
		t.Helper()
		select {
		case <-m.wake:
		case <-time.After(time.Second):
			t.Fatal("lost network event")
		}
		if err := m.reconcile(d, native); err != nil {
			t.Fatal(err)
		}
	}
	subscribed.signal(false)
	reconcile()
	if len(d.redial) != 0 {
		t.Fatal("unchanged route redialled")
	}
	route = "gateway-b"
	reconcile()
	if len(d.redial) != 1 {
		t.Fatal("lost change during snapshot")
	}
	<-d.redial
	route = "gateway-c"
	subscribed.signal(false)
	reconcile()
	if m.previous != "gateway-b" || m.retry == nil || len(d.redial) > 0 {
		t.Fatal("failed inventory replaced last known state")
	}
	select {
	case <-m.retry.C:
	case <-time.After(time.Second):
		t.Fatal("missing retry")
	}
	m.signal(false)
	reconcile()
	if len(d.redial) != 1 || m.retry != nil || m.previous != route {
		t.Fatal("failed to recover")
	}
	m.stop(d)
	if !closed {
		t.Fatal("subscription leaked")
	}
}

func TestNetworkMonitorFailureFencesSession(t *testing.T) {
	for _, registration := range []bool{false, true} {
		closed := false
		d := &connectionDriver{lifetime: t.Context(), factory: &connectionFactory{config: connectionConfig{WriteBudget: time.Second, RetryInterval: time.Second, RenewalInterval: time.Hour, ProbeInterval: time.Hour}}}
		d.factory.network = networkSource{subscribe: func(e *networkEvents) (func() error, error) {
			if registration {
				return nil, errors.New("registration")
			}
			e.fail(errors.New("stream stopped"))
			return func() error { closed = true; return nil }, nil
		}, snapshot: func(context.Context) (string, error) { return "gateway", nil }}
		native := &testNetworkSession{}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		err := d.applyMaps(ctx, false, native)
		cancel()
		if err == nil || !native.revoked || closed == registration {
			t.Fatalf("failure=%v revoked=%v closed=%v", err, native.revoked, closed)
		}
	}
}

func TestNetworkEndpointRenewalDoesNotPoll(t *testing.T) {
	d := &connectionDriver{factory: &connectionFactory{}}
	addr := netip.MustParseAddrPort("192.0.2.1:51820")
	lookups := 0
	d.factory.endpoint = func() (netip.AddrPort, error) {
		lookups++
		if lookups == 2 {
			d.invalidateUnderlay()
		}
		return addr, nil
	}
	for range 60 {
		got, err := d.underlayEndpoint()
		if got != addr || err != nil {
			t.Fatal(got, err)
		}
	}
	if lookups != 1 {
		t.Fatal("renewals polled OS", lookups)
	}
	d.invalidateUnderlay()
	if _, err := d.underlayEndpoint(); !errors.Is(err, errUnderlayPending) {
		t.Fatal("stale lookup survived network change", err)
	}
	if got, err := d.underlayEndpoint(); got != addr || err != nil || lookups != 3 {
		t.Fatal("stale lookup was cached", got, err, lookups)
	}
}
