package state

import (
	"bytes"
	"testing"
	"testing/iotest"
)

func TestReadSizedSlotRequiresExactLength(t *testing.T) {
	data := []byte("state")
	for _, size := range []uint64{0, 4, 5, 6, 1 << 32, ^uint64(0)} {
		got, err := readSizedSlot(iotest.OneByteReader(bytes.NewReader(data)), size, 6)
		if size == 5 {
			if err != nil || !bytes.Equal(got, data) {
				t.Fatal("short reads", err)
			}
		} else if err == nil || got != nil {
			t.Fatal("accepted inconsistent size", size)
		}
	}
	if got, err := readSizedSlot(bytes.NewReader(data), 5, 4); err == nil || got != nil {
		t.Fatal("ignored size bound")
	}
}
