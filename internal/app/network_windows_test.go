package app

import (
	"testing"
	"time"
)

func TestWindowsNetworkIsIndependentOfTransportTimer(t *testing.T) {
	for _, idle := range []bool{true, false} {
		f := newConnectionBackendFixture(t)
		f.factory.config.ProbeInterval = time.Hour
		if idle {
			f.factory.config.ProbeInterval = time.Millisecond
		}
		f.factory.config.RenewalInterval = time.Hour
		events := make(chan *networkEvents, 1)
		f.factory.network.subscribe = func(e *networkEvents) (func() error, error) { events <- e; return func() error { return nil }, nil }
		owner, err := f.factory.newOwner(t.Context(), workerProfile, 1)
		if err != nil {
			t.Fatal(err)
		}
		d := owner.(*connectionDriver)
		if err := d.Connect(backendOperation(t, f), false); err != nil {
			t.Fatal(err)
		}
		e := <-events
		wait := func(ready func() bool) {
			t.Helper()
			deadline := time.After(3 * time.Second)
			for !ready() {
				select {
				case <-deadline:
					t.Fatal("network event stalled")
				case <-d.done:
					t.Fatal(d.result())
				case <-time.After(time.Millisecond):
				}
			}
		}
		wait(func() bool { return f.native.networkChecks.Load() == 1 })
		if idle {
			wait(func() bool { return f.native.probes.Load() >= 60 })
			if f.native.networkChecks.Load() != 1 {
				t.Fatal("transport timer scanned local network")
			}
		} else {
			e.signal(false)
			wait(func() bool { return f.native.networkChecks.Load() == 2 })
			if f.native.probes.Load() != 0 || f.native.moves.Load() != 0 {
				t.Fatal("LAN event forced probe or redial")
			}
		}
		if err := d.Disconnect(workerCallContext(t)); err != nil {
			t.Fatal(err)
		}
	}
}
