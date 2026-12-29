package state

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestRetryScanCancellationAndFatalErrors(t *testing.T) {
	for _, failure := range []error{ErrCorrupt, ErrMissing, ErrUnsupportedFormat, ErrUncertain, context.Canceled, errors.Join(ErrCorrupt, context.DeadlineExceeded)} {
		calls := 0
		err := RetryScan(t.Context(), nil, "load", time.Millisecond, func(context.Context) error {
			calls++
			if calls > 1 {
				return nil
			}
			return failure
		})
		if err != failure || calls != 1 {
			t.Fatal("retried a permanent failure", failure)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- RetryScan(ctx, nil, "load", time.Hour, func(context.Context) error { close(started); return ErrBusy })
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("scan ignored cancellation")
	}
}

func TestRetryScanRecordsEveryAttempt(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	attempts := 0
	err := RetryScan(t.Context(), logger, "recover", time.Millisecond, func(context.Context) error {
		attempts++
		if attempts <= 5 {
			return ErrBusy
		}
		return nil
	})
	if err != nil || bytes.Count(logs.Bytes(), []byte("\"outcome\":\"retry\"")) != 5 || !bytes.Contains(logs.Bytes(), []byte("\"outcome\":\"success\"")) {
		t.Fatal(err, logs.String())
	}
}
