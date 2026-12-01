package connectivity

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	publicv1connect "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"

	"connectrpc.com/connect"
	"github.com/endless-net/client/api/transport"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

// DirectSignals is shared by verified maps for the same local device binding.
// Each WatchMaps connection owns its queues and cancels outstanding sends on exit.
type DirectSignals struct {
	mu     sync.RWMutex
	stream *signalStream
}
type signalStream struct {
	ctx                context.Context
	cancel             context.CancelFunc
	incoming, outgoing chan transport.Control
	committed          chan transport.Control
}

func (m Map) DirectSignals() *DirectSignals { return m.signals }

func (s *DirectSignals) Receive() <-chan transport.Control {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stream == nil || s.stream.ctx.Err() != nil {
		return nil
	}
	return s.stream.incoming
}

func (s *DirectSignals) Send(c transport.Control) error {
	if s == nil {
		return ErrUnavailable
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stream == nil || s.stream.ctx.Err() != nil {
		return ErrUnavailable
	}
	queue := s.stream.outgoing
	if c.Kind == transport.Committed {
		queue = s.stream.committed
	}
	select {
	case queue <- c:
		return nil
	default:
		return ErrUnavailable
	}
}

func (t *Transport) signalPath(binding deviceBinding) *DirectSignals {
	t.signalsMu.Lock()
	defer t.signalsMu.Unlock()
	if t.signalBinding != binding || t.signals == nil {
		t.signalBinding = binding
		t.signals = &DirectSignals{}
	}
	return t.signals
}

func (t *Transport) handleSignals(ctx context.Context, s *DirectSignals, session *deviceSession, stream *signalStream) {
	defer func() {
		s.mu.Lock()
		if s.stream == stream {
			s.stream = nil
		}
		s.mu.Unlock()
	}()
	// A stalled PREPARE/COMMIT RPC must not hold COMMITTED behind it while
	// the peer's UDP proof expires. Both queues belong to this WatchMaps stream.
	var workers sync.WaitGroup
	workers.Go(func() { t.sendSignals(ctx, session, stream.outgoing) })
	workers.Go(func() { t.sendSignals(ctx, session, stream.committed) })
	workers.Wait()
}

func (t *Transport) sendSignals(ctx context.Context, session *deviceSession, queue <-chan transport.Control) {
	client := t.client(t.calls, session.binding.origin)
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case c := <-queue:
			raw, err := transport.MarshalControl(c)
			if err != nil {
				continue
			}
			send := func(attempt int) (retErr error) {
				steps := diagnostics.Start(ctx, "direct.send", "authenticate", "attempt_id", c.CandidateID, "signal_kind", c.Kind, "source_node_id", c.SourceNodeID, "destination_node_id", c.DestinationNodeID, "network_revision", c.NetworkRevision, "delivery_attempt", attempt)
				defer func() { steps.End(retErr) }()
				req := connect.NewRequest(&wire.SendDirectSignalRequest{Signal: &wire.DirectSignal{Control: raw}})
				callCtx := ctx
				if c.Kind == transport.Committed {
					var cancel context.CancelFunc
					callCtx, cancel = context.WithTimeout(ctx, time.Second)
					defer cancel()
				}
				if err := t.authorizeDeviceRequest(callCtx, session, publicv1connect.ConnectivityServiceSendDirectSignalProcedure, req.Msg, req.Header()); err != nil {
					return err
				}
				steps.Next("rpc")
				_, err := client.SendDirectSignal(callCtx, req)
				return err
			}
			if err := send(1); c.Kind == transport.Committed && ctx.Err() == nil &&
				(errors.Is(err, context.DeadlineExceeded) || connect.CodeOf(err) == connect.CodeUnavailable || connect.CodeOf(err) == connect.CodeDeadlineExceeded) {
				_ = send(2)
			}
		}
	}
}
