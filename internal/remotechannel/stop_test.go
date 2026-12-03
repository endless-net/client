package remotechannel

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type stopAuthority struct {
	DeviceAuthority
	stop func(context.Context, state.Profile, *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error)
}

func (a stopAuthority) Stop(ctx context.Context, p state.Profile, req *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
	return a.stop(ctx, p, req)
}

func TestRemoteStopReceipt(t *testing.T) {
	for _, mode := range []string{"lost-ack", "peer-pending", "unreachable", "rejected", "missing-time", "premature-time", "empty"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fixture := newTargetFixture(t, wire.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH)
				want := &wire.ReportRemoteAccessStopRequest{Channel: proto.CloneOf(fixture.binding), Reason: wire.RemoteAccessStopReason_REMOTE_ACCESS_STOP_REASON_OPERATOR_CLOSED}
				start := time.Now()
				calls := 0
				authority := stopAuthority{stop: func(ctx context.Context, p state.Profile, r *wire.ReportRemoteAccessStopRequest) (*wire.ReportRemoteAccessStopResponse, error) {
					calls++
					if ctx.Err() != nil || !proto.Equal(r, want) || p.Attempt != fixture.h.profile.Attempt {
						t.Fatal("receipt was rebound or inherited a canceled view")
					}
					switch mode {
					case "lost-ack":
						if calls == 1 {
							return nil, control.ErrRemoteUnavailable
						}
						return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_STOPPED, StopConfirmedAt: timestamppb.New(time.Now())}, nil
					case "peer-pending":
						return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING}, nil
					case "unreachable":
						<-ctx.Done()
						return nil, ctx.Err()
					case "rejected":
						return nil, control.ErrTargetDenied
					case "missing-time":
						return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_STOPPED}, nil
					case "premature-time":
						return &wire.ReportRemoteAccessStopResponse{State: wire.RemoteAccessState_REMOTE_ACCESS_STATE_CLOSING, StopConfirmedAt: timestamppb.Now()}, nil
					default:
						return nil, nil
					}
				}}
				parent, cancel := context.WithCancel(t.Context())
				cancel()
				err := reportStopped(parent, authority, fixture.h.profile, fixture.binding, want.Reason)
				switch mode {
				case "lost-ack":
					if calls != 2 || err != nil {
						t.Fatal(calls, err)
					}
				case "peer-pending":
					if calls != 1 || err != nil {
						t.Fatal(calls, err)
					}
				case "unreachable":
					if calls != 1 || !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != limits.LeaseLifetime {
						t.Fatal(calls, err, time.Since(start))
					}
				case "rejected":
					if calls != 1 || !errors.Is(err, control.ErrTargetDenied) {
						t.Fatal(calls, err)
					}
				default:
					if calls != 1 || !errors.Is(err, control.ErrTargetProtocol) {
						t.Fatal(calls, err)
					}
				}
			})
		})
	}
}
