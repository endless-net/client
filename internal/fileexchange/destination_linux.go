//go:build linux

package fileexchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"
)

// The unprivileged CLI selects both the parent and an unnamed candidate on its
// filesystem. Only that same helper can link the result at the selected name.
func LinuxCandidate(path string) (parent, candidate *os.File, err error) {
	if os.Geteuid() == 0 || !filepath.IsAbs(path) || filepath.Clean(path) != path || !ValidName(filepath.Base(path)) {
		return nil, nil, ErrAccess
	}
	fd, e := unix.Openat2(unix.AT_FDCWD, filepath.Dir(path), &unix.OpenHow{Flags: unix.O_DIRECTORY | unix.O_RDONLY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS})
	if e != nil {
		return nil, nil, ErrAccess
	}
	parent = os.NewFile(uintptr(fd), "selected-parent")
	var st unix.Stat_t
	if e = unix.Fstatat(fd, filepath.Base(path), &st, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(e, unix.ENOENT) {
		_ = parent.Close()
		return nil, nil, ErrAccess
	}
	tmp, e := unix.Openat(fd, ".", unix.O_TMPFILE|unix.O_RDWR|unix.O_CLOEXEC, 0600)
	if e != nil {
		_ = parent.Close()
		return nil, nil, ErrStorage
	}
	return parent, os.NewFile(uintptr(tmp), "unpublished-copy"), nil
}

func linuxObjectID(f *os.File) (string, error) {
	var meta unix.Statx_t
	if unix.Statx(int(f.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_INO|unix.STATX_BTIME, &meta) != nil || meta.Mask&(unix.STATX_INO|unix.STATX_BTIME) != unix.STATX_INO|unix.STATX_BTIME {
		return "", ErrStorage
	}
	return fmt.Sprintf("%x:%x:%x:%d:%d", meta.Dev_major, meta.Dev_minor, meta.Ino, meta.Btime.Sec, meta.Btime.Nsec), nil
}

func packetSocket(f *os.File) (*net.UnixConn, error) {
	conn, err := net.FileConn(f)
	if err != nil {
		return nil, ErrAccess
	}
	c, ok := conn.(*net.UnixConn)
	if !ok || c.LocalAddr().Network() != "unixpacket" {
		_ = conn.Close()
		return nil, ErrAccess
	}
	return c, nil
}

// ServeLinuxCandidate runs exclusively in the selecting user's process. No
// message contains another path or grants a general filesystem operation.
func ServeLinuxCandidate(socket, parent, temp *os.File, path string) error {
	if os.Geteuid() == 0 || !filepath.IsAbs(path) || !ValidName(filepath.Base(path)) {
		return ErrAccess
	}
	return serveLinuxCandidate(socket, parent, temp, path, time.Time{}, func() error {
		from := "/proc/self/fd/" + strconv.Itoa(int(temp.Fd()))
		return unix.Linkat(unix.AT_FDCWD, from, int(parent.Fd()), filepath.Base(path), unix.AT_SYMLINK_FOLLOW)
	})
}

func serveLinuxCandidate(socket, parent, temp *os.File, path string, until time.Time, commit func() error) error {
	c, err := packetSocket(socket)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if !until.IsZero() && c.SetDeadline(until) != nil {
		return ErrStorage
	}
	hash := sha256.Sum256([]byte(path))
	rights := unix.UnixRights(int(parent.Fd()), int(temp.Fd()))
	n, k, err := c.WriteMsgUnix(hash[:], rights, nil)
	if err != nil || n != len(hash) || k != len(rights) {
		return ErrStorage
	}
	var command [2]byte
	n, err = c.Read(command[:])
	if err != nil || n != 1 || command[0] != 1 {
		return ErrAccess
	}
	if !until.IsZero() && !time.Now().Before(until) {
		return ErrAccess
	}
	err = commit()
	if errors.Is(err, unix.EEXIST) {
		_, _ = c.Write([]byte{2})
		return errNameOccupied
	}
	if err != nil && !errors.Is(err, ErrUnconfirmed) {
		_, _ = c.Write([]byte{3})
		return err
	}
	if err != nil || parent.Sync() != nil {
		return ErrStorage
	}
	n, err = c.Write([]byte{1})
	if err != nil || n != 1 {
		return ErrStorage
	}
	return nil
}

func packetRights(c *net.UnixConn, path string, count int) ([]*os.File, error) {
	data := make([]byte, sha256.Size)
	control := make([]byte, unix.CmsgSpace(8))
	n, k, flags, _, err := c.ReadMsgUnix(data, control)
	if err != nil {
		return nil, ErrStorage
	}
	msgs, err := unix.ParseSocketControlMessage(control[:k])
	if err != nil {
		return nil, ErrAccess
	}
	hash := sha256.Sum256([]byte(path))
	ok := n == len(hash) && bytes.Equal(data, hash[:]) && flags&(unix.MSG_CTRUNC|unix.MSG_TRUNC) == 0
	var handles []*os.File
	for _, msg := range msgs {
		fds, e := unix.ParseUnixRights(&msg)
		if e != nil {
			ok = false
			continue
		}
		for _, fd := range fds {
			handles = append(handles, os.NewFile(uintptr(fd), "selected-object"))
		}
	}
	if !ok || len(handles) != count {
		for _, f := range handles {
			_ = f.Close()
		}
		return nil, ErrAccess
	}
	return handles, nil
}

func OpenLinuxDestination(ctx context.Context, owner localipc.Principal, path string) (*Destination, error) {
	socket, err := localipc.SelectedLinuxFile(ctx, owner)
	if err != nil {
		return nil, ErrAccess
	}
	c, err := packetSocket(socket)
	_ = socket.Close()
	if err != nil {
		return nil, err
	}
	return linuxDestinationSocket(ctx, path, c)
}
func linuxDestinationSocket(ctx context.Context, path string, c *net.UnixConn) (*Destination, error) {
	succeeded := false
	defer func() {
		if !succeeded {
			_ = c.Close()
		}
	}()
	raw, err := c.SyscallConn()
	if err != nil {
		return nil, ErrAccess
	}
	var cred *unix.Ucred
	if raw.Control(func(fd uintptr) { cred, _ = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) }) != nil || cred == nil || cred.Uid == 0 {
		return nil, ErrAccess
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(30 * time.Second)
	}
	if c.SetDeadline(deadline) != nil {
		return nil, ErrStorage
	}
	handles, err := packetRights(c, path, 2)
	if err != nil {
		return nil, err
	}
	parent, tmp := handles[0], handles[1]
	defer func() {
		if !succeeded {
			_ = parent.Close()
			_ = tmp.Close()
		}
	}()
	var dir, file unix.Stat_t
	flags, err := unix.FcntlInt(tmp.Fd(), unix.F_GETFL, 0)
	if err != nil || flags&unix.O_TMPFILE != unix.O_TMPFILE || flags&unix.O_ACCMODE != unix.O_RDWR || unix.Fstat(int(parent.Fd()), &dir) != nil || dir.Mode&unix.S_IFMT != unix.S_IFDIR ||
		unix.Fstat(int(tmp.Fd()), &file) != nil || file.Mode&unix.S_IFMT != unix.S_IFREG || file.Nlink != 0 || file.Size != 0 || file.Uid != cred.Uid || file.Dev != dir.Dev {
		return nil, ErrAccess
	}
	pid, err := linuxObjectID(parent)
	if err != nil {
		return nil, err
	}
	cid, err := linuxObjectID(tmp)
	if err != nil {
		return nil, err
	}
	succeeded = true
	return &Destination{ParentID: pid, CandidateID: cid, File: tmp, Close: func() { _ = c.Close(); _ = tmp.Close(); _ = parent.Close() }, Commit: func(ctx context.Context) error {
		until, ok := ctx.Deadline()
		if !ok {
			until = time.Now().Add(30 * time.Second)
		}
		if ctx.Err() != nil || c.SetDeadline(until) != nil {
			return ErrAccess
		}
		if n, err := c.Write([]byte{1}); err != nil || n != 1 {
			return ErrStorage
		}
		var ack [2]byte
		n, err := c.Read(ack[:])
		if err == nil && n == 1 && ack[0] == 3 {
			return ErrAccess
		}
		if err == nil && n == 1 && ack[0] == 2 {
			return errNameOccupied
		}
		if err != nil || n != 1 || ack[0] != 1 {
			return ErrUnconfirmed
		}
		if e := checkLinuxLink(parent, filepath.Base(path), cid); e != nil {
			return ErrUnconfirmed
		}
		return nil
	}}, nil
}

func checkLinuxLink(dir *os.File, name, candidateID string) error {
	fd, err := unix.Openat2(int(dir.Fd()), name, &unix.OpenHow{Flags: unix.O_PATH | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_BENEATH})
	if err != nil {
		return ErrStorage
	}
	final := os.NewFile(uintptr(fd), "published-object")
	defer func() { _ = final.Close() }()
	id, err := linuxObjectID(final)
	if err != nil || id != candidateID || dir.Sync() != nil {
		return ErrStorage
	}
	return nil
}

// Recovery uses metadata-only handles and the protected identities captured
// before publication. It neither reads bytes nor reopens a grant for data.
func RecoverLinuxDestination(r state.FileReceipt) (bool, error) {
	open := func(dir int, name string, flags uint64) (*os.File, error) {
		fd, err := unix.Openat2(dir, name, &unix.OpenHow{Flags: unix.O_PATH | unix.O_CLOEXEC | flags, Resolve: unix.RESOLVE_NO_SYMLINKS})
		if err != nil {
			return nil, ErrStorage
		}
		return os.NewFile(uintptr(fd), "receipt-object"), nil
	}
	dir, err := open(unix.AT_FDCWD, filepath.Dir(r.Destination), unix.O_DIRECTORY)
	if err != nil {
		return false, err
	}
	defer func() { _ = dir.Close() }()
	id, err := linuxObjectID(dir)
	if err != nil || id != r.DestinationParent {
		return false, ErrAccess
	}
	f, err := open(int(dir.Fd()), filepath.Base(r.Destination), 0)
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	id, err = linuxObjectID(f)
	return id == r.Publication, err
}
