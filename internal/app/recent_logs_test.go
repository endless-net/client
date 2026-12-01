package app

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/endless-net/client/internal/state"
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
