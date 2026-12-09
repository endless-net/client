package state

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"testing"
)

func TestCheckFormatNeverConvertsOrResetsPrivateData(t *testing.T) {
	for _, kind := range []string{"current", "unsupported", "retired-key"} {
		t.Run(kind, func(t *testing.T) {
			store, backend, _ := registeredStateFixture(t)
			current, err := store.Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if kind == "unsupported" {
				current.Version = CurrentVersion - 1
			}
			if kind == "retired-key" {
				p := current.Profiles[profileID]
				p.Keys.IdentityPrivate = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{27}, 32))
				current.Profiles[profileID] = p
			}
			raw, err := json.Marshal(current)
			if err != nil {
				t.Fatal(err)
			}
			backend.data, err = store.protector.Seal(raw)
			if err != nil {
				t.Fatal(err)
			}
			sealed := bytes.Clone(backend.data)
			for range 2 {
				err = store.CheckFormat(t.Context())
				if kind == "current" && err != nil || kind != "current" && err == nil {
					t.Fatal("unexpected format acceptance", kind, err)
				}
				if kind == "unsupported" && !errors.Is(err, ErrUnsupportedFormat) {
					t.Fatal("unsupported format not explicit", err)
				}
				if !bytes.Equal(sealed, backend.data) {
					t.Fatal("format check rewrote data")
				}
			}
		})
	}
	store, backend := fixture(t)
	backend.data = nil
	if err := store.CheckFormat(t.Context()); !errors.Is(err, ErrMissing) || backend.data != nil {
		t.Fatal("format check initialized missing state", err)
	}
}
