package fileexchange

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"

	ipc "github.com/endless-net/client/api/client/v0"
)

func TestLinuxDirectoryListsOnlyChildrenOfOriginalRoot(t *testing.T) {
	exerciseDirectoryList(t, func(path string) (func(context.Context, string, string, int) ([]*ipc.SharedFolderEntry, error), func(), error) {
		root, err := os.Open(path)
		if err != nil {
			return nil, nil, err
		}
		if err = os.Symlink(filepath.Dir(path), filepath.Join(path, "outside-link")); err != nil {
			t.Fatal(err)
		}
		if _, err = listLinuxDirectory(t.Context(), root, path, "outside-link", "", 3); err == nil {
			t.Fatal("external directory followed")
		}
		return func(ctx context.Context, rel, after string, n int) ([]*ipc.SharedFolderEntry, error) {
			return listLinuxDirectory(ctx, root, path, rel, after, n)
		}, func() { _ = root.Close() }, nil
	})
}

func TestLinuxSharedReadKeepsOriginalObjectAndBounds(t *testing.T) {
	exerciseSharedRead(t, func(base string) (ReadDirectoryPart, func(), error) {
		root, err := os.Open(base)
		if err != nil {
			return nil, nil, err
		}
		if err = os.Symlink(filepath.Join(filepath.Dir(base), "other"), filepath.Join(base, "link")); err != nil {
			t.Fatal(err)
		}
		if _, e := readLinuxDirectoryPart(t.Context(), root, base, "link", 0, 1); e == nil {
			t.Fatal("followed link")
		}
		return func(ctx context.Context, path string, offset uint64, n uint32) (ReadPart, error) {
			return readLinuxDirectoryPart(ctx, root, base, path, offset, n)
		}, func() { _ = root.Close() }, nil
	})
}

func TestLinuxSharedMutationKeepsBothEndpoints(t *testing.T) {
	base := t.TempDir()
	root, e := os.Open(base)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = root.Close() }()
	if e = withMutationRoot(root, func() error { return nil }); e != nil {
		t.Skip("kernel has no usable Landlock domain")
	}
	exerciseNameChange(t, base, func(ctx context.Context, from, to string, want *state.FolderObject) (state.FolderObject, error) {
		return changeLinuxDirectory(ctx, root, base, from, to, want)
	})
}

// Exercise the captured-object commit in isolation even in a container whose
// security profile disallows creating Landlock domains.
func TestLinuxCapturedChangeKeepsOriginalOnConflict(t *testing.T) {
	base := t.TempDir()
	root, e := os.Open(base)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = root.Close() }()
	put := func(name, value string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(base, name), []byte(value), 0600); e != nil {
			t.Fatal(e)
		}
	}
	put("file", "original")
	want, e := changeLinuxDirectory(t.Context(), root, base, "file", "new", nil)
	if e != nil {
		t.Fatal(e)
	}
	marker, e := stageName(want.Stash)
	if e != nil {
		t.Fatal(e)
	}
	put("new", "untouched")
	if e = applyCapturedChange(t.Context(), root, root, "file", "new", marker, want); e == nil {
		t.Fatal("overwrote occupied target")
	}
	check := func(name, value string) {
		t.Helper()
		data, e := os.ReadFile(filepath.Join(base, name))
		if e != nil || string(data) != value {
			t.Fatal(name, e, string(data))
		}
	}
	check("file", "original")
	check("new", "untouched")
	if e = os.Remove(filepath.Join(base, "new")); e != nil {
		t.Fatal(e)
	}
	if e = applyCapturedChange(t.Context(), root, root, "file", "new", marker, want); e != nil {
		t.Fatal(e)
	}
	check("new", "original")
	del, e := changeLinuxDirectory(t.Context(), root, base, "new", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	marker, e = stageName(del.Stash)
	if e != nil {
		t.Fatal(e)
	}
	if e = applyCapturedChange(t.Context(), root, nil, "new", "", marker, del); e != nil {
		t.Fatal(e)
	}
	completed, known, e := recoverLinuxChange(root, base, "new", "", del, false)
	if !completed || !known || e != nil {
		t.Fatal(completed, known, e)
	}
	check(filepath.Join(marker, "entry"), "original")
}

// Docker's overlay can lack O_TMPFILE. Run publication on a local filesystem
// that supports the same anonymous file primitive used by the Ubuntu Client.
func linuxPublicationRoot(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	fd, e := unix.Open(base, unix.O_TMPFILE|unix.O_RDWR|unix.O_CLOEXEC, 0600)
	if e == nil {
		_ = unix.Close(fd)
		return base
	}
	if !errors.Is(e, unix.EOPNOTSUPP) {
		t.Fatal(e)
	}
	dir, e := os.MkdirTemp("/dev/shm", "endlessnet-unit-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := os.RemoveAll(dir); e != nil {
			t.Error(e)
		}
	})
	return dir
}
func TestLinuxFolderCreatePublishesOnlyCompleteExclusiveFile(t *testing.T) {
	base := linuxPublicationRoot(t)
	root, e := os.Open(base)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = root.Close() }()
	prepare := func(name string) (*Destination, error) {
		dir, file, commit, e := linuxSharedCandidate(root, base, sharedCandidateRequest{Path: name, Until: time.Now().Add(time.Minute)})
		if e != nil {
			return nil, e
		}
		return &Destination{File: file, Commit: func(ctx context.Context) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return commit()
		}, Close: func() { _ = dir.Close(); _ = file.Close() }}, nil
	}
	exerciseCreate(t, base, prepare)
}

func TestLinuxFolderReplaceRequiresOriginalAndKeepsReceipt(t *testing.T) {
	base := linuxPublicationRoot(t)
	root, e := os.Open(base)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = root.Close() }()
	target := filepath.Join(base, "target")
	if e = os.WriteFile(target, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	old, e := linuxWriteTarget(root, base, "target")
	if e != nil {
		t.Fatal(e)
	}
	r := sharedCandidateRequest{Path: "target", Replace: true, Previous: old, Until: time.Now().Add(time.Minute)}
	parent, tmp, commit, e := linuxSharedCandidate(root, base, r)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = tmp.Close(); _ = parent.Close() }()
	if _, e = tmp.WriteString("updated"); e != nil {
		t.Fatal(e)
	}
	if e = tmp.Sync(); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(target); e != nil || string(b) != "old" {
		t.Fatal("partial replace", e)
	}
	if e = commit(); e != nil {
		t.Fatal(e)
	}
	cid, e := linuxObjectID(tmp)
	if e != nil {
		t.Fatal(e)
	}
	obj := state.FolderObject{Object: cid, Parent: old.Parent, Previous: old.Object, Stash: replaceStash(cid)}
	if found, e := inspectLinuxSharedWrite(root, base, "target", obj); e != nil || !found {
		t.Fatal("recovery", e)
	}
	if b, e := os.ReadFile(target); e != nil || string(b) != "updated" {
		t.Fatal("lost replacement", e)
	}
	if p, f, _, e := linuxSharedCandidate(root, base, r); e == nil {
		_ = p.Close()
		_ = f.Close()
		t.Fatal("accepted a different target")
	}
	obj.Object = old.Object
	if done, known, e := recoverLinuxChange(root, base, "target", "", obj, true); !done || !known || e != nil {
		t.Fatal("cleanup", e)
	}
}

func TestLinuxFolderDrainWaitsForOnlyTheRestrictedOperation(t *testing.T) {
	var w linuxFolderWrites
	first, _ := w.add("first")
	second, _ := w.add("second")
	started, finish, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { _ = first.apply(func() error { close(started); <-finish; return nil }); close(done) }()
	<-started
	fenced := make(chan struct{})
	go func() { w.drain("first"); close(fenced) }()
	if e := second.apply(func() error { return nil }); e != nil {
		t.Fatal(e)
	}
	select {
	case <-fenced:
		t.Fatal("acknowledged a running commit")
	default:
	}
	close(finish)
	<-done
	<-fenced
	if e := first.apply(func() error { t.Fatal("stale commit"); return nil }); !errors.Is(e, ErrAccess) {
		t.Fatal(e)
	}
	w.remove("first", first)
	w.remove("second", second)
}
