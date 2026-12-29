package app

import (
	"context"
	"time"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
)

type fileReceiptStore interface {
	Load(context.Context) (state.State, error)
	UpdateCurrent(context.Context, func(*state.State) error) error
}

type fileReceiptReporter interface {
	ReportReceipt(context.Context, state.Profile, state.FileReceipt) error
	ReconcileSend(context.Context, state.Profile, state.FileSend) (ipc.FileDeliveryState, error)
}

const receiptCommitLimit = 32

type reportedReceipt struct {
	operation string
	receipt   state.FileReceipt
}

type fileReceipts struct {
	store    fileReceiptStore
	reporter fileReceiptReporter
	retry    time.Duration
	wake     chan struct{}
}

func newFileReceipts(store fileReceiptStore, reporter fileReceiptReporter, retry time.Duration) *fileReceipts {
	return &fileReceipts{store: store, reporter: reporter, retry: retry, wake: make(chan struct{}, 1)}
}

func (w *fileReceipts) notify() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Scan at startup, on a terminal decision, or after an unacknowledged report.
// The protected receipt is the outbox; a lost remote response or failed local
// commit leaves the identical event available for another attempt.
func (w *fileReceipts) run(ctx context.Context) error {
	for ctx.Err() == nil {
		var retry <-chan time.Time
		if w.flush(ctx) {
			retry = time.After(w.retry)
		}
		select {
		case <-ctx.Done():
		case <-w.wake:
		case <-retry:
		}
	}
	return ctx.Err()
}

func (w *fileReceipts) flush(ctx context.Context) (pending bool) {
	s, err := w.store.Load(ctx)
	defer clearConnectionKeys(s)
	diagnostics.Report(ctx, "file.receipts.load", err)
	if err != nil {
		return true
	}
	for id, profile := range s.Profiles {
		for op, send := range profile.OutgoingFiles {
			if ctx.Err() != nil {
				return true
			}
			if !send.Dispatched || send.Terminal() {
				continue
			}
			if id != s.ActiveProfileID {
				pending = true
				continue
			}
			next, err := w.reporter.ReconcileSend(ctx, profile, send)
			diagnostics.Report(ctx, "file.send.reconcile", err)
			if err != nil || next == send.State {
				pending = true
				continue
			}
			err = w.store.UpdateCurrent(ctx, func(current *state.State) error {
				p := current.Profiles[id]
				if current.ActiveProfileID != id || p.OutgoingFiles[op] != send {
					return state.ErrStale
				}
				send.State = next
				p.OutgoingFiles[op] = send
				current.Profiles[id] = p
				return nil
			})
			diagnostics.Report(ctx, "file.send.persist", err)
			if err != nil || !send.Terminal() {
				pending = true
			}
		}
		var retained [receiptCommitLimit]reportedReceipt
		batch := retained[:0]
		commit := func() bool {
			if len(batch) == 0 {
				return true
			}
			stale, err := w.markReported(ctx, s.OwnerSID, id, batch)
			diagnostics.Report(ctx, "file.receipts.commit", err)
			pending = pending || stale
			batch = batch[:0]
			// A failed commit can have reached disk. Reload on the next pass.
			return err == nil
		}
		for op, receipt := range profile.IncomingFiles {
			if ctx.Err() != nil {
				return true
			}
			if receipt.Reported || !receipt.Reportable() {
				continue
			}
			if s.ActiveProfileID != id {
				pending = true
				continue
			}
			if err := w.reporter.ReportReceipt(ctx, profile, receipt); err != nil {
				diagnostics.Report(ctx, "file.receipts.report", err)
				pending = true
				continue
			}
			batch = append(batch, reportedReceipt{operation: op, receipt: receipt})
			if len(batch) == receiptCommitLimit && !commit() {
				return true
			}
		}
		if !commit() {
			return true
		}
	}
	return pending
}

func (w *fileReceipts) markReported(ctx context.Context, owner, profile string, batch []reportedReceipt) (stale bool, err error) {
	if err = ctx.Err(); err != nil {
		return false, err
	}
	err = w.store.UpdateCurrent(ctx, func(current *state.State) error {
		p, ok := current.Profiles[profile]
		if !ok || current.OwnerSID != owner || current.ActiveProfileID != profile {
			return state.ErrStale
		}
		changed := false
		for _, ack := range batch {
			receipt, ok := p.IncomingFiles[ack.operation]
			if !ok || receipt != ack.receipt {
				stale = true
				continue
			}
			receipt.Reported = true
			p.IncomingFiles[ack.operation] = receipt
			changed = true
		}
		if !changed {
			return state.ErrStale
		}
		current.Profiles[profile] = p
		return nil
	})
	return stale, err
}
