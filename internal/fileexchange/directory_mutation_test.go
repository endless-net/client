package fileexchange

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/endless-net/client/internal/state"
)

type nameChange func(context.Context, string, string, *state.FolderObject) (state.FolderObject, error)

func exerciseNameChange(t *testing.T, base string, change nameChange) {
	t.Helper()
	ctx := t.Context()
	if err := os.Mkdir(filepath.Join(base, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(base, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	contents := func(name, want string) {
		t.Helper()
		buf, e := os.ReadFile(filepath.Join(base, name))
		if e != nil || string(buf) != want {
			t.Fatalf("%s contents: %q, %v", name, buf, e)
		}
	}
	write("source", "original")
	write("taken", "local")
	for _, pair := range [][2]string{{"source", "taken"}, {"source", "source"}, {"../escape", "sub/new"}, {"source", "../outside"}, {"sub", ""}} {
		if _, e := change(ctx, pair[0], pair[1], nil); e == nil {
			t.Fatalf("accepted %v", pair)
		}
	}
	expect, e := change(ctx, "source", "sub/new", nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(filepath.Join(base, "source"), filepath.Join(base, "first")); e != nil {
		t.Fatal(e)
	}
	write("source", "changed")
	if _, e = change(ctx, "source", "sub/new", &expect); e == nil {
		t.Fatal("renamed new occupant")
	}
	contents("source", "changed")
	expect, e = change(ctx, "source", "sub/new", nil)
	if e != nil {
		t.Fatal(e)
	}
	write("sub/new", "racing")
	if _, e = change(ctx, "source", "sub/new", &expect); e == nil {
		t.Fatal("overwrote concurrent target")
	}
	contents("sub/new", "racing")
	if e = os.Remove(filepath.Join(base, "sub/new")); e != nil {
		t.Fatal(e)
	}
	if _, e = change(ctx, "source", "sub/new", &expect); e != nil {
		t.Fatal("rename", e)
	}
	contents("sub/new", "changed")
	if _, e = os.Stat(filepath.Join(base, "source")); !os.IsNotExist(e) {
		t.Fatal("rename left source", e)
	}
	expect, e = change(ctx, "sub/new", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	stop, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = change(stop, "sub/new", "", &expect); e == nil {
		t.Fatal("cancelled delete succeeded")
	}
	contents("sub/new", "changed")
	if _, e = change(ctx, "sub/new", "", &expect); e != nil {
		t.Fatal("delete", e)
	}
	if _, e = os.Stat(filepath.Join(base, "sub/new")); !os.IsNotExist(e) {
		t.Fatal("delete left source", e)
	}
	contents("first", "original")
	contents("taken", "local")
}

func exerciseCreate(t *testing.T, base string, prepare func(string) (*Destination, error)) {
	t.Helper()
	if _, e := prepare("../outside"); e == nil {
		t.Fatal("accepted invalid path")
	}
	first, e := prepare("result")
	if e != nil {
		t.Fatal("prepare", e)
	}
	if _, e = first.File.WriteString("discard"); e != nil {
		t.Fatal(e)
	}
	first.Close()
	target := filepath.Join(base, "result")
	if _, e = os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("aborted data became visible", e)
	}
	first, e = prepare("result")
	if e != nil {
		t.Fatal(e)
	}
	defer first.Close()
	if _, e = first.File.WriteString("verified"); e != nil {
		t.Fatal(e)
	}
	if e = first.File.Sync(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("unfinished file visible", e)
	}
	if e = first.Commit(t.Context()); e != nil {
		t.Fatal("commit", e)
	}
	first.Close()
	b, e := os.ReadFile(target)
	if e != nil || string(b) != "verified" {
		t.Fatal("wrong result", e)
	}
	if _, e = prepare("result"); e == nil {
		t.Fatal("accepted occupied target")
	}
	race, e := prepare("race")
	if e != nil {
		t.Fatal(e)
	}
	defer race.Close()
	other := filepath.Join(base, "race")
	if e = os.WriteFile(other, []byte("local"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = race.Commit(t.Context()); e == nil {
		t.Fatal("overwrote a concurrent file")
	}
	b, e = os.ReadFile(other)
	if e != nil || string(b) != "local" {
		t.Fatal("lost concurrent file", e)
	}
}
