package connectivity

import (
	"net"
	"net/netip"
	"testing"
)

type overlayAddresses struct {
	net.Conn
	local, remote net.Addr
}

func (c overlayAddresses) LocalAddr() net.Addr  { return c.local }
func (c overlayAddresses) RemoteAddr() net.Addr { return c.remote }

func TestRemoteAccessSocketMatchesAppliedPair(t *testing.T) {
	path := RemotePeerPath{Node: "target", Local: netip.MustParseAddr("100.70.0.1"), Remote: netip.MustParseAddr("100.70.0.2")}
	tcp := func(ip string) net.Addr { return &net.TCPAddr{IP: net.ParseIP(ip), Port: 12345} }
	for _, tc := range []struct {
		name          string
		local, remote net.Addr
		want          bool
	}{
		{"assigned", tcp("100.70.0.1"), tcp("100.70.0.2"), true},
		{"reversed", tcp("100.70.0.2"), tcp("100.70.0.1"), false},
		{"another-target", tcp("100.70.0.1"), tcp("100.70.0.3"), false},
		{"wildcard", tcp("0.0.0.0"), tcp("100.70.0.2"), false},
		{"underlay", tcp("192.0.2.1"), tcp("192.0.2.2"), false},
		{"udp", &net.UDPAddr{IP: net.ParseIP("100.70.0.1")}, tcp("100.70.0.2"), false},
		{"unknown", nil, tcp("100.70.0.2"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := path.Matches(overlayAddresses{local: tc.local, remote: tc.remote}); got != tc.want {
				t.Fatal("unexpected socket assignment", got)
			}
		})
	}
}
