package dataplane

import (
	"encoding/binary"
	"maps"
	"net/netip"
	"os"
	"strconv"
	"sync"
	"time"

	c "github.com/endless-net/coordinator/api/enrollment"
)

func sameResourceRule(a, b resourcePacketRule) bool {
	return a.peer == b.peer && a.end.Equal(b.end) && a.exitOverlay == b.exitOverlay && maps.Equal(a.ports, b.ports) && (a.fragments == nil) == (b.fragments == nil)
}

// UDP control frames are confined to peer pairs. Fragmented UDP outside
// that pair still requires a matching resource rule at each boundary.
func validApplication(raw []byte, src, dst netip.Addr, resource bool) bool {
	if resource && src.Is4() && len(raw) >= 20 && raw[9] == 17 && binary.BigEndian.Uint16(raw[6:])&0x3fff != 0 {
		a, e := packetAddress(raw, 12)
		b, f := packetAddress(raw, 16)
		return e == nil && f == nil && src == a && dst == b
	}
	return applicationForPair(raw, src, dst) == nil
}

type fragmentID struct {
	src, dst netip.Addr
	id       uint32
	proto    byte
	peer     string
	forward  bool
}
type domainFragment struct {
	fragmentID
	header, offset int
	more           bool
}

func resourceFragment(raw []byte) (domainFragment, bool) {
	var f domainFragment
	if len(raw) < 20 {
		return f, false
	}
	if raw[0]>>4 == 4 {
		flags := binary.BigEndian.Uint16(raw[6:])
		if flags&0x3fff == 0 {
			return f, false
		}
		f.header = int(raw[0]&15) * 4
		f.offset = int(flags&0x1fff) * 8
		f.more = flags&0x2000 != 0
		f.id = uint32(binary.BigEndian.Uint16(raw[4:]))
		f.proto = raw[9]
		f.src = netip.AddrFrom4([4]byte(raw[12:16]))
		f.dst = netip.AddrFrom4([4]byte(raw[16:20]))
		if flags&0xc000 != 0 {
			f.header = -1
		}
		return f, true
	}
	if !validV6Packet(raw) {
		return f, false
	}
	off, next := 40, raw[6]
	for next == 0 || next == 43 || next == 60 {
		if off+8 > len(raw) {
			return f, false
		}
		next, off = raw[off], off+8*(1+int(raw[off+1]))
	}
	if next != 44 || off+8 > len(raw) {
		return f, false
	}
	flags := binary.BigEndian.Uint16(raw[off+2:])
	if flags == 0 {
		return f, false
	}
	f.header = off + 8
	f.offset = int(flags & 0xfff8)
	f.more = flags&1 != 0
	f.id = binary.BigEndian.Uint32(raw[off+4:])
	f.proto = raw[off]
	f.src = netip.AddrFrom16([16]byte(raw[8:24]))
	f.dst = netip.AddrFrom16([16]byte(raw[24:40]))
	return f, true
}
func (f domainFragment) complete(raw []byte) bool {
	if f.header < 20 || len(raw) < f.header+8 {
		return false
	}
	h := raw[f.header:]
	switch f.proto {
	case 6:
		return completeTCPHeader(h)
	case 17:
		return int(binary.BigEndian.Uint16(h[4:])) > len(h)
	case 58:
		return f.src.Is6()
	case 1:
		return f.src.Is4()
	}
	return false
}

type fragmentPermit struct {
	until time.Time
	size  int
}

// This bounds concurrent fragment verdicts only. It never counts DNS
// answers or routes. Each new ruleset has an independent decision table.
func fragmentCapacity(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 16384
	}
	return n
}

type fragmentDecisions struct {
	capacity  int
	nextSweep time.Time
	mu        sync.Mutex
	entries   map[fragmentID]fragmentPermit
}

func (d *fragmentDecisions) allow(f domainFragment, raw []byte, r resourcePacketRule, forward bool, now time.Time) bool {
	f.peer, f.forward = r.peer, forward
	k := f.fragmentID
	d.mu.Lock()
	defer d.mu.Unlock()
	n := len(raw) - f.header
	old, exists := d.entries[k]
	if f.offset == 0 || f.offset < old.size || !now.Before(old.until) {
		delete(d.entries, k)
		if f.offset != 0 {
			return false
		}
	}
	if f.header < 20 || n <= 0 || f.more && n%8 != 0 || f.offset+n > 65535 {
		return false
	}
	if f.offset != 0 {
		return exists
	}
	if !f.complete(raw) {
		return false
	}
	if !r.ports[c.ACLPort{Protocol: c.ProtocolAll}] {
		proto := "tcp"
		if f.proto == 17 {
			proto = "udp"
		} else if f.proto != 6 {
			return false
		}
		pos := f.header
		if forward {
			pos += 2
		}
		if !r.ports[c.ACLPort{Protocol: proto, Port: int(binary.BigEndian.Uint16(raw[pos:]))}] {
			return false
		}
	}
	if d.entries == nil {
		d.entries = make(map[fragmentID]fragmentPermit)
		d.capacity = fragmentCapacity(os.Getenv("ENDLESSNET_CLIENT_FRAGMENT_MAX_ENTRIES"))
	}
	if !now.Before(d.nextSweep) {
		maps.DeleteFunc(d.entries, func(_ fragmentID, p fragmentPermit) bool { return !now.Before(p.until) })
		d.nextSweep = now.Add(10 * time.Second)
	}
	if len(d.entries) >= d.capacity {
		return false
	}
	d.entries[k] = fragmentPermit{now.Add(30 * time.Second), n}
	return true
}
