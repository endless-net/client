package fileexchange

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/endless-net/client/internal/state"

	files "github.com/endless-net/client/api/client/files/v1"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"golang.org/x/sys/unix"
	"google.golang.org/protobuf/proto"
)

const folderPacketMax = ChunkSize + 1024
const (
	folderList byte = 1
	folderRead byte = 2
)

const (
	folderChange      byte = 3
	folderRecover     byte = 4
	folderPrepare     byte = 5
	folderInspect     byte = 6
	folderWriteTarget byte = 7
	folderDrain       byte = 8
	folderDiscard     byte = 9
)

type linuxChangeRequest struct {
	From, To string
	Expected *state.FolderObject
	Until    time.Time
	Cleanup  bool
}
type linuxChangeResult struct {
	Object           state.FolderObject
	Completed, Known bool
}

func listLinuxDirectory(ctx context.Context, root *os.File, path, rel, after string, limit int) ([]*ipc.SharedFolderEntry, error) {
	// Reopen the original path as the selector on each request. Neither
	// a moved root nor a change to an ancestor's search permission is ignored.
	reopened, err := reopenLinuxRoot(root, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = reopened.Close() }()
	fd := int(reopened.Fd())
	const resolve = unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV
	dirfd, err := openExchangeAt(fd, rel, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: resolve})
	if err != nil {
		return nil, ErrAccess
	}
	dir := os.NewFile(uintptr(dirfd), "shared-directory")
	defer func() { _ = dir.Close() }()
	entries, err := collectChildren(ctx, dir, after, limit, func(name string) (*ipc.SharedFolderEntry, error) {
		child, e := openExchangeAt(fd, rel+"/"+name, &unix.OpenHow{Flags: unix.O_PATH | unix.O_CLOEXEC, Resolve: resolve})
		if e != nil {
			return nil, nil
		}
		defer func() { _ = unix.Close(child) }()
		var stat unix.Stat_t
		if unix.Fstat(child, &stat) != nil {
			return nil, ErrStorage
		}
		switch stat.Mode & unix.S_IFMT {
		case unix.S_IFDIR:
			return &ipc.SharedFolderEntry{Name: name, Directory: true}, nil
		case unix.S_IFREG:
			if stat.Nlink == 1 && stat.Size >= 0 {
				return &ipc.SharedFolderEntry{Name: name, SizeBytes: uint64(stat.Size)}, nil
			}
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	confirm, e := openExchangeAt(fd, rel, &unix.OpenHow{Flags: unix.O_PATH | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: resolve})
	if e != nil {
		return nil, ErrAccess
	}
	recheck := os.NewFile(uintptr(confirm), "confirmed-directory")
	defer func() { _ = recheck.Close() }()
	dirID, e := linuxObjectID(dir)
	current, e2 := linuxObjectID(recheck)
	if e != nil || e2 != nil || dirID != current {
		return nil, ErrAccess
	}
	return entries, ctx.Err()
}

// ServeLinuxDirectory is the unprivileged selecting user's helper. The
// helper serves only checked entries and regular files in this root. Closing
// the service socket ends the helper.
func ServeLinuxDirectory(socket, root *os.File, path string) error {
	if os.Geteuid() == 0 {
		return ErrAccess
	}
	if _, err := selectedDirectoryID(root, path); err != nil {
		return err
	}
	c, err := packetSocket(socket)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	hash := sha256.Sum256([]byte(path))
	rights := unix.UnixRights(int(root.Fd()))
	if n, k, e := c.WriteMsgUnix(hash[:], rights, nil); e != nil || n != len(hash) || k != len(rights) {
		return ErrStorage
	}
	writes := new(linuxFolderWrites)
	defer writes.drain("")
	slots := make(chan struct{}, 16)
	buf := make([]byte, folderPacketMax+1)
	for {
		n, e := c.Read(buf)
		if e != nil || n == 0 {
			return nil
		}
		if n <= 16 || n > folderPacketMax {
			return ErrProtocol
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		var payload []byte
		var candidate *os.File
		switch buf[16] {
		case folderPrepare:
			candidate, e = serveSharedCandidate(root, path, buf[17:n], slots, writes)
		case folderDrain:
			op := string(buf[17:n])
			if op != "" && !validID(op) {
				e = ErrProtocol
			} else {
				writes.drain(op)
			}
		default:
			payload, e = linuxDirectoryCall(ctx, root, path, buf[16], buf[17:n])
		}
		cancel()
		reply := append(bytes.Clone(buf[:16]), byte(0))
		switch {
		case e == nil:
			reply[16] = 1
			reply = append(reply, payload...)
		case errors.Is(e, ErrUnconfirmed):
			reply[16] = 5
		case errors.Is(e, errNameOccupied):
			reply[16] = 6
		case errors.Is(e, ErrSize):
			reply[16] = 2
		case errors.Is(e, ErrIntegrity):
			reply[16] = 3
		case errors.Is(e, ErrStorage):
			reply[16] = 4
		}
		if candidate != nil {
			_, _, e = c.WriteMsgUnix(reply, unix.UnixRights(int(candidate.Fd())), nil)
			_ = candidate.Close()
			if e != nil {
				return e
			}
			continue
		}
		if n, e = c.Write(reply); e != nil || n != len(reply) {
			return nil
		}
	}
}

func linuxDirectoryCall(ctx context.Context, root *os.File, path string, method byte, data []byte) ([]byte, error) {
	switch method {
	case folderList:
		msg := new(files.BrowseFolderRequest)
		if proto.Unmarshal(data, msg) != nil || msg.PageSize == 0 || msg.PageSize > 101 {
			return nil, ErrProtocol
		}
		rel, e := relative(msg.Directory, true)
		if e != nil {
			return nil, e
		}
		entries, e := listLinuxDirectory(ctx, root, path, rel, msg.PageToken, int(msg.PageSize))
		if e != nil {
			return nil, e
		}
		return proto.Marshal(&files.BrowseFolderResponse{Entries: entries})
	case folderRead:
		if len(data) < 13 || len(data) > 12+4095 {
			return nil, ErrProtocol
		}
		part, e := readLinuxDirectoryPart(ctx, root, path, string(data[12:]), binary.BigEndian.Uint64(data[:8]), binary.BigEndian.Uint32(data[8:12]))
		if e != nil {
			return nil, e
		}
		return encodePart(part), nil
	case folderDiscard:
		var m linuxChangeRequest
		if json.Unmarshal(data, &m) != nil || m.Expected == nil || !validChangePaths(m.From, "") {
			return nil, ErrProtocol
		}
		dropped, e := discardLinuxSharedWrite(root, path, m.From, *m.Expected)
		if e != nil {
			return nil, e
		}
		return json.Marshal(linuxChangeResult{Known: dropped})
	case folderWriteTarget:
		var m linuxChangeRequest
		if json.Unmarshal(data, &m) != nil || !validChangePaths(m.From, "") {
			return nil, ErrProtocol
		}
		obj, e := linuxWriteTarget(root, path, m.From)
		if e != nil {
			return nil, e
		}
		return json.Marshal(linuxChangeResult{Object: obj})
	case folderInspect:
		var m linuxChangeRequest
		if json.Unmarshal(data, &m) != nil || m.Expected == nil || !validChangePaths(m.From, "") {
			return nil, ErrProtocol
		}
		found, e := inspectLinuxSharedWrite(root, path, m.From, *m.Expected)
		if e != nil {
			return nil, e
		}
		return json.Marshal(linuxChangeResult{Completed: found, Known: found})
	case folderChange, folderRecover:
		var m linuxChangeRequest
		if json.Unmarshal(data, &m) != nil || !validChangePaths(m.From, m.To) || !time.Now().Before(m.Until) {
			return nil, ErrAccess
		}
		ctx, stop := context.WithDeadline(ctx, m.Until)
		defer stop()
		var response linuxChangeResult
		var e error
		if method == folderChange {
			response.Object, e = changeLinuxDirectory(ctx, root, path, m.From, m.To, m.Expected)
		} else if m.Expected != nil {
			response.Completed, response.Known, e = recoverLinuxChange(root, path, m.From, m.To, *m.Expected, m.Cleanup)
		} else {
			return nil, ErrProtocol
		}
		if e != nil {
			return nil, e
		}
		return json.Marshal(response)
	default:
		return nil, ErrProtocol
	}
}

func queryLinuxDirectory(c *net.UnixConn, ctx context.Context, method byte, body []byte) ([]byte, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, ErrStorage
	}
	data := append(append(id[:], method), body...)
	until := time.Now().Add(30 * time.Second)
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(until) {
		until = deadline
	}
	if c.SetDeadline(until) != nil {
		return nil, ErrStorage
	}
	changing := method == folderChange || method == folderRecover
	stopped := make(chan struct{})
	stop := func() bool { return true }
	if !changing {
		stop = context.AfterFunc(ctx, func() { defer close(stopped); _ = c.SetDeadline(time.Now()) })
	}
	defer func() {
		if !stop() {
			<-stopped
		}
	}()
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if n, e := c.Write(data); e != nil || n != len(data) {
		return nil, ErrStorage
	}
	buf := make([]byte, folderPacketMax+1)
	if changing {
		// The helper enforces the operation deadline. Keep the stream tracked
		// until it replies, even when a revoke cancels the network request.
		if c.SetReadDeadline(time.Now().Add(35*time.Second)) != nil {
			return nil, ErrUnconfirmed
		}
	}
	for changing || ctx.Err() == nil {
		n, e := c.Read(buf)
		if e != nil || n < 17 || n > folderPacketMax {
			if changing {
				return nil, ErrUnconfirmed
			}
			return nil, ErrStorage
		}
		if !bytes.Equal(id[:], buf[:16]) {
			continue
		} // late reply to a cancelled page
		switch buf[16] {
		case 1:
			return buf[17:n], nil
		case 2:
			return nil, ErrSize
		case 3:
			return nil, ErrIntegrity
		case 5:
			return nil, ErrUnconfirmed
		case 6:
			return nil, errNameOccupied
		case 4:
			return nil, ErrStorage
		default:
			return nil, ErrAccess
		}
	}
	return nil, ctx.Err()
}

func readLinuxPage(c *net.UnixConn, ctx context.Context, path, after string, limit int) ([]*ipc.SharedFolderEntry, error) {
	dir := new(ipc.SharedFolderPath)
	if path != "." {
		dir.Components = strings.Split(path, "/")
	}
	if !ValidDirectory(dir) || limit < 1 || limit > 101 || after != "" && !ValidName(after) {
		return nil, ErrProtocol
	}
	data, e := proto.Marshal(&files.BrowseFolderRequest{Directory: dir, PageSize: uint32(limit), PageToken: after})
	if e != nil {
		return nil, ErrProtocol
	}
	data, e = queryLinuxDirectory(c, ctx, folderList, data)
	if e != nil {
		return nil, e
	}
	reply := new(files.BrowseFolderResponse)
	if proto.Unmarshal(data, reply) != nil || len(reply.Entries) > limit {
		return nil, ErrProtocol
	}
	return reply.Entries, nil
}

func queryLinuxPart(c *net.UnixConn, ctx context.Context, rel string, offset uint64, length uint32) (ReadPart, error) {
	if len(rel) > 4095 || length > ChunkSize {
		return ReadPart{}, ErrProtocol
	}
	data := make([]byte, 12, 12+len(rel))
	binary.BigEndian.PutUint64(data, offset)
	binary.BigEndian.PutUint32(data[8:], length)
	raw, e := queryLinuxDirectory(c, ctx, folderRead, append(data, rel...))
	if e != nil {
		return ReadPart{}, e
	}
	if len(raw) < 40 || len(raw) > 40+int(length) {
		return ReadPart{}, ErrProtocol
	}
	return ReadPart{Version: [32]byte(raw[:32]), Size: binary.BigEndian.Uint64(raw[32:40]), Data: raw[40:]}, nil
}

func OpenLinuxSharedRoot(ctx context.Context, owner localipc.Principal, path string) (*Directory, error) {
	socket, err := localipc.SelectedLinuxFile(ctx, owner)
	if err != nil {
		return nil, ErrAccess
	}
	c, err := packetSocket(socket)
	_ = socket.Close()
	if err != nil {
		return nil, err
	}
	return openLinuxDirectorySocket(ctx, c, path, "")
}

// The peer is authenticated before disclosing the saved path on recovery.
func openLinuxDirectorySocket(ctx context.Context, c *net.UnixConn, path, expectedOwner string) (*Directory, error) {
	ok := false
	defer func() {
		if !ok {
			_ = c.Close()
		}
	}()
	raw, err := c.SyscallConn()
	if err != nil {
		return nil, ErrAccess
	}
	owner, err := directorySocketOwner(c)
	if err != nil || owner == "0" || expectedOwner != "" && owner != expectedOwner {
		return nil, ErrAccess
	}
	deadline := time.Now().Add(5 * time.Second)
	if at, found := ctx.Deadline(); found && at.Before(deadline) {
		deadline = at
	}
	if c.SetDeadline(deadline) != nil {
		return nil, ErrStorage
	}
	if expectedOwner != "" {
		if n, e := c.Write([]byte(path)); e != nil || n != len(path) {
			return nil, ErrAccess
		}
	}
	handles, err := packetRights(c, path, 1)
	if err != nil {
		return nil, err
	}
	id, err := selectedDirectoryID(handles[0], path)
	_ = handles[0].Close()
	if err != nil {
		return nil, err
	}
	if c.SetDeadline(time.Time{}) != nil {
		return nil, ErrAccess
	}
	ok = true
	var mu sync.Mutex
	queryChange := func(ctx context.Context, method byte, from, to string, want *state.FolderObject, cleanup bool) (linuxChangeResult, error) {
		var result linuxChangeResult
		mu.Lock()
		defer mu.Unlock()
		if err := ctx.Err(); err != nil {
			return result, err
		}
		until := time.Now().Add(30 * time.Second)
		if d, ok := ctx.Deadline(); ok && d.Before(until) {
			until = d
		}
		data, e := json.Marshal(linuxChangeRequest{From: from, To: to, Expected: want, Until: until, Cleanup: cleanup})
		if e != nil {
			return result, ErrProtocol
		}
		raw, e := queryLinuxDirectory(c, ctx, method, data)
		if e != nil {
			return result, e
		}
		if json.Unmarshal(raw, &result) != nil {
			return result, ErrUnconfirmed
		}
		return result, nil
	}
	return &Directory{Identity: id, OSOwner: owner, Alive: func() bool {
		alive := false
		err := raw.Control(func(fd uintptr) {
			fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLRDHUP}}
			_, e := unix.Poll(fds, 0)
			alive = e == unix.EINTR || e == nil && fds[0].Revents == 0
		})
		return err == nil && alive
	},
		Drain: func(ctx context.Context, op string) error {
			mu.Lock()
			defer mu.Unlock()
			_, e := queryLinuxDirectory(c, ctx, folderDrain, []byte(op))
			return e
		},
		PrepareWrite: func(ctx context.Context, op, rel string, replace bool) (*Destination, error) {
			mu.Lock()
			defer mu.Unlock()
			return requestSharedCandidate(ctx, c, op, rel, replace)
		},
		CleanWrite: func(ctx context.Context, rel string, obj state.FolderObject) error {
			obj.Object = obj.Previous
			r, e := queryChange(ctx, folderRecover, rel, "", &obj, true)
			if e != nil || !r.Known || !r.Completed {
				return ErrUnconfirmed
			}
			return nil
		},
		DiscardWrite: func(ctx context.Context, rel string, want state.FolderObject) (bool, error) {
			r, e := queryChange(ctx, folderDiscard, rel, "", &want, false)
			return r.Known, e
		},
		RecoverWrite: func(ctx context.Context, rel string, want state.FolderObject) (bool, error) {
			res, e := queryChange(ctx, folderInspect, rel, "", &want, false)
			return res.Completed, e
		},
		Change: func(ctx context.Context, from, to string, want *state.FolderObject) (state.FolderObject, error) {
			r, e := queryChange(ctx, folderChange, from, to, want, false)
			return r.Object, e
		},
		RecoverChange: func(ctx context.Context, from, to string, want state.FolderObject, cleanup bool) (bool, bool, error) {
			r, e := queryChange(ctx, folderRecover, from, to, &want, cleanup)
			return r.Completed, r.Known, e
		},
		List: func(ctx context.Context, path, after string, limit int) ([]*ipc.SharedFolderEntry, error) {
			mu.Lock()
			defer mu.Unlock()
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return readLinuxPage(c, ctx, path, after, limit)
		}, Read: func(ctx context.Context, path string, offset uint64, length uint32) (ReadPart, error) {
			mu.Lock()
			defer mu.Unlock()
			if e := ctx.Err(); e != nil {
				return ReadPart{}, e
			}
			return queryLinuxPart(c, ctx, path, offset, length)
		}, Close: func() { _ = c.Close() }}, nil
}
