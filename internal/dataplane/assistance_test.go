package dataplane

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/rfb"
)

type rfbSample struct {
	input *bytes.Reader
	bytes.Buffer
}

func (s *rfbSample) Read(p []byte) (int, error) { return s.input.Read(p) }
func (s *rfbSample) Close() error               { return nil }
func (s *rfbSample) Row(_ context.Context, x, y uint16, b []byte) error {
	for i := range b {
		b[i] = byte(i + int(y) + int(x))
	}
	return nil
}
func (s *rfbSample) Key(context.Context, bool, uint32) error { return errors.New("unexpected key") }
func (s *rfbSample) Pointer(context.Context, byte, uint16, uint16) error {
	return errors.New("unexpected pointer")
}

// Produce a real Raw rectangle using synthetic pixels. Exercise the path
// ciphers independently from the application TLS, TCP stack and host ACL.
func assistancePacket(t *testing.T, src, dst string) []byte {
	t.Helper()
	exchange := &rfbSample{input: bytes.NewReader(append([]byte("RFB 003.008\n"), 1, 1, 3, 0, 0, 0, 0, 0, 0, 8, 0, 4))}
	if err := rfb.Serve(t.Context(), exchange, exchange, 8, 4, false); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	if exchange.Len() != 52+16+128 {
		t.Fatal("missing framebuffer update")
	}
	packet := make([]byte, 40+exchange.Len())
	copy(packet, cipherIPv4(src, dst, 0)[:20])
	packet[9] = 6
	binary.BigEndian.PutUint16(packet[2:], uint16(len(packet)))
	binary.BigEndian.PutUint16(packet[20:], connectivity.RemoteCarrierPort)
	binary.BigEndian.PutUint16(packet[22:], 49152)
	packet[32], packet[33] = 0x50, 0x18
	copy(packet[40:], exchange.Bytes())
	return packet
}
