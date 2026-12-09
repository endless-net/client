package connectivity

import (
	"bytes"
	"context"
	"crypto/sha256"

	publicv1connect "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/state"
	contract "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DirectStopReader checks the stopped registration's packet switch and its
// native adapter. Failure, cancellation or uncertain ownership yields no proof.
type DirectStopReader interface{ VerifyDirectPathStopped(context.Context) error }

func CaptureDirectStop(ctx context.Context, p state.Profile, c VerifierConfig, reader DirectStopReader) (*state.DirectStopReadback, error) {
	v, err := newBinding(p, c, false)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if reader == nil || p.Secrets.RegistrationID == "" {
		return nil, ErrMap
	}
	at := c.Now().UTC()
	if err := reader.VerifyDirectPathStopped(ctx); err != nil {
		return nil, err
	}
	if end := c.Now(); end.Before(at) {
		return nil, ErrClock
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &state.DirectStopReadback{Account: v.account, Network: v.network, Node: v.node, Registration: p.Secrets.RegistrationID,
		DeviceKeyHash: p.Attempt.DeviceKeyHash, Generation: p.Connection.Generation, VerifiedAt: at}, nil
}

func observeDirectStop(ctx context.Context, p state.Profile, v *Verifier, ch *wire.DirectStopChallenge, readback *state.DirectStopReadback) (*wire.ReportDirectStopRequest, [32]byte, error) {
	var empty [32]byte
	if ch == nil || readback == nil || !readback.Matches(p) || v == nil || ch.AccountId != v.account || ch.NetworkId != v.network || ch.NodeId != v.node ||
		ch.PublicKey != v.public || ch.RegistrationId == "" || ch.RegistrationId != p.Secrets.RegistrationID {
		return nil, empty, ErrMap
	}
	if err := ctx.Err(); err != nil {
		return nil, empty, err
	}
	now := v.config.Now()
	if readback.VerifiedAt.After(now) {
		return nil, empty, ErrClock
	}
	obs := &wire.DirectStopObservation{Challenge: ch, VerifiedAt: timestamppb.New(readback.VerifiedAt), PacketSwitchDrained: true, NativePeerAbsent: true}
	payload, err := contract.DirectStopPayload(obs)
	if err != nil {
		return nil, empty, ErrProtocol
	}
	if err = ctx.Err(); err != nil {
		return nil, empty, err
	}
	key, err := p.Keys.IdentitySigningKey()
	if err != nil {
		return nil, empty, ErrMap
	}
	signature, err := key.Sign(nil, payload, nil)
	if err != nil {
		return nil, empty, ErrProtocol
	}
	return &wire.ReportDirectStopRequest{Observation: obs, IdentitySignature: signature}, sha256.Sum256(payload), nil
}

func (t *Transport) ReportStoppedDirectPaths(parent context.Context, p state.Profile, c VerifierConfig, readback *state.DirectStopReadback) error {
	v, err := newBinding(p, c, false)
	if err != nil {
		return err
	}
	if _, ok := parent.Deadline(); !ok {
		return ErrConfig
	}
	select {
	case t.activeCalls <- struct{}{}:
		defer func() { <-t.activeCalls }()
	default:
		return ErrUnavailable
	}
	client := t.client(t.calls, v.origin)
	for parent.Err() == nil {
		session, err := t.deviceSession(parent, v)
		if err != nil {
			return err
		}
		get := connect.NewRequest(&wire.GetDirectStopChallengeRequest{NodeId: v.node})
		call, cancel := context.WithTimeout(parent, t.config.CallTimeout)
		if err := t.authorizeDeviceRequest(call, session, publicv1connect.ConnectivityServiceGetDirectStopChallengeProcedure, get.Msg, get.Header()); err != nil {
			cancel()
			return err
		}
		reply, err := client.GetDirectStopChallenge(call, get)
		cancel()
		if err != nil {
			return connectivityCallError(err, false)
		}
		if reply == nil || reply.Msg == nil || len(reply.Msg.ProtoReflect().GetUnknown()) != 0 {
			return ErrProtocol
		}
		if reply.Msg.Challenge == nil {
			return nil
		}
		report, digest, err := observeDirectStop(parent, p, v, reply.Msg.Challenge, readback)
		if err != nil {
			return err
		}
		req := connect.NewRequest(report)
		// A lost response may follow a committed observation. Retry only the same signed bytes.
		for attempt := 0; attempt < 2; attempt++ {
			if parent.Err() != nil {
				return parent.Err()
			}
			call, cancel = context.WithTimeout(parent, t.config.CallTimeout)
			if err := t.authorizeDeviceRequest(call, session, publicv1connect.ConnectivityServiceReportDirectStopProcedure, req.Msg, req.Header()); err != nil {
				cancel()
				return err
			}
			accepted, reportErr := client.ReportDirectStop(call, req)
			cancel()
			if reportErr != nil {
				err = connectivityCallError(reportErr, true)
				if attempt == 0 && (connect.CodeOf(reportErr) == connect.CodeUnavailable || connect.CodeOf(reportErr) == connect.CodeDeadlineExceeded) {
					continue
				}
				return err
			}
			if accepted == nil || accepted.Msg == nil || len(accepted.Msg.ProtoReflect().GetUnknown()) != 0 || !bytes.Equal(accepted.Msg.ObservationSha256, digest[:]) {
				return ErrProtocol
			}
			break
		}
	}
	return parent.Err()
}
