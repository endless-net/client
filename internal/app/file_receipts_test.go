package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strconv"
	"testing"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
)

type busyFileBackend struct {
	calls  int
	cancel context.CancelFunc
}

func (b *busyFileBackend) Exclusive(ctx context.Context, _ func(state.Slot) error) error {
	b.calls++
	if b.calls == 1 {
		return state.ErrBusy
	}
	b.cancel()
	return ctx.Err()
}

func TestFileWorkersRetryBusyState(t *testing.T) {
	for _, name := range []string{"file_receipts", "file_transfers"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			var journal bytes.Buffer
			ctx = diagnostics.New(slog.New(slog.NewJSONHandler(&journal, nil)), operationFailureCode).Context(ctx)
			backend := &busyFileBackend{cancel: cancel}
			store, err := state.New(backend, workerCodec{}, workerInstallation, 1<<20, 2<<20)
			if err != nil {
				t.Fatal(err)
			}
			receipts := newFileReceipts(store, nil, time.Millisecond)
			run := receipts.run
			if name == "file_transfers" {
				routes := testConnectionWorker(t, store, &workerHarness{})
				run = newFileTransfers(store, nil, routes, fileexchange.NewSources(1, nil), nil, nil, time.Millisecond, 1, 1, receipts.notify).Run
			}
			if err := run(ctx); err != context.Canceled || backend.calls != 2 {
				t.Fatalf("calls=%d err=%v", backend.calls, err)
			}
			if !bytes.Contains(journal.Bytes(), []byte("state_busy")) {
				t.Fatal("missing contention event", journal.String())
			}
		})
	}
}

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
	calls    []state.FileReceipt
	onReport func()
	lost     bool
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
	if c.onReport != nil {
		c.onReport()
	}
	if c.lost {
		return context.DeadlineExceeded
	}
	return nil
}

type receiptStoreProbe struct {
	*receiptMemory
	beforeSave func(*state.State)
	commits    int
	uncertain  bool
}

func (s *receiptStoreProbe) UpdateCurrent(ctx context.Context, f func(*state.State) error) error {
	if s.beforeSave != nil {
		s.beforeSave(&s.s)
	}
	if err := s.receiptMemory.UpdateCurrent(ctx, f); err != nil {
		return err
	}
	s.commits++
	if s.uncertain {
		return state.ErrUncertain
	}
	return nil
}

func receiptBatchFixture(n int) (*receiptStoreProbe, *receiptRemote, *fileReceipts) {
	p := state.Profile{ID: "local", IncomingFiles: make(map[string]state.FileReceipt, n)}
	for i := range n {
		op := strconv.Itoa(i)
		p.IncomingFiles[op] = state.FileReceipt{Offer: state.FileOffer{Operation: op}, State: state.FileCancelled, CancelCommand: "decision"}
	}
	store := &receiptStoreProbe{receiptMemory: &receiptMemory{
		s: state.State{OwnerSID: "owner", ActiveProfileID: p.ID, Profiles: map[string]state.Profile{p.ID: p}},
	}}
	remote := &receiptRemote{}
	return store, remote, newFileReceipts(store, remote, time.Second)
}

func TestReceiptWorkerBoundsLocalCommits(t *testing.T) {
	const n = 100
	store, remote, worker := receiptBatchFixture(n)
	remote.onReport = func() {
		acknowledgedBeforeThisCall := len(remote.calls) - 1
		if got, want := store.commits, acknowledgedBeforeThisCall/receiptCommitLimit; got != want {
			t.Fatalf("commit count before remote call %d: got %d, want %d", len(remote.calls), got, want)
		}
	}
	if worker.flush(t.Context()) {
		t.Fatal("successful commits left pending work")
	}
	if worker.flush(t.Context()) {
		t.Fatal("retry found pending work after successful commits")
	}
	if store.commits != 4 || len(remote.calls) != n {
		t.Fatalf("got %d commits and %d reports", store.commits, len(remote.calls))
	}
}

func TestReceiptWorkerKeepsCurrentOwnerAndReceipt(t *testing.T) {
	for _, tc := range []struct {
		name        string
		change      func(*state.State)
		wantCommits int
	}{
		{name: "owner changed", change: func(s *state.State) { s.OwnerSID = "another" }},
		{name: "profile changed", change: func(s *state.State) { s.ActiveProfileID = "another" }},
		{name: "receipt changed", wantCommits: 1, change: func(s *state.State) {
			receipts := s.Profiles["local"].IncomingFiles
			stale := receipts["0"]
			stale.CancelCommand = "new decision"
			receipts["0"] = stale
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, _, worker := receiptBatchFixture(2)
			store.beforeSave = tc.change
			if !worker.flush(t.Context()) {
				t.Fatal("stale acknowledgement did not request another pass")
			}
			receipts := store.s.Profiles["local"].IncomingFiles
			if store.commits != tc.wantCommits || receipts["0"].Reported || receipts["1"].Reported != (tc.wantCommits == 1) {
				t.Fatal("acknowledgements did not preserve current scope or state")
			}
		})
	}
}

func TestReceiptWorkerReloadsAfterUncertainCommit(t *testing.T) {
	store, remote, worker := receiptBatchFixture(receiptCommitLimit + 1)
	store.uncertain = true
	if !worker.flush(t.Context()) || store.commits != 1 || len(remote.calls) != receiptCommitLimit {
		t.Fatal("worker continued after uncertain commit")
	}
	store.uncertain = false
	if worker.flush(t.Context()) || store.commits != 2 || len(remote.calls) != receiptCommitLimit+1 {
		t.Fatal("reload replayed a committed receipt or lost an unreported receipt")
	}
}

func TestReceiptWorkerStopsOnCancellation(t *testing.T) {
	store, remote, worker := receiptBatchFixture(2)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	remote.onReport = cancel
	if !worker.flush(ctx) || store.commits != 0 || len(remote.calls) != 1 {
		t.Fatal("cancelled flush issued another report or committed its partial batch")
	}
	remote.onReport = nil
	if worker.flush(t.Context()) || store.commits != 1 || len(remote.calls) != 3 {
		t.Fatal("subsequent flush failed to replay the uncommitted receipt")
	}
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
