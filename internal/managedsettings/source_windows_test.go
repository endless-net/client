package managedsettings

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/sys/windows/registry"
)

func TestMachineStoreValueAndRemoval(t *testing.T) {
	const root = registry.CURRENT_USER
	path := `Software\EndlessNet-024-test-` + uuid.NewString()
	key, existing, err := registry.CreateKey(root, path, registry.SET_VALUE|registry.WOW64_64KEY)
	if err != nil || existing {
		t.Fatalf("isolated registry key: %v", err)
	}
	t.Cleanup(func() {
		if err := key.Close(); err != nil {
			t.Error(err)
		}
		if err := registry.DeleteKey(root, path); err != nil {
			t.Error(err)
		}
	})
	read := func() (*Assignment, error) { return readRegistry(t.Context(), root, path) }
	if value, err := read(); value != nil || err != nil {
		t.Fatalf("empty store: %+v %v", value, err)
	}
	if err := key.SetStringValue("Settings", `{"policy_id":"pilot","revision":1,"fields":{"allow_inbound":false}}`); err != nil {
		t.Fatal(err)
	}
	got, err := read()
	if err != nil || got == nil || got.ID != "pilot" || got.Revision != 1 || got.Fields[AllowInbound] {
		t.Fatalf("machine value: %+v %v", got, err)
	}
	if err := key.SetDWordValue("Settings", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := read(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("registry type accepted: %v", err)
	}
	if err := key.DeleteValue("Settings"); err != nil {
		t.Fatal(err)
	}
	if value, err := read(); value != nil || err != nil {
		t.Fatalf("removed value: %+v %v", value, err)
	}
}
