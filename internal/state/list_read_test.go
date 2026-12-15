package state

import (
	"testing"

	ms "github.com/endless-net/client/internal/managedsettings"
)

func TestListRequiresStableVersion(t *testing.T) {
	s, b := fixture(t)
	ctx := WithListRead(t.Context())
	if err := s.Update(ctx, 1, addAttempt); err != nil {
		t.Fatal(err)
	}
	if owner, err := s.Owner(ctx); err != nil || owner == "" {
		t.Fatal("missing owner", err)
	}
	if s.list != nil {
		t.Fatal("cached unpinned state")
	}
	b.data[0] ^= 1
	if owner, err := s.Owner(ctx); err == nil || owner != "" {
		t.Fatal("owner from corrupt state")
	}
	if _, err := s.LoadListView(ctx); err == nil {
		t.Fatal("view from corrupt state")
	}
}

func TestListProjectionOwnsMutableData(t *testing.T) {
	a := &ms.Assignment{Fields: ms.Values{ms.AcceptDNS: true}}
	cursor := &MapCursor{PayloadHash: "original"}
	original := State{ActiveProfileID: profileID, DevicePolicy: &ms.Receipt{Active: a, Observed: a, LastApplied: a, Withdrawal: a},
		Profiles: map[string]Profile{profileID: {Preferences: a.Fields, Connection: &ConnectionState{MapCursor: cursor, LastAppliedMap: cursor}}}}
	v := listProjection(original)
	p := v.Profiles[profileID]
	p.Preferences[ms.AcceptDNS] = false
	p.Connection.MapCursor.PayloadHash = ""
	p.Connection.LastAppliedMap.PayloadHash = ""
	r := v.DevicePolicy
	for _, policy := range []*ms.Assignment{r.Active, r.Observed, r.LastApplied, r.Withdrawal} {
		policy.Fields[ms.AcceptDNS] = false
	}
	if !a.Fields[ms.AcceptDNS] || cursor.PayloadHash != "original" {
		t.Fatal("handler mutated cached state")
	}
}
