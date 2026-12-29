//go:build windows

package dataplane

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
)

func TestWintunPresenceRequiresTwoCompleteInventories(t *testing.T) {
	key, err := canonicalGUID(policySession)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name                 string
		installed, present   bool
		allErr, liveErr      error
		wantPresent, phantom bool
	}{
		{"removed", false, false, nil, nil, false, false},
		{"phantom", true, false, nil, nil, false, true},
		{"disabled but present", true, true, nil, nil, true, false},
		{"appears during check", false, true, nil, nil, true, false},
		{"unknown full inventory", false, false, ErrAdapterPermission, nil, false, false},
		{"unknown presence", true, false, nil, ErrAdapterUncertain, false, false},
		{"too many devices", true, false, nil, ErrAdapterLimit, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			ctx := adapterLogContext(t, &buf)
			calls := 0
			got, err := checkWintunPresence(ctx, key, 256, func(_ context.Context, id windows.GUID, limit int, flags windows.DIGCF) (bool, error) {
				calls++
				if id != key || limit != 256 {
					t.Fatal("changed identity or inventory limit")
				}
				if calls == 1 && flags == 0 {
					return test.installed, test.allErr
				}
				if calls == 2 && flags == windows.DIGCF_PRESENT {
					return test.present, test.liveErr
				}
				t.Fatalf("unexpected scan %d flags %d", calls, flags)
				return false, nil
			})
			expected := test.allErr
			if expected == nil {
				expected = test.liveErr
			}
			if got != test.wantPresent || err != expected || test.allErr == nil && calls != 2 {
				t.Fatal(got, err, calls)
			}
			if bytes.Contains(buf.Bytes(), []byte("\"outcome\":\"phantom\"")) != test.phantom || test.phantom && !bytes.Contains(buf.Bytes(), []byte(policySession)) {
				t.Fatal(buf.String())
			}
		})
	}
}

func TestWindowsCleanupJournalStagesAndWait(t *testing.T) {
	for _, cancelWait := range []bool{false, true} {
		c, store, _, guards := cleanupFixture(t)
		var buf bytes.Buffer
		ctx, cancel := context.WithTimeout(adapterLogContext(t, &buf), time.Second)
		calls := 0
		c.adapter = cleanupAdapterFunc(func(_ context.Context, r state.AdapterRecord) error {
			calls++
			if calls == 1 {
				if cancelWait {
					cancel()
				}
				return ErrAdapterCleanupRequired
			}
			return nil
		})
		err := c.Run(ctx, cleanupProfile, policySession, 1)
		cancel()
		if cancelWait {
			if !errors.Is(err, context.Canceled) || store.writes != 0 || guards.removes != 0 {
				t.Fatal("cancelled cleanup changed state", err)
			}
		} else if err != nil || store.value.Profiles[cleanupProfile].Connection.Journal != nil {
			t.Fatal("cleanup failed", err)
		}
		var transitions []string
		decoder := json.NewDecoder(&buf)
		for decoder.More() {
			var e struct {
				Operation, Stage, Outcome string
				GUID                      string `json:"interface_guid"`
				Generation                uint64
				Elapsed                   *int64 `json:"elapsed_ms"`
				Attempts                  int
			}
			if err := decoder.Decode(&e); err != nil {
				t.Fatal(err)
			}
			if e.Operation != "windows.cleanup" && e.Operation != "windows.cleanup.wait" {
				continue
			}
			if e.GUID != policySession || e.Generation != 1 {
				t.Fatal("lost adapter or generation", e)
			}
			if e.Outcome != "started" && e.Outcome != "waiting" && e.Elapsed == nil {
				t.Fatal("missing elapsed time", e)
			}
			if e.Operation == "windows.cleanup.wait" && e.Outcome != "waiting" && e.Attempts == 0 {
				t.Fatal("missing poll count")
			}
			transitions = append(transitions, e.Stage+"/"+e.Outcome)
		}
		want := []string{"cleanup_lock/started", "cleanup_journal/started", "cleanup_adapter_absence/started", "cleanup_adapter_absence/waiting"}
		if cancelWait {
			want = append(want, "cleanup_adapter_absence/interrupted", "cleanup_adapter_absence/cancelled")
		} else {
			want = append(want, "cleanup_adapter_absence/absent", "cleanup_adapter_recheck/success", "cleanup_wfp_preflight/success", "cleanup_wfp_remove/success", "cleanup_retire/success")
		}
		for _, got := range transitions {
			if len(want) > 0 && got == want[0] {
				want = want[1:]
			}
		}
		if len(want) > 0 {
			t.Fatal("missing stages", want, transitions)
		}
	}
}
