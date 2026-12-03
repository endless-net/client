package fileexchange

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	rpc "github.com/endless-net/client/api/client/files/v1/filesv1connect"
	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

// FolderAccess methods run under the publishing OS user's rights. They must
// bind the TLS peer and grant to the operation and resolve paths by handle.
type FolderReader interface {
	CheckRead(context.Context, *files.FileOperationBinding) error
	ConfirmRead(context.Context, *files.FileOperationBinding) error
	OpenRead(context.Context, *files.FileOperationBinding, string) (io.ReadCloser, uint64, error)
}

type FolderAccess interface {
	Rename(context.Context, *files.FileOperationBinding, string, string) error
	Delete(context.Context, *files.FileOperationBinding, string) error
}

type Handler struct {
	Readers   FolderReader
	Directory func(context.Context, *files.FileOperationBinding, string, uint32, string) ([]*client.SharedFolderEntry, string, error)
	Inbox     *Inbox
	Publish   PublishTransfer
	Begin     func(context.Context, state.FileReceipt) (func(bool), error)
	Writes    WriteAuthority
	Folders   FolderAccess
}

var _ rpc.FileExchangeServiceHandler = (*Handler)(nil)

func publicError(err error) error {
	switch {
	case errors.Is(err, ErrAccess):
		return connect.NewError(connect.CodePermissionDenied, ErrAccess)
	case errors.Is(err, ErrSize):
		return connect.NewError(connect.CodeOutOfRange, ErrSize)
	case errors.Is(err, ErrProtocol):
		return connect.NewError(connect.CodeInvalidArgument, ErrProtocol)
	case errors.Is(err, ErrIntegrity):
		return connect.NewError(connect.CodeDataLoss, ErrIntegrity)
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, context.Canceled)
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeDeadlineExceeded, context.DeadlineExceeded)
	default:
		return connect.NewError(connect.CodeUnavailable, ErrStorage)
	}
}

func (h *Handler) WriteFile(ctx context.Context, stream *connect.ClientStream[files.WriteFileRequest]) (*connect.Response[files.WriteFileResponse], error) {
	id, err := Receive(ctx, func() (*files.WriteFileRequest, error) {
		if stream.Receive() {
			return stream.Msg(), nil
		}
		if err := stream.Err(); err != nil {
			return nil, err
		}
		return nil, io.EOF
	}, consentWrite{WriteAuthority: h.Writes, inbox: h.Inbox, publish: h.Publish, begin: h.Begin})
	if err != nil {
		return nil, publicError(err)
	}
	return connect.NewResponse(&files.WriteFileResponse{OperationId: id}), nil
}

// sendPayload reads exactly the advertised length and rejects a growing source
// before emitting an end frame. Sent chunks never make a partial copy visible.
func sendPayload(ctx context.Context, source io.Reader, size uint64, check func(context.Context) error, chunk func(*files.FilePayloadChunk) error, end func(*files.FilePayloadEnd) error) error {
	if size > MaxFileSize {
		return ErrSize
	}
	hash := sha256.New()
	buf := make([]byte, ChunkSize)
	for offset := uint64(0); offset < size; {
		if err := check(ctx); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		b := buf[:min(uint64(len(buf)), size-offset)]
		if _, err := io.ReadFull(source, b); err != nil {
			return ErrIntegrity
		}
		if err := check(ctx); err != nil {
			return err
		}
		_, _ = hash.Write(b)
		if err := chunk(&files.FilePayloadChunk{Offset: offset, Data: b}); err != nil {
			return err
		}
		offset += uint64(len(b))
	}
	if err := check(ctx); err != nil {
		return err
	}
	if _, err := io.ReadFull(source, buf[:1]); !errors.Is(err, io.EOF) {
		return ErrIntegrity
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := check(ctx); err != nil {
		return err
	}
	return end(&files.FilePayloadEnd{SizeBytes: size, Sha256: hash.Sum(nil)})
}

func (h *Handler) ReadFile(ctx context.Context, req *connect.Request[files.ReadFileRequest], stream *connect.ServerStream[files.ReadFileResponse]) error {
	m := req.Msg
	if h.Readers == nil || !permitsRPC(ctx, m.GetBinding(), wire.FileOperationAction_FILE_OPERATION_ACTION_READ) {
		return publicError(ErrAccess)
	}
	path, err := relative(m.Path, false)
	if err != nil {
		return publicError(err)
	}
	check := func(ctx context.Context) error {
		if !permitsRPC(ctx, m.Binding, wire.FileOperationAction_FILE_OPERATION_ACTION_READ) {
			return ErrAccess
		}
		return h.Readers.CheckRead(ctx, m.Binding)
	}
	if err = check(ctx); err != nil {
		return publicError(err)
	}
	file, size, err := h.Readers.OpenRead(ctx, m.Binding, path)
	if err != nil {
		return publicError(err)
	}
	defer func() { _ = file.Close() }()
	if size > MaxFileSize {
		return publicError(ErrSize)
	}
	if err = check(ctx); err != nil {
		return publicError(err)
	}
	if err = stream.Send(&files.ReadFileResponse{Frame: &files.ReadFileResponse_Header{Header: &files.FileReadHeader{SizeBytes: size}}}); err != nil {
		return publicError(err)
	}
	err = sendPayload(ctx, file, size, check, func(c *files.FilePayloadChunk) error {
		return stream.Send(&files.ReadFileResponse{Frame: &files.ReadFileResponse_Chunk{Chunk: c}})
	}, func(end *files.FilePayloadEnd) error {
		if err := h.Readers.ConfirmRead(ctx, m.Binding); err != nil {
			return err
		}
		return stream.Send(&files.ReadFileResponse{Frame: &files.ReadFileResponse_End{End: end}})
	})
	if err != nil {
		return publicError(err)
	}
	return nil
}

func (h *Handler) BrowseFolder(ctx context.Context, req *connect.Request[files.BrowseFolderRequest]) (*connect.Response[files.BrowseFolderResponse], error) {
	m := req.Msg
	if h.Directory == nil || !permitsRPC(ctx, m.GetBinding(), wire.FileOperationAction_FILE_OPERATION_ACTION_LIST) {
		return nil, publicError(ErrAccess)
	}
	path, err := relative(m.Directory, true)
	if err != nil {
		return nil, publicError(err)
	}
	if m.PageSize > 100 || len(m.PageToken) > 4096 {
		return nil, publicError(ErrProtocol)
	}
	size := m.PageSize
	if size == 0 {
		size = 50
	}
	entries, next, err := h.Directory(ctx, m.Binding, path, size, m.PageToken)
	if err != nil {
		return nil, publicError(err)
	}
	if !permitsRPC(ctx, m.Binding, wire.FileOperationAction_FILE_OPERATION_ACTION_LIST) {
		return nil, publicError(ErrAccess)
	}
	page := &files.BrowseFolderResponse{Entries: entries, NextPageToken: next}
	if err := ValidateFolderPage(page, size, m.PageToken); err != nil {
		return nil, publicError(err)
	}
	return connect.NewResponse(page), nil
}

func (h *Handler) RenameFile(ctx context.Context, req *connect.Request[files.RenameFileRequest]) (*connect.Response[files.RenameFileResponse], error) {
	m := req.Msg
	if h.Folders == nil || !permitsRPC(ctx, m.GetBinding(), wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME) {
		return nil, publicError(ErrAccess)
	}
	from, err := relative(m.Source, false)
	if err != nil {
		return nil, publicError(err)
	}
	to, err := relative(m.Destination, false)
	if err != nil {
		return nil, publicError(err)
	}
	if err = h.Folders.Rename(ctx, m.Binding, from, to); err != nil {
		return nil, publicError(err)
	}
	return connect.NewResponse(&files.RenameFileResponse{OperationId: m.Binding.OperationId}), nil
}

func (h *Handler) DeleteFile(ctx context.Context, req *connect.Request[files.DeleteFileRequest]) (*connect.Response[files.DeleteFileResponse], error) {
	m := req.Msg
	if h.Folders == nil || !permitsRPC(ctx, m.GetBinding(), wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE) {
		return nil, publicError(ErrAccess)
	}
	path, err := relative(m.Path, false)
	if err != nil {
		return nil, publicError(err)
	}
	if err = h.Folders.Delete(ctx, m.Binding, path); err != nil {
		return nil, publicError(err)
	}
	return connect.NewResponse(&files.DeleteFileResponse{OperationId: m.Binding.OperationId}), nil
}
