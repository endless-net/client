//go:build linux && !android

package app

import (
	"encoding/binary"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestNetworkMessagesAndReaderShutdown(t *testing.T) {
	msg := make([]byte, unix.NLMSG_HDRLEN+4)
	binary.NativeEndian.PutUint32(msg, uint32(len(msg)))
	for _, kind := range []uint16{unix.RTM_NEWLINK, unix.RTM_DELADDR, unix.RTM_NEWROUTE, unix.RTM_DELRULE, unix.NFNL_SUBSYS_NFTABLES<<8 | unix.NFT_MSG_DELTABLE, unix.NLMSG_OVERRUN} {
		binary.NativeEndian.PutUint16(msg[4:], kind)
		msg[unix.NLMSG_HDRLEN] = unix.NFPROTO_INET
		if change, lost := networkMessage(msg); !change || lost != (kind == unix.NLMSG_OVERRUN) {
			t.Fatal(kind, change, lost)
		}
	}
	if _, lost := networkMessage(msg[:3]); !lost {
		t.Fatal("missed truncated message")
	}
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_DGRAM|unix.SOCK_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unix.Close(pair[1]) }()
	events := newNetworkEvents()
	stop, err := readNetwork(events, pair[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = unix.Write(pair[1], msg); err != nil {
		t.Fatal(err)
	}
	select {
	case <-events.wake:
	case <-time.After(time.Second):
		t.Fatal("reader missed notification")
	}
	done := make(chan error, 1)
	go func() { done <- stop() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked reader survived shutdown")
	}
}

func TestNetworkDetectsGatewayChangeEvenWithOnLinkProbe(t *testing.T) {
	a := `{"dev":"eth0","gateway":"192.0.2.1","metric":10}`
	b := `{"dev":"eth0","gateway":"192.0.2.3","metric":10}`
	c := `{"dev":"eth1","gateway":"192.0.2.5","metric":50}`
	snapshot := func(x, y string) string {
		t.Helper()
		v, err := defaultRoutes([]byte("[" + x + "," + y + "]"))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if snapshot(a, c) != snapshot(c, a) || snapshot(a, c) == snapshot(b, c) {
		t.Fatal("unstable or incomplete default route identity")
	}
}
