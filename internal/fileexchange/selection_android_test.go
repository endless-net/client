package fileexchange

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/endless-net/client/internal/localipc"
)

func TestAndroidExchange(t *testing.T) {
	base, err := os.Getwd()
	if err != nil || filepath.Base(base) != "no_backup" {
		t.Skip("requires instrumented app no_backup working directory")
	}
	a := AndroidSelections{Base: filepath.Join(base, "exchange")}
	p := localipc.Principal{SID: "uid:" + strconv.Itoa(os.Getuid())}
	ctx := t.Context()
	newDir := func(kind string) string {
		parent := filepath.Join(a.Base, kind)
		if err := os.MkdirAll(parent, 0700); err != nil {
			t.Fatal(err)
		}
		dir, err := os.MkdirTemp(parent, "selection")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	src := filepath.Join(newDir("outbox"), "document")
	if err := os.WriteFile(src, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	file, _, n, err := a.Source(ctx, p, src)
	if err != nil || n != 4 {
		t.Fatal("source", n, err)
	}
	_ = file.Close()
	if err := os.Symlink(src, src+"link"); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := a.Source(ctx, p, src+"link"); err == nil {
		t.Fatal("symlink accepted")
	}
	publish := func(d *Destination, err error) {
		if err != nil {
			t.Fatal("prepare", err)
		}
		defer d.Close()
		if _, err := d.File.WriteString("data"); err != nil {
			t.Fatal(err)
		}
		if err := d.Commit(ctx); err != nil {
			t.Fatal("commit", err)
		}
	}
	publish(a.Destination(ctx, p, filepath.Join(newDir("inbox"), "target")))
	dir, err := a.Folder(ctx, p, newDir("folders"))
	if err != nil {
		t.Fatal("folder", err)
	}
	defer dir.Close()
	publish(dir.PrepareWrite(ctx, "e0980f2c-2ca7-4444-bad7-92584a487ec0", "document", false))
	part, err := dir.Read(ctx, "document", 0, 4)
	if err != nil || string(part.Data) != "data" {
		t.Fatal("read", err)
	}
	entries, err := dir.List(ctx, ".", "", 10)
	if err != nil || len(entries) != 1 {
		t.Fatal("list", entries, err)
	}
}
