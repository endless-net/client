package app

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"strconv"
	"syscall"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/status"
)

// Only bounded codes reach the local journal. Wrapped errors can contain URLs,
// operating system paths, credentials and remote response bodies.
func logOperationFailure(ctx context.Context, logger *slog.Logger, operation string, err error) {
	logger.WarnContext(ctx, "client.operation.failed", "operation", operation, "outcome", "failure", "code", operationFailureCode(err))
}

func operationFailureCode(err error) string {
	var validation diagnostics.Code
	var endpoint *connectivity.EndpointFailure
	var rpc *connect.Error
	var kind connectivity.FailureKind
	var httpStatus metricsHTTPStatus
	var dns *net.DNSError
	var timeout net.Error
	var cert *tls.CertificateVerificationError
	var errno syscall.Errno
	switch {
	case errors.As(err, &validation):
		return string(validation)
	case err == nil:
		return "unexpected_return"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, net.ErrClosed):
		return "listener_closed"
	case errors.As(err, &endpoint) && endpoint.RPCCode != "":
		return "endpoint_" + endpoint.Step + "_" + endpoint.RPCCode
	case errors.As(err, &rpc):
		return "rpc_" + rpc.Code().String()
	case errors.Is(err, localipc.ErrPipeAuthentication):
		return "pipe_authentication_failed"
	case errors.Is(err, localipc.ErrSocketAccess):
		return "unix_socket_inaccessible"
	case errors.Is(err, dataplane.ErrIPConflict):
		return "ip_conflict"
	case errors.Is(err, dataplane.ErrAdapterCleanupRequired):
		return "adapter_still_present"
	case errors.Is(err, dataplane.ErrPolicyCleanupRequired):
		return "policy_cleanup_required"
	case errors.Is(err, dataplane.ErrAdapterLimit):
		return "adapter_inventory_limit"
	case errors.Is(err, dataplane.ErrAdapterPermission):
		return "adapter_permission"
	case errors.Is(err, dataplane.ErrAdapterConflict):
		return "adapter_conflict"
	case errors.Is(err, dataplane.ErrIPOwnership):
		return "ip_ownership"
	case errors.Is(err, dataplane.ErrPolicyOwnership):
		return "policy_ownership"
	case errors.Is(err, dataplane.ErrAdapterUncertain):
		return "adapter_state_uncertain"
	case errors.Is(err, dataplane.ErrAdapterOwnership):
		return "adapter_ownership"
	case errors.Is(err, connectivity.ErrDNSQuery):
		return "dns_invalid_query"
	case errors.Is(err, connectivity.ErrDNSUnmanaged):
		return "dns_no_managed_route"
	case errors.Is(err, connectivity.ErrDNSUpstream):
		return "dns_upstreams_unavailable"
	case errors.Is(err, io.ErrShortWrite):
		return "short_write"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "unexpected_end_of_stream"
	case errors.Is(err, io.EOF):
		return "end_of_stream"
	case errors.Is(err, dataplane.ErrEngine):
		return "kernel_engine"
	case errors.Is(err, dataplane.ErrPacketIO):
		return "packet_io"
	case errors.Is(err, dataplane.ErrNoAuthority):
		return "no_authority"
	case errors.Is(err, connectivity.ErrPublication):
		return "invalid_publication_state"
	case errors.Is(err, connectivity.ErrClock):
		return "clock_unsafe"
	case errors.As(err, &kind):
		return localapi.ObservedConnectionFailure(kind).ReasonKey
	case errors.Is(err, fs.ErrPermission):
		return "permission_denied"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection_refused"
	case errors.As(err, &httpStatus):
		return httpStatus.Error()
	case errors.As(err, &cert):
		return "certificate_verification_failed"
	case errors.As(err, &dns):
		if dns.IsTimeout {
			return "dns_timeout"
		}
		return "dns_failure"
	case errors.As(err, &timeout) && timeout.Timeout():
		return "timeout"
	case errors.As(err, &errno):
		return "os_" + strconv.FormatUint(uint64(errno), 10)
	case errors.Is(err, control.ErrCredentialsLogin):
		return "login_required"
	case errors.Is(err, errUnderlayPending):
		return "underlay_pending"
	case errors.Is(err, errEndpointReceiptNotCurrent):
		return "endpoint_receipt_not_current"
	case errors.Is(err, connectivity.ErrSourceChanged):
		return "source_changed"
	case errors.Is(err, connectivity.ErrReplay):
		return "map_replay"
	case errors.Is(err, state.ErrBusy):
		return "state_busy"
	case errors.Is(err, control.ErrTargetDenied):
		return "target_denied"
	case errors.Is(err, control.ErrTargetProtocol):
		return "target_protocol"
	case errors.Is(err, control.ErrRemoteUnavailable):
		return "remote_unavailable"
	case errors.Is(err, fileexchange.ErrAccess):
		return "file_access_denied"
	case errors.Is(err, fileexchange.ErrStorage):
		return "file_storage"
	case errors.Is(err, fileexchange.ErrSize):
		return "file_size"
	case errors.Is(err, state.ErrMissing):
		return "state_missing"
	case errors.Is(err, state.ErrCorrupt):
		return "state_invalid_or_inaccessible"
	case errors.Is(err, state.ErrStale):
		return "state_revision_changed"
	case errors.Is(err, state.ErrUncertain):
		return "state_write_uncertain"
	case errors.Is(err, state.ErrCapacity):
		return "state_capacity"
	default:
		if rpcStatus, ok := status.FromError(err); ok {
			return "grpc_" + rpcStatus.Code().String()
		}
		return connectionFailureCode(err)
	}
}
