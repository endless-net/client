// Package fileexchange implements the peer-only framed file exchange.
package fileexchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"

	"google.golang.org/protobuf/proto"

	files "github.com/endless-net/client/api/client/files/v1"
	"github.com/google/uuid"
)

var ErrUnconfirmed = errors.New("filesystem outcome unconfirmed")

const MaxFileSize uint64 = 1 << 30
const ChunkSize = 64 << 10

var (
	ErrProtocol  = errors.New("invalid file exchange")
	ErrSize      = errors.New("file size exceeds the permitted limit")
	ErrIntegrity = errors.New("incomplete or damaged file")
	ErrAccess    = errors.New("file access denied")
	ErrStorage   = errors.New("local file operation failed")
)

func validID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

func validBinding(b *files.FileOperationBinding) bool {
	return b != nil && len(b.ProtoReflect().GetUnknown()) == 0 && validID(b.OperationId) && validID(b.GrantId) && validID(b.ResourceId) && b.GrantRevision > 0
}

// Staged holds uncommitted bytes outside the user's namespace. Publish must
// recheck authority under the local restriction fence, make the complete copy
// visible atomically and persist its receipt. Abort removes failed staging.
type Staged interface {
	io.Writer
	Publish(context.Context, uint64, [sha256.Size]byte) error
	Abort() error
}

type WriteAuthority interface {
	CheckWrite(context.Context, *files.FileWriteHeader) error
	Stage(context.Context, *files.FileWriteHeader) (Staged, error)
}

func validHeader(h *files.FileWriteHeader) error {
	if h == nil || len(h.ProtoReflect().GetUnknown()) != 0 || !validBinding(h.Binding) {
		return ErrProtocol
	}
	if h.SizeBytes > MaxFileSize {
		return ErrSize
	}
	switch target := h.Target.(type) {
	case *files.FileWriteHeader_Transfer:
		if target.Transfer == nil || len(target.Transfer.ProtoReflect().GetUnknown()) != 0 || !ValidName(target.Transfer.DisplayName) {
			return ErrProtocol
		}
	case *files.FileWriteHeader_Folder:
		if target.Folder == nil || len(target.Folder.ProtoReflect().GetUnknown()) != 0 {
			return ErrProtocol
		}
		if _, err := relative(target.Folder.Path, false); err != nil {
			return err
		}
	default:
		return ErrProtocol
	}
	return nil
}

// Receive checks framing, live authority and actual byte counts independently
// of the sender's declaration. No network or OS access is implicit in next.
func Receive(ctx context.Context, next func() (*files.WriteFileRequest, error), auth WriteAuthority) (id string, err error) {
	frame, err := next()
	if err != nil || frame == nil || len(frame.ProtoReflect().GetUnknown()) != 0 {
		return "", ErrProtocol
	}
	h := frame.GetHeader()
	if err = validHeader(h); err != nil {
		return "", err
	}
	if err = auth.CheckWrite(ctx, h); err != nil {
		return "", err
	}
	stage, err := auth.Stage(ctx, h)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil && stage.Abort() != nil {
			err = errors.Join(err, ErrStorage)
		}
	}()
	digest, err := receiveBody(ctx, h.SizeBytes, next, stage, func(ctx context.Context) error { return auth.CheckWrite(ctx, h) })
	if err != nil {
		return "", err
	}
	if err = stage.Publish(ctx, h.SizeBytes, digest); err != nil {
		return "", err
	}
	return h.Binding.OperationId, nil
}

type filePayloadFrame interface {
	proto.Message
	GetChunk() *files.FilePayloadChunk
	GetEnd() *files.FilePayloadEnd
}

func receiveBody[T filePayloadFrame](ctx context.Context, size uint64, next func() (T, error), dst io.Writer, check func(context.Context) error) ([sha256.Size]byte, error) {
	hash := sha256.New()
	var total uint64
	for {
		if err := ctx.Err(); err != nil {
			return [32]byte{}, err
		}
		frame, err := next()
		if err != nil {
			return [32]byte{}, ErrIntegrity
		}
		if !frame.ProtoReflect().IsValid() || len(frame.ProtoReflect().GetUnknown()) != 0 {
			return [32]byte{}, ErrProtocol
		}
		if err = check(ctx); err != nil {
			return [32]byte{}, err
		}
		if end := frame.GetEnd(); end != nil {
			if len(end.ProtoReflect().GetUnknown()) != 0 || end.SizeBytes != total || total != size || !bytes.Equal(end.Sha256, hash.Sum(nil)) {
				return [32]byte{}, ErrIntegrity
			}
			if _, err = next(); !errors.Is(err, io.EOF) {
				return [32]byte{}, ErrProtocol
			}
			if err = ctx.Err(); err != nil {
				return [32]byte{}, err
			}
			if err = check(ctx); err != nil {
				return [32]byte{}, err
			}
			return [sha256.Size]byte(end.Sha256), nil
		}
		chunk := frame.GetChunk()
		if chunk == nil || len(chunk.ProtoReflect().GetUnknown()) != 0 || chunk.Offset != total || len(chunk.Data) == 0 || len(chunk.Data) > ChunkSize {
			return [32]byte{}, ErrProtocol
		}
		count := uint64(len(chunk.Data))
		if count > size-total {
			return [32]byte{}, ErrSize
		}
		n, err := dst.Write(chunk.Data)
		if err != nil || n != len(chunk.Data) {
			return [32]byte{}, ErrStorage
		}
		_, _ = hash.Write(chunk.Data)
		total += count
	}
}

// ReceiveRead writes only to an unpublished destination. The caller can
// commit it after the affirmed end frame, EOF and a fresh grant check.
func ReceiveRead(ctx context.Context, next func() (*files.ReadFileResponse, error), dst io.Writer, check func(context.Context) error) error {
	first, e := next()
	if e != nil {
		return e
	}
	header := first.GetHeader()
	if first == nil || len(first.ProtoReflect().GetUnknown()) != 0 || header == nil || len(header.ProtoReflect().GetUnknown()) != 0 {
		return ErrProtocol
	}
	if header.SizeBytes > MaxFileSize {
		return ErrSize
	}
	if e = check(ctx); e != nil {
		return e
	}
	_, e = receiveBody(ctx, header.SizeBytes, next, dst, check)
	return e
}
