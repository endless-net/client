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
