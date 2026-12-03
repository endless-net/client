package fileexchange

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
)

// A fresh, scoped OS open for each part enforces current permissions. Version
// binds all returned parts to one unchanged regular file in the selected tree.
type ReadPart struct {
	Version [sha256.Size]byte
	Size    uint64
	Data    []byte
}

type ReadDirectoryPart func(context.Context, string, uint64, uint32) (ReadPart, error)

func readRegularPart(f *os.File, size uint64, identity string, offset uint64, length uint32) (ReadPart, error) {
	if size > MaxFileSize {
		return ReadPart{}, ErrSize
	}
	if identity == "" || offset > size || length > ChunkSize {
		return ReadPart{}, ErrProtocol
	}
	out := ReadPart{Size: size, Version: sha256.Sum256([]byte(identity))}
	n := min(uint64(length), size-offset)
	if n != 0 {
		out.Data = make([]byte, int(n))
		if got, err := f.ReadAt(out.Data, int64(offset)); got != len(out.Data) || err != nil && !errors.Is(err, io.EOF) {
			return ReadPart{}, ErrIntegrity
		}
	}
	return out, nil
}

type directoryReader struct {
	ctx    context.Context
	read   ReadDirectoryPart
	path   string
	meta   ReadPart
	offset uint64
}

func (d *Directory) OpenRead(ctx context.Context, path string) (io.ReadCloser, uint64, error) {
	if d == nil || d.Read == nil {
		return nil, 0, ErrAccess
	}
	first, err := d.Read(ctx, path, 0, 0)
	if err != nil {
		return nil, 0, err
	}
	if first.Size > MaxFileSize {
		return nil, 0, ErrSize
	}
	if first.Version == [32]byte{} || len(first.Data) != 0 {
		return nil, 0, ErrProtocol
	}
	return &directoryReader{ctx: ctx, read: d.Read, path: path, meta: first}, first.Size, nil
}
func (r *directoryReader) Read(dst []byte) (int, error) {
	if r.read == nil {
		return 0, ErrAccess
	}
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if len(dst) == 0 {
		return 0, nil
	}
	length := min(uint64(len(dst)), uint64(ChunkSize), r.meta.Size-r.offset)
	part, err := r.read(r.ctx, r.path, r.offset, uint32(length))
	if err != nil {
		return 0, err
	}
	if part.Size != r.meta.Size || part.Version != r.meta.Version || uint64(len(part.Data)) != length {
		return 0, ErrIntegrity
	}
	if length == 0 {
		return 0, io.EOF
	}
	n := copy(dst, part.Data)
	r.offset += uint64(n)
	return n, nil
}
func (r *directoryReader) Close() error { r.read = nil; return nil }
