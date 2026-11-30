package connectivity

import (
	"context"
	"sync"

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
	select {
	case s.stream.outgoing <- c:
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
	client := t.client(t.calls, session.binding.origin)
	for {
		select {
		case <-ctx.Done():
			return
		case c := <-stream.outgoing:
			raw, err := transport.MarshalControl(c)
			if err != nil {
				continue
			}
			req := connect.NewRequest(&wire.SendDirectSignalRequest{Signal: &wire.DirectSignal{Control: raw}})
			req.Header().Set("Authorization", "Bearer "+session.bearer)
			_, _ = client.SendDirectSignal(ctx, req)
		}
	}
}
