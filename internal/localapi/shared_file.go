package localapi

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localipc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *Controller) GetSharedFileResult(ctx context.Context, r *ipc.GetSharedFileResultRequest) (*ipc.GetSharedFileResultResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || !validID(r.OperationId) {
		return nil, folderInputError()
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, caller, r.Profile)
	if err != nil {
		return nil, err
	}
	record, ok := p.SharedFiles[r.OperationId]
	if !ok || !record.Matches(p, c.config.Now()) {
		return nil, status.Error(codes.NotFound, "client.files.operation_unknown")
	}
	return &ipc.GetSharedFileResultResponse{Result: record.Result(r.OperationId)}, nil
}

func (c *Controller) StartSharedFileOperation(ctx context.Context, r *ipc.StartSharedFileOperationRequest) (*ipc.StartSharedFileOperationResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || !validID(r.OperationId) || !validID(r.GrantId) || r.GrantRevision == 0 || !fileexchange.ValidFilePath(r.Path) ||
		r.Mutation == nil || len(r.Mutation.ProtoReflect().GetUnknown()) != 0 {
		return nil, folderInputError()
	}
	if err = c.mutation(r.Mutation); err != nil {
		return nil, err
	}
	switch {
	case r.GetWrite() != nil:
		w := r.GetWrite()
		if len(w.ProtoReflect().GetUnknown()) != 0 || !filepath.IsAbs(w.LocalSource) || filepath.Clean(w.LocalSource) != w.LocalSource || strings.ContainsRune(w.LocalSource, 0) || len(w.LocalSource) > 32767 {
			return nil, folderInputError()
		}
	case r.GetRename() != nil:
		rename := r.GetRename()
		if len(rename.ProtoReflect().GetUnknown()) != 0 || !fileexchange.ValidFilePath(rename.Destination) || slices.Equal(rename.Destination.Components, r.Path.Components) {
			return nil, folderInputError()
		}
	case r.GetDelete() != nil:
		if len(r.GetDelete().ProtoReflect().GetUnknown()) != 0 {
			return nil, folderInputError()
		}
	case r.GetRead() != nil:
		read := r.GetRead()
		dest := read.LocalDestination
		if len(read.ProtoReflect().GetUnknown()) != 0 || !filepath.IsAbs(dest) || filepath.Clean(dest) != dest || len(dest) > 32767 || strings.ContainsRune(dest, 0) || !fileexchange.ValidName(filepath.Base(dest)) {
			return nil, folderInputError()
		}
	default:
		return nil, status.Error(codes.Unimplemented, "client.files.action_unavailable")
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, caller, r.Profile)
	if err != nil {
		return nil, err
	}
	if c.config.StartSharedFile == nil {
		return nil, status.Error(codes.Unavailable, "client.files.folder_unavailable")
	}
	if _, err = c.config.StartSharedFile(ctx, caller, p, r); err != nil {
		return nil, targetError(err)
	}
	out, err := c.GetSharedFileResult(ctx, &ipc.GetSharedFileResultRequest{Profile: &ipc.ProfileRef{ProfileId: p.ID}, OperationId: r.OperationId})
	if err != nil {
		return nil, err
	}
	return &ipc.StartSharedFileOperationResponse{Result: out.Result}, nil
}
