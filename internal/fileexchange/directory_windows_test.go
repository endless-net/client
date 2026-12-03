package fileexchange

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"

	ipc "github.com/endless-net/client/api/client/v0"
)

func TestWindowsDirectoryListsOnlyChildrenOfOriginalRoot(t *testing.T) {
	exerciseDirectoryList(t, func(path string) (func(context.Context, string, string, int) ([]*ipc.SharedFolderEntry, error), func(), error) {
		root, id, err := winDirectory(path)
		if err != nil {
			return nil, nil, err
		}
		_ = root.Close()
		return func(ctx context.Context, rel, after string, n int) ([]*ipc.SharedFolderEntry, error) {
			return listWindowsDirectory(ctx, path, id, rel, after, n)
		}, func() {}, nil
	})
}

func TestWindowsSharedReadKeepsOriginalObjectAndBounds(t *testing.T) {
	exerciseSharedRead(t, func(base string) (ReadDirectoryPart, func(), error) {
		root, id, err := winDirectory(base)
		if err != nil {
			return nil, nil, err
		}
		_ = root.Close()
		return func(ctx context.Context, path string, offset uint64, n uint32) (ReadPart, error) {
			return readWindowsDirectoryPart(base, id, path, offset, n)
		}, func() {}, nil
	})
}

func TestWindowsSharedMutationKeepsBothEndpoints(t *testing.T) {
	base := t.TempDir()
	root, id, e := winDirectory(base)
	if e != nil {
		t.Fatal(e)
	}
	_ = root.Close()
	exerciseNameChange(t, base, func(ctx context.Context, from, to string, want *state.FolderObject) (state.FolderObject, error) {
		return changeWindowsDirectory(ctx, base, id, from, to, want)
	})
}

func TestWindowsFolderCreatePublishesOnlyCompleteExclusiveFile(t *testing.T) {
	base := t.TempDir()
	root, id, e := winDirectory(base)
	if e != nil {
		t.Fatal(e)
	}
	_ = root.Close()
	user, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		t.Fatal(e)
	}
	prepare := func(name string) (*Destination, error) {
		return prepareWindowsSharedWrite(t.Context(), base, id, user.User.Sid.String(), name, false, func(ctx context.Context, fn func() error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fn()
		})
	}
	exerciseCreate(t, base, prepare)
}

func TestWindowsFolderReplacePreservesOldContentUntilCommit(t *testing.T) {
	base := t.TempDir()
	root, id, e := winDirectory(base)
	if e != nil {
		t.Fatal(e)
	}
	_ = root.Close()
	current := func(ctx context.Context, fn func() error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fn()
	}
	replace := func(name string) (*Destination, error) {
		return prepareWindowsReplacement(t.Context(), base, id, name, current)
	}
	if _, e := replace("missing"); e == nil {
		t.Fatal("recreated missing target")
	}
	target := filepath.Join(base, "file")
	if e = os.WriteFile(target, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	var lastID string
	var evidence state.FolderObject
	for _, publish := range []bool{false, true} {
		c, e := replace("file")
		if e != nil {
			t.Fatal("prepare", e)
		}
		if _, e = c.File.WriteString("replacement"); e != nil {
			c.Close()
			t.Fatal(e)
		}
		if e = c.File.Sync(); e != nil {
			c.Close()
			t.Fatal(e)
		}
		if b, e := os.ReadFile(target); e == nil && string(b) != "old" || e != nil && !errors.Is(e, windows.ERROR_SHARING_VIOLATION) {
			c.Close()
			t.Fatal("partial replace", e, string(b))
		}
		if publish {
			if e = c.Commit(t.Context()); e != nil {
				c.Close()
				t.Fatal("commit", e)
			}
			lastID = c.CandidateID
			evidence = state.FolderObject{Object: lastID, Parent: c.ParentID, Proof: c.ProofID, Stash: c.Stash}
		}
		c.Close()
		if !publish {
			if b, e := os.ReadFile(target); e != nil || string(b) != "old" {
				t.Fatal("abort lost original", e)
			}
		}
	}
	if b, e := os.ReadFile(target); e != nil || string(b) != "replacement" {
		t.Fatal("final", e, string(b))
	}
	found, e := windowsWriteProof(t.Context(), base, id, "file", evidence, false, current)
	if !found || e != nil {
		t.Fatal("missing transaction proof", e)
	}
	if _, e = windowsWriteProof(t.Context(), base, id, "file", evidence, true, current); e != nil {
		t.Fatal("cleanup", e)
	}
	p, e := os.Open(target)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	got, e := winObjectID(p, false)
	if e != nil || got != lastID {
		t.Fatal("lost receipt identity", e, got, lastID)
	}
}

func TestWindowsDeleteReceiptSurvivesAnotherFileAtTheSameName(t *testing.T) {
	base := t.TempDir()
	root, rootID, err := winDirectory(base)
	if err != nil {
		t.Fatal(err)
	}
	_ = root.Close()
	ctx := t.Context()
	target := filepath.Join(base, "document")
	if err := os.WriteFile(target, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	object, err := changeWindowsDirectory(ctx, base, rootID, "document", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := changeWindowsDirectory(ctx, base, rootID, "document", "", &object); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	object.Proof = object.Object
	current := func(_ context.Context, call func() error) error { return call() }
	foreign := object
	foreign.Proof = "other-object"
	if seen, err := windowsWriteProof(ctx, base, rootID, "document", foreign, true, current); seen || !errors.Is(err, ErrUnconfirmed) {
		t.Fatal("foreign proof accepted", seen, err)
	}
	for _, cleanup := range []bool{false, true} {
		if seen, err := windowsWriteProof(ctx, base, rootID, "document", object, cleanup, current); !seen || err != nil {
			t.Fatal("original delete receipt", seen, err)
		}
	}
	if seen, err := windowsWriteProof(ctx, base, rootID, "document", object, true, current); seen || err != nil {
		t.Fatal("repeated cleanup", seen, err)
	}
	if content, err := os.ReadFile(target); err != nil || string(content) != "replacement" {
		t.Fatal("new occupant changed", err)
	}
}
