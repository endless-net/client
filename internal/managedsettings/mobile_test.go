package managedsettings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAndroidRestrictionChannelDistinguishesRemovalFromPending(t *testing.T) {
	dir := t.TempDir()
	if _, err := ReadAndroidApp(dir); !errors.Is(err, ErrPending) {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "managed-settings.json")
	for _, tc := range []struct {
		state, assignment string
		want              error
		present           bool
	}{
		{"unsupported", "", ErrUnsupportedProfile, false}, {"pending", "", ErrPending, false}, {"invalid", "", ErrInvalid, false},
		{"managed", "", nil, false}, {"managed", `{"policy_id":"work","revision":2,"fields":{"allow_inbound":false}}`, nil, true},
		{"managed", `{"policy_id":"work","revision":3,"fields":{"accept_dns":false}}`, ErrUnsupported, false},
	} {
		payload := map[string]string{"state": tc.state}
		if tc.assignment != "" {
			payload["settings"] = tc.assignment
		}
		bytes, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, bytes, 0600); err != nil {
			t.Fatal(err)
		}
		a, err := ReadAndroidApp(dir)
		if !errors.Is(err, tc.want) || (a != nil) != tc.present {
			t.Fatal(tc, a, err)
		}
		if a != nil && (a.ID != "work" || a.Revision != 2 || a.Fields[AllowInbound]) {
			t.Fatal(a)
		}
	}
}
