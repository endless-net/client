//go:build windows && amd64

package rfb

import (
	"context"
	"unicode/utf16"
	"unsafe"
)

// Win32 INPUT on amd64 has an eight-byte header and a 32-byte union.
type keyboardInput struct {
	kind, pad uint32
	key, scan uint16
	flags     uint32
	reserved  [24]byte
}
type mouseInput struct {
	kind, pad   uint32
	x, y        int32
	data, flags uint32
	reserved    [16]byte
}

var special = map[uint32]uint16{
	0xff08: 8, 0xff09: 9, 0xff0d: 13, 0xff1b: 27, 0xffff: 46,
	0xff50: 36, 0xff51: 37, 0xff52: 38, 0xff53: 39, 0xff54: 40, 0xff55: 33, 0xff56: 34, 0xff57: 35, 0xff63: 45,
	0xffe1: 160, 0xffe2: 161, 0xffe3: 162, 0xffe4: 163, 0xffe9: 164, 0xffea: 165,
}

func (c *console) Key(ctx context.Context, down bool, sym uint32) error {
	if ctx.Err() != nil || !c.unlocked() {
		return errDesktop
	}
	if !down && c.held[sym] == 0 {
		return nil
	}
	k := keyboardInput{kind: 1, key: special[sym]}
	if !down {
		k.flags = 2
		k.key = c.held[sym]
	}
	if k.key == 0 {
		// Send text as Unicode, except for an explicit Ctrl/Alt shortcut.
		if (sym >= 'a' && sym <= 'z' || sym >= 'A' && sym <= 'Z') && (c.held[0xffe3] != 0 || c.held[0xffe4] != 0 || c.held[0xffe9] != 0 || c.held[0xffea] != 0) {
			k.key = uint16(sym &^ 32)
		} else {
			if !down {
				return nil
			}
			code := sym
			if sym >= 0x01000100 && sym <= 0x0110ffff {
				code = sym - 0x01000000
			} else if sym > 255 {
				return nil
			}
			if code < 32 || code >= 127 && code < 160 || code >= 0xd800 && code <= 0xdfff {
				return nil
			}
			for _, u := range utf16.Encode([]rune{rune(code)}) {
				pair := [2]keyboardInput{{kind: 1, scan: u, flags: 4}, {kind: 1, scan: u, flags: 6}}
				if win("SendInput", 2, uintptr(unsafe.Pointer(&pair[0])), unsafe.Sizeof(k)) != 2 {
					return errDesktop
				}
			}
			return nil
		}
	}

	if win("SendInput", 1, uintptr(unsafe.Pointer(&k)), unsafe.Sizeof(k)) != 1 {
		return errDesktop
	}
	if down {
		c.held[sym] = k.key
	} else {
		delete(c.held, sym)
	}
	return nil
}

func (c *console) Pointer(ctx context.Context, buttons byte, x, y uint16) error {
	if ctx.Err() != nil || !c.unlocked() {
		return errDesktop
	}
	m := mouseInput{flags: 0x8001, x: int32(uintptr(x) * 65535 / max(1, c.width-1)), y: int32(uintptr(y) * 65535 / max(1, c.height-1))}
	for i, flag := range []uint32{2, 32, 8} {
		mask := byte(1 << i)
		if (buttons^c.buttons)&mask != 0 {
			if buttons&mask == 0 {
				flag <<= 1
			}
			m.flags |= flag
		}
	}
	if buttons&24 != 0 {
		m.flags |= 0x800
		m.data = 120
		if buttons&16 != 0 {
			m.data = ^uint32(119)
		}
	}
	if win("SendInput", 1, uintptr(unsafe.Pointer(&m)), unsafe.Sizeof(m)) != 1 {
		return errDesktop
	}
	c.buttons = buttons & 7
	return nil
}

func (c *console) release() {
	if !c.unlocked() {
		return
	}
	for sym := range c.held {
		_ = c.Key(context.Background(), false, sym)
	}
	m := mouseInput{}
	for i, flag := range []uint32{4, 64, 16} {
		if c.buttons&(1<<i) != 0 {
			m.flags |= flag
		}
	}
	if m.flags != 0 {
		win("SendInput", 1, uintptr(unsafe.Pointer(&m)), unsafe.Sizeof(m))
	}
}
