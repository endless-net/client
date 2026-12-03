package main

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sys/unix"
)

const selectionPrefix = "@endlessnet-file-"

var errSelection = errors.New("не удалось передать выбранный дескриптор локальной службе")

func selectionPeer(c *net.UnixConn) (*unix.Ucred, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return nil, errSelection
	}
	var cred *unix.Ucred
	var readErr error
	if raw.Control(func(fd uintptr) { cred, readErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) }) != nil || readErr != nil || cred == nil {
		return nil, errSelection
	}
	return cred, nil
}

// Only an already-open descriptor crosses this private local rendezvous. sudo
// receives the terminal streams and never receives file contents through stdin.
func bridgeSelection(args []string, source *os.File) error {
	address := selectionPrefix + uuid.NewString()
	l, err := net.ListenUnix("unixpacket", &net.UnixAddr{Name: address, Net: "unixpacket"})
	if err != nil {
		return errSelection
	}
	defer func() { _ = l.Close() }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd := exec.CommandContext(ctx, "/usr/bin/sudo", append([]string{"--", "/usr/bin/endlessnet", "--selected-file", address}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err = cmd.Start(); err != nil {
		return errSelection
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait(); _ = l.Close() }()
	for {
		c, err := l.AcceptUnix()
		if err != nil {
			return <-done
		}
		peer, e := selectionPeer(c)
		if e != nil || peer.Uid != 0 {
			_ = c.Close()
			continue
		}
		oob := unix.UnixRights(int(source.Fd()))
		n, rights, err := c.WriteMsgUnix([]byte{1}, oob, nil)
		_ = c.Close()
		childErr := <-done
		if err != nil || n != 1 || rights != len(oob) {
			return errSelection
		}
		return childErr
	}
}

func receiveSelection(address string) (*os.File, error) {
	suffix, ok := strings.CutPrefix(address, selectionPrefix)
	id, err := uuid.Parse(suffix)
	if !ok || err != nil || id == uuid.Nil || id.String() != suffix {
		return nil, errSelection
	}
	c, err := net.DialUnix("unixpacket", nil, &net.UnixAddr{Name: address, Net: "unixpacket"})
	if err != nil {
		return nil, errSelection
	}
	defer func() { _ = c.Close() }()
	peer, err := selectionPeer(c)
	if err != nil || peer.Uid == 0 || c.SetReadDeadline(time.Now().Add(2*time.Second)) != nil {
		return nil, errSelection
	}
	buf := make([]byte, 1)
	oob := make([]byte, unix.CmsgSpace(4))
	n, k, flags, _, err := c.ReadMsgUnix(buf, oob)
	if err != nil {
		return nil, errSelection
	}
	messages, err := unix.ParseSocketControlMessage(oob[:k])
	if err != nil {
		return nil, errSelection
	}
	var handles []int
	valid := n == 1 && buf[0] == 1 && flags&(unix.MSG_TRUNC|unix.MSG_CTRUNC) == 0
	for _, m := range messages {
		fds, e := unix.ParseUnixRights(&m)
		if e != nil {
			valid = false
			continue
		}
		handles = append(handles, fds...)
	}
	if !valid || len(handles) != 1 {
		for _, fd := range handles {
			_ = unix.Close(fd)
		}
		return nil, errSelection
	}
	return os.NewFile(uintptr(handles[0]), "selected-source"), nil
}
