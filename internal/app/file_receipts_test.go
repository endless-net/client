package app

import (
	"context"
	"errors"
	"testing"
	"time"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
)

type receiptMemory struct {
	s        state.State
	failSave bool
}

func (s *receiptMemory) Load(context.Context) (state.State, error) { return s.s, nil }
func (s *receiptMemory) UpdateCurrent(_ context.Context, f func(*state.State) error) error {
	if s.failSave {
		return errors.New("interrupted save")
	}
	return f(&s.s)
}

type receiptRemote struct {
	calls []state.FileReceipt
	lost  bool
}

func (c *receiptRemote) ReconcileSend(context.Context, state.Profile, state.FileSend) (ipc.FileDeliveryState, error) {
	if c.lost {
		return 0, context.DeadlineExceeded
	}
	return state.FileDelivered, nil
}

func TestSenderRecoversDeliveryWithoutResendingPeerBytes(t *testing.T) {
	send := state.FileSend{Dispatched: true, State: ipc.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED}
	p := state.Profile{ID: "sender", OutgoingFiles: map[string]state.FileSend{"op": send}}
	store := &receiptMemory{s: state.State{ActiveProfileID: p.ID, Profiles: map[string]state.Profile{p.ID: p}}}
	remote := &receiptRemote{lost: true}
	w := newFileReceipts(store, remote, time.Second)
	if !w.flush(t.Context()) || p.OutgoingFiles["op"].State != send.State {
		t.Fatal("unreachable receipt implied delivery")
	}
	remote.lost = false
	if w.flush(t.Context()) || p.OutgoingFiles["op"].State != state.FileDelivered || len(remote.calls) != 0 {
		t.Fatal("did not recover exact terminal outcome")
	}
}

func (c *receiptRemote) ReportReceipt(_ context.Context, _ state.Profile, r state.FileReceipt) error {
	c.calls = append(c.calls, r)
	if c.lost {
		return context.DeadlineExceeded
	}
	return nil
}
func TestReceiptWorkerReplaysOnlyUnacknowledgedTerminalDecisions(t *testing.T) {
	r := state.FileReceipt{Offer: state.FileOffer{Operation: "op"}, State: state.FileCancelled, CancelCommand: "decision"}
	p := state.Profile{ID: "local", IncomingFiles: map[string]state.FileReceipt{"op": r, "accepted": {State: state.FileAccepted}}}
	store := &receiptMemory{s: state.State{ActiveProfileID: p.ID, Profiles: map[string]state.Profile{p.ID: p}}}
	remote := &receiptRemote{lost: true}
	worker := newFileReceipts(store, remote, time.Second)
	if !worker.flush(t.Context()) || len(remote.calls) != 1 || p.IncomingFiles["op"].Reported {
		t.Fatal("lost receipt dropped")
	}
	remote.lost = false
	store.failSave = true
	if !worker.flush(t.Context()) || p.IncomingFiles["op"].Reported {
		t.Fatal("ack marked before commit")
	}
	store.failSave = false
	restarted := newFileReceipts(store, remote, time.Second)
	if restarted.flush(t.Context()) || !p.IncomingFiles["op"].Reported || restarted.flush(t.Context()) || len(remote.calls) != 3 {
		t.Fatal("restart lost or duplicated final report")
	}
	for _, sent := range remote.calls {
		if sent != r {
			t.Fatal("replay changed event")
		}
	}
}
