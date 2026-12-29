package app

import (
	"context"
	"errors"
	"io"

	"github.com/endless-net/client/internal/diagnostics"

	files "github.com/endless-net/client/api/client/files/v1"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
)

func (f *fileTransfers) saveSend(ctx context.Context, profile string, before, after state.FileSend) error {
	if before == after {
		return nil
	}
	return f.store.UpdateCurrent(ctx, func(current *state.State) error {
		p := current.Profiles[profile]
		if current.ActiveProfileID != profile || !p.FileSender(after.Offer, f.now()) || p.OutgoingFiles[before.Offer.Operation] != before {
			return state.ErrStale
		}
		p.OutgoingFiles[before.Offer.Operation] = after
		current.Profiles[profile] = p
		return nil
	})
}

func (f *fileTransfers) send(ctx context.Context, profile string, send state.FileSend) {
	s, err := f.store.Load(ctx)
	diagnostics.Report(ctx, "file.send.load", err)
	defer clearConnectionKeys(s)
	p := s.Profiles[profile]
	if err != nil || s.ActiveProfileID != profile || !p.FileSender(send.Offer, f.now()) || p.OutgoingFiles[send.Offer.Operation] != send {
		return
	}
	advance := func(next ipc.FileDeliveryState) {
		old := send
		send.State = next
		err := f.saveSend(ctx, profile, old, send)
		diagnostics.Report(ctx, "file.send.advance", err)
		if err == nil && send.Terminal() {
			f.sources.Release(profile, send.Offer.Operation)
		}
	}
	local, remote, ready := fileAddresses(p, f.routes.ConnectionSnapshot(), send.Offer.RecipientNode, f.now())
	if !ready || !f.sources.Has(profile, send) || (!send.ExpiresAt.IsZero() && !f.now().Before(send.ExpiresAt)) {
		advance(state.FileFailed)
		return
	}
	if !send.Dispatched {
		old := send
		send.Dispatched = true
		if err := f.saveSend(ctx, profile, old, send); err != nil {
			diagnostics.Report(ctx, "file.send.dispatch", err)
			return
		}
		f.notifyReceipt()
	}
	if err = f.control.PrepareSend(ctx, p, send); err != nil {
		diagnostics.Report(ctx, "file.send.prepare", err)
		if errors.Is(err, control.ErrTargetDenied) || errors.Is(err, control.ErrTargetProtocol) {
			advance(state.FileFailed)
		}
		return
	}
	key, lease, err := f.authority(ctx, p, send.Offer)
	diagnostics.Report(ctx, "file.send.authority", err)
	if err != nil {
		if errors.Is(err, control.ErrTargetDenied) || errors.Is(err, fileexchange.ErrAccess) {
			advance(state.FileFailed)
		}
		return
	}
	defer clear(key)
	peer, closeClient, err := fileexchange.PeerClient(key, lease, local, remote, f.now)
	diagnostics.Report(ctx, "file.send.peer", err)
	if err != nil {
		return
	}
	defer closeClient()
	opCtx, cancel := context.WithDeadline(ctx, lease.Until)
	defer cancel()
	check := func(ctx context.Context) error {
		s, err := f.store.Load(ctx)
		defer clearConnectionKeys(s)
		active := s.Profiles[profile]
		if err != nil || s.ActiveProfileID != profile || active.OutgoingFiles[send.Offer.Operation] != send || !active.FileSender(send.Offer, f.now()) || !f.now().Before(lease.Until) {
			return fileexchange.ErrAccess
		}
		newKey, current, err := f.authority(ctx, active, send.Offer)
		clear(newKey)
		if err != nil || current.PeerKey != lease.PeerKey {
			return fileexchange.ErrAccess
		}
		return nil
	}
	open := func(ctx context.Context) (io.ReadCloser, error) {
		source, err := f.sources.Read(profile, send)
		if err != nil {
			return nil, err
		}
		old := send
		send.State = ipc.FileDeliveryState_FILE_DELIVERY_STATE_TRANSFERRING
		if err = f.saveSend(ctx, profile, old, send); err != nil {
			_ = source.Close()
			return nil, err
		}
		return source, nil
	}
	o := send.Offer
	h := &files.FileWriteHeader{Binding: &files.FileOperationBinding{OperationId: o.Operation, ResourceId: o.Resource, GrantId: o.Grant, GrantRevision: o.Revision},
		SizeBytes: o.Size, Target: &files.FileWriteHeader_Transfer{Transfer: &files.OfferedFile{DisplayName: o.Name}}}
	steps := diagnostics.Start(opCtx, "file.send", "transfer")
	out, err := fileexchange.SendTransfer(opCtx, peer, h, open, check)
	steps.End(err)
	if out != 0 {
		advance(out)
		f.notifyReceipt()
		return
	}
	if errors.Is(err, fileexchange.ErrStorage) || errors.Is(err, fileexchange.ErrSize) {
		advance(state.FileFailed)
	}
}
