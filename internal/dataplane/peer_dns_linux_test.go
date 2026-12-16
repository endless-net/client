package dataplane

import "testing"

func TestPeerDNSNativeBudget(t *testing.T) {
	for _, router := range []bool{false, true} {
		snap := manyPeerDNSRoutes(t, router)
		plan, err := prepareLinuxFilter(snap, 16, DefaultMaxProtected)
		if err != nil || len(plan.transit)+len(plan.activeResources) != 1025 {
			t.Fatal("dynamic policy", router, err)
		}
		if err := plan.retainDomainGuards(linuxFilterPlan{}, DefaultMaxProtected); err != nil {
			t.Fatal(err)
		}
	}
}
