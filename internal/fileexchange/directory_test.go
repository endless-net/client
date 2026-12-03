package fileexchange

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	ipc "github.com/endless-net/client/api/client/v0"
)

func TestDirectoryCursorRequiresSameGrantRevisionAndPath(t *testing.T) {
	b := offered(0).GetHeader().Binding
	seed := make([]byte, 32)
	d := &Directory{List: func(ctx context.Context, path, after string, limit int) ([]*ipc.SharedFolderEntry, error) {
		if limit != 2 {
			t.Fatal(limit)
		}
		if after == "" {
			return []*ipc.SharedFolderEntry{{Name: "a"}, {Name: "b"}}, nil
		}
		if after != "a" {
			t.Fatal(after)
		}
		return []*ipc.SharedFolderEntry{{Name: "b"}}, nil
	}}
	entries, token, err := FolderPage(t.Context(), d, seed, b, ".", 1, "")
	if err != nil || len(entries) != 1 || entries[0].Name != "a" || token == "" {
		t.Fatal(entries, err)
	}
	b.OperationId = b.ResourceId
	entries, next, err := FolderPage(t.Context(), d, seed, b, ".", 1, token)
	if err != nil || next != "" || len(entries) != 1 || entries[0].Name != "b" {
		t.Fatal(entries, err)
	}
	if _, _, err = FolderPage(t.Context(), d, seed, b, "sub", 1, token); !errors.Is(err, ErrAccess) {
		t.Fatal("cursor crossed a directory")
	}
	b.GrantRevision++
	if _, _, err = FolderPage(t.Context(), d, seed, b, ".", 1, token); !errors.Is(err, ErrAccess) {
		t.Fatal("cursor survived a permission change")
	}
}

func exerciseDirectoryList(t *testing.T, open func(path string) (func(context.Context, string, string, int) ([]*ipc.SharedFolderEntry, error), func(), error)) {
	t.Helper()
	parent := t.TempDir()
	root := filepath.Join(parent, "root")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"z", "c", "b", "a", "sub/nested"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(parent, "outside")
	if err := os.WriteFile(outside, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(outside, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	list, closeDir, err := open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDir()
	got, err := list(t.Context(), ".", "", 2)
	if err != nil || len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" || got[1].SizeBytes != 4 {
		t.Fatal("first page", got, err)
	}
	got, err = list(t.Context(), ".", "b", 4)
	if err != nil || len(got) != 3 || got[0].Name != "c" || got[1].Name != "sub" || !got[1].Directory || got[2].Name != "z" {
		t.Fatal("next page", got, err)
	}
	got, err = list(t.Context(), "sub", "", 2)
	if err != nil || len(got) != 1 || got[0].Name != "nested" {
		t.Fatal("child directory", got, err)
	}
	if _, err = list(t.Context(), "..", "", 2); err == nil {
		t.Fatal("parent is outside the shared root")
	}
	if err = os.Rename(root, filepath.Join(parent, "old")); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = list(t.Context(), ".", "", 2); err == nil {
		t.Fatal("replacement root inherited previous grant")
	}
}
