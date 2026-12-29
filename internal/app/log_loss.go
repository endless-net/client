package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Keep valid JSON and correlation fields even when the optional details
// (for example an interface inventory) exceed a sink's record budget.
const journalRecordBytes = 2048

func compactLog(line []byte, limit int) []byte {
	var raw map[string]json.RawMessage
	if json.Unmarshal(line, &raw) != nil {
		return nil
	}
	kept := map[string]any{"truncated": true, "original_bytes": len(line)}
	for _, key := range []string{"time", "level", "msg", "service", "resource", "component", "operation", "stage", "outcome", "code", "error_code", "reason_key", "reason", "trace_id", "span_id", "generation", "network_revision", "elapsed_ms", "attempt", "transport", "http_status"} {
		if value, ok := raw[key]; ok {
			kept[key] = value
		}
	}
	out, err := json.Marshal(kept)
	if err != nil || len(out)+1 > limit {
		return nil
	}
	return append(out, '\n')
}

type logLoss struct {
	mu              sync.Mutex
	pending         map[string]int
	notifyOutput    bool
	wake            chan struct{}
	version, commit string
}

func (q *logQueue) drop(reason string) { q.dropN(reason, 1) }
func (q *logQueue) dropN(reason string, n int) {
	q.total.Add(uint64(n))
	q.dropped.Add(context.Background(), int64(n), metric.WithAttributes(attribute.String("reason", reason)))
	q.loss.mu.Lock()
	if q.loss.pending == nil {
		q.loss.pending = make(map[string]int)
	}
	q.loss.pending[reason] += n
	switch reason {
	case "journal_failure", "journal_queue_full", "startup_evicted", "journal_too_large":
		q.loss.notifyOutput = true
	}
	q.loss.mu.Unlock()
	select {
	case q.loss.wake <- struct{}{}:
	default:
	}
}

// The journal worker writes its own loss notices without recursing through
// the overloaded queue. Disk failures are reported through the other sink.
func (q *logQueue) flushLoss() {
	q.loss.mu.Lock()
	counts, notifyOutput := q.loss.pending, q.loss.notifyOutput
	q.loss.pending = nil
	// A failed notice must not recursively trigger another notice when
	// both the disk and the output writer are unavailable.
	q.loss.notifyOutput = false
	q.loss.mu.Unlock()
	if len(counts) == 0 {
		return
	}
	var buf bytes.Buffer
	logger := diagnostics.WithBuild(slog.New(slog.NewJSONHandler(&buf, nil)), q.loss.version, q.loss.commit)
	logger.Warn("client.logs.loss", "service", "client", "counts", counts)
	if buf.Len() > journalRecordBytes {
		return
	}
	if err := q.journal.write([][]byte{buf.Bytes()}, time.Now()); err != nil {
		// Retain the counts for a later successful commit. Never retry in a tight loop.
		q.loss.mu.Lock()
		if q.loss.pending == nil {
			q.loss.pending = make(map[string]int)
		}
		for reason, n := range counts {
			q.loss.pending[reason] += n
		}
		q.loss.mu.Unlock()
	}
	if notifyOutput {
		q.mu.Lock()
		if !q.closed && buf.Len() <= q.max {
			select {
			case q.queue <- buf.Bytes():
			default:
			}
		}
		q.mu.Unlock()
	}
}
