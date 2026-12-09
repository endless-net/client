//go:build windows || linux

package app

import (
	"crypto/mldsa"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
)

func TestRemoteTargetListenerFollowsActiveRegistration(t *testing.T) {
	now := time.Unix(1000, 0)
	p := state.Profile{ID: "profile", Keys: state.Keys{IdentityPrivate: make([]byte, mldsa.PrivateKeySize)}, Attempt: &enrollment.Attempt{Phase: enrollment.Registered}, Connection: &state.ConnectionState{Generation: 2, Intent: state.IntentConnected}}
	p.Attempt.NodeID, p.Attempt.NetworkID, p.Attempt.AccountID = "target", "network", "account"
	v := connectivity.Observation{Profile: p.ID, Generation: 2, Intent: state.IntentConnected, Phase: connectivity.PhaseConnected, Local: connectivity.LocalObservation{
		Known: true, Applied: true, MapRevision: 1, Address: "100.64.0.1", Permission: connectivity.Permission{NewFlows: true, ExpiresAt: now.Add(time.Minute)},
	}}
	first, ok := targetKey(p, v, now)
	if !ok {
		t.Fatal("registered target not eligible")
	}
	legacy := p
	legacy.Keys.IdentityPrivate = make([]byte, 64)
	if _, ok := targetKey(legacy, v, now); ok {
		t.Fatal("legacy identity exposed listener")
	}
	for _, change := range []func(*connectivity.Observation){
		func(v *connectivity.Observation) { v.Generation++ }, func(v *connectivity.Observation) { v.Profile = "other" }, func(v *connectivity.Observation) { v.Local.Applied = false },
		func(v *connectivity.Observation) { v.Local.Address = "0.0.0.0" }, func(v *connectivity.Observation) { v.Local.Permission.Revoked = true },
		func(v *connectivity.Observation) { v.Local.ControlUnavailable = true }, func(v *connectivity.Observation) { v.Local.Permission.ExpiresAt = now },
	} {
		other := v
		change(&other)
		if _, ok := targetKey(p, other, now); ok {
			t.Fatal("stale registration exposed listener")
		}
	}
	// A verified update may choose another physical path with a later map
	// revision, while keeping the same authenticated registration and address.
	v.Local.MapRevision++
	if changed, ok := targetKey(p, v, now); !ok || changed != first {
		t.Fatal("map refresh retired the registered target")
	}
	v.Local.Permission.ExpiresAt = time.Time{}
	if changed, ok := targetKey(p, v, now); !ok || changed != first {
		t.Fatal("device without key expiry lost target capability")
	}
	p.Keys.IdentityPrivate[0]++
	second, ok := targetKey(p, v, now)
	if !ok || first == second {
		t.Fatal("registration key replacement retained listener")
	}
}
