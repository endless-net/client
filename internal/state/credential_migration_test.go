package state

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestV6CredentialUpgradePreservesInitialDataWithoutInventingRenewal(t *testing.T) {
	store, backend, _ := registeredStateFixture(t)
	before, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	old := before
	old.Version = 6
	raw, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	backend.data, err = store.protector.Seal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Upgrade(t.Context()); err != nil {
		t.Fatal(err)
	}
	after, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if after.Version != CurrentVersion || after.Revision != before.Revision+1 || !reflect.DeepEqual(before.Profiles, after.Profiles) || before.InstallationID != after.InstallationID || before.OwnerSID != after.OwnerSID {
		t.Fatal("upgrade changed registration, identity or initial credential")
	}
	p := after.Profiles[profileID]
	if p.ActiveSession != nil || p.SessionRefresh != nil {
		t.Fatal("migration invented current authority or an operation")
	}
	if err = store.Upgrade(t.Context()); err != nil {
		t.Fatal(err)
	}
	again, err := store.Load(t.Context())
	if err != nil || again.Revision != after.Revision {
		t.Fatal("migration repeated a completed upgrade", err)
	}
}

func TestV9UpgradeDropsObsoleteSecretsAndPreservesRegisteredDevice(t *testing.T) {
	store, backend, _ := registeredStateFixture(t)
	before, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(before)
	if err != nil {
		t.Fatal(err)
	}
	var disk map[string]any
	if err = json.Unmarshal(raw, &disk); err != nil {
		t.Fatal(err)
	}
	disk["Version"] = 9
	p := disk["Profiles"].(map[string]any)[profileID].(map[string]any)
	p["Secrets"].(map[string]any)["NodeCredential"] = "legacy-secret"
	p["Attempt"].(map[string]any)["CredentialEnds"] = "2026-01-01T00:00:00Z"
	p["NodeRenewal"] = map[string]any{"Request": "legacy-request"}
	p["ActiveNodeCredential"] = map[string]any{"Receipt": "legacy-receipt"}
	raw, err = json.Marshal(disk)
	if err != nil {
		t.Fatal(err)
	}
	backend.data, err = store.protector.Seal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Upgrade(t.Context()); err != nil {
		t.Fatal(err)
	}
	after, err := store.Load(t.Context())
	if err != nil || after.Version != CurrentVersion || !reflect.DeepEqual(before.Profiles, after.Profiles) {
		t.Fatal("lost registered profile during upgrade", err)
	}
	raw, err = store.protector.Open(backend.data)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(raw)
	for _, field := range []string{"NodeCredential", "NodeRenewal", "CredentialEnds", "legacy-secret"} {
		if bytes.Contains(raw, []byte(field)) {
			t.Fatalf("retained obsolete field %s", field)
		}
	}
}

func TestV10UpgradeLeavesManagedSettingsUnassigned(t *testing.T) {
	store, backend, _ := registeredStateFixture(t)
	before, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	before.Version = 10
	raw, err := json.Marshal(before)
	if err != nil {
		t.Fatal(err)
	}
	backend.data, err = store.protector.Seal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Upgrade(t.Context()); err != nil {
		t.Fatal(err)
	}
	after, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if after.Version != CurrentVersion || after.Revision != before.Revision+1 || after.DevicePolicy != nil ||
		!reflect.DeepEqual(before.Profiles, after.Profiles) || after.InstallationID != before.InstallationID {
		t.Fatal("upgrade lost a profile or invented a managed assignment")
	}
}
