package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LogAndroidStep records only static operation names and typed diagnostics.
// The command's stdout is reserved for the private VpnService protocol.
func LogAndroidStep(logger *slog.Logger, operation string, err error) {
	const event = "client.android.runtime"
	if err == nil {
		logger.Info(event, "operation", operation, "outcome", "success")
		return
	}
	if errors.Is(err, context.Canceled) {
		logger.Info(event, "operation", operation, "outcome", "cancelled")
		return
	}
	// status.Code may format a wrapped error, including its private message.
	grpcCode := codes.Unknown
	var grpcError interface{ GRPCStatus() *status.Status }
	if errors.As(err, &grpcError) {
		if st := grpcError.GRPCStatus(); st != nil {
			grpcCode = st.Code()
		}
	}
	fields := []any{"operation", operation, "outcome", "failure", "error_code", connectionFailureCode(err),
		"error_type", fmt.Sprintf("%T", err), "grpc_code", grpcCode.String()}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		fields = append(fields, "os_code", uint64(errno))
	}
	var matches []string
	for _, item := range mobileErrors {
		if errors.Is(err, item.err) {
			matches = append(matches, item.name)
		}
	}
	if len(matches) > 0 {
		fields = append(fields, "causes", matches)
	}
	logger.Warn(event, mapFailureFields(fields, err)...)
}

// Preserve all matches, including wrapped and joined causes. Error strings
// can contain bootstrap credentials, account identifiers or local paths.
var mobileErrors = []struct {
	err  error
	name string
}{
	{connectivity.ErrRelayGrantChanged, "connectivity.ErrRelayGrantChanged"},
	{connectivity.ErrDNSAssignment, "connectivity.ErrDNSAssignment"},
	{connectivity.ErrDNSUnsupported, "connectivity.ErrDNSUnsupported"},
	{connectivity.ErrDNSUnmanaged, "connectivity.ErrDNSUnmanaged"},
	{connectivity.ErrDNSQuery, "connectivity.ErrDNSQuery"},
	{connectivity.ErrDNSUpstream, "connectivity.ErrDNSUpstream"},
	{connectivity.ErrFlowUnconfirmed, "connectivity.ErrFlowUnconfirmed"},
	{connectivity.ErrUnavailable, "connectivity.ErrUnavailable"},
	{connectivity.ErrStreamInterrupted, "connectivity.ErrStreamInterrupted"},
	{connectivity.ErrMapStreamRotation, "connectivity.ErrMapStreamRotation"},
	{connectivity.ErrMapStreamRead, "connectivity.ErrMapStreamRead"},
	{connectivity.ErrMapFrame, "connectivity.ErrMapFrame"},
	{connectivity.ErrProtocol, "connectivity.ErrProtocol"},
	{connectivity.ErrDenied, "connectivity.ErrDenied"},
	{connectivity.ErrRevoked, "connectivity.ErrRevoked"},
	{connectivity.ErrEndpointUncertain, "connectivity.ErrEndpointUncertain"},
	{connectivity.ErrClock, "connectivity.ErrClock"},
	{connectivity.ErrExpired, "connectivity.ErrExpired"},
	{connectivity.ErrSourceChanged, "connectivity.ErrSourceChanged"},
	{connectivity.ErrConfig, "connectivity.ErrConfig"},
	{connectivity.ErrMap, "connectivity.ErrMap"},
	{connectivity.ErrMapEvent, "connectivity.ErrMapEvent"},
	{connectivity.ErrMapEnvelope, "connectivity.ErrMapEnvelope"},
	{connectivity.ErrMapTimeProof, "connectivity.ErrMapTimeProof"},
	{connectivity.ErrMapNotYetValid, "connectivity.ErrMapNotYetValid"},
	{connectivity.ErrMapRelay, "connectivity.ErrMapRelay"},
	{connectivity.ErrMapProfile, "connectivity.ErrMapProfile"},
	{connectivity.ErrTrust, "connectivity.ErrTrust"},
	{connectivity.ErrMapSigningKey, "connectivity.ErrMapSigningKey"},
	{connectivity.ErrMapRevisionRollback, "connectivity.ErrMapRevisionRollback"},
	{connectivity.ErrMapIssueRollback, "connectivity.ErrMapIssueRollback"},
	{connectivity.ErrMapContentConflict, "connectivity.ErrMapContentConflict"},
	{connectivity.ErrControlConflict, "connectivity.ErrControlConflict"},
	{connectivity.ErrReplay, "connectivity.ErrReplay"},
	{connectivity.ErrStale, "connectivity.ErrStale"},
	{connectivity.ErrNoMap, "connectivity.ErrNoMap"},
	{connectivity.ErrResync, "connectivity.ErrResync"},
	{connectivity.ErrCredentialInvalid, "connectivity.ErrCredentialInvalid"},
	{connectivity.ErrPublication, "connectivity.ErrPublication"},
	{connectivity.ErrPublicationTarget, "connectivity.ErrPublicationTarget"},
	{state.ErrFileConflict, "state.ErrFileConflict"},
	{state.ErrFileRestricted, "state.ErrFileRestricted"},
	{state.ErrUnsupportedFormat, "state.ErrUnsupportedFormat"},
	{state.ErrMissing, "state.ErrMissing"},
	{state.ErrCorrupt, "state.ErrCorrupt"},
	{state.ErrStale, "state.ErrStale"},
	{state.ErrUncertain, "state.ErrUncertain"},
	{state.ErrCapacity, "state.ErrCapacity"},
	{dataplane.ErrDirectPath, "dataplane.ErrDirectPath"},
	{dataplane.ErrNoAuthority, "dataplane.ErrNoAuthority"},
	{dataplane.ErrPacketIO, "dataplane.ErrPacketIO"},
	{dataplane.ErrAdapterUncertain, "dataplane.ErrAdapterUncertain"},
	{dataplane.ErrAdapterPermission, "dataplane.ErrAdapterPermission"},
	{dataplane.ErrAdapterConflict, "dataplane.ErrAdapterConflict"},
	{dataplane.ErrAdapterOwnership, "dataplane.ErrAdapterOwnership"},
	{dataplane.ErrIPPermission, "dataplane.ErrIPPermission"},
	{dataplane.ErrIPConflict, "dataplane.ErrIPConflict"},
	{dataplane.ErrIPOwnership, "dataplane.ErrIPOwnership"},
	{dataplane.ErrPolicyPermission, "dataplane.ErrPolicyPermission"},
	{dataplane.ErrPolicyOwnership, "dataplane.ErrPolicyOwnership"},
	{dataplane.ErrHysteresis, "dataplane.ErrHysteresis"},
	{dataplane.ErrProbeBudget, "dataplane.ErrProbeBudget"},
	{dataplane.ErrRelay, "dataplane.ErrRelay"},
	{dataplane.ErrRelayPeer, "dataplane.ErrRelayPeer"},
	{dataplane.ErrTransportCapacity, "dataplane.ErrTransportCapacity"},
	{dataplane.ErrConfiguration, "dataplane.ErrConfiguration"},
	{dataplane.ErrEngine, "dataplane.ErrEngine"},
	{dataplane.ErrClosed, "dataplane.ErrClosed"},
	{control.ErrApprovalNotDue, "control.ErrApprovalNotDue"},
	{control.ErrBootstrap, "control.ErrBootstrap"},
	{control.ErrBootstrapProtocol, "control.ErrBootstrapProtocol"},
	{control.ErrBootstrapState, "control.ErrBootstrapState"},
	{control.ErrCredentialsLogin, "control.ErrCredentialsLogin"},
	{control.ErrCredentialsProtocol, "control.ErrCredentialsProtocol"},
	{control.ErrCredentialsUnavailable, "control.ErrCredentialsUnavailable"},
	{control.ErrDashboardConflict, "control.ErrDashboardConflict"},
	{control.ErrDashboardInput, "control.ErrDashboardInput"},
	{control.ErrDashboardUnavailable, "control.ErrDashboardUnavailable"},
	{control.ErrDefaultTargetProtocol, "control.ErrDefaultTargetProtocol"},
	{control.ErrLoginQueueFull, "control.ErrLoginQueueFull"},
	{control.ErrLoginPhaseUnsupported, "control.ErrLoginPhaseUnsupported"},
	{control.ErrLoginWorkerRunning, "control.ErrLoginWorkerRunning"},
	{control.ErrNativeProtocol, "control.ErrNativeProtocol"},
	{control.ErrRegistrationProtocol, "control.ErrRegistrationProtocol"},
	{control.ErrRegistrationUnavailable, "control.ErrRegistrationUnavailable"},
	{control.ErrRemoteStepUp, "control.ErrRemoteStepUp"},
	{control.ErrRemoteUnavailable, "control.ErrRemoteUnavailable"},
	{control.ErrRemoteConflict, "control.ErrRemoteConflict"},
	{control.ErrRevocationUnknown, "control.ErrRevocationUnknown"},
	{control.ErrRevocationConflict, "control.ErrRevocationConflict"},
	{control.ErrQueryLimit, "control.ErrQueryLimit"},
	{control.ErrTargetDenied, "control.ErrTargetDenied"},
	{control.ErrSessionDenied, "control.ErrSessionDenied"},
	{control.ErrTargetProtocol, "control.ErrTargetProtocol"},
}
