package remotechannel

import (
	"context"
	"errors"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
)

// Either peer may first notice a broken connection at I/O or on the next
// lease check. Preserve a locally observed removal of the underlying TCP grant.
func stoppedForPermit(reason wire.RemoteAccessStopReason, permit connectivity.RemoteTCPPermit) wire.RemoteAccessStopReason {
	switch reason {
	case wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_DENIED,
		wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_AUTHORITY_UNAVAILABLE,
		wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_SERVICE_UNAVAILABLE:
		if permit != nil && permit.Remaining() <= 0 {
			return wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_ACCESS_REVOKED
		}
	}
	return reason
}

// Both callers have closed their data path before reporting. A lost reply
// may be retried with the identical receipt, even if the view has gone away.
func reportStopped(parent context.Context, authority DeviceAuthority, profile state.Profile, channel *wire.RemoteAccessChannelBinding, reason wire.RemoteAccessStopReason) error {
	return sendStopReceipt(parent, func(ctx context.Context, req *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
		return authority.Stop(ctx, profile, req)
	}, channel, reason)
}

// StopSender sends a receipt as the original device after its data path ends.
type StopSender func(context.Context, *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error)

func sendStopReceipt(parent context.Context, send StopSender, channel *wire.RemoteAccessChannelBinding, reason wire.RemoteAccessStopReason) (retErr error) {
	steps := diagnostics.Start(parent, "remote.stop_receipt", "send", "stop_reason", reason.String())
	defer func() { steps.End(retErr) }()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), limits.LeaseLifetime)
	defer cancel()
	req := &wire.ReportRemoteAccessStopRequest{Channel: channel, Reason: reason}
	for delay := 250 * time.Millisecond; ; delay = min(2*delay, time.Second) {
		response, err := send(ctx, req)
		if err == nil {
			switch response.GetState() {
			case wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING:
				if response.StopConfirmedAt == nil {
					return nil
				}
			case wire.RemoteAccessState_REMOTE_ACCESS_STATE_STOPPED:
				if response.StopConfirmedAt.CheckValid() == nil {
					return nil
				}
			}
			return control.ErrTargetProtocol
		}
		if !errors.Is(err, control.ErrRemoteUnavailable) && !errors.Is(err, control.ErrBootstrap) && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			steps.End(err)
			steps.Next("retry")
		}
	}
}
