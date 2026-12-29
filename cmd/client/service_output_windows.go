package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"

	"github.com/endless-net/client/internal/windowsservice"
	"golang.org/x/sys/windows/svc/eventlog"
)

func commandOutput(mode string) io.Writer {
	if mode == "installed-run" {
		return serviceOutput{stderr: os.Stderr, report: reportServiceEvent}
	}
	return os.Stderr
}

func reportServiceEvent(failed bool, message string) error {
	events, err := eventlog.Open(windowsservice.ServiceName)
	if err != nil {
		return err
	}
	defer func() { _ = events.Close() }()
	if failed {
		return events.Error(1, message)
	}
	return events.Info(1, message)
}

// SCM may have no stderr and the state journal may not be open yet. Mirror
// lifecycle and journal health events, leaving request and network data in the local journal.
type serviceOutput struct {
	stderr io.Writer
	report func(bool, string) error
}

func (s serviceOutput) Write(p []byte) (int, error) {
	n, err := s.stderr.Write(p)
	if !bytes.Contains(p, []byte("client.logs.")) && !bytes.Contains(p, []byte(`"client.lifecycle"`)) && !bytes.Contains(p, []byte(`"client.fx"`)) && !bytes.Contains(p, []byte(`"component":"app"`)) {
		return n, err
	}
	var record struct{ Msg, Level string }
	if json.Unmarshal(p, &record) != nil {
		return n, err
	}
	switch record.Msg {
	case "client.lifecycle", "client.fx", "client.logs.loss", "client.logs.archive_unavailable", "client.logs.failure_snapshot_unavailable", "client build identity rejected", "installed client configuration rejected", "client configuration rejected", "client application rejected", "client application stopped":
	default:
		return n, err
	}
	if s.report(record.Level == "ERROR", string(bytes.TrimSpace(p))) == nil {
		return len(p), nil
	}
	return n, err
}
