package dataplane

import (
	"context"
	"errors"
	"testing"

	"github.com/endless-net/client/internal/connectivity"
)

func TestPeerDNSNativeBudget(t *testing.T) {
	snap := manyPeerDNSRoutes(t, false)
	plan, err := filterPlan(snap, "de305d54-75b4-431b-adb2-eb6b9e546014", 1, 1, 16, DefaultMaxProtected, false)
	if err != nil || plan.resourceCount != 1025 {
		t.Fatal("host routes charged to static peer budget", plan.resourceCount, err)
	}
	if _, err = filterPlan(snap, "de305d54-75b4-431b-adb2-eb6b9e546014", 1, 1, 65536, 1, false); err == nil {
		t.Fatal("lost static limit")
	}
}

func TestPeerDNSPreflightDoesNotTearDownSession(t *testing.T) {
	s, _, _, m, _, _, _, _, _ := wiredSessionFixture(t)
	if err := startSessionFixture(t, s, m); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Stop(context.Background()) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.planFilters = func(context.Context, connectivity.Map, string, uint64, uint32, int, int, bool) (FilterPlan, error) {
		return FilterPlan{}, ErrPolicyLimit
	}
	var mutated bool
	err := s.refreshProjection(t.Context(), m, true, true, &mutated)
	if !errors.Is(err, ErrPolicyLimit) || mutated || s.stopped || !s.lease.Permissions().NewFlows || m.Cursor() != s.current.Cursor() {
		t.Fatal("preflight affected live session", mutated, err)
	}
}
