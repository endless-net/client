package dataplane

import (
	"bytes"
	"encoding/hex"
	"net/netip"
	"testing"
)

func TestRejectUnrelatedBinding(t *testing.T) {
	raw, _ := hex.DecodeString("0101000c2112a4420102030405060708090a0b0c002000080001f523ea12d545")
	server := netip.MustParseAddrPort("192.0.2.1:3478")
	tr := stunTransaction{server: server}
	copy(tr.id[:], raw[8:20])
	if _, ok := tr.mapped(netip.MustParseAddrPort("192.0.2.2:3478"), raw); ok {
		t.Fatal("foreign server")
	}
	for _, pos := range []int{0, 3, 4, 8, 21, 23, 25} {
		bad := bytes.Clone(raw)
		bad[pos] ^= 1
		if _, ok := tr.mapped(server, bad); ok {
			t.Fatal("invalid response", pos)
		}
	}
}
