package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	files "github.com/endless-net/client/api/client/files/v1"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func folderWriteAction(h *files.FileWriteHeader) wire.FileOperationAction {
	if h.GetFolder().GetReplace() {
		return wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE
	}
	return wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE
}
func (f *fileTransfers) CheckWrite(ctx context.Context, h *files.FileWriteHeader) error {
	return f.checkFolderStream(ctx, h.GetBinding(), folderWriteAction(h))
}

type sharedWriteStage struct {
	f         *fileTransfers
	k         sharedKey
	m         state.FolderMutation
	header    *files.FileWriteHeader
	file      *os.File
	leave     func()
	uncertain bool
}

func (f *fileTransfers) Stage(ctx context.Context, h *files.FileWriteHeader) (fileexchange.Staged, error) {
	action := folderWriteAction(h)
	p, _, done, e := f.folderForRPC(ctx, h.Binding, action)
	if e != nil {
		return nil, e
	}
	defer done()
	k := sharedKey{p.ID, h.Binding.OperationId}
	leave, ok := f.beginShared(k)
	if !ok {
		return nil, fileexchange.ErrUnconfirmed
	}
	m, e := f.mutationRecord(ctx, p, k, h.Binding, action, strings.Join(h.GetFolder().GetPath().GetComponents(), "/"), "")
	if e == nil {
		e = f.saveMutation(ctx, k, state.FolderMutation{}, m)
	}
	if e != nil {
		leave()
		return nil, e
	}
	w := &sharedWriteStage{f: f, k: k, m: m, header: h, leave: leave}
	w.file, e = f.store.NewFileStage(ctx)
	if e != nil {
		diagnostics.Report(ctx, "file.folder.create_stage", e)
		diagnostics.Report(ctx, "file.folder.abort", w.Abort())
		return nil, fileexchange.ErrStorage
	}
	return w, nil
}

func (w *sharedWriteStage) Write(p []byte) (int, error) { return w.file.Write(p) }

func (w *sharedWriteStage) finish(completed bool) error {
	if w.leave == nil {
		return nil
	}
	defer w.f.notify()
	defer w.leave()
	w.leave = nil
	if w.file != nil {
		_ = w.file.Close()
	}
	if w.uncertain {
		return fileexchange.ErrUnconfirmed
	}
	next := w.m
	next.Confirmed, next.Completed = true, completed
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if e := w.f.saveMutation(ctx, w.k, w.m, next); e != nil {
		return fileexchange.ErrUnconfirmed
	}
	return nil
}
func (w *sharedWriteStage) Abort() error { return w.finish(false) }

func (w *sharedWriteStage) Publish(ctx context.Context, size uint64, hash [sha256.Size]byte) (err error) {
	defer func() { err = errors.Join(err, w.finish(err == nil)) }()
	if size != w.header.SizeBytes {
		return fileexchange.ErrIntegrity
	}
	_, d, done, e := w.f.folderForRPC(ctx, w.header.Binding, w.m.Action)
	if e != nil {
		return e
	}
	defer done()
	dest, e := d.PrepareWrite(ctx, w.k.id, w.m.Source, w.header.GetFolder().GetReplace())
	if e != nil {
		return e
	}
	defer dest.Close()
	digest := sha256.New()
	src := io.NewSectionReader(w.file, 0, int64(size))
	out := io.MultiWriter(dest.File, digest)
	buf := make([]byte, fileexchange.ChunkSize)
	for n := uint64(0); n < size; {
		if e = w.f.CheckWrite(ctx, w.header); e != nil {
			return e
		}
		count, e := src.Read(buf)
		if count == 0 || e != nil && !errors.Is(e, io.EOF) {
			return fileexchange.ErrIntegrity
		}
		if wrote, e := out.Write(buf[:count]); e != nil || wrote != count {
			return fileexchange.ErrStorage
		}
		n += uint64(count)
	}
	if [sha256.Size]byte(digest.Sum(nil)) != hash {
		return fileexchange.ErrIntegrity
	}
	if dest.File.Sync() != nil {
		return fileexchange.ErrStorage
	}
	next := w.m
	next.Attempted = true
	next.Object = state.FolderObject{Object: dest.CandidateID, Parent: dest.ParentID, Previous: dest.PreviousID, Proof: dest.ProofID, Stash: dest.Stash}
	if e = w.f.saveMutation(ctx, w.k, w.m, next); e != nil {
		return e
	}
	w.m = next
	_, current, release, e := w.f.folderForRPC(ctx, w.header.Binding, w.m.Action)
	if e != nil {
		return e
	}
	defer release()
	if current != d {
		return fileexchange.ErrAccess
	}
	e = dest.Commit(ctx)
	w.uncertain = errors.Is(e, fileexchange.ErrUnconfirmed)
	return e
}
