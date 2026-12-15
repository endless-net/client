package localapi

import (
	"context"
	"errors"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// connectionDetails recognizes only finite safe failures; arbitrary backend
// text, native codes and transport bodies are never projected into the API.
func connectionDetails(err error) *clientv0.Failure {
	var kind connectivity.FailureKind
	if !errors.As(err, &kind) {
		if errors.Is(err, connectivity.ErrClock) {
			return &clientv0.Failure{Code: clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, ReasonKey: "client.connection.clock_unsafe", ActionOwner: clientv0.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR}
		}
		return nil
	}
	f := &clientv0.Failure{Retryable: true, ActionOwner: clientv0.ActionOwner_ACTION_OWNER_USER}
	switch kind {
	case connectivity.FailureSessionCreate:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.session_create_failed"
	case connectivity.FailureSessionConnect:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.session_connect_failed"
	case connectivity.FailureSessionServe:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.session_interrupted"
	case connectivity.FailureEndpointAnnouncement:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.endpoint_announcement_failed"
	case connectivity.FailureMapRevisionRollback:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.map_revision_rollback", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureMapIssueRollback:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.map_issue_time_rollback", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureMapContentConflict:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.map_content_conflict", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureControlConflict:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.control_conflict", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureMapQueue:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.map_queue_full"
	case connectivity.FailureStateCapacity:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.state_capacity"
	case connectivity.FailureStateUnavailable:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.state_unavailable"
	case connectivity.FailureStateWrite:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.state_write_unconfirmed"
	case connectivity.FailurePermissionRevoked:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_POLICY_BLOCKED, "client.connection.permission_revoked", clientv0.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR, false
	case connectivity.FailureAccess:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_POLICY_BLOCKED, "client.connection.access_denied", clientv0.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR, false
	case connectivity.FailurePermission:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_PERMISSION_REQUIRED, "client.connection.permission_required", clientv0.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR, false
	case connectivity.FailureConflict:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_RESOURCE_CONFLICT, "client.connection.resource_conflict", clientv0.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR, false
	case connectivity.FailureRefreshState:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_state", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshAuthorization:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_authorization", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshAddress:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_address", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshRoutes:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_routes", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshFilters:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_filters", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshPaths:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_paths", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshDNS:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_dns", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureRefreshContext:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.refresh_context", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailureApply:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.apply_failed", clientv0.ActionOwner_ACTION_OWNER_SUPPORT
	case connectivity.FailurePath:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.path_unconfirmed"
	case connectivity.FailureCleanup:
		f.Code, f.ReasonKey, f.ActionOwner = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.cleanup_unconfirmed", clientv0.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR
	case connectivity.FailureControl:
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, "client.connection.control_unavailable"
	case connectivity.FailureDNSAssignment:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.dns_assignment_invalid", clientv0.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR, false
	case connectivity.FailureDNSUnsupported:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.dns_unsupported", clientv0.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR, false
	case connectivity.FailureMap:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.map_rejected", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureConfiguration:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.configuration_invalid", clientv0.ActionOwner_ACTION_OWNER_DEVICE_ADMINISTRATOR, false
	case connectivity.FailureCheckpoint:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.checkpoint_unavailable", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureProtocol:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_APPLY_FAILED, "client.connection.protocol_rejected", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureTrust:
		f.Code, f.ReasonKey, f.Retryable = clientv0.ErrorCode_ERROR_CODE_POLICY_BLOCKED, "client.connection.trust_required", false
	case connectivity.FailureCredentialInvalid:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_POLICY_BLOCKED, "client.connection.credential_rejected", clientv0.ActionOwner_ACTION_OWNER_SUPPORT, false
	case connectivity.FailureCredential:
		f.Code, f.ReasonKey, f.Retryable = clientv0.ErrorCode_ERROR_CODE_POLICY_BLOCKED, "client.connection.credential_expired", false
	case connectivity.FailureLogin:
		f.Code, f.ReasonKey, f.Retryable = clientv0.ErrorCode_ERROR_CODE_NEEDS_LOGIN, "client.connection.login_required", false
	case connectivity.FailureRevoked:
		f.Code, f.ReasonKey, f.ActionOwner, f.Retryable = clientv0.ErrorCode_ERROR_CODE_POLICY_BLOCKED, "client.connection.registration_revoked", clientv0.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR, false
	default:
		return nil
	}
	return f
}

// ObservedConnectionFailure projects an error into bounded public diagnostics for status and logs.
func ObservedConnectionFailure(err error) *clientv0.Failure {
	if err == nil {
		return nil
	}
	if f := connectionDetails(err); f != nil {
		return f
	}
	f := &clientv0.Failure{Code: clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, ReasonKey: "client.connection.failed", Retryable: true, ActionOwner: clientv0.ActionOwner_ACTION_OWNER_USER}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_DEADLINE_EXCEEDED, "client.connection.deadline"
	case errors.Is(err, context.Canceled):
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_CANCELLED, "client.connection.cancelled"
	case errors.Is(err, state.ErrStale):
		f.Code, f.ReasonKey = clientv0.ErrorCode_ERROR_CODE_STALE_STATE, "client.connection.stale"
	}
	return f
}

func observedMapMatchesTarget(local connectivity.LocalObservation, target *state.MapCursor) bool {
	return target == nil || local.MapRevision == target.Revision.Network && local.MapPayloadHash == target.PayloadHash
}

func endpointExchange(connection *state.ConnectionState) *clientv0.EndpointExchange {
	pending := connection.EndpointRequest
	if pending == nil || pending.IntentGeneration != connection.Generation {
		return nil
	}
	exchange := &clientv0.EndpointExchange{}
	if !pending.PreviousConfirmedAt.IsZero() {
		exchange.LastConfirmedAt = timestamppb.New(pending.PreviousConfirmedAt)
		if !pending.PreviousOnlineUntil.IsZero() {
			exchange.ExpiresAt = timestamppb.New(pending.PreviousOnlineUntil)
		}
	}
	dispatch := pending.LastDispatch()
	if dispatch == nil {
		if exchange.LastConfirmedAt == nil {
			return nil
		}
		return exchange
	}
	exchange.Endpoints = dispatch.Endpoints
	exchange.InterfaceEndpoints = dispatch.Sources.Interface
	exchange.StunMappedEndpoints = dispatch.Sources.STUN
	exchange.AnnouncedOnline = dispatch.Online
	if !dispatch.At.IsZero() {
		exchange.DispatchedAt = timestamppb.New(dispatch.At)
	}
	if receipt := pending.Receipt; receipt != nil {
		exchange.Acknowledged = true
		exchange.LastConfirmedAt = timestamppb.New(receipt.UpdatedAt)
		exchange.ExpiresAt = timestamppb.New(receipt.ExpiresAt)
	}
	return exchange
}

// A cached dataplane sample can outlive a trial between two local API reads.
func publicPeerTransport(v *clientv0.PeerTransportStatus, current bool, metadata *clientv0.SnapshotMetadata) *clientv0.PeerTransportStatus {
	out := proto.CloneOf(v)
	if !current {
		out.SelectedCandidate = nil
		out.EstablishedCryptoSuite = ""
	}
	if attempt := out.DirectAttempt; attempt != nil {
		now := metadata.GetGeneratedAt()
		if !current || !now.IsValid() || !attempt.ExpiresAt.IsValid() || !now.AsTime().Before(attempt.ExpiresAt.AsTime()) {
			out.DirectAttempt = nil
		}
	}
	return out
}

// Keep only the durable fields needed to overlay a fresh runtime sample.
// The watch stream must never retain the store profile or endpoint request.
type connectionProjection struct {
	generation                               uint64
	intent                                   state.DesiredIntent
	registered, hasAttempt, journal, pending bool
	network                                  string
	target, last                             *state.MapCursor
}

func connectionBase(r *clientv0.Status, p state.Profile) connectionProjection {
	connection := p.Connection
	if connection == nil {
		return connectionProjection{}
	}
	r.EndpointExchange = endpointExchange(connection)
	desired := clientv0.DesiredState_DESIRED_STATE_DISCONNECTED
	if connection.Intent == state.IntentConnected {
		desired = clientv0.DesiredState_DESIRED_STATE_CONNECTED
	}
	r.Intent = &clientv0.ConnectionIntent{DesiredState: desired, UpdatedAt: timestamppb.New(connection.AcceptedAt)}
	r.UserDisconnected = connection.Intent == state.IntentDisconnected
	r.ServiceState = clientv0.ServiceState_SERVICE_STATE_RECOVERING
	r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_UNSPECIFIED
	view := connectionProjection{generation: connection.Generation, intent: connection.Intent, journal: connection.Journal != nil}
	if p.Attempt != nil {
		view.hasAttempt = true
		view.network = p.Attempt.NetworkID
		view.registered = p.Attempt.Phase == enrollment.Registered
	}
	if target := connection.MapCursor; target != nil {
		view.target = &state.MapCursor{Revision: target.Revision, PayloadHash: target.PayloadHash}
	}
	if last := connection.LastAppliedMap; last != nil {
		view.last = &state.MapCursor{Revision: last.Revision}
	}
	pending := connection.EndpointRequest
	view.pending = pending != nil && pending.IntentGeneration == connection.Generation && pending.Receipt == nil
	return view
}

func projectConnection(r *clientv0.Status, view connectionProjection, v connectivity.Observation) {
	if v.Profile == "" {
		return
	}
	r.ApiLink = proto.CloneOf(v.Local.APILink)
	r.RelayLink = proto.CloneOf(v.Local.RelayLink)
	if f := ObservedConnectionFailure(v.Failure); f != nil {
		r.Failures = append(r.Failures, f)
	}
	if f := ObservedConnectionFailure(v.CleanupFailure); f != nil {
		r.Failures = append(r.Failures, f)
	}
	if v.Phase == connectivity.PhaseConnected && v.Local.Permission.ClockUnsafe {
		r.ServiceState = clientv0.ServiceState_SERVICE_STATE_ERROR
		r.ControlState = clientv0.ControlState_CONTROL_STATE_CACHE_INVALID
		r.Failures = append(r.Failures, connectionDetails(connectivity.ErrClock))
		return
	}
	if v.Phase == connectivity.PhaseConnected && v.Local.Permission.Revoked {
		r.ServiceState = clientv0.ServiceState_SERVICE_STATE_POLICY_BLOCKED
		r.ControlState = clientv0.ControlState_CONTROL_STATE_POLICY_BLOCKED
		r.Failures = append(r.Failures, connectionDetails(connectivity.FailurePermissionRevoked))
		return
	}
	matchesTarget := observedMapMatchesTarget(v.Local, view.target)
	if (!v.Local.Known || !v.Local.Applied) && view.target != nil && view.intent == state.IntentConnected && view.hasAttempt {
		r.Agent = &clientv0.AgentStatus{SnapshotState: clientv0.AgentSnapshotState_AGENT_SNAPSHOT_STATE_ABSENT, NodeId: r.NodeId, NetworkId: view.network, TargetMapRevision: view.target.Revision.Network}
		if last := view.last; last != nil {
			r.Agent.SnapshotState = clientv0.AgentSnapshotState_AGENT_SNAPSHOT_STATE_PREVIOUS
			r.Agent.MapRevision = last.Revision.Network
		}
	}
	if v.Local.Known && v.Local.Applied {
		local := v.Local
		r.MapRevision, r.PeerCount = local.MapRevision, local.PeerCount
		if local.Address != "" {
			r.OverlayAddresses = []string{local.Address}
		}
		r.Agent = &clientv0.AgentStatus{SnapshotState: clientv0.AgentSnapshotState_AGENT_SNAPSHOT_STATE_PREVIOUS, MapRevision: local.MapRevision, ConnectionPaused: !local.Permission.NewFlows, NodeId: r.NodeId, NetworkId: view.network, OverlayAddresses: append([]string(nil), r.OverlayAddresses...), PeerCount: local.PeerCount, GeneratedAt: timestamppb.New(local.GeneratedAt), DirectPathCount: local.DirectPaths}
		r.Agent.RelayPathCount = local.RelayPaths
		for _, transport := range local.PeerTransports {
			if transport != nil {
				current := local.Permission.NewFlows && matchesTarget && v.Phase == connectivity.PhaseConnected
				r.PeerTransports = append(r.PeerTransports, publicPeerTransport(transport, current, r.Metadata))
			}
		}
		if local.Permission.NewFlows && matchesTarget {
			r.Agent.SnapshotState = clientv0.AgentSnapshotState_AGENT_SNAPSHOT_STATE_CURRENT
		}
		if view.target != nil {
			r.Agent.TargetMapRevision = view.target.Revision.Network
		}
	}
	switch v.Phase {
	case connectivity.PhaseConnecting:
		r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_CONNECTING
	case connectivity.PhaseDisconnecting:
		r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_DISCONNECTING
	case connectivity.PhaseDisconnected:
		if !v.CleanupPending && !view.journal {
			r.ServiceState = clientv0.ServiceState_SERVICE_STATE_DISCONNECTED
			r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_DISCONNECTED
			if view.pending {
				r.ControlState = clientv0.ControlState_CONTROL_STATE_DEGRADED
				r.Failures = append(r.Failures, &clientv0.Failure{Code: clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, ReasonKey: "client.connection.discovery_unconfirmed", ActionOwner: clientv0.ActionOwner_ACTION_OWNER_SUPPORT})
			}
		}
	case connectivity.PhaseConnected:
		local := v.Local
		if local.ControlUnavailable {
			r.Failures = append(r.Failures, connectionDetails(connectivity.FailureControl))
		}
		if local.EndpointRefreshUnconfirmed {
			r.Failures = append(r.Failures, &clientv0.Failure{
				Code: clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, ReasonKey: "client.connection.endpoint_refresh_unconfirmed",
				Retryable: true, ActionOwner: clientv0.ActionOwner_ACTION_OWNER_SUPPORT,
			})
		}
		// The owner entered this phase after the tunnel started. Map
		// installation and packet permissions are reported by Agent.
		r.ServiceState = clientv0.ServiceState_SERVICE_STATE_CONNECTED
		r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_CONNECTED
		r.ControlState = clientv0.ControlState_CONTROL_STATE_READY
		if local.ControlUnavailable {
			r.ControlState = clientv0.ControlState_CONTROL_STATE_OFFLINE_CACHE
			r.ServiceState = clientv0.ServiceState_SERVICE_STATE_DEGRADED
		} else if local.EndpointRefreshUnconfirmed {
			r.ControlState = clientv0.ControlState_CONTROL_STATE_DEGRADED
		}
		if local.MapApplyPending {
			r.ServiceState = clientv0.ServiceState_SERVICE_STATE_DEGRADED
			r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_CONNECTING
			r.Failures = append(r.Failures, connectionDetails(connectivity.FailureApply))
		} else if local.Known && local.Applied && local.PeerCount == 0 && local.Address != "" && !local.ControlUnavailable {
			r.ServiceState = clientv0.ServiceState_SERVICE_STATE_LOCAL_READY
			r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_LOCAL_READY
		}
	case connectivity.PhaseFailed:
		if v.RetryScheduled {
			r.Failures = append(r.Failures, &clientv0.Failure{
				Code: clientv0.ErrorCode_ERROR_CODE_UNAVAILABLE, ReasonKey: "client.connection.retry_scheduled",
				Retryable: true, ActionOwner: clientv0.ActionOwner_ACTION_OWNER_USER,
			})
		}
		r.ServiceState = clientv0.ServiceState_SERVICE_STATE_ERROR
		if !v.CleanupPending && !view.journal {
			r.ConnectionPhase = clientv0.ConnectionPhase_CONNECTION_PHASE_DISCONNECTED
		}
	}
}
