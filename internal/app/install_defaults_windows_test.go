//go:build windows

package app

import (
	"testing"

	"github.com/caarlos0/env/v11"
)

func TestWindowsDefaultsAndPartialOverrides(t *testing.T) {
	settings := configEnvironment()
	for name := range windowsDefaults() {
		delete(settings, name)
	}
	c, err := ParseWindows(settings)
	if err != nil || c.StopTimeout.String() != "10s" || c.MaxPending != 4 {
		t.Fatal(c.StopTimeout, c.MaxPending, err)
	}
	settings["ENDLESSNET_CLIENT_MAX_PENDING"] = "5"
	c, err = ParseWindows(settings)
	if err != nil || c.MaxPending != 5 {
		t.Fatal(c.MaxPending, err)
	}
	values := windowsDefaults()
	for _, key := range []string{"ENDLESSNET_CLIENT_MAX_STATE_PLAIN_BYTES", "ENDLESSNET_CLIENT_MAX_STATE_CIPHER_BYTES"} {
		if _, present := values[key]; present {
			t.Fatalf("unexpected state limit in installation defaults: %s", key)
		}
	}
	fixture := configEnvironment()
	for _, key := range []string{"APPROVAL_BASE", "INSTALLATION_ID", "STATE_DIRECTORY", "SERVICE_SID", "ALLOWED_SIDS", "CONTROL_ORIGIN", "CONNECTION_ENDPOINT"} {
		name := "ENDLESSNET_CLIENT_" + key
		if _, present := values[name]; present {
			t.Fatalf("machine/server fact in defaults: %s", key)
		}
		values[name] = fixture[name]
	}
	if _, err := ParseWindows(values); err != nil {
		t.Fatal("installation defaults do not satisfy the producer runtime")
	}
}

func windowsDefaults() map[string]string {
	fields, err := env.GetFieldParamsWithOptions(&Config{}, env.Options{Prefix: "ENDLESSNET_CLIENT_"})
	if err != nil {
		panic(err)
	}
	values := map[string]string{}
	for _, field := range fields {
		if field.DefaultValue != "" {
			values[field.Key] = field.DefaultValue
		}
	}
	return values
}
