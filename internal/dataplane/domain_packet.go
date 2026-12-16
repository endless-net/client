package dataplane

import (
	"encoding/binary"
	"net/netip"
)

func tunnelFor(peer, peer6, resource netip.Addr) netip.Addr {
	if resource.Is6() {
		return peer6
	}
	return peer
}
func validV6Packet(raw []byte) bool {
	return len(raw) >= 40 && raw[0]>>4 == 6 && int(binary.BigEndian.Uint16(raw[4:]))+40 == len(raw)
}

// Walk extension headers before checking signed ports or updating checksums.
// Stop at the fragment header for non-atomic datagrams.
func domainV6Header(raw []byte) (int, byte) {
	if !validV6Packet(raw) {
		return -1, 0
	}
	off, next := 40, raw[6]
	seenFragment := false
	for {
		switch next {
		case 0, 60, 43:
			if off+8 > len(raw) || next == 0 && off != 40 || next == 43 && raw[off+3] != 0 {
				return -1, 0
			}
			size := 8 * (1 + int(raw[off+1]))
			if off+size > len(raw) {
				return -1, 0
			}
			next, off = raw[off], off+size
		case 44:
			if seenFragment || off+8 > len(raw) || raw[off+1] != 0 || raw[off+3]&6 != 0 {
				return -1, 0
			}
			seenFragment = true
			if binary.BigEndian.Uint16(raw[off+2:]) != 0 {
				switch raw[off] {
				case 6, 17, 58:
					return off + 8, raw[off]
				default:
					return -1, 0
				}
			}
			next, off = raw[off], off+8
		default:
			return off, next
		}
	}
}
func transportOffset(raw []byte) int {
	if raw[0]>>4 == 6 {
		off, _ := domainV6Header(raw)
		return off
	}
	return int(raw[0]&15) * 4
}

// Translate at the native interface only. RFC 1624 updates the pseudo-header
// without hiding a corrupt payload or altering the packet in a retry queue.
func translateDomain(raw []byte, source bool, to netip.Addr) ([]byte, error) {
	off := 16
	if source {
		off = 12
	}
	old, err := packetAddress(raw, off)
	if err != nil || old.BitLen() != to.BitLen() {
		return nil, ErrPacketIO
	}
	if old == to {
		return raw, nil
	}
	next := raw[9]
	if to.Is6() {
		off = 24
		if source {
			off = 8
		}
		_, next = domainV6Header(raw)
	}
	result := append([]byte(nil), raw...)
	copy(result[off:], to.AsSlice())
	h := transportOffset(raw)
	if to.Is4() {
		clear(result[10:12])
		binary.BigEndian.PutUint16(result[10:], packetChecksum(result[:h], 0))
	}
	frag, fragmented := resourceFragment(raw)
	if fragmented && frag.offset > 0 {
		return result, nil
	}
	var pos int
	switch next {
	case 6, 17:
		if _, _, ok := outboundFlowPort(raw); !ok && (!fragmented || !frag.complete(raw)) {
			return nil, ErrPacketIO
		}
		pos = h + 16
		if next == 17 {
			pos = h + 6
			if to.Is4() && binary.BigEndian.Uint16(raw[pos:]) == 0 {
				return result, nil
			}
		}
	case 58:
		if !to.Is6() || len(raw) < h+8 || raw[h] < 128 {
			return nil, ErrPacketIO
		}
		pos = h + 2
	case 1:
		if to.Is4() && len(raw) >= h+8 && (raw[h] == 8 || raw[h] == 0) {
			return result, nil
		}
		return nil, ErrPacketIO
	default:
		return nil, ErrPacketIO
	}
	sum := uint32(^binary.BigEndian.Uint16(raw[pos:]))
	for i := off; i < off+to.BitLen()/8; i += 2 {
		sum += uint32(^binary.BigEndian.Uint16(raw[i:])) + uint32(binary.BigEndian.Uint16(result[i:]))
	}
	for sum > 65535 {
		sum = sum>>16 + sum&65535
	}
	check := ^uint16(sum)
	if check == 0 && next == 17 {
		check = 65535
	}
	binary.BigEndian.PutUint16(result[pos:], check)
	return result, nil
}
