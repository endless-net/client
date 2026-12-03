package fileexchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"testing"

	files "github.com/endless-net/client/api/client/files/v1"
	client "github.com/endless-net/client/api/client/v0"
)

type stageUnit struct {
	data                              bytes.Buffer
	n                                 uint64
	discard, committed, aborted, fail bool
}

func (s *stageUnit) Write(p []byte) (int, error) {
	if s.fail {
		return 0, ErrStorage
	}
	s.n += uint64(len(p))
	if s.discard {
		return len(p), nil
	}
	return s.data.Write(p)
}
func (s *stageUnit) Publish(ctx context.Context, n uint64, _ [32]byte) error {
	if ctx.Err() != nil || n != s.n {
		return ErrStorage
	}
	s.committed = true
	return nil
}
func (s *stageUnit) Abort() error { s.aborted = true; s.data.Reset(); return nil }

type authorityUnit struct {
	stage          *stageUnit
	checks, denyAt int
}

func (a *authorityUnit) CheckWrite(context.Context, *files.FileWriteHeader) error {
	a.checks++
	if a.denyAt > 0 && a.checks >= a.denyAt {
		return ErrAccess
	}
	return nil
}
func (a *authorityUnit) Stage(context.Context, *files.FileWriteHeader) (Staged, error) {
	return a.stage, nil
}

func offered(size uint64) *files.WriteFileRequest {
	return &files.WriteFileRequest{Frame: &files.WriteFileRequest_Header{Header: &files.FileWriteHeader{SizeBytes: size, Binding: &files.FileOperationBinding{
		OperationId: "d650626e-6724-4314-bbb8-f3c027dfa972", GrantId: "1d1072f4-a3ae-422b-b85a-f665cee1cc17", ResourceId: "ab201a16-6fe3-41bd-a70d-38e11624834c", GrantRevision: 1}, Target: &files.FileWriteHeader_Transfer{Transfer: &files.OfferedFile{DisplayName: "notes.txt"}}}}}
}
func payload(offset uint64, data []byte) *files.WriteFileRequest {
	return &files.WriteFileRequest{Frame: &files.WriteFileRequest_Chunk{Chunk: &files.FilePayloadChunk{Offset: offset, Data: data}}}
}
func endFrame(n uint64, hash []byte) *files.WriteFileRequest {
	return &files.WriteFileRequest{Frame: &files.WriteFileRequest_End{End: &files.FilePayloadEnd{SizeBytes: n, Sha256: hash}}}
}
func feed(frames ...*files.WriteFileRequest) func() (*files.WriteFileRequest, error) {
	return func() (*files.WriteFileRequest, error) {
		if len(frames) == 0 {
			return nil, io.EOF
		}
		f := frames[0]
		frames = frames[1:]
		return f, nil
	}
}

func TestReceivePublishesOnlyVerifiedCompleteCopy(t *testing.T) {
	data := []byte("some bytes")
	hash := sha256.Sum256(data)
	size := uint64(len(data))
	header := offered(size)
	chunk := payload(0, data)
	end := endFrame(size, hash[:])
	for _, c := range []struct {
		name     string
		frames   []*files.WriteFileRequest
		deny     int
		fail, ok bool
	}{
		{"complete", []*files.WriteFileRequest{header, chunk, end}, 0, false, true},
		{"truncated", []*files.WriteFileRequest{header, chunk}, 0, false, false},
		{"bad digest", []*files.WriteFileRequest{header, chunk, endFrame(size, make([]byte, 32))}, 0, false, false},
		{"extra frame", []*files.WriteFileRequest{header, chunk, end, chunk}, 0, false, false},
		{"over announced size", []*files.WriteFileRequest{offered(size - 1), chunk, end}, 0, false, false},
		{"out of order", []*files.WriteFileRequest{header, payload(1, data), end}, 0, false, false},
		{"read only", []*files.WriteFileRequest{header, chunk, end}, 1, false, false},
		{"revoked after bytes", []*files.WriteFileRequest{header, chunk, end}, 3, false, false},
		{"expired before publish", []*files.WriteFileRequest{header, chunk, end}, 4, false, false},
		{"storage full", []*files.WriteFileRequest{header, chunk, end}, 0, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			stage := &stageUnit{fail: c.fail}
			auth := &authorityUnit{stage: stage, denyAt: c.deny}
			id, err := Receive(t.Context(), feed(c.frames...), auth)
			if c.ok {
				if err != nil || id != header.GetHeader().Binding.OperationId || !stage.committed || !bytes.Equal(stage.data.Bytes(), data) {
					t.Fatal("published copy", id, err)
				}
			} else if err == nil || id != "" || stage.committed || stage.data.Len() != 0 || c.deny != 1 && !stage.aborted {
				t.Fatal("partial publication", id, err)
			}
		})
	}
}

func TestFileSizeBoundaries(t *testing.T) {
	for _, target := range []string{"transfer", "create", "replace"} {
		t.Run(target, func(t *testing.T) {
			header := func(size uint64) *files.WriteFileRequest {
				req := offered(size)
				if target != "transfer" {
					req.GetHeader().Target = &files.FileWriteHeader_Folder{Folder: &files.FolderWrite{
						Path: &client.SharedFolderPath{Components: []string{"selected"}}, Replace: target == "replace",
					}}
				}
				return req
			}
			grant := &authorityUnit{stage: &stageUnit{discard: true}}
			if _, err := Receive(t.Context(), feed(header(MaxFileSize+1)), grant); !errors.Is(err, ErrSize) || grant.checks != 0 || grant.stage.committed {
				t.Fatal("oversized object reached storage", err)
			}
			for _, size := range []uint64{0, MaxFileSize} {
				checkBoundaryStream(t, header(size), size)
			}
		})
	}
}

func checkBoundaryStream(t *testing.T, header *files.WriteFileRequest, size uint64) {
	t.Helper()
	block := make([]byte, ChunkSize)
	digest := sha256.New()
	var offset uint64
	ended := false
	next := func() (*files.WriteFileRequest, error) {
		if header != nil {
			first := header
			header = nil
			return first, nil
		}
		if offset < size {
			chunk := block[:min(uint64(len(block)), size-offset)]
			frame := payload(offset, chunk)
			_, _ = digest.Write(chunk)
			offset += uint64(len(chunk))
			return frame, nil
		}
		if !ended {
			ended = true
			return endFrame(size, digest.Sum(nil)), nil
		}
		return nil, io.EOF
	}
	stage := &stageUnit{discard: true}
	if _, err := Receive(t.Context(), next, &authorityUnit{stage: stage}); err != nil || stage.n != size || !stage.committed {
		t.Fatal("boundary", size, err)
	}
}

func TestPortableSharedFolderComponents(t *testing.T) {
	for _, bad := range []string{"", ".", "..", "../top", "C:outside", "a/b", "a\\b", "LPT1.txt", "con .txt", "com¹.", "file:stream", "hidden ", "?name", "re\x00ad"} {
		if _, err := relative(&client.SharedFolderPath{Components: []string{"child", bad}}, false); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if result, err := relative(&client.SharedFolderPath{Components: []string{"каталог", "файл.txt"}}, false); err != nil || result != "каталог/файл.txt" {
		t.Fatal("ordinary path", result, err)
	}
	if _, err := relative(&client.SharedFolderPath{}, false); err == nil {
		t.Fatal("mutable root")
	}
}
