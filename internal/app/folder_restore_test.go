package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
)

func TestFolderRestoreRequiresTheOriginalObjectAndOperatingSystemUser(t *testing.T) {
	const folder = "1462410f-b88c-4828-84f9-2779ba2b2a77"
	const session = "96f829fe-7c04-4872-bd7c-6aeeb635dade"
	now := time.Now().UTC()
	path := t.TempDir()
	store, _ := workerStorePrepared(t, func(p *state.Profile) {
		p.Secrets.UserID, p.Secrets.SessionID = "native", session
		p.Secrets.Access, p.Secrets.Renewal = strings.Repeat("a", 43), strings.Repeat("r", 43)
		p.Secrets.SessionExpiresAt, p.Secrets.RenewalExpiresAt = now.Add(time.Hour), now.Add(2*time.Hour)
		p.SharedRoots = map[string]state.FolderRoot{folder: {Path: path, Identity: "bound-directory", OSOwner: "selecting-user", User: "native",
			Node: p.Attempt.NodeID, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID}}
	})
	s, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p := s.Profiles[s.ActiveProfileID]
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	f := fileTransfers{store: store, now: func() time.Time { return now }, lifetime: ctx}
	t.Run("restore automatically on owner login", func(t *testing.T) {
		online, alive := false, true
		opened, closed := 0, 0
		f.openLoggedInDirectory = func(_ context.Context, root state.FolderRoot) (*fileexchange.Directory, error) {
			opened++
			if !online {
				return nil, fileexchange.ErrAccess
			}
			return &fileexchange.Directory{Identity: root.Identity, OSOwner: root.OSOwner,
				Alive: func() bool { return alive }, Close: func() { closed++ }}, nil
		}
		poll := func() {
			now = now.Add(5 * time.Second)
			f.scheduleDirectoryRestore(ctx, p)
			f.jobs.Wait()
		}
		poll()
		if opened != 1 || f.directory(p, folder) != nil {
			t.Fatal("folder available before OS login")
		}
		online = true
		poll()
		restored := f.directory(p, folder)
		if restored == nil || opened != 2 {
			t.Fatal("login did not restore the folder")
		}
		poll()
		if opened != 2 || f.directory(p, folder) != restored {
			t.Fatal("duplicate restoration")
		}
		alive, online = false, false
		poll()
		if closed != 1 || f.directory(p, folder) != nil {
			t.Fatal("dead helper retained")
		}
		alive, online = true, true
		poll()
		if f.directory(p, folder) == nil || f.directory(p, folder) == restored {
			t.Fatal("next login did not restore the folder")
		}
		f.dropDirectories("")
	})
	newHandle := func(id, owner string, closed *int) *fileexchange.Directory {
		return &fileexchange.Directory{Identity: id, OSOwner: owner, Close: func() { (*closed)++ }}
	}
	for _, wrong := range [][2]string{{"other-directory", "selecting-user"}, {"bound-directory", "other-user"}} {
		closed := 0
		err := f.restoreDirectory(ctx, p, folder, func() (*fileexchange.Directory, error) { return newHandle(wrong[0], wrong[1], &closed), nil })
		if err == nil || closed != 1 || f.directory(p, folder) != nil {
			t.Fatal("unverified handle retained", wrong, err, closed)
		}
	}
	closedOnExpiry := 0
	beforeOpen := now
	err = f.restoreDirectory(ctx, p, folder, func() (*fileexchange.Directory, error) {
		now = now.Add(2 * time.Hour)
		return newHandle("bound-directory", "selecting-user", &closedOnExpiry), nil
	})
	now = beforeOpen
	if err == nil || closedOnExpiry != 1 || f.directory(p, folder) != nil {
		t.Fatal("attached after native session expired", err, closedOnExpiry)
	}
	selectedClosed, duplicateClosed := 0, 0
	selected := newHandle("bound-directory", "selecting-user", &selectedClosed)
	duplicate := newHandle("bound-directory", "selecting-user", &duplicateClosed)
	err = f.restoreDirectory(ctx, p, folder, func() (*fileexchange.Directory, error) {
		// Another valid selection finishes while the recovery opens its handle.
		f.publishDirectory(p.ID, folder, p.SharedRoots[folder], selected)
		return duplicate, nil
	})
	if err != nil || selectedClosed != 0 || duplicateClosed != 1 || f.directory(p, folder) != selected {
		t.Fatal("concurrent selection replaced", err)
	}
	if err = f.restoreDirectory(ctx, p, folder, func() (*fileexchange.Directory, error) { t.Fatal("reopened live selection"); return nil, nil }); err != nil {
		t.Fatal(err)
	}
	f.dropDirectories("")
	if selectedClosed != 1 {
		t.Fatal("leaked handle")
	}
	stop()
	closed := 0
	err = f.restoreDirectory(t.Context(), p, folder, func() (*fileexchange.Directory, error) {
		return newHandle("bound-directory", "selecting-user", &closed), nil
	})
	if err == nil || closed != 1 || f.directory(p, folder) != nil {
		t.Fatal("attached after worker shutdown", err, closed)
	}
}
