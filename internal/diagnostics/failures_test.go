package diagnostics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"testing"
)

func TestJournalKeepsNewCausesAndIgnoresShutdown(t *testing.T) {
	var buf bytes.Buffer
	cause := errors.New("private-fixture")
	ctx, cancel := context.WithCancel(New(slog.New(slog.NewJSONHandler(&buf, nil)), func(e error) string {
		if errors.Is(e, cause) {
			return "socket_io"
		}
		return "closed"
	}).Context(t.Context()))
	defer cancel()
	Report(ctx, "broker.receive", cause)
	Report(ctx, "broker.receive", cause)
	Report(ctx, "broker.receive", net.ErrClosed)
	cancel()
	Report(ctx, "broker.send", net.ErrClosed)
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(lines) != 2 || bytes.Contains(buf.Bytes(), []byte("private-fixture")) {
		t.Fatal(buf.String())
	}
	for i, want := range []string{"socket_io", "closed"} {
		var event struct{ Operation, Code string }
		if json.Unmarshal(lines[i], &event) != nil || event.Operation != "broker.receive" || event.Code != want {
			t.Fatal(string(lines[i]))
		}
	}
}

func TestStepJournalRecordsOrderAndRedactedFailure(t *testing.T) {
	var buf bytes.Buffer
	ctx := New(slog.New(slog.NewJSONHandler(&buf, nil)), func(error) string { return "ip_conflict" }).Context(t.Context())
	steps := Start(ctx, "map.apply", "plan", "generation", 7)
	steps.Next("configure_route")
	steps.End(errors.New("sensitive-os-detail"))
	steps.End(nil)
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	want := []struct{ stage, outcome string }{{"plan", "started"}, {"plan", "success"}, {"configure_route", "started"}, {"configure_route", "failed"}}
	if len(lines) != len(want) || bytes.Contains(buf.Bytes(), []byte("sensitive-os-detail")) {
		t.Fatal(buf.String())
	}
	for i, line := range lines {
		var e struct {
			Stage, Outcome, Code string
			Generation           int
			Elapsed              *int64 `json:"elapsed_ms"`
		}
		if err := json.Unmarshal(line, &e); err != nil || e.Generation != 7 || e.Stage != want[i].stage || e.Outcome != want[i].outcome || (e.Outcome != "started" && e.Elapsed == nil) || (e.Outcome == "failed" && e.Code != "ip_conflict") {
			t.Fatal(string(line))
		}
	}
}

func TestProbeLogLevels(t *testing.T) {
	for _, level := range []slog.Level{slog.LevelDebug, slog.LevelInfo} {
		var buf bytes.Buffer
		ctx := New(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: level})), func(error) string { return "probe_failed" }).Context(t.Context())
		s := StartProbe(ctx, "preflight", "generation", 7)
		s.Next("verify_activation")
		s.End(errors.New("sensitive"))
		if bytes.Count(buf.Bytes(), []byte("DEBUG")) != map[slog.Level]int{slog.LevelDebug: 3, slog.LevelInfo: 0}[level] || bytes.Count(buf.Bytes(), []byte("WARN")) != 1 || !bytes.Contains(buf.Bytes(), []byte("verify_activation")) || !bytes.Contains(buf.Bytes(), []byte("probe_failed")) || bytes.Contains(buf.Bytes(), []byte("sensitive")) {
			t.Fatal(buf.String())
		}
	}
}
