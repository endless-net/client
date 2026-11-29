package clientapp

import (
	"testing"

	"github.com/endless-net/client/internal/state"
)

func TestWindowsStartupAcceptsProfilesAboveCreationLimit(t *testing.T) {
	cfg, err := ParseWindows(configEnvironment())
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxProfiles = 1
	first := cfg.DefaultProfileID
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
		t.Fatal("existing profiles rejected at startup after lowering creation limit")
	}
}
