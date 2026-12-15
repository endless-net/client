//go:build windows && integration

package state

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

type countedDPAPI struct {
	*DPAPI
	opens int
}

func (d *countedDPAPI) Open(data []byte) ([]byte, error) {
	d.opens++
	return d.DPAPI.Open(data)
}

func TestWindowsObservationPin(t *testing.T) {
	if testing.Short() {
		t.Skip("isolated Windows DPAPI and file sharing fixture")
	}
	dir, sid := protectedDirectory(t)
	open := func() *WindowsBackend {
		b, err := OpenWindows(dir, sid, time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := b.Close(); err != nil {
				t.Error(err)
			}
		})
		return b
	}
	protector, err := NewDPAPI(installation)
	if err != nil {
		t.Fatal(err)
	}
	counted := &countedDPAPI{DPAPI: protector}
	reader, err := New(open(), counted, installation, 1<<20, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	writer, err := New(open(), protector, installation, 1<<20, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err = writer.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = reader.PollConnection(ctx); err != nil {
		t.Fatal(err)
	}
	initial, version, err := reader.LoadObservation(ctx, nil)
	if err != nil || version == nil || initial == nil || initial.Revision != 1 {
		t.Fatal("missing initial revision", err)
	}
	for range 100 {
		if _, err = reader.PollConnection(ctx); err != nil {
			t.Fatal(err)
		}
		if s, id, e := reader.LoadObservation(ctx, version); e != nil || s != nil || id != version {
			t.Fatal("missed reuse", e)
		}
	}
	if counted.opens != 2 {
		t.Fatal("redundant opens", counted.opens)
	}
	path := filepath.Join(dir, "state.bin")
	if f, e := os.OpenFile(path, os.O_WRONLY, 0); e == nil {
		_ = f.Close()
		t.Fatal("pinned file writable")
	}
	if err = writer.Update(ctx, 1, addAttempt); err != nil {
		t.Fatal("external replacement blocked", err)
	}
	next, id, err := reader.LoadObservation(ctx, version)
	if err != nil || id == version || next == nil || next.Revision != 2 || counted.opens != 3 {
		t.Fatal("replacement not observed", err)
	}
	if err = reader.Update(ctx, 2, func(*State) error { return nil }); err != nil || counted.opens != 4 {
		t.Fatal("mutation did not use a single new read", err)
	}
	next, id, err = reader.LoadObservation(ctx, id)
	if err != nil || next == nil || next.Revision != 3 {
		t.Fatal("local replacement missed", err)
	}
	list := WithListRead(ctx)
	before := counted.opens
	done := make(chan struct{}, 10)
	for range cap(done) {
		go func() {
			defer func() { done <- struct{}{} }()
			if owner, e := reader.Owner(WithListRead(ctx)); e != nil || owner != next.OwnerSID {
				t.Error("concurrent owner", e)
			}
		}()
	}
	for range cap(done) {
		<-done
	}
	for range 60 {
		if owner, e := reader.Owner(WithListRead(ctx)); e != nil || owner != next.OwnerSID || owner == "" {
			t.Fatal("wrong list owner", e)
		}
	}
	if counted.opens != before+1 {
		t.Fatal("owner reread", counted.opens-before)
	}
	view, err := reader.LoadListView(list)
	if err != nil {
		t.Fatal(err)
	}
	profile := view.Profiles[profileID]
	if profile.Secrets.RequestProof != "" || len(profile.Keys.IdentityPrivate) != 0 {
		t.Fatal("private data in list")
	}
	profile.Attempt.Phase = ""
	delete(view.Profiles, profileID)
	again, err := reader.LoadListView(list)
	if err != nil || again.Profiles[profileID].Attempt.Phase != next.Profiles[profileID].Attempt.Phase {
		t.Fatal("shared list view", err)
	}

	// Replace from another backend without changing revision or SID length.
	replacement := *next
	replacement.OwnerSID = "S-1-5-21-2"
	replacement.Profiles[profileID].Attempt.Owner = replacement.OwnerSID
	if err = writer.backend.Exclusive(ctx, func(slot Slot) error { return writer.save(ctx, slot, replacement) }); err != nil {
		t.Fatal(err)
	}
	if owner, e := reader.Owner(list); e != nil || owner != replacement.OwnerSID || counted.opens != before+2 {
		t.Fatal("old owner after replacement", e)
	}
	if err = os.Link(path, filepath.Join(dir, "extra")); err != nil {
		t.Fatal(err)
	}
	if _, _, err = reader.LoadObservation(ctx, id); !errors.Is(err, ErrCorrupt) {
		t.Fatal("hardlink ignored", err)
	}
	if owner, e := reader.Owner(list); !errors.Is(e, ErrCorrupt) || owner != "" {
		t.Fatal("cached owner despite hardlink", e)
	}
	if err = os.Remove(filepath.Join(dir, "extra")); err != nil {
		t.Fatal(err)
	}
	if _, err = reader.Owner(list); err != nil {
		t.Fatal(err)
	}
	// Even a same-length replacement must pass DPAPI integrity checks.
	if err = writer.backend.Exclusive(ctx, func(slot Slot) error {
		data, e := slot.Read(writer.maxCipher)
		if e != nil {
			return e
		}
		data[len(data)-1] ^= 1
		return slot.Replace(data)
	}); err != nil {
		t.Fatal(err)
	}
	if owner, e := reader.Owner(list); !errors.Is(e, ErrCorrupt) || owner != "" {
		t.Fatal("owner despite corrupt replacement", e)
	}
	if err = writer.backend.Exclusive(ctx, func(slot Slot) error { return writer.save(ctx, slot, replacement) }); err != nil {
		t.Fatal(err)
	}
	if owner, e := reader.Owner(list); e != nil || owner != replacement.OwnerSID {
		t.Fatal("recovery failed", e)
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;" + sid + ")(A;;FR;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
	if owner, e := reader.Owner(list); !errors.Is(e, ErrCorrupt) || owner != "" {
		t.Fatal("cached owner despite ACL", e)
	}
	if _, err = reader.PollConnection(ctx); !errors.Is(err, ErrCorrupt) {
		t.Fatal("ACL ignored", err)
	}
}
