package dataplane

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"golang.org/x/sys/windows"
)

func adapterLogContext(t *testing.T, buf *bytes.Buffer) context.Context {
	logger := slog.New(slog.NewJSONHandler(buf, nil))
	return diagnostics.New(logger, func(error) string { return "native_error" }).Context(t.Context())
}

func checkAdapterPair(t *testing.T, buf *bytes.Buffer, guid, stage, source, outcome string) {
	t.Helper()
	decoder := json.NewDecoder(buf)
	var events []map[string]any
	for decoder.More() {
		var event map[string]any
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		if event["operation"] == "windows.adapter" && event["stage"] == stage {
			events = append(events, event)
		}
	}
	if len(events) != 2 {
		t.Fatalf("expected one native write, got %v", events)
	}
	for i, event := range events {
		if event["stage"] != stage || event["source"] != source || event["interface_guid"] != guid || event["write_id"] == nil || event["write_id"] != events[0]["write_id"] || event["time"] == nil || event["outcome"] != []string{"started", outcome}[i] {
			t.Fatalf("invalid event %v", event)
		}
	}
}

func TestAdapterLogSearchOnlyOnWrite(t *testing.T) {
	s, _, _, m, _, _, _, _, _ := wiredSessionFixture(t)
	if err := startSessionFixture(t, s, m); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	ctx := withAdapterCause(adapterLogContext(t, &buf), "settings", s.id, m.Cursor().Revision.Network)
	before := []string{"private.example"}
	s.readSearch = func(windows.GUID) ([]string, error) { return before, nil }
	failure := errors.New("sensitive native text")
	s.writeSearch = func(windows.GUID, []string) error { return failure }
	if err := s.changeSearch(ctx, before, before); err != nil || buf.Len() != 0 {
		t.Fatal("unchanged search list logged as write", err)
	}
	if err := s.changeSearch(ctx, before, nil); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if bytes.Contains(buf.Bytes(), []byte("private.example")) || bytes.Contains(buf.Bytes(), []byte(failure.Error())) || !bytes.Contains(buf.Bytes(), []byte(`"before_count":1`)) {
		t.Fatal("unsafe or incomplete search log")
	}
	checkAdapterPair(t, &buf, s.id, "dns_search", "settings", "failed")
}

func TestAdapterLogMapChanges(t *testing.T) {
	s, _, _, m, _, _, _, _, clock := wiredSessionFixture(t)
	if err := startSessionFixture(t, s, m); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	ctx := adapterLogContext(t, &buf)
	clock.advance(time.Second)
	renewed := nextSessionMap(t, s, m, clock, func(*coordinator.NetworkMapSnapshot) {})
	if err := s.Refresh(ctx, renewed); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(buf.Bytes(), []byte("windows.adapter")) {
		t.Fatal("renewal logged as a native write")
	}
	buf.Reset()
	clock.advance(time.Second)
	next := nextSessionMap(t, s, renewed, clock, func(snapshot *coordinator.NetworkMapSnapshot) { addedPeerSnapshot(t, snapshot) })
	if err := s.Refresh(ctx, next); err != nil {
		t.Fatal(err)
	}
	copyLog := bytes.NewBuffer(bytes.Clone(buf.Bytes()))
	checkAdapterPair(t, copyLog, s.id, "wfp_commit", "map_refresh", "success")
	checkAdapterPair(t, &buf, s.id, "route_add", "map_refresh", "success")
}
