package app

import (
	"context"
	"os"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func (f *fileTransfers) runSharedMutation(ctx context.Context, k sharedKey, r state.SharedFileCommand, req *ipc.StartSharedFileOperationRequest, source *os.File, size uint64) {
	s, e := f.store.Load(ctx)
	defer clearConnectionKeys(s)
	p := s.Profiles[k.profile]
	if e != nil || s.ActiveProfileID != k.profile || p.SharedFiles[k.id] != r || !r.Matches(p, f.now()) {
		return
	}
	err := f.withFolderPeer(ctx, p, k.id, r.Grant, r.Revision, r.Action, func(a control.FileAccess) error {
		next := r
		next.Resource, next.OwnerNode = a.Resource, a.OwnerNode
		if e := f.updateShared(ctx, k, r, next, nil); e != nil {
			return e
		}
		r = next
		return nil
	}, func(peerCtx context.Context, peer folderPeer) error {
		if e := peer.confirm(peerCtx); e != nil {
			return e
		}
		next := r
		next.Dispatched = true
		if e := f.updateShared(peerCtx, k, r, next, nil); e != nil {
			return e
		}
		r = next
		switch r.Action {
		case wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE, wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE:
			if source == nil {
				return fileexchange.ErrProtocol
			}
			header := &files.FileWriteHeader{Binding: peer.binding, SizeBytes: size, Target: &files.FileWriteHeader_Folder{Folder: &files.FolderWrite{Path: req.Path, Replace: req.GetWrite().Replace}}}
			return fileexchange.SendFolderFile(peerCtx, peer.client, header, source, peer.check)
		case wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME:
			reply, e := peer.client.RenameFile(peerCtx, connect.NewRequest(&files.RenameFileRequest{Binding: peer.binding, Source: req.Path, Destination: req.GetRename().Destination}))
			if e != nil {
				return e
			}
			if reply.Msg.OperationId != k.id {
				return fileexchange.ErrProtocol
			}
		case wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE:
			reply, e := peer.client.DeleteFile(peerCtx, connect.NewRequest(&files.DeleteFileRequest{Binding: peer.binding, Path: req.Path}))
			if e != nil {
				return e
			}
			if reply.Msg.OperationId != k.id {
				return fileexchange.ErrProtocol
			}
		default:
			return fileexchange.ErrProtocol
		}
		return nil
	})
	if err != nil && !r.Dispatched {
		next := r
		next.Confirmed, next.Error = true, readFailure(err)
		local, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		diagnostics.Report(local, "file.shared_mutation.persist", f.updateShared(local, k, r, next, nil))
		return
	}
	f.reconcileRemoteMutation(ctx, p, k, r)
}

// Only the owner can confirm a remote publication. Losing a reply never
// replays a name-changing operation against a possibly different file.
func (f *fileTransfers) reconcileRemoteMutation(ctx context.Context, p state.Profile, k sharedKey, r state.SharedFileCommand) {
	if r.Confirmed {
		return
	}
	next := r
	if !r.Dispatched {
		next.Error = ipc.ErrorCode_ERROR_CODE_UNAVAILABLE
	} else {
		a := control.FileAccess{Operation: k.id, Grant: r.Grant, Resource: r.Resource, OwnerNode: r.OwnerNode, RecipientNode: r.Node, Revision: r.Revision, Action: r.Action}
		remote, e := f.control.FolderResult(ctx, p, a)
		if e != nil {
			return
		}
		switch remote {
		case wire.FileOperationState_FILE_OPERATION_STATE_COMPLETED:
			next.Completed = true
		case wire.FileOperationState_FILE_OPERATION_STATE_FAILED:
			next.Error = ipc.ErrorCode_ERROR_CODE_UNAVAILABLE
		case wire.FileOperationState_FILE_OPERATION_STATE_CANCELLED:
			next.Error = ipc.ErrorCode_ERROR_CODE_CANCELLED
		default:
			return
		}
	}
	next.Confirmed = true
	diagnostics.Report(ctx, "file.shared_mutation.persist", f.updateShared(ctx, k, r, next, nil))
}
