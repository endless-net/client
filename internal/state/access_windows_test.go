package state

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestWindowsStateAccessDiagnostics(t *testing.T) {
	var out bytes.Buffer
	b := &WindowsBackend{WriteLogger: slog.New(slog.NewJSONHandler(&out, nil))}
	ctx := WithWorker(t.Context(), "session_login")
	started := time.Now()
	b.holder.Store(&lockHolder{worker: "connection", since: started})
	if err := b.accessFailure(ctx, "wait_lock", context.DeadlineExceeded, context.DeadlineExceeded, started); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
	cause := &os.PathError{Op: "open", Path: "private", Err: windows.ERROR_SHARING_VIOLATION}
	if err := b.accessFailure(ctx, "open_state", cause, openFailure(cause), started); err != ErrBusy {
		t.Fatal(err)
	}
	for _, field := range []string{"wait_lock", "elapsed_ms", "session_login", "holder_worker", "connection", "held_ms", "open_state", "busy", `"win32_code":32`} {
		if !strings.Contains(out.String(), field) {
			t.Fatal(field, out.String())
		}
	}
	if strings.Contains(out.String(), "private") || openFailure(windows.ERROR_ACCESS_DENIED) != ErrCorrupt || openFailure(windows.STATUS_SHARING_VIOLATION) != ErrBusy {
		t.Fatal("unsafe access classification or diagnostic")
	}
}
