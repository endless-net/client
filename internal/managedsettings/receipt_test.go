package managedsettings

import (
	"errors"
	"testing"
	"time"
)

func TestFailedReadAndAuthoritativeRemoval(t *testing.T) {
	at := time.Unix(100, 0)
	assigned := &Assignment{"fleet", 3, Values{AllowInbound: false}}
	accept := func(*Assignment) error { return nil }
	ok, err := (Receipt{}).Observe(assigned, nil, at, accept)
	if err != nil || ok.State != Applied || ok.Active != assigned {
		t.Fatalf("first assignment: %+v %v", ok, err)
	}
	for _, failure := range []error{ErrInvalid, ErrPending, ErrUnsupported} {
		next, err := ok.Observe(nil, failure, at.Add(time.Second), func(*Assignment) error {
			t.Fatal("applied an untrusted read")
			return nil
		})
		if err == nil || next.Active != assigned || next.LastAppliedAt != ok.LastAppliedAt || next.Observed != nil {
			t.Fatalf("lost lock after %v: %+v", err, next)
		}
	}
	changed := &Assignment{"fleet", 3, Values{AllowInbound: true}}
	if next, err := ok.Observe(changed, nil, at, accept); !errors.Is(err, ErrStale) || next.Active != assigned {
		t.Fatalf("reused revision: %+v %v", next, err)
	}
	failed, err := ok.Observe(nil, nil, at, func(*Assignment) error { return errors.New("filter busy") })
	if err == nil || failed.State != Failed || failed.Active != assigned {
		t.Fatalf("unconfirmed removal: %+v %v", failed, err)
	}
	removed, err := failed.Observe(nil, nil, at, accept)
	if err != nil || removed.State != Removed || removed.Active != nil || removed.LastApplied != assigned {
		t.Fatalf("removal receipt: %+v %v", removed, err)
	}
	lost, _ := removed.Observe(nil, ErrPending, at, accept)
	if lost.Active != nil {
		t.Fatal("failed read resurrected removed assignment")
	}
}

func TestEmptySnapshotRemovesLastField(t *testing.T) {
	at := time.Now()
	receipt, err := (Receipt{}).Observe(&Assignment{"machine", 1, Values{AllowInbound: false}}, nil, at, func(*Assignment) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	empty := &Assignment{"machine", 2, Values{}}
	removed, err := receipt.Observe(empty, nil, at.Add(time.Second), func(a *Assignment) error {
		if a != nil {
			t.Fatal("empty assignment still active")
		}
		return nil
	})
	if err != nil || !removed.Valid() || removed.State != Removed || removed.Active != nil || removed.LastApplied.Revision != 1 || removed.Observed.Revision != 2 {
		t.Fatal(removed, err)
	}
	stale, err := removed.Observe(receipt.Active, nil, at.Add(2*time.Second), func(*Assignment) error { t.Fatal("replayed withdrawn assignment"); return nil })
	if !errors.Is(err, ErrStale) || stale.Active != nil {
		t.Fatal(stale, err)
	}

}
