package androidvpn

import (
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

const bridgeTimeout = 5 * time.Second

var errBridge = errors.New("Android VPN descriptor bridge failed")

type Bridge struct {
	conn *net.UnixConn
	mu   sync.Mutex
}

// Prepare the listener in the app-private directory before asking Android to
// establish the TUN. Closing the bridge tears down the service's TUN duplicate.
func Accept(listener *net.UnixListener) (*Bridge, *os.File, error) {
	if err := listener.SetDeadline(time.Now().Add(bridgeTimeout)); err != nil {
		return nil, nil, err
	}
	conn, err := listener.AcceptUnix()
	if err != nil {
		return nil, nil, err
	}
	tunnel, err := receiveTunnel(conn)
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	return &Bridge{conn: conn}, tunnel, nil
}

func receiveTunnel(conn *net.UnixConn) (*os.File, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return nil, err
	}
	var credentials *unix.Ucred
	var credentialErr error
	if err := raw.Control(func(fd uintptr) {
		credentials, credentialErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return nil, err
	}
	if credentialErr != nil || credentials == nil || credentials.Uid != uint32(os.Getuid()) {
		return nil, errBridge
	}
	if err := conn.SetReadDeadline(time.Now().Add(bridgeTimeout)); err != nil {
		return nil, err
	}
	var command [1]byte
	ancillary := make([]byte, unix.CmsgSpace(4*16))
	n, size, flags, _, err := conn.ReadMsgUnix(command[:], ancillary)
	if err != nil {
		return nil, err
	}
	messages, err := unix.ParseSocketControlMessage(ancillary[:size])
	if err != nil {
		return nil, err
	}
	var descriptors []int
	for _, message := range messages {
		fds, parseErr := unix.ParseUnixRights(&message)
		if parseErr == nil {
			descriptors = append(descriptors, fds...)
		}
	}
	if n != 1 || command[0] != 1 || flags&unix.MSG_CTRUNC != 0 || len(messages) != 1 || len(descriptors) != 1 {
		for _, fd := range descriptors {
			_ = unix.Close(fd)
		}
		return nil, errBridge
	}
	unix.CloseOnExec(descriptors[0])
	if err := unix.SetNonblock(descriptors[0], true); err != nil {
		_ = unix.Close(descriptors[0])
		return nil, err
	}
	tunnel := os.NewFile(uintptr(descriptors[0]), "endlessnet-android-tun")
	var status unix.Stat_t
	if err := unix.Fstat(descriptors[0], &status); err != nil || status.Mode&unix.S_IFMT != unix.S_IFCHR {
		_ = tunnel.Close()
		return nil, errBridge
	}
	return tunnel, nil
}

// Protect must be called before the first connect or send on the transport socket.
func (b *Bridge) Protect(fd int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.conn.SetDeadline(time.Now().Add(bridgeTimeout)); err != nil {
		return err
	}
	n, _, err := b.conn.WriteMsgUnix([]byte{2}, unix.UnixRights(fd), nil)
	if err != nil {
		return err
	}
	if n != 1 {
		return io.ErrShortWrite
	}
	var result [1]byte
	if _, err := io.ReadFull(b.conn, result[:]); err != nil {
		return err
	}
	if result[0] != 1 {
		return errBridge
	}
	return nil
}

func (b *Bridge) Close() error {
	return b.conn.Close()
}
