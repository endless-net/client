package rfb

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

type memory struct {
	io.Reader
	bytes.Buffer
}

func (m *memory) Read(p []byte) (int, error) { return m.Reader.Read(p) }
func (m *memory) Close() error               { return nil }

type sample struct{ keys, pointers, rows int }

func (s *sample) Row(_ context.Context, x, y uint16, b []byte) error {
	s.rows++
	for j := 0; j < len(b); j += 4 {
		b[j] = byte(x) + byte(j/4)
		b[j+1] = byte(y)
	}
	return nil
}
func (s *sample) Key(context.Context, bool, uint32) error             { s.keys++; return nil }
func (s *sample) Pointer(context.Context, byte, uint16, uint16) error { s.pointers++; return nil }

const hello = "RFB 003.008\n\x01\x01"

func TestRawAndPermissions(t *testing.T) {
	for _, control := range []bool{false, true} {
		input := append([]byte(hello), 0, 0, 0, 0)
		input = append(input, format[:]...)
		input = append(input, 2, 0, 0, 1, 0, 0, 0, 0, 4, 1, 0, 0, 0, 0, 0, 65, 5, 1, 0, 1, 0, 0, 3, 0, 0, 1, 0, 0, 0, 2, 0, 2)
		rw := &memory{Reader: bytes.NewReader(input)}
		screen := new(sample)
		if err := Serve(t.Context(), rw, screen, 3, 2, control); !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}
		expected := 0
		if control {
			expected = 1
		}
		if screen.keys != expected || screen.pointers != expected || screen.rows != 2 {
			t.Fatal(screen)
		}
		want := []byte{0, 0, 0, 1, 0, 1, 0, 0, 0, 2, 0, 2, 0, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 1, 1, 0, 0, 2, 1, 0, 0}
		if rw.Len() != 52+len(want) || !bytes.Equal(rw.Bytes()[52:], want) {
			t.Fatalf("bad update %x", rw.Bytes())
		}
	}
}

func TestRejectInvalid(t *testing.T) {
	for _, bad := range [][]byte{{6}, {3, 0, 0, 1, 0, 0, 255, 255, 0, 1}, {5, 0, 0, 3, 0, 0}, {2, 0, 1, 1}, {4, 2, 0, 0, 0, 0, 0, 1}} {
		rw := &memory{Reader: bytes.NewReader(append([]byte(hello), bad...))}
		screen := new(sample)
		if err := Serve(t.Context(), rw, screen, 3, 2, true); !errors.Is(err, errProtocol) || *screen != (sample{}) {
			t.Fatal(bad, err)
		}
	}
}

func TestCancellationUnblocksStream(t *testing.T) {
	a, b := net.Pipe()
	defer func() { _ = b.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, a, new(sample), 3, 2, false) }()
	if _, err := io.ReadFull(b, make([]byte, 12)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("missing cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("blocked stream")
	}
}

func TestCancelWithBlockedFrame(t *testing.T) {
	a, b := net.Pipe()
	defer func() { _ = b.Close() }()
	if err := b.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, a, new(sample), 3, 2, true) }()
	read := func(n int) {
		t.Helper()
		if _, err := io.ReadFull(b, make([]byte, n)); err != nil {
			t.Fatal(err)
		}
	}
	write := func(data []byte) {
		t.Helper()
		if _, err := b.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	read(12)
	write([]byte(hello[:12]))
	read(2)
	write([]byte{1})
	read(4)
	write([]byte{1})
	read(34)
	write([]byte{3, 0, 0, 0, 0, 0, 0, 3, 0, 2})
	read(16)
	// Leave the first row unread. Cancellation must interrupt a full outbound queue.
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("missing cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("frame write blocked after stop")
	}
	if n, err := b.Read(make([]byte, 12)); n != 0 || err == nil {
		t.Fatal("frame after stop")
	}
}

type movingPixel struct {
	sample
	frame int
}

func (s *movingPixel) Row(ctx context.Context, x, y uint16, b []byte) error {
	if y == 0 {
		s.frame++
	}
	if err := s.sample.Row(ctx, x, y, b); err != nil {
		return err
	}
	if y == 1 && s.frame >= 3 {
		b[4] = 99
	}
	return nil
}
func TestIncrementalRaw(t *testing.T) {
	input := []byte(hello)
	for _, inc := range []byte{0, 1, 1, 0} {
		input = append(input, 3, inc, 0, 0, 0, 0, 0, 3, 0, 2)
	}
	rw := &memory{Reader: bytes.NewReader(input)}
	if err := Serve(t.Context(), rw, new(movingPixel), 3, 2, false); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	updates := rw.Bytes()[52:]
	want := []byte{0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 0, 0, 0, 99, 1, 0, 0}
	if len(updates) != 40+len(want)+40 || !bytes.Equal(updates[40:40+len(want)], want) {
		t.Fatalf("bad delta %x", updates)
	}
}
