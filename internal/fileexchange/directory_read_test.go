package fileexchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	files "github.com/endless-net/client/api/client/files/v1"
)

func exerciseSharedRead(t *testing.T, binder func(string) (ReadDirectoryPart, func(), error)) {
	t.Helper()
	parent := t.TempDir()
	root := filepath.Join(parent, "shared")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(root, "item")
	outside := filepath.Join(parent, "other")
	for _, name := range []string{inside, outside} {
		if err := os.WriteFile(name, []byte("abcdef"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(outside, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	read, closeRoot, e := binder(root)
	if e != nil {
		t.Fatal(e)
	}
	defer closeRoot()
	d := Directory{Read: read}
	for _, rel := range []string{"..", "../other", "alias"} {
		if _, _, e = d.OpenRead(t.Context(), rel); e == nil {
			t.Fatal("outside file accepted", rel)
		}
	}
	source, size, e := d.OpenRead(t.Context(), "item")
	if e != nil || size != 6 {
		t.Fatal("selected file", size, e)
	}
	defer func() { _ = source.Close() }()
	var buf [2]byte
	if n, e := source.Read(buf[:]); n != 2 || e != nil || string(buf[:]) != "ab" {
		t.Fatal("first part", n, e)
	}
	if e = os.Rename(inside, filepath.Join(root, "previous")); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(inside, []byte("uvwxyz"), 0600); e != nil {
		t.Fatal(e)
	}
	if n, e := source.Read(buf[:]); n != 0 || !errors.Is(e, ErrIntegrity) {
		t.Fatal("substituted file returned bytes", n, e)
	}
}

func TestReadStreamRequiresCompleteFileAndLiveGrantAtEnd(t *testing.T) {
	data := []byte("data")
	hash := sha256.Sum256(data)
	for _, tc := range []struct {
		name                       string
		badHash, lateRevoke, extra bool
	}{
		{"complete", false, false, false}, {"changed", true, false, false}, {"revoked", false, true, false}, {"trailing", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			digest := hash
			if tc.badHash {
				digest[0]++
			}
			stream := []*files.ReadFileResponse{
				{Frame: &files.ReadFileResponse_Header{Header: &files.FileReadHeader{SizeBytes: uint64(len(data))}}},
				{Frame: &files.ReadFileResponse_Chunk{Chunk: &files.FilePayloadChunk{Data: data}}},
				{Frame: &files.ReadFileResponse_End{End: &files.FilePayloadEnd{SizeBytes: uint64(len(data)), Sha256: digest[:]}}},
			}
			if tc.extra {
				stream = append(stream, stream[1])
			}
			eof := false
			next := func() (*files.ReadFileResponse, error) {
				if len(stream) == 0 {
					eof = true
					return nil, io.EOF
				}
				f := stream[0]
				stream = stream[1:]
				return f, nil
			}
			var private bytes.Buffer
			e := ReceiveRead(t.Context(), next, &private, func(context.Context) error {
				if tc.lateRevoke && eof {
					return ErrAccess
				}
				return nil
			})
			if (e == nil) != (tc.name == "complete") || !bytes.Equal(private.Bytes(), data) {
				t.Fatal(e)
			}
		})
	}
}
