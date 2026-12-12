// Package rfb implements the RFB 3.8 Raw subset on an already authenticated
// and locally approved byte stream. It never opens a listener.
package rfb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
)

var errProtocol = errors.New("unsupported RFB message")
var order = binary.BigEndian
var format = [16]byte{32, 24, 0, 1, 0, 255, 0, 255, 0, 255, 16, 8, 0}

// Desktop supplies tightly packed BGRX rows. Implementations must recheck the
// live desktop and authorization at the point of capture and input delivery.
type Desktop interface {
	Row(ctx context.Context, x, y uint16, bgrx []byte) error
	Key(ctx context.Context, down bool, keysym uint32) error
	Pointer(ctx context.Context, buttons byte, x, y uint16) error
}

// Serve requires a cancellable, exclusive stream. None is only the inner RFB
// security type. The caller provides peer authentication, encryption and consent.
// Cancellation closes the stream even if a read or a write is blocked.
func Serve(ctx context.Context, stream io.ReadWriteCloser, screen Desktop, width, height uint16, control bool) error {
	closeStream := sync.OnceFunc(func() { _ = stream.Close() })
	defer closeStream()
	if width == 0 || height == 0 || width > 8192 || height > 8192 || uint32(width)*uint32(height) > 1<<24 {
		return errProtocol
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, closeStream)
	defer stop()
	var previous []byte
	defer func() { clear(previous) }()
	if err := handshake(stream, width, height); err != nil {
		return err
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var kind [1]byte
		if _, err := io.ReadFull(stream, kind[:]); err != nil {
			return err
		}
		if err := message(ctx, stream, screen, width, height, control, kind[0], &previous); err != nil {
			return err
		}
	}
}

func handshake(rw io.ReadWriter, w, h uint16) error {
	const version = "RFB 003.008\n"
	var reply [12]byte
	if _, err := io.WriteString(rw, version); err != nil {
		return err
	}
	if _, err := io.ReadFull(rw, reply[:]); err != nil {
		return err
	}
	if string(reply[:]) != version {
		return errProtocol
	}
	if _, err := rw.Write([]byte{1, 1}); err != nil {
		return err
	}
	if _, err := io.ReadFull(rw, reply[:1]); err != nil {
		return err
	}
	if reply[0] != 1 {
		return errProtocol
	}
	if _, err := rw.Write([]byte{0, 0, 0, 0}); err != nil {
		return err
	}
	if _, err := io.ReadFull(rw, reply[:1]); err != nil {
		return err
	}
	const name = "EndlessNet"
	header := order.AppendUint16(nil, w)
	header = order.AppendUint16(header, h)
	header = append(header, format[:]...)
	header = order.AppendUint32(header, uint32(len(name)))
	_, err := rw.Write(append(header, name...))
	return err
}

func message(ctx context.Context, rw io.ReadWriter, d Desktop, w, h uint16, control bool, kind byte, previous *[]byte) error {
	sizes := [6]int{19, 0, 3, 9, 7, 5}
	if int(kind) >= len(sizes) || sizes[kind] == 0 {
		return errProtocol
	}
	var b [19]byte
	if _, err := io.ReadFull(rw, b[:sizes[kind]]); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	switch kind {
	case 0:
		if [16]byte(b[3:]) != format {
			return errProtocol
		}
	case 2:
		n := order.Uint16(b[1:])
		if n > 256 {
			return errProtocol
		}
		// Raw is mandatory even when omitted from SetEncodings.
		_, err := io.CopyN(io.Discard, rw, int64(n)*4)
		return err
	case 3:
		x, y := order.Uint16(b[1:]), order.Uint16(b[3:])
		dx, dy := order.Uint16(b[5:]), order.Uint16(b[7:])
		if b[0] > 1 || x >= w || y >= h || dx == 0 || dy == 0 || dx > w-x || dy > h-y {
			return errProtocol
		}
		if start, ok := d.(interface{ BeginFrame(context.Context) error }); ok {
			if err := start.BeginFrame(ctx); err != nil {
				return err
			}
		}
		return update(ctx, rw, d, w, h, x, y, dx, dy, b[0] == 1, previous)
	case 4:
		if b[0] > 1 {
			return errProtocol
		}
		if control {
			return d.Key(ctx, b[0] == 1, order.Uint32(b[3:]))
		}
	case 5:
		x, y := order.Uint16(b[1:]), order.Uint16(b[3:])
		if x >= w || y >= h {
			return errProtocol
		}
		if control {
			return d.Pointer(ctx, b[0], x, y)
		}
	}
	return nil
}

// Cache only a complete desktop from this connection. A subregion request
// invalidates the baseline so a later incremental refresh cannot miss pixels.
func update(ctx context.Context, out io.Writer, d Desktop, w, h, x, y, dx, dy uint16, incremental bool, previous *[]byte) error {
	full := dx == w && dy == h
	compare := full && incremental && *previous != nil
	if !full {
		clear(*previous)
		*previous = nil
	} else if *previous == nil {
		*previous = make([]byte, 4*int(w)*int(h))
	}
	stride := int(dx) * 4
	row := make([]byte, stride)
	defer clear(row)
	left, top, right, bottom := int(dx), int(dy), 0, 0
	if full {
		for j := 0; j < int(h); j++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := d.Row(ctx, 0, uint16(j), row); err != nil {
				return err
			}
			prior := (*previous)[j*stride : (j+1)*stride]
			if compare {
				if bytes.Equal(row, prior) {
					continue
				}
				top = min(top, j)
				bottom = j + 1
				for i := 0; i < left; i++ {
					if !bytes.Equal(row[4*i:4*i+4], prior[4*i:4*i+4]) {
						left = i
						break
					}
				}
				for i := int(dx); i > right; i-- {
					if !bytes.Equal(row[4*i-4:4*i], prior[4*i-4:4*i]) {
						right = i
						break
					}
				}
			}
			copy(prior, row)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if compare {
		if bottom == 0 {
			_, err := out.Write([]byte{0, 0, 0, 0})
			return err
		}
		x, y, dx, dy = uint16(left), uint16(top), uint16(right-left), uint16(bottom-top)
	}
	var header [16]byte
	header[3] = 1
	for i, v := range []uint16{x, y, dx, dy} {
		order.PutUint16(header[4+2*i:], v)
	}
	if _, err := out.Write(header[:]); err != nil {
		return err
	}
	for yy := y; yy < y+dy; yy++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		pixels := row
		if full {
			offset := int(yy)*stride + 4*int(x)
			pixels = (*previous)[offset : offset+4*int(dx)]
		} else if err := d.Row(ctx, x, yy, row); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := out.Write(pixels); err != nil {
			return err
		}
	}
	return nil
}
