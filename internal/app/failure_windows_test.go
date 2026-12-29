package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
)

func TestFailureFileOwnerCanRead(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "failure.json")
	page := failurePage(time.Now(), "session_login", "deadline", nil, telemetryBuild().Version, telemetryBuild().Commit)
	if err = writeFailureFile(path, user.User.Sid.String(), page); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, page) {
		t.Fatal("snapshot not readable")
	}
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		_ = f.Close()
		if user.User.Sid.String() != "S-1-5-18" {
			t.Fatal("unexpected write access")
		}
	}
}

func TestWorkerFailureDiagnosticAfterShutdownRequest(t *testing.T) {
	h, s := &hooks{}, &shutdown{}
	cause := errors.Join(control.ErrSessionRecovery, context.DeadlineExceeded)
	w, err := NewWorkers(h, s, testSignals(t), waitCancelled, waitCancelled, waitCancelled, func(context.Context) error { return cause })
	if err != nil {
		t.Fatal(err)
	}
	var recorded bool
	w.onFailure = func(component string, err error) {
		recorded = component == "session_login" && err == cause && s.calls.Load() == 1
	}
	if err := h.hook.OnStart(budget(t)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-w.done:
	case <-budget(t).Done():
		t.Fatal("shutdown timed out")
	}
	if !recorded || w.firstFailedComponent() != "session_login" || h.hook.OnStop(budget(t)) != ErrWorkers {
		t.Fatal("missing or reordered failure diagnostic")
	}
}

func TestFailurePage(t *testing.T) {
	now := time.Now().UTC()
	for err, want := range map[error]string{context.DeadlineExceeded: "deadline", state.ErrCorrupt: "state_invalid_or_inaccessible", errors.New("private"): "other"} {
		if failureReason(err) != want {
			t.Fatal("wrong error classification")
		}
	}
	logs := []localapi.RecentLog{{Time: now.Add(-25 * time.Hour), Message: "{\"msg\":\"expired\"}"}, {Time: now, Message: "invalid"}}
	for range 100 {
		logs = append(logs, localapi.RecentLog{Time: now, Message: "{\"msg\":\"" + strings.Repeat("x", 1800) + "\"}"})
	}
	page := failurePage(now, "session_login", "recovery_deadline", logs, telemetryBuild().Version, telemetryBuild().Commit)
	if !bytes.Contains(page, []byte(telemetryBuild().Commit)) || !json.Valid(page) || len(page) > 32768 || bytes.Contains(page, []byte("expired")) || !bytes.Contains(page, []byte("recovery_deadline")) || len(page) < 1800 {
		t.Fatal("incorrect failure snapshot")
	}
	if writeFailureFile("ignored", "invalid", page) == nil {
		t.Fatal("accepted invalid owner")
	}
}
