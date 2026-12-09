package app

import (
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/endless-net/client/internal/state"
	bolt "go.etcd.io/bbolt"
)

func TestRecentLogsSurviveRestartAndExpireAfterDay(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	var j recentJournal
	if err := j.open(dir, now); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := j.close(); err != nil {
			t.Error(err)
		}
	})
	old := []byte(fmt.Sprintf("{\"time\":%q,\"msg\":\"old\"}", now.Format(time.RFC3339Nano)))
	if !retainedLog(old) || retainedLog([]byte(fmt.Sprintf("{\"time\":%q,\"operation\":\"ListRecentLogs\",\"outcome\":\"success\"}", now.Format(time.RFC3339Nano)))) {
		t.Fatal("retention filter")
	}
	if err := j.write([][]byte{old}, now); err != nil {
		t.Fatal(err)
	}
	var batch [][]byte
	for i := range 320 {
		batch = append(batch, fmt.Appendf(nil, "{\"time\":%q,\"i\":%d}", now.Add(time.Hour).Format(time.RFC3339Nano), i))
	}
	if err := j.write(batch, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := j.close(); err != nil {
		t.Fatal(err)
	}
	if err := j.open(dir, now.Add(23*time.Hour)); err != nil {
		t.Fatal(err)
	}
	page, err := j.page(0, 321, now.Add(23*time.Hour))
	if err != nil || len(page) != 321 {
		t.Fatalf("restored %d: %v", len(page), err)
	}
	cursor := page[0].Sequence
	page, err = j.page(cursor, 500, now.Add(logRetention+time.Second))
	if err != nil || len(page) != 319 {
		t.Fatalf("expiry and cursor: %d %v", len(page), err)
	}
	if _, err = j.page(cursor, 2, now.Add(26*time.Hour)); !errors.Is(err, state.ErrStale) {
		t.Fatalf("expired cursor: %v", err)
	}
}

func journalRecordCount(t *testing.T, j *recentJournal) int {
	t.Helper()
	j.mu.RLock()
	defer j.mu.RUnlock()
	var count int
	if err := j.db.View(func(tx *bolt.Tx) error {
		count = tx.Bucket(logBucket).Stats().KeyN
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return count
}

func seedExpiredJournal(t *testing.T, j *recentJournal, now time.Time, count int) string {
	t.Helper()
	dir := t.TempDir()
	if err := j.open(dir, now); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := j.close(); err != nil {
			t.Error(err)
		}
	})
	old := now.Add(-logRetention - time.Hour)
	record := fmt.Appendf(nil, "{\"time\":%q,\"msg\":\"expired\"}", old.Format(time.RFC3339Nano))
	batch := make([][]byte, count)
	for i := range batch {
		batch[i] = record
	}
	if err := j.write(batch, old); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRecentLogsOpenAndWriteDoNotSweepExpiredBacklog(t *testing.T) {
	now := time.Now().UTC()
	var j recentJournal
	const backlog = 4096 + 17
	dir := seedExpiredJournal(t, &j, now, backlog)
	if err := j.close(); err != nil {
		t.Fatal(err)
	}
	if err := j.open(dir, now); err != nil {
		t.Fatal(err)
	}
	if got := journalRecordCount(t, &j); got != backlog {
		t.Fatalf("startup swept backlog: got %d records, want %d", got, backlog)
	}
	fresh := fmt.Appendf(nil, "{\"time\":%q,\"msg\":\"fresh\"}", now.Format(time.RFC3339Nano))
	if err := j.write([][]byte{fresh}, now); err != nil {
		t.Fatal(err)
	}
	if got := journalRecordCount(t, &j); got != backlog+1 {
		t.Fatalf("archive write swept backlog: got %d records", got)
	}
	page, err := j.page(0, 100, now)
	if err != nil || len(page) != 1 || page[0].Message != string(fresh) {
		t.Fatalf("expired records leaked during catch-up: %v %v", page, err)
	}
	for remaining := backlog; remaining > 0; {
		more, err := j.expire(now)
		if err != nil {
			t.Fatal(err)
		}
		remaining -= min(remaining, logExpiryBatchSize)
		if got := journalRecordCount(t, &j); got != remaining+1 || more != (remaining > 0) {
			t.Fatalf("expiry batch: got %d, remaining %d, more %v", got, remaining, more)
		}
	}
	page, err = j.page(0, 100, now)
	if err != nil || len(page) != 1 || page[0].Message != string(fresh) {
		t.Fatalf("fresh record lost after catch-up: %v %v", page, err)
	}
}

func TestRecentLogsIdleWorkerCatchesUpAndStops(t *testing.T) {
	now := time.Now().UTC()
	h := &hooks{}
	tel, err := NewTelemetry(h, telemetryConfig(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	seedExpiredJournal(t, &tel.logs.journal, now, 4096)
	if err := h.hook.OnStart(budget(t)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := h.hook.OnStop(budget(t)); err != nil {
			t.Error(err)
		}
	})
	deadline := budget(t)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for journalRecordCount(t, &tel.logs.journal) != 0 {
		select {
		case <-deadline.Done():
			t.Fatal("idle journal did not finish bounded catch-up")
		case <-ticker.C:
		}
	}
}

func TestRecentLogsShutdownDoesNotDrainExpiredBacklog(t *testing.T) {
	now := time.Now().UTC()
	h := &hooks{}
	tel, err := NewTelemetry(h, telemetryConfig(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	const backlog = 4096
	j := &tel.logs.journal
	dir := seedExpiredJournal(t, j, now, backlog)
	// Hold maintenance at its first transaction while closing admission.
	j.mu.Lock()
	err = h.hook.OnStart(budget(t))
	tel.logs.closeAdmission()
	j.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if err := h.hook.OnStop(budget(t)); err != nil {
		t.Fatal(err)
	}
	if err := j.open(dir, now); err != nil {
		t.Fatal(err)
	}
	if got := journalRecordCount(t, j); got < backlog-logExpiryBatchSize {
		t.Fatalf("shutdown swept backlog: %d records remain", got)
	}
}
