package clientapp

import (
	"testing"

	"github.com/endless-net/client/internal/state"
)

func TestWindowsStartupAcceptsStoredProfiles(t *testing.T) {
	cfg, err := ParseWindows(configEnvironment())
	if err != nil {
		t.Fatal(err)
	}
	first := "5e510773-e1cf-440f-9224-d0cdf454a185"
	second := "29405e6f-8f39-4fb3-a3d0-6f4ceff5069a"
	s := state.State{
		Version: state.CurrentVersion, InstallationID: cfg.InstallationID, Revision: 3,
		OwnerSID: "S-1-5-18", ActiveProfileID: first,
		Profiles: map[string]state.Profile{
			first:  {ID: first, DisplayName: "Main", ControlOrigin: cfg.ControlOrigin},
			second: {ID: second, DisplayName: "Other", ControlOrigin: cfg.ControlOrigin},
		},
	}
	if err := s.Validate(cfg.InstallationID); err != nil {
		t.Fatal(err)
	}
	protected := ProtectedState{config: cfg}
	if !protected.accepts(s) {
		t.Fatal("existing profiles rejected at startup")
	}
}
