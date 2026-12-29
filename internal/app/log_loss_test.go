package app

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

func TestJournalOverflowPreservesWarningAndReportsGap(t *testing.T) {
	h := &hooks{}
	c := telemetryConfig()
	tel, err := NewTelemetry(h, c, io.Discard, telemetryBuild())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := tel.logs.journal.open(dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	// Fill before the consumers start so scheduling cannot hide overflow.
	n := cap(tel.logs.archive) - journalBatchSize
	for i := range n + 3 {
		tel.signals.logger.Info("status", "operation", "GetStatus", "outcome", "success", "sequence", i)
	}
	tel.signals.logger.Warn("client.operation.failed", "operation", "map.stream", "code", "deadline", "generation", 7, "optional", strings.Repeat("x", 4096))
	if err := h.hook.OnStart(budget(t)); err != nil {
		t.Fatal(err)
	}
	if err := h.hook.OnStop(budget(t)); err != nil {
		t.Fatal(err)
	}
	var j recentJournal
	if err := j.open(dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := j.close(); err != nil {
			t.Error(err)
		}
	}()
	logs, err := j.page(0, n+10, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var gap, queued, status int
	var warning bool
	for _, line := range logs {
		var event struct {
			Msg, Operation, Code string
			Counts               map[string]int
			Truncated            bool
			Generation           int
			Resource             map[string]string
		}
		if err := json.Unmarshal([]byte(line.Message), &event); err != nil {
			t.Fatal(err)
		}
		if event.Resource["service.version"] != telemetryBuild().Version {
			t.Fatal("missing build")
		}
		switch event.Msg {
		case "status":
			status++
		case "client.logs.loss":
			gap += event.Counts["journal_queue_full"]
			queued += event.Counts["queue_full"]
		case "client.operation.failed":
			warning = event.Truncated && event.Operation == "map.stream" && event.Code == "deadline" && event.Generation == 7 && !strings.Contains(line.Message, "optional")
		}
	}
	if !warning || gap != 3 || queued != n+4-c.LogQueueSize || status != n {
		t.Fatalf("warning %v journal gap %d output gap %d status %d", warning, gap, queued, status)
	}
}

func TestJournalReportsTerminalSinkFailure(t *testing.T) {
	h := &hooks{}
	tel, err := NewTelemetry(h, telemetryConfig(), failedWriter{}, telemetryBuild())
	if err != nil {
		t.Fatal(err)
	}
	if err := h.hook.OnStart(budget(t)); err != nil {
		t.Fatal(err)
	}
	tel.signals.logger.Error("incident")
	if err := h.hook.OnStop(budget(t)); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, line := range tel.logs.journal.startup {
		if strings.Contains(string(line), "synthetic-private") {
			t.Fatal("raw sink error")
		}
		if strings.Contains(string(line), "\"sink_failure\":1") {
			found = true
		}
	}
	if !found {
		t.Fatal("lost sink failure on shutdown")
	}
}

func TestLossNoticeDoesNotLoopWhenBothSinksFail(t *testing.T) {
	tel, err := NewTelemetry(&hooks{}, telemetryConfig(), io.Discard, telemetryBuild())
	if err != nil {
		t.Fatal(err)
	}
	q := tel.logs
	if err := q.journal.open(t.TempDir(), time.Now()); err != nil {
		t.Fatal(err)
	}
	// Simulate an unavailable database without racing any worker.
	if err := q.journal.db.Close(); err != nil {
		t.Fatal(err)
	}
	q.dropN("journal_failure", 4)
	q.flushLoss()
	if len(q.queue) != 1 {
		t.Fatal("missing external disk failure notice")
	}
	<-q.queue
	q.drop("sink_failure")
	q.flushLoss()
	if len(q.queue) != 0 || q.loss.pending["journal_failure"] != 4 || q.loss.pending["sink_failure"] != 1 {
		t.Fatal("feedback loop or lost counts")
	}
	if err := tel.stop(budget(t)); err != nil {
		t.Fatal(err)
	}
}
