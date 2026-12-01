package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"path/filepath"
	"sync"
	"time"

	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/state"
	bolt "go.etcd.io/bbolt"
	"go.uber.org/fx"
)

const logRetention = 24 * time.Hour

var logBucket = []byte("records")

// Before startup has verified the protected state directory, retain only the
// bounded startup queue. The asynchronous sink serializes subsequent writes.
type recentJournal struct {
	mu      sync.RWMutex
	db      *bolt.DB
	startup [][]byte
}

func (t *Telemetry) bindJournal(lc fx.Lifecycle, dir string) {
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		if err := t.logs.journal.open(dir, time.Now()); err != nil {
			t.logs.drop("journal_failure")
			t.signals.logger.Warn("client.logs.archive_unavailable")
		}
		return nil
	}})
}

func (j *recentJournal) open(dir string, now time.Time) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	db, err := bolt.Open(filepath.Join(dir, "recent-logs.db"), 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		return err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(logBucket)
		if err != nil {
			return err
		}
		if err = expireLogs(b, now); err != nil {
			return err
		}
		return appendLogs(b, j.startup, now)
	})
	if err != nil {
		_ = db.Close()
		return err
	}
	j.db = db
	j.startup = nil
	return nil
}

func (j *recentJournal) close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.db == nil {
		return nil
	}
	err := j.db.Close()
	j.db = nil
	return err
}

func logKey(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }

func expireLogs(b *bolt.Bucket, now time.Time) error {
	cutoff := logKey(uint64(now.Add(-logRetention).UnixNano()))
	c := b.Cursor()
	for k, _ := c.First(); k != nil && bytes.Compare(k, cutoff) < 0; k, _ = c.First() {
		if err := c.Delete(); err != nil {
			return err
		}
	}
	return nil
}

func appendLogs(b *bolt.Bucket, records [][]byte, now time.Time) error {
	seq := uint64(now.UnixNano())
	last, _ := b.Cursor().Last()
	if last != nil {
		seq = max(seq, binary.BigEndian.Uint64(last)+1)
	}
	for _, data := range records {
		if err := b.Put(logKey(seq), data); err != nil {
			return err
		}
		seq++
	}
	return nil
}

func retainedLog(data []byte) bool {
	var event struct {
		Time               time.Time
		Operation, Outcome string
	}
	if len(data) > 2048 || json.Unmarshal(data, &event) != nil || event.Time.IsZero() {
		return false
	}
	if event.Outcome == "success" || event.Outcome == "started" {
		switch event.Operation {
		case "GetStatus", "GetRuntimeInfo", "WatchEvents", "ListRecentLogs":
			return false
		}
	}
	return true
}

func (j *recentJournal) write(records [][]byte, now time.Time) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.db == nil {
		for _, data := range records {
			if len(j.startup) == 256 {
				j.startup = j.startup[1:]
			}
			j.startup = append(j.startup, data)
		}
		return nil
	}
	return j.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(logBucket)
		if err := expireLogs(b, now); err != nil {
			return err
		}
		return appendLogs(b, records, now)
	})
}

// before is the exclusive cursor of the preceding (newer) page.
func (j *recentJournal) page(before uint64, limit int, now time.Time) ([]localapi.RecentLog, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	if j.db == nil {
		return nil, ErrSignals
	}
	result := make([]localapi.RecentLog, 0, limit)
	err := j.db.View(func(tx *bolt.Tx) error {
		c := tx.Bucket(logBucket).Cursor()
		oldest := now.Add(-logRetention)
		cutoff := uint64(oldest.UnixNano())
		k, v := c.Last()
		if before != 0 {
			if before < cutoff {
				return state.ErrStale
			}
			k, _ = c.Seek(logKey(before))
			if k == nil || binary.BigEndian.Uint64(k) != before {
				return state.ErrStale
			}
			k, v = c.Prev()
		}
		for ; k != nil && len(result) < limit; k, v = c.Prev() {
			seq := binary.BigEndian.Uint64(k)
			if seq < cutoff {
				break
			}
			var e struct{ Time time.Time }
			if err := json.Unmarshal(v, &e); err != nil {
				return err
			}
			if e.Time.Before(oldest) {
				continue
			}
			result = append(result, localapi.RecentLog{Sequence: seq, Time: e.Time, Message: string(bytes.TrimSpace(v))})
		}
		return nil
	})
	return result, err
}

func (t *Telemetry) RecentLogs(before uint64, limit int) ([]localapi.RecentLog, error) {
	return t.logs.journal.page(before, limit, time.Now())
}
