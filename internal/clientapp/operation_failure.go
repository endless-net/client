package clientapp

import (
	"context"
	"crypto/tls"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"strconv"
	"syscall"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
)

// Only bounded codes reach the local journal. Wrapped errors can contain URLs,
// operating system paths, credentials and remote response bodies.
func logOperationFailure(ctx context.Context, logger *slog.Logger, operation string, err error) {
	logger.WarnContext(ctx, "client.operation.failed", "operation", operation, "outcome", "failure", "code", operationFailureCode(err))
}

func operationFailureCode(err error) string {
	var status metricsHTTPStatus
	var dns *net.DNSError
	var timeout net.Error
	var cert *tls.CertificateVerificationError
	var errno syscall.Errno
	switch {
	case err == nil:
		return "unexpected_return"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, net.ErrClosed):
		return "listener_closed"
	case errors.Is(err, fs.ErrPermission):
		return "permission_denied"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection_refused"
	case errors.As(err, &status):
		return status.Error()
	case errors.As(err, &cert):
		return "certificate_verification_failed"
	case errors.As(err, &dns):
		return "dns_failure"
	case errors.As(err, &timeout) && timeout.Timeout():
		return "timeout"
	case errors.As(err, &errno):
		return "os_" + strconv.FormatUint(uint64(errno), 10)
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
	case errors.Is(err, connectivity.ErrCredentialExpired):
		return "credential_expired"
	default:
		return connectionFailureCode(err)
	}
}
