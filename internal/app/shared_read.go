package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/proto"
)

type sharedKey struct{ profile, id string }

func (f *fileTransfers) beginShared(key sharedKey) (func(), bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.workingShared[key] || len(f.workingShared) >= f.maxActive {
		return nil, false
	}
	if f.workingShared == nil {
		f.workingShared = map[sharedKey]bool{}
	}
	f.workingShared[key] = true
	return func() { f.mu.Lock(); delete(f.workingShared, key); f.mu.Unlock() }, true
}

func (f *fileTransfers) updateShared(ctx context.Context, k sharedKey, old, next state.SharedFileCommand, commit func() error) error {
	return f.store.UpdateCurrent(ctx, func(s *state.State) error {
		p := s.Profiles[k.profile]
		if s.ActiveProfileID != k.profile || !old.Matches(p, f.now()) || p.SharedFiles[k.id] != old {
			return state.ErrStale
		}
		if commit != nil {
			if err := commit(); err != nil {
				return err
			}
		}
		p.SharedFiles[k.id] = next
		s.Profiles[k.profile] = p
		return nil
	})
}

func readFailure(err error) ipc.ErrorCode {
	switch {
	case errors.Is(err, fileexchange.ErrAccess), errors.Is(err, control.ErrTargetDenied), connect.CodeOf(err) == connect.CodePermissionDenied:
		return ipc.ErrorCode_ERROR_CODE_PERMISSION_REQUIRED
	case errors.Is(err, fileexchange.ErrSize), connect.CodeOf(err) == connect.CodeOutOfRange:
		return ipc.ErrorCode_ERROR_CODE_LIMIT_EXCEEDED
	case errors.Is(err, context.Canceled):
		return ipc.ErrorCode_ERROR_CODE_CANCELLED
	case errors.Is(err, context.DeadlineExceeded):
		return ipc.ErrorCode_ERROR_CODE_DEADLINE_EXCEEDED
	default:
		return ipc.ErrorCode_ERROR_CODE_UNAVAILABLE
	}
}

func (f *fileTransfers) startShared(ctx context.Context, osUser localipc.Principal, p state.Profile, req *ipc.StartSharedFileOperationRequest) (*ipc.SharedFileResult, error) {
	r := proto.CloneOf(req)
	r.Profile, r.Mutation = nil, nil
	raw, err := (proto.MarshalOptions{Deterministic: true}).Marshal(r)
	if err != nil {
		return nil, control.ErrTargetProtocol
	}
	session, err := p.CurrentSession()
	if err != nil || p.Attempt == nil {
		return nil, control.ErrSessionDenied
	}
	old := state.SharedFileCommand{Request: sha256.Sum256(raw), Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID, User: session.UserID, Node: p.Attempt.NodeID, Registration: p.Secrets.RegistrationID,
		Grant: r.GrantId, Revision: r.GrantRevision, Destination: r.GetRead().GetLocalDestination()}
	switch {
	case r.GetWrite() != nil:
		old.Action = wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE
		if r.GetWrite().Replace {
			old.Action = wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE
		}
	case r.GetRename() != nil:
		old.Action = wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME
	case r.GetDelete() != nil:
		old.Action = wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE
	case r.GetRead() == nil:
		return nil, control.ErrTargetProtocol
	}
	if !old.Matches(p, f.now()) {
		return nil, control.ErrSessionDenied
	}
	k := sharedKey{profile: p.ID, id: r.OperationId}
	if previous, ok := p.SharedFiles[k.id]; ok {
		if !previous.Matches(p, f.now()) || previous.Request != old.Request {
			return nil, control.ErrTargetDenied
		}
		return previous.Result(k.id), nil
	}
	leave, ok := f.beginShared(k)
	if !ok {
		return nil, state.ErrStale
	}
	queued := false
	defer func() {
		if !queued {
			leave()
			f.notify()
		}
	}()
	err = f.store.Update(ctx, req.Mutation.ExpectedRevision, func(s *state.State) error {
		active := s.Profiles[p.ID]
		if s.ActiveProfileID != p.ID || !old.Matches(active, f.now()) {
			return control.ErrTargetDenied
		}
		if _, found := active.SharedFiles[k.id]; found {
			return state.ErrStale
		}
		if active.SharedFiles == nil {
			active.SharedFiles = map[string]state.SharedFileCommand{}
		}
		active.SharedFiles[k.id] = old
		s.Profiles[p.ID] = active
		return nil
	})
	if err != nil {
		return nil, err
	}
	var source *os.File
	var size uint64
	var dest *fileexchange.Destination
	if r.GetRead() != nil {
		dest, err = f.openDestination(ctx, osUser, old.Destination)
	} else if r.GetWrite() != nil {
		source, size, err = f.sources.OpenFolderSource(ctx, osUser, r.GetWrite().LocalSource)
	}
	if err == nil {
		f.mu.Lock()
		lifetime := f.lifetime
		if lifetime != nil && lifetime.Err() == nil {
			queued = true
			f.jobs.Go(func() {
				defer f.notify()
				defer leave()
				if dest != nil {
					defer dest.Close()
					f.runSharedRead(lifetime, k, old, r.Path, dest)
				} else {
					if source != nil {
						defer func() { _ = source.Close() }()
					}
					f.runSharedMutation(lifetime, k, old, r, source, size)
				}
			})
		}
		f.mu.Unlock()
		if queued {
			return old.Result(k.id), nil
		}
		if source != nil {
			_ = source.Close()
		}
		if dest != nil {
			dest.Close()
		}
		err = fileexchange.ErrStorage
	}
	failed := old
	failed.Confirmed = true
	failed.Error = readFailure(err)
	if err = f.updateShared(ctx, k, old, failed, nil); err != nil {
		return nil, err
	}
	return failed.Result(k.id), nil
}

func (f *fileTransfers) runSharedRead(ctx context.Context, k sharedKey, old state.SharedFileCommand, path *ipc.SharedFolderPath, dest *fileexchange.Destination) {
	s, err := f.store.Load(ctx)
	defer clearConnectionKeys(s)
	p := s.Profiles[k.profile]
	if err != nil || s.ActiveProfileID != k.profile || p.SharedFiles[k.id] != old || !old.Matches(p, f.now()) {
		return
	}
	attempted := false
	err = f.withFolderPeer(ctx, p, k.id, old.Grant, old.Revision, wire.FileOperationAction_FILE_OPERATION_ACTION_READ,
		func(a control.FileAccess) error {
			next := old
			next.Resource, next.OwnerNode = a.Resource, a.OwnerNode
			if e := f.updateShared(ctx, k, old, next, nil); e != nil {
				return e
			}
			old = next
			return nil
		}, func(opCtx context.Context, peer folderPeer) error {
			stream, e := peer.client.ReadFile(opCtx, connect.NewRequest(&files.ReadFileRequest{Binding: peer.binding, Path: path}))
			if e != nil {
				return e
			}
			defer func() { _ = stream.Close() }()
			nextFrame := func() (*files.ReadFileResponse, error) {
				if stream.Receive() {
					return stream.Msg(), nil
				}
				if e := stream.Err(); e != nil {
					return nil, e
				}
				return nil, io.EOF
			}
			if e = fileexchange.ReceiveRead(opCtx, nextFrame, dest.File, peer.check); e != nil {
				return e
			}
			if e = dest.File.Sync(); e != nil {
				return fileexchange.ErrStorage
			}
			if e = peer.confirm(opCtx); e != nil {
				return e
			}
			ready := old
			ready.Parent, ready.Candidate = dest.ParentID, dest.CandidateID
			if e = f.updateShared(opCtx, k, old, ready, nil); e != nil {
				return e
			}
			old = ready
			if e = peer.confirm(opCtx); e != nil {
				return e
			}
			done := ready
			done.Completed, done.Confirmed = true, true
			e = f.updateShared(opCtx, k, ready, done, func() error {
				if err := peer.check(opCtx); err != nil {
					return err
				}
				attempted = true
				return dest.Commit(opCtx)
			})
			if e == nil {
				old = done
			}
			return e
		})
	if err != nil && (!attempted || fileexchange.DestinationOccupied(err)) {
		failed := old
		failed.Confirmed = true
		failed.Error = readFailure(err)
		local, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		diagnostics.Report(local, "file.shared_read.persist", f.updateShared(local, k, old, failed, nil))
	}
}

// Retry only the terminal receipt. A restart before preparation proves that
// no publication was attempted; afterwards only a matching object proves success.
func (f *fileTransfers) recoverShared(ctx context.Context, p state.Profile) {
	for id, r := range p.SharedFiles {
		if ctx.Err() != nil {
			return
		}
		if !r.Matches(p, f.now()) || r.Reported || r.Confirmed && (r.Resource == "" || r.Action != 0) {
			continue
		}
		k := sharedKey{p.ID, id}
		leave, ok := f.beginShared(k)
		if !ok {
			continue
		}
		f.reconcileShared(ctx, p, k, r)
		leave()
	}
}

func (f *fileTransfers) reconcileShared(ctx context.Context, p state.Profile, k sharedKey, r state.SharedFileCommand) {
	if r.Action != 0 {
		f.reconcileRemoteMutation(ctx, p, k, r)
		return
	}
	if !r.Confirmed {
		next := r
		if r.Candidate != "" {
			yes, e := f.inspect(state.FileReceipt{Destination: r.Destination, DestinationParent: r.Parent, Publication: r.Candidate})
			if e != nil || !yes {
				return
			}
			next.Completed = true
		} else {
			next.Error = ipc.ErrorCode_ERROR_CODE_UNAVAILABLE
		}
		next.Confirmed = true
		if f.updateShared(ctx, k, r, next, nil) != nil {
			return
		}
		r = next
	}
	if r.Resource == "" {
		return
	}
	a := control.FileAccess{Operation: k.id, Grant: r.Grant, Revision: r.Revision, Resource: r.Resource, OwnerNode: r.OwnerNode, RecipientNode: r.Node, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_READ}
	if f.control.ReportFolderOutcome(ctx, p, a, r.Completed) != nil {
		return
	}
	next := r
	next.Reported = true
	diagnostics.Report(ctx, "file.shared_read.persist", f.updateShared(ctx, k, r, next, nil))
}
