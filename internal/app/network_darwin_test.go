package app

import (
	"encoding/binary"
	"testing"

	"golang.org/x/sys/unix"
)

func TestDarwinRouteNotifications(t *testing.T) {
	b := []byte{0, 0, unix.RTM_VERSION, 0}
	binary.NativeEndian.PutUint16(b, uint16(len(b)))
	for _, kind := range []byte{unix.RTM_ADD, unix.RTM_DELETE, unix.RTM_NEWADDR, unix.RTM_DELADDR, unix.RTM_IFINFO, unix.RTM_GET, unix.RTM_MISS} {
		b[3] = kind
		if changed, lost := networkMessage(b); lost || changed != (kind != unix.RTM_GET && kind != unix.RTM_MISS) {
			t.Fatal(kind, changed, lost)
		}
	}
	if _, lost := networkMessage(b[:3]); !lost {
		t.Fatal("missed truncated frame")
	}
}
