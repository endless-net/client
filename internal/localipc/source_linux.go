//go:build linux

package localipc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"syscall"

	"golang.org/x/net/http2"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc/peer"
)

type sourceWriteConn struct {
	*net.UnixConn
	source *os.File
	mu     sync.Mutex
}

func (c *sourceWriteConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.source == nil || len(p) == 0 {
		return c.UnixConn.Write(p)
	}
	oob := unix.UnixRights(int(c.source.Fd()))
	n, sent, err := c.WriteMsgUnix(p, oob, nil)
	if err == nil && (sent != len(oob) || n <= 0) {
		err = ErrSocketAccess
	}
	if n > 0 {
		c.source = nil
	}
	return n, err
}

type sourceReadConn struct {
	net.Conn
	prefix   *bytes.Reader
	mu       sync.Mutex
	selected *os.File
}

func (c *sourceReadConn) Read(b []byte) (int, error) {
	if c.prefix.Len() != 0 {
		return c.prefix.Read(b)
	}
	return c.Conn.Read(b)
}
func (c *sourceReadConn) Close() error {
	c.mu.Lock()
	if c.selected != nil {
		_ = c.selected.Close()
		c.selected = nil
	}
	c.mu.Unlock()
	return c.Conn.Close()
}

func (c *sourceReadConn) copyFile() (*os.File, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.selected == nil {
		return nil, ErrSocketAccess
	}
	fd, err := unix.FcntlInt(c.selected.Fd(), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return nil, ErrSocketAccess
	}
	return os.NewFile(uintptr(fd), "selected-source"), nil
}

// receiveSelection reads only the standard HTTP/2 preface. Ancillary rights
// add no protocol bytes. Descriptors received by the kernel are noninheritable.
func receiveSelection(c net.Conn) (*sourceReadConn, error) {
	raw, err := c.(syscall.Conn).SyscallConn()
	if err != nil {
		return nil, err
	}
	buf := make([]byte, len(http2.ClientPreface))
	oob := make([]byte, unix.CmsgSpace(4))
	var n, control, flags int
	var readErr error
	err = raw.Read(func(fd uintptr) bool {
		for {
			n, control, flags, _, readErr = unix.Recvmsg(int(fd), buf, oob, unix.MSG_CMSG_CLOEXEC)
			if errors.Is(readErr, unix.EINTR) {
				continue
			}
			return !errors.Is(readErr, unix.EAGAIN)
		}
	})
	if err != nil || readErr != nil || n <= 0 {
		return nil, ErrSocketAccess
	}
	msgs, err := unix.ParseSocketControlMessage(oob[:control])
	if err != nil {
		return nil, ErrSocketAccess
	}
	var handles []int
	bad := flags&unix.MSG_CTRUNC != 0
	for _, msg := range msgs {
		fds, e := unix.ParseUnixRights(&msg)
		if e != nil {
			bad = true
			continue
		}
		handles = append(handles, fds...)
	}
	if bad || len(handles) > 1 {
		for _, fd := range handles {
			_ = unix.Close(fd)
		}
		return nil, ErrSocketAccess
	}
	var selected *os.File
	if len(handles) == 1 {
		selected = os.NewFile(uintptr(handles[0]), "owner-selected-source")
	}
	if _, err = io.ReadFull(c, buf[n:]); err != nil || string(buf) != http2.ClientPreface {
		if selected != nil {
			_ = selected.Close()
		}
		return nil, ErrSocketAccess
	}
	return &sourceReadConn{Conn: c, prefix: bytes.NewReader(buf), selected: selected}, nil
}

// SelectedLinuxFile duplicates only the caller-opened descriptor attached to
// this verified IPC connection. The privileged service never opens its path.
func SelectedLinuxFile(ctx context.Context, owner Principal) (*os.File, error) {
	p, ok := peer.FromContext(ctx)
	if !ok || ctx.Err() != nil {
		return nil, ErrSocketAccess
	}
	info, ok := p.AuthInfo.(AuthInfo)
	if !ok || info.principal != owner || owner.SID != "uid:0" || info.selectedSource == nil {
		return nil, ErrSocketAccess
	}
	return info.selectedSource()
}
