package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/endless-net/client/internal/connectivity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAndroidDiagnosticsKeepMapAndDNSDetailsWithoutErrorText(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&out, nil))
	LogAndroidStep(logger, "exit", errors.Join(
		&connectivity.MapStreamFailure{Step: "verify", EventRevision: 23, FrameKind: "snapshot", RPCCode: "invalid_argument"},
		&connectivity.UnsupportedDNS{Magic: true, PeerZone: true, Zones: 1, SearchDomains: 2},
		status.Error(codes.Unavailable, "synthetic-secret"), syscall.EACCES))
	var event struct {
		Operation, Outcome string
		Step               string `json:"map_step"`
		Revision           uint64 `json:"last_event_revision"`
		Code               string `json:"error_code"`
		GRPC               string `json:"grpc_code"`
		OS                 uint64 `json:"os_code"`
		Zones              int    `json:"dns_zones"`
		Causes             []string
	}
	if err := json.Unmarshal(out.Bytes(), &event); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "synthetic-secret") || event.Operation != "exit" || event.Outcome != "failure" ||
		event.Step != "verify" || event.Revision != 23 || event.Code != "dns_unsupported" || event.Zones != 1 ||
		event.GRPC != "Unavailable" || event.OS != uint64(syscall.EACCES) ||
		!slices.Contains(event.Causes, "connectivity.ErrDNSUnsupported") || !slices.Contains(event.Causes, "connectivity.ErrMap") {
		t.Fatal("missing or unsafe diagnostics", event)
	}
}

func TestAndroidProgressAndCancellation(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&out, nil))
	LogAndroidStep(logger, "ready", nil)
	LogAndroidStep(logger, "vpn_bridge", context.Canceled)
	if !strings.Contains(out.String(), `"outcome":"success"`) || !strings.Contains(out.String(), `"outcome":"cancelled"`) || strings.Contains(out.String(), "error_code") {
		t.Fatal(out.String())
	}
}
