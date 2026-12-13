package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/state"
)

// nativeConnectionFailure discards raw backend diagnostics. Keep only known
// actionable classifications, with no arbitrary message or native code payload.
func nativeConnectionFailure(err error, fallback connectivity.FailureKind) error {
	kind := nativeFailureKind(err, fallback)
	if kind != connectivity.FailureApply {
		return kind
	}
	var refresh interface{ RefreshStep() string }
	if !errors.As(err, &refresh) {
		return kind
	}
	switch refresh.RefreshStep() {
	case "profile", "persist_cursor", "read_journal", "record_address", "journal_removal", "record_removal", "journal_addition", "record_route", "reload_profile", "record_applied":
		return connectivity.FailureRefreshState
	case "confirm_lease", "activation_fence", "schedule_expiry", "resume_source", "verify_lease":
		return connectivity.FailureRefreshAuthorization
	case "plan_addresses_and_routes", "inspect_address":
		return connectivity.FailureRefreshAddress
	case "pin_outer", "verify_routes", "retire_direct_routes", "inspect_route", "remove_route", "create_route":
		return connectivity.FailureRefreshRoutes
	case "plan_filters", "install_filters", "replan_filters":
		return connectivity.FailureRefreshFilters
	case "refresh_paths":
		return connectivity.FailureRefreshPaths
	case "compile_dns", "apply_dns":
		return connectivity.FailureRefreshDNS
	case "context":
		return connectivity.FailureRefreshContext
	default:
		return kind
	}
}

// Recovery uses the underlying classification before presentation details.
func nativeFailureKind(err error, fallback connectivity.FailureKind) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, control.ErrCredentialsLogin):
		return connectivity.FailureLogin
	case errors.Is(err, control.ErrBootstrapUnavailable), errors.Is(err, connectivity.ErrUnavailable):
		return connectivity.FailureControl
	case errors.Is(err, control.ErrBootstrapState):
		return connectivity.FailureCheckpoint
	case errors.Is(err, control.ErrBootstrapProtocol), errors.Is(err, connectivity.ErrProtocol):
		return connectivity.FailureProtocol
	case errors.Is(err, connectivity.ErrDNSAssignment):
		return connectivity.FailureDNSAssignment
	case errors.Is(err, connectivity.ErrDNSUnsupported):
		return connectivity.FailureDNSUnsupported
	case errors.Is(err, connectivity.ErrMapRevisionRollback):
		return connectivity.FailureMapRevisionRollback
	case errors.Is(err, connectivity.ErrMapIssueRollback):
		return connectivity.FailureMapIssueRollback
	case errors.Is(err, connectivity.ErrMapContentConflict):
		return connectivity.FailureMapContentConflict
	case errors.Is(err, connectivity.ErrControlConflict):
		return connectivity.FailureControlConflict
	case errors.Is(err, connectivity.ErrMap), errors.Is(err, connectivity.ErrStale):
		return connectivity.FailureMap
	case errors.Is(err, connectivity.ErrConfig):
		return connectivity.FailureConfiguration
	case errors.Is(err, control.ErrBootstrap), errors.Is(err, control.ErrCredentialsProtocol):
		return connectivity.FailureTrust
	case errors.Is(err, dataplane.ErrAdapterPermission), errors.Is(err, dataplane.ErrIPPermission), errors.Is(err, dataplane.ErrPolicyPermission):
		return connectivity.FailurePermission
	case errors.Is(err, dataplane.ErrAdapterConflict), errors.Is(err, dataplane.ErrIPConflict), errors.Is(err, dataplane.ErrAdapterOwnership), errors.Is(err, dataplane.ErrIPOwnership), errors.Is(err, dataplane.ErrPolicyOwnership):
		return connectivity.FailureConflict
	case errors.Is(err, connectivity.ErrClock):
		return connectivity.ErrClock
	case errors.Is(err, connectivity.ErrTrust):
		return connectivity.FailureTrust
	case errors.Is(err, connectivity.ErrCredentialInvalid):
		return connectivity.FailureCredentialInvalid
	case errors.Is(err, connectivity.ErrRevoked):
		return connectivity.FailureRevoked
	case errors.Is(err, connectivity.ErrExpired):
		return connectivity.FailureAccess
	case errors.Is(err, connectivity.ErrDenied):
		return connectivity.FailureAccess
	case errors.Is(err, state.ErrStale):
		return state.ErrStale
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		if fallback == connectivity.FailurePath {
			return connectivity.FailurePath
		}
		return context.DeadlineExceeded
	default:
		return fallback
	}
}

// connectionFailureCode returns an allowlisted diagnostic code shared by both runtimes.
func connectionFailureCode(err error) string {
	var expiredCandidates *connectivity.PairCandidatesExpired
	switch {
	case errors.As(err, &expiredCandidates):
		return "pair_candidates_expired"
	case errors.Is(err, connectivity.ErrResync):
		return "resync_required"
	case errors.Is(err, connectivity.ErrExpired):
		return "authority_expired"
	case errors.Is(err, connectivity.ErrDenied):
		return "access_denied"
	case errors.Is(err, connectivity.ErrRevoked):
		return "access_revoked"
	case errors.Is(err, connectivity.ErrMapRevisionRollback):
		return "map_revision_rollback"
	case errors.Is(err, connectivity.ErrMapIssueRollback):
		return "map_issue_time_rollback"
	case errors.Is(err, connectivity.ErrMapContentConflict):
		return "map_content_conflict"
	case errors.Is(err, connectivity.ErrControlConflict):
		return "control_conflict"
	case errors.Is(err, connectivity.ErrMapStreamRead):
		return "map_stream_interrupted"
	case errors.Is(err, connectivity.ErrMapFrame):
		return "map_frame_invalid"
	case errors.Is(err, connectivity.ErrStale):
		return "map_stale"
	case errors.Is(err, connectivity.ErrMapEvent):
		return "map_event_invalid"
	case errors.Is(err, connectivity.ErrMapNotYetValid):
		return "map_issue_time_future"
	case errors.Is(err, connectivity.ErrMapTimeProof):
		return "map_time_proof_invalid"
	case errors.Is(err, connectivity.ErrMapSigningKey):
		return "map_signing_key_untrusted"
	case errors.Is(err, connectivity.ErrMapEnvelope):
		return "map_envelope_invalid"
	case errors.Is(err, connectivity.ErrMapRelay):
		return "map_relay_invalid"
	case errors.Is(err, connectivity.ErrMapProfile):
		return "map_profile_invalid"
	case errors.Is(err, connectivity.ErrEndpointUncertain):
		return "endpoint_outcome_unknown"
	case errors.Is(err, dataplane.ErrTransportCapacity):
		return "endpoint_capacity"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	}
	switch nativeConnectionFailure(err, connectivity.FailureUnknown) {
	case connectivity.FailureControl:
		return "unavailable"
	case connectivity.FailureCheckpoint:
		return "checkpoint_unavailable"
	case connectivity.FailureProtocol:
		return "protocol_rejected"
	case connectivity.FailureCredentialInvalid:
		return "credential_rejected"
	case connectivity.FailureDNSAssignment:
		return "dns_assignment_invalid"
	case connectivity.FailureDNSUnsupported:
		return "dns_unsupported"
	case connectivity.FailureMap:
		return "map_rejected"
	case connectivity.FailureTrust:
		return "trust_required"
	case connectivity.FailureConfiguration:
		return "invalid_configuration"
	default:
		return "failed"
	}
}

var errEndpointReceiptNotCurrent = fmt.Errorf("%w: receipt does not match current announcement after recovery", connectivity.ErrEndpointUncertain)

func mapFailureFields(fields []any, err error) []any {
	var dns *connectivity.UnsupportedDNS
	if errors.As(err, &dns) {
		fields = append(fields, "dns_resolver", dns.Resolver, "dns_magic", dns.Magic, "dns_peer_zone", dns.PeerZone,
			"dns_zones", dns.Zones, "dns_search_domains", dns.SearchDomains, "dns_nameservers", dns.Nameservers,
			"dns_override", dns.Override, "dns_certificates", dns.Certificates, "dns_filter", dns.Filter, "services", dns.Services)
	}
	var login *connectivity.DeviceLoginFailure
	if errors.As(err, &login) {
		fields = append(fields, "rpc", login.RPC, "device_login_step", login.Step)
		if login.RPCCode != "" {
			fields = append(fields, "rpc_code", login.RPCCode)
		}
		return fields
	}
	if errors.Is(err, errEndpointReceiptNotCurrent) {
		return append(fields, "rpc", "UpdateNodeEndpoint", "endpoint_step", "reconcile_receipt")
	}
	var endpoint *connectivity.EndpointFailure
	if errors.As(err, &endpoint) {
		fields = append(fields, "rpc", "UpdateNodeEndpoint", "endpoint_step", endpoint.Step, "endpoint_generation", endpoint.Generation)
		if endpoint.RPCCode != "" {
			fields = append(fields, "rpc_code", endpoint.RPCCode)
		}
		return fields
	}
	var expiredCandidates *connectivity.PairCandidatesExpired
	if errors.As(err, &expiredCandidates) {
		fields = append(fields,
			"pair_plan_expires_at", expiredCandidates.ExpiresAt.UTC(),
			"pair_plan_local_time", expiredCandidates.LocalTime.UTC(),
			"pair_plan_server_time_upper", expiredCandidates.ServerTimeUpper.UTC())
	}
	var d *connectivity.MapStreamFailure
	if !errors.As(err, &d) {
		return fields
	}
	fields = append(fields, "rpc", "WatchMaps", "map_step", d.Step, "full_snapshot", d.FullSnapshot, "requested_revision", d.RequestRevision, "received_records", d.Records, "last_event_revision", d.EventRevision)
	if d.HTTPSpan.IsValid() {
		fields = append(fields, "trace_id", d.HTTPSpan.TraceID().String(), "span_id", d.HTTPSpan.SpanID().String())
	}
	if d.FloorRevision != 0 {
		fields = append(fields, "map_floor_revision", d.FloorRevision)
	}
	if d.PreviousRevision != 0 {
		fields = append(fields, "map_previous_revision", d.PreviousRevision)
	}
	if d.FrameKind != "" {
		fields = append(fields, "map_frame_kind", d.FrameKind)
	}
	if d.FrameFromRevision != nil {
		fields = append(fields, "map_frame_from_revision", *d.FrameFromRevision)
	}
	if d.BodyReadOutcome != "" {
		fields = append(fields, "map_body_end", d.BodyReadOutcome)
	}
	if d.ReceiveBytes != 0 {
		fields = append(fields, "map_receive_bytes", d.ReceiveBytes)
	}
	if d.RPCCode != "" {
		fields = append(fields, "rpc_code", d.RPCCode)
	}
	return fields
}
