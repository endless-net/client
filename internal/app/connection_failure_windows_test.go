//go:build windows

package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/dataplane"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/sys/windows"
)

func TestNativeConnectionFailuresKeepSafeActionableCategory(t *testing.T) {
	for _, tc := range []struct {
		native   error
		fallback connectivity.FailureKind
		want     error
	}{
		{dataplane.ErrAdapterPermission, connectivity.FailureApply, connectivity.FailurePermission},
		{dataplane.ErrIPPermission, connectivity.FailureApply, connectivity.FailurePermission},
		{dataplane.ErrPolicyPermission, connectivity.FailureApply, connectivity.FailurePermission},
		{dataplane.ErrIPConflict, connectivity.FailureApply, connectivity.FailureConflict},
		{dataplane.ErrPolicyOwnership, connectivity.FailureCleanup, connectivity.FailureConflict},
		{dataplane.ErrPolicyUncertain, connectivity.FailureCleanup, connectivity.FailureCleanup},
		{dataplane.ErrEngine, connectivity.FailureApply, connectivity.FailureApply},
		{context.DeadlineExceeded, connectivity.FailurePath, connectivity.FailurePath},
		{connectivity.ErrExpired, connectivity.FailureApply, connectivity.FailureAccess},
		{connectivity.ErrDenied, connectivity.FailureApply, connectivity.FailureAccess},
		{connectivity.ErrRevoked, connectivity.FailureApply, connectivity.FailureRevoked},
		{connectivity.ErrTrust, connectivity.FailureApply, connectivity.FailureTrust},
		{connectivity.ErrClock, connectivity.FailureApply, connectivity.ErrClock},
	} {
		got := nativeConnectionFailure(errors.Join(tc.native, errors.New("synthetic-secret backend response")), tc.fallback)
		if got != tc.want || strings.Contains(got.Error(), "synthetic-secret") || connectionOperationError(got) != tc.want {
			t.Fatal("classification or sanitization lost through worker", got)
		}
	}
}

func TestWindowsMapFailureLogsSafeCorrelation(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}})
	detail := &connectivity.MapStreamFailure{
		Step: "verify_event", FullSnapshot: true, FloorRevision: 40, PreviousRevision: 42, EventRevision: 41,
		FrameKind: "resync", FrameFromRevision: new(uint64(42)), ReceiveBytes: 120, HTTPSpan: sc,
	}
	signals.windowsNetworkFailure(141, "map_stream_ended", errors.Join(detail, connectivity.ErrMapEnvelope, errors.New("synthetic-secret")))
	var record map[string]any
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{
		"trace_id": sc.TraceID().String(), "span_id": sc.SpanID().String(),
		"error_code": "map_envelope_invalid",
		"map_step":   "verify_event", "map_frame_kind": "resync", "map_frame_from_revision": float64(42),
		"map_floor_revision": float64(40), "map_previous_revision": float64(42),
		"last_event_revision": float64(41), "map_receive_bytes": float64(120),
	} {
		if got := record[key]; got != want {
			t.Errorf("%s = %v, want %v", key, got, want)
		}
	}
	if strings.Contains(logs.String(), "synthetic-secret") {
		t.Fatal("logged raw error")
	}
}

type testDNSFailure struct{ error }

func (e testDNSFailure) Unwrap() error { return e.error }
func (testDNSFailure) DNSStep() string { return "effective_dns" }

func TestWindowsDNSFailureKeepsTypeWithoutResolverData(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	signals.windowsNetworkFailure(1, "apply_dns", testDNSFailure{&json.UnmarshalTypeError{Value: "synthetic-secret"}})
	var record struct {
		Step  string   `json:"dns_step"`
		Types []string `json:"error_types"`
	}
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil || record.Step != "effective_dns" || len(record.Types) != 2 || record.Types[1] != "*json.UnmarshalTypeError" || strings.Contains(logs.String(), "synthetic-secret") {
		t.Fatal("missing or unsafe DNS diagnostic", record, err)
	}
}

func TestWindowsNetworkFailureLogsStageWithoutRawError(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	signals.windowsNetworkFailure(141, "cleanup_wfp_remove", errors.Join(dataplane.ErrPolicyPermission, windows.ERROR_ACCESS_DENIED, errors.New("synthetic-secret")))
	signals.windowsNetworkFailure(141, "apply_route", context.Canceled)
	var record struct {
		Message     string `json:"msg"`
		Operation   string `json:"operation"`
		ErrorCode   string `json:"error_code"`
		Generation  uint64 `json:"generation"`
		WindowsCode uint32 `json:"win32_code"`
	}
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if record.Message != "client.connection.native_failure" || record.Operation != "cleanup_wfp_remove" || record.ErrorCode != "permission_denied" || record.Generation != 141 || record.WindowsCode != uint32(windows.ERROR_ACCESS_DENIED) || strings.Contains(logs.String(), "synthetic-secret") {
		t.Fatal("missing or unsafe network failure event", record)
	}
}

func TestWindowsExpiredPairCandidatesLogsReasonAndTimeBounds(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	expires := time.Date(2026, 12, 7, 8, 32, 19, 0, time.UTC)
	failure := &connectivity.PairCandidatesExpired{
		ExpiresAt: expires, LocalTime: expires.Add(-time.Second), ServerTimeUpper: expires.Add(time.Second),
	}
	detail := &connectivity.MapStreamFailure{Step: "verify_pair_candidates", FrameKind: "pair_candidates"}
	signals.windowsNetworkFailure(194, "map_stream_ended", errors.Join(detail, failure))
	var record map[string]any
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"error_code": "pair_candidates_expired", "map_step": "verify_pair_candidates", "map_frame_kind": "pair_candidates",
		"pair_plan_expires_at": expires.Format(time.RFC3339), "pair_plan_local_time": failure.LocalTime.Format(time.RFC3339),
		"pair_plan_server_time_upper": failure.ServerTimeUpper.Format(time.RFC3339),
	} {
		if got := record[key]; got != want {
			t.Errorf("%s = %v, want %s", key, got, want)
		}
	}
}

type refreshTestError struct{ error }

func (refreshTestError) RefreshStep() string { return "plan_filters" }
func (e refreshTestError) Unwrap() error     { return e.error }
func TestRefreshFailurePreservesActionableClassification(t *testing.T) {
	for _, tc := range []struct {
		cause error
		want  connectivity.FailureKind
	}{
		{errors.New("private backend detail"), connectivity.FailureRefreshFilters},
		{dataplane.ErrPolicyPermission, connectivity.FailurePermission},
	} {
		got := nativeConnectionFailure(refreshTestError{tc.cause}, connectivity.FailureApply)
		if connectionOperationError(got) != tc.want {
			t.Fatalf("unexpected refresh failure: %v", got)
		}
	}
}

func (refreshTestError) MapRevisions() (uint64, uint64) { return 41, 42 }

func TestRefreshFailureLogsRevisionsAndRetainsRecovery(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	err := refreshTestError{errors.New("synthetic-secret")}
	if !recoverMapApplication(err) {
		t.Fatal("stage details disabled recovery")
	}
	signals.windowsNetworkFailure(141, "map.refresh.plan_filters", err)
	var record map[string]any
	if json.Unmarshal(logs.Bytes(), &record) != nil || record["previous_map_revision"] != float64(41) || record["target_map_revision"] != float64(42) || strings.Contains(logs.String(), "synthetic-secret") {
		t.Fatal("missing revisions or unsafe diagnostics")
	}
}
