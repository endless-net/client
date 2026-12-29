package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"
	"unsafe"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
)

func failureReason(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, state.ErrMissing):
		return "state_missing"
	case errors.Is(err, state.ErrCorrupt):
		return "state_invalid_or_inaccessible"
	case errors.Is(err, ErrProtectedState):
		return "state_unavailable"
	case errors.Is(err, control.ErrNativeProtocol):
		return "native_protocol"
	case errors.Is(err, control.ErrLoginWorkerRunning):
		return "already_running"
	case err == nil:
		return "unexpected_return"
	default:
		return "other"
	}
}

// Reuse the already redacted journal. A failing state read must not be needed
// to record the failure. The installation owner is immutable once claimed.
func (t *Telemetry) recordWorkerFailure(c Config, owner, component string, cause error) {
	now := time.Now().UTC()
	reason := failureReason(cause)
	if errors.Is(cause, control.ErrSessionRecovery) {
		reason = "recovery_" + reason
	}
	t.signals.logger.Error("client.worker.failed", "component", component, "reason", reason)
	if owner == "" || !slices.Contains(c.AllowedSIDs, owner) || c.ServiceSID != "S-1-5-18" {
		return
	}
	logs, err := t.RecentLogs(0, 100)
	if err != nil {
		logs = nil
	}
	path := filepath.Join(filepath.Dir(c.RuntimeInstanceFile), "last-worker-failure.json")
	if writeFailureFile(path, owner, failurePage(now, component, reason, logs, t.logs.loss.version, t.logs.loss.commit)) != nil {
		t.signals.logger.Warn("client.logs.failure_snapshot_unavailable")
	}
}

func failurePage(now time.Time, component, reason string, logs []localapi.RecentLog, version, commit string) []byte {
	var buf bytes.Buffer
	logger := diagnostics.WithBuild(slog.New(slog.NewJSONHandler(&buf, nil)), version, commit)
	logger.Error("client.worker.failed", "service", "client", "component", component, "reason", reason)
	first := bytes.TrimSpace(buf.Bytes())
	page := append([]byte{'['}, first...)
	for _, entry := range logs {
		if entry.Time.Before(now.Add(-logRetention)) || entry.Time.After(now) || len(entry.Message) > journalRecordBytes || !json.Valid([]byte(entry.Message)) {
			continue
		}
		if len(page)+len(entry.Message)+2 > 32*1024 {
			break
		}
		page = append(page, ',')
		page = append(page, entry.Message...)
	}
	return append(page, ']')
}

func writeFailureFile(path, owner string, page []byte) error {
	if !configSID(owner) {
		return ErrConfig
	}
	// Apply the protected DACL at creation, before writing any bytes.
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FR;;;" + owner + ")")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	name, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if err = os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE, 0, &sa, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp) }()
	f := os.NewFile(uintptr(h), tmp)
	_, err = f.Write(page)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return windows.MoveFileEx(name, target, windows.MOVEFILE_REPLACE_EXISTING)
}
