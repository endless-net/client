package main

import (
	"io"
	"log/slog"
	"testing"
)

func TestInstalledWindowsLifecycleOutput(t *testing.T) {
	var info, failures []string
	out := serviceOutput{stderr: io.Discard, report: func(failed bool, v string) error {
		if failed {
			failures = append(failures, v)
		} else {
			info = append(info, v)
		}
		return nil
	}}
	logger := slog.New(slog.NewJSONHandler(out, nil))
	logger.Info("client.lifecycle", "component", "state", "phase", "start", "outcome", "success")
	logger.Warn("client.connection.native_failure", "operation", "apply_dns")
	logger.Info("client.request", "component", "app", "data", "synthetic-secret")
	commandLogger(out).Error("client application stopped", "outcome", "failed")
	commandLogger(out).Error("client build identity rejected")
	if len(info) != 1 || len(failures) != 2 {
		t.Fatal(info, failures)
	}
}
