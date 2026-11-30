//go:build windows

package main

import (
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/endless-net/client/internal/clientapp"

	"golang.org/x/sys/windows"
)

func TestInstalledSettingsWithAndWithoutOverrideFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	for _, override := range []bool{false, true} {
		if override {
			if err := os.WriteFile(path, []byte(`{"ENDLESSNET_CLIENT_CONNECTION_LISTEN_PORT":"52888","ENDLESSNET_CLIENT_LOG_LEVEL":"debug"}`), 0600); err != nil {
				t.Fatal(err)
			}
		}
		settings, err := loadInstalledSettings(dir, "11111111-1111-4111-8111-111111111111", "S-1-5-21-123", func() (netip.Addr, error) { return netip.MustParseAddr("192.0.2.1"), nil })
		if err != nil {
			t.Fatal(err)
		}
		c, err := clientapp.ParseWindows(settings)
		if err != nil {
			t.Fatal(err)
		}
		if override && (c.Endpoint != "192.0.2.1:52888" || c.LogLevel != "debug") || !override && (c.Endpoint != "192.0.2.1:51820" || c.LogLevel != "info") {
			t.Fatal(c.Endpoint, c.LogLevel)
		}
	}
}

func TestExistingPublicProfileAndExplicitEndpoint(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const id = "ac87bff3-60e3-42ac-84d1-5963dfc89198"
	write("launch-policy.json", `{"control_origin":"https://api.endlessnet.ru","profile_id":"`+id+`"}`)
	write("config.json", `{"ENDLESSNET_CLIENT_CONNECTION_ENDPOINT":"192.0.2.5:52000"}`)
	address := func() (netip.Addr, error) { t.Fatal("explicit endpoint triggered discovery"); return netip.Addr{}, nil }
	settings, err := loadInstalledSettings(dir, "11111111-1111-4111-8111-111111111111", "S-1-5-21-123", address)
	if err != nil {
		t.Fatal(err)
	}
	c, err := clientapp.ParseWindows(settings)
	if err != nil || c.Endpoint != "192.0.2.5:52000" {
		t.Fatal(c.Endpoint, err)
	}
	write("config.json", "null")
	if _, err := loadInstalledSettings(dir, "", "", address); err == nil {
		t.Fatal("malformed override file accepted")
	}
}

func TestInstalledEnvironmentRefusesInteractiveCaller(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if user.User.Sid.String() == "S-1-5-18" {
		t.Skip("ordinary caller boundary")
	}
	if values, err := installedEnvironment(); err == nil || values != nil {
		t.Fatal("interactive process read installed service configuration")
	}
}
