package fileexchange

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"
)

type sharedCandidateRequest struct {
	Operation string
	Path      string
	Replace   bool
	Previous  state.FolderObject
	Until     time.Time
}

func inspectLinuxSharedWrite(root *os.File, base, rel string, want state.FolderObject) (bool, error) {
	if !validChangePaths(rel, "") {
		return false, ErrAccess
	}
	anchor, e := reopenLinuxRoot(root, base)
	if e != nil {
		return false, e
	}
	defer func() { _ = anchor.Close() }()
	dir, id, e := changeDirectoryFD(anchor, path.Dir(rel))
	if e != nil {
		return false, e
	}
	defer func() { _ = dir.Close() }()
	if id != want.Parent {
		return false, ErrAccess
	}
	actual, e := changeFileID(dir, path.Base(rel))
	if e != nil || actual != want.Object {
		return false, e
	}
	if want.Previous != "" {
		marker, e := stageName(want.Stash)
		if e != nil {
			return false, e
		}
		stage, e := privateStage(dir, marker)
		if e != nil {
			return false, e
		}
		defer func() { _ = stage.Close() }()
		got, e := changeFileID(stage, "entry")
		if e != nil || got != want.Previous {
			return false, ErrUnconfirmed
		}
		if e = syncChangeDirs(stage, dir); e != nil {
			return false, e
		}
	}
	return true, nil
}

func linuxSharedCandidate(root *os.File, base string, r sharedCandidateRequest) (parent, tmp *os.File, commit func() error, err error) {
	if !validChangePaths(r.Path, "") || !time.Now().Before(r.Until) {
		return nil, nil, nil, ErrAccess
	}
	anchor, e := reopenLinuxRoot(root, base)
	if e != nil {
		return nil, nil, nil, e
	}
	defer func() { _ = anchor.Close() }()
	parentfd, e := unix.Openat2(int(anchor.Fd()), path.Dir(r.Path), &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: beneath})
	if e != nil {
		return nil, nil, nil, ErrAccess
	}
	parent = os.NewFile(uintptr(parentfd), "shared-parent")
	pid, e := linuxObjectID(parent)
	if e != nil {
		_ = parent.Close()
		return nil, nil, nil, e
	}
	var st unix.Stat_t
	name := path.Base(r.Path)
	if r.Replace {
		prev, e := writableLinuxChild(parent, name)
		if e != nil || prev != r.Previous.Object || r.Previous.Parent != pid {
			_ = parent.Close()
			return nil, nil, nil, ErrAccess
		}
	} else if e = unix.Fstatat(parentfd, name, &st, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(e, unix.ENOENT) {
		_ = parent.Close()
		if e == nil {
			return nil, nil, nil, errNameOccupied
		}
		return nil, nil, nil, ErrAccess
	}
	e = withRootRights(anchor, unix.LANDLOCK_ACCESS_FS_WRITE_FILE, func() error {
		fd, e := unix.Openat(parentfd, ".", unix.O_TMPFILE|unix.O_RDWR|unix.O_CLOEXEC, 0600)
		if e != nil {
			return errors.Join(ErrStorage, e)
		}
		tmp = os.NewFile(uintptr(fd), "unpublished-shared-file")
		return nil
	})
	if e != nil {
		_ = parent.Close()
		return nil, nil, nil, e
	}
	commit = func() error {
		if !time.Now().Before(r.Until) {
			return ErrAccess
		}
		current, e := reopenLinuxRoot(root, base)
		if e != nil {
			return e
		}
		defer func() { _ = current.Close() }()
		d, id, e := changeDirectoryFD(current, path.Dir(r.Path))
		if e != nil {
			return e
		}
		defer func() { _ = d.Close() }()
		if id != pid {
			return ErrAccess
		}
		return withRootRights(current, unix.LANDLOCK_ACCESS_FS_WRITE_FILE, func() error {
			if !time.Now().Before(r.Until) {
				return ErrAccess
			}
			if r.Replace {
				return exchangeLinuxFile(d, name, tmp, r.Previous.Object, r.Until)
			}
			from := "/proc/self/fd/" + strconv.Itoa(int(tmp.Fd()))
			return unix.Linkat(unix.AT_FDCWD, from, int(d.Fd()), name, unix.AT_SYMLINK_FOLLOW)
		})
	}
	return parent, tmp, commit, nil
}

func serveSharedCandidate(root *os.File, base string, data []byte, slots chan struct{}, writes *linuxFolderWrites) (*os.File, error) {
	var r sharedCandidateRequest
	if json.Unmarshal(data, &r) != nil || !validID(r.Operation) {
		return nil, ErrProtocol
	}
	// A dead consumer cannot leave a user helper holding anonymous files indefinitely.
	if r.Until.After(time.Now().Add(10 * time.Minute)) {
		r.Until = time.Now().Add(10 * time.Minute)
	}
	select {
	case slots <- struct{}{}:
	default:
		return nil, ErrStorage
	}
	parent, tmp, commit, e := linuxSharedCandidate(root, base, r)
	if e != nil {
		<-slots
		return nil, e
	}
	ends, e := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if e != nil {
		_ = tmp.Close()
		_ = parent.Close()
		<-slots
		return nil, ErrStorage
	}
	socket := os.NewFile(uintptr(ends[0]), "candidate-owner")
	gate, ok := writes.add(r.Operation)
	if !ok {
		_ = socket.Close()
		_ = unix.Close(ends[1])
		_ = tmp.Close()
		_ = parent.Close()
		<-slots
		return nil, ErrAccess
	}
	go func() {
		defer func() { _ = tmp.Close(); _ = parent.Close(); _ = socket.Close(); <-slots }()
		defer writes.remove(r.Operation, gate)
		_ = serveLinuxCandidate(socket, parent, tmp, r.Path, r.Until, func() error { return gate.apply(commit) })
	}()
	return os.NewFile(uintptr(ends[1]), "candidate-consumer"), nil
}

func requestSharedCandidate(ctx context.Context, c *net.UnixConn, op, rel string, replace bool) (*Destination, error) {
	if !validID(op) || !validChangePaths(rel, "") || ctx.Err() != nil {
		return nil, ErrAccess
	}
	until, ok := ctx.Deadline()
	if !ok {
		until = time.Now().Add(10 * time.Minute)
	}
	var id [16]byte
	if _, e := rand.Read(id[:]); e != nil {
		return nil, ErrStorage
	}
	r := sharedCandidateRequest{Operation: op, Path: rel, Replace: replace, Until: until}
	if replace {
		query, e := json.Marshal(linuxChangeRequest{From: rel})
		if e != nil {
			return nil, e
		}
		reply, e := queryLinuxDirectory(c, ctx, folderWriteTarget, query)
		if e != nil {
			return nil, e
		}
		var result linuxChangeResult
		if json.Unmarshal(reply, &result) != nil || result.Object.Object == "" || result.Object.Parent == "" {
			return nil, ErrProtocol
		}
		r.Previous = result.Object
	}
	data, e := json.Marshal(r)
	if e != nil {
		return nil, e
	}
	msg := append(append(id[:], folderPrepare), data...)
	if c.SetDeadline(minDeadline(until, time.Now().Add(30*time.Second))) != nil {
		return nil, ErrStorage
	}
	if n, e := c.Write(msg); e != nil || n != len(msg) {
		return nil, ErrStorage
	}
	for ctx.Err() == nil {
		var reply [17]byte
		ancillary := make([]byte, unix.CmsgSpace(4))
		n, k, flags, _, e := c.ReadMsgUnix(reply[:], ancillary)
		if e != nil {
			return nil, ErrStorage
		}
		var handles []*os.File
		msgs, e := unix.ParseSocketControlMessage(ancillary[:k])
		if e != nil {
			return nil, ErrStorage
		}
		for _, message := range msgs {
			fds, e := unix.ParseUnixRights(&message)
			if e != nil {
				continue
			}
			for _, fd := range fds {
				unix.CloseOnExec(fd)
				handles = append(handles, os.NewFile(uintptr(fd), "bound-candidate"))
			}
		}
		match := n == len(reply) && bytes.Equal(reply[:16], id[:])
		if !match || reply[16] != 1 || len(handles) != 1 || flags&(unix.MSG_TRUNC|unix.MSG_CTRUNC) != 0 {
			for _, f := range handles {
				_ = f.Close()
			}
			if !match {
				continue
			}
			if reply[16] == 6 {
				return nil, errNameOccupied
			}
			return nil, ErrAccess
		}
		socket, e := packetSocket(handles[0])
		_ = handles[0].Close()
		if e != nil {
			return nil, e
		}
		dest, e := linuxDestinationSocket(ctx, rel, socket)
		if e == nil && r.Replace {
			if dest.ParentID != r.Previous.Parent {
				dest.Close()
				return nil, ErrAccess
			}
			dest.PreviousID = r.Previous.Object
			dest.Stash = replaceStash(dest.CandidateID)
		}
		return dest, e
	}
	return nil, ctx.Err()
}
func minDeadline(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
