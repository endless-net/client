package dataplane

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestAndroidLeaseSurvivesMapRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newCandidateFixture(t)
		done := make(chan struct{})
		go func() {
			defer close(done)
			waitAndroidLeaseEnd(t.Context(), f.lease, time.Second)
		}()
		synctest.Wait()
		tick := func(wantEnd bool) {
			t.Helper()
			time.Sleep(time.Second)
			synctest.Wait()
			select {
			case <-done:
				if !wantEnd {
					t.Fatal("watcher ended an active tunnel during map refresh")
				}
			default:
				if wantEnd {
					t.Fatal("watcher missed revocation during packet pause")
				}
			}
		}

		f.lease.PausePackets(true)
		tick(false)
		cursor := f.verified.Cursor()
		f.clock.advance(time.Second, time.Second)
		f.snapshot.Revision.Network++
		f.snapshot.Network.Revision = f.snapshot.Revision.Network
		f.refresh(t, &cursor)
		tick(false)
		if f.lease.Permit(true) || f.lease.Permit(false) {
			t.Fatal("packet I/O allowed before map installation finished")
		}
		f.lease.PausePackets(false)
		tick(false)
		if !f.lease.Permit(true) || !f.lease.Permit(false) {
			t.Fatal("traffic did not resume after map installation")
		}
		f.lease.PausePackets(true)
		f.lease.Revoke()
		tick(true)
	})
}
