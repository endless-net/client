package dataplane

import (
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

func TestLinuxProxyBuffersRespectHostLimits(t *testing.T) {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	raw, err := c.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	read := func(opt int) int {
		var size int
		var e error
		if err := raw.Control(func(fd uintptr) { size, e = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, opt) }); err != nil || e != nil {
			t.Fatal(err, e)
		}
		return size
	}
	if err = c.SetReadBuffer(4096); err != nil {
		t.Fatal(err)
	}
	if err = c.SetWriteBuffer(4096); err != nil {
		t.Fatal(err)
	}
	r, w := read(unix.SO_RCVBUF), read(unix.SO_SNDBUF)
	growProxyBuffers(c)
	if read(unix.SO_RCVBUF) <= r || read(unix.SO_SNDBUF) <= w {
		t.Fatal("proxy buffers did not grow")
	}
}
