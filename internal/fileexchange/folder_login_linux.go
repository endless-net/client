package fileexchange

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"
)

func directorySocketOwner(c *net.UnixConn) (string, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return "", ErrAccess
	}
	var cred *unix.Ucred
	if raw.Control(func(fd uintptr) { cred, _ = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) }) != nil || cred == nil {
		return "", ErrAccess
	}
	return strconv.FormatUint(uint64(cred.Uid), 10), nil
}

func loginProperties(ctx context.Context, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, "/usr/bin/loginctl", args...).Output()
}

func loggedInFolderOwner(ctx context.Context, owner string, query func(context.Context, ...string) ([]byte, error)) bool {
	uid, err := strconv.ParseUint(owner, 10, 32)
	if err != nil || uid == 0 || strconv.FormatUint(uid, 10) != owner {
		return false
	}
	raw, err := query(ctx, "show-user", "--property=Sessions", "--value", "--", owner)
	if err != nil {
		return false
	}
	ids := strings.Fields(string(raw))
	if len(ids) == 0 {
		return false
	}
	args := []string{"show-session", "--property=User", "--property=Class", "--property=State", "--"}
	raw, err = query(ctx, append(args, ids...)...)
	if err != nil {
		return false
	}
	// A lingering user manager, greeter or background job is not a login.
	for _, session := range strings.Split(strings.TrimSpace(string(raw)), "\n\n") {
		var user, class, state string
		for line := range strings.SplitSeq(session, "\n") {
			name, value, _ := strings.Cut(line, "=")
			switch name {
			case "User":
				user = value
			case "Class":
				class = value
			case "State":
				state = value
			}
		}
		switch class {
		case "user", "user-early", "user-light", "user-early-light":
			if user == owner && (state == "active" || state == "online") {
				return true
			}
		}
	}
	return false
}

func RestoreLoggedInDirectory(ctx context.Context, root state.FolderRoot) (*Directory, error) {
	if !loggedInFolderOwner(ctx, root.OSOwner, loginProperties) {
		return nil, ErrAccess
	}
	conn, err := new(net.Dialer).DialContext(ctx, "unixpacket", "@endlessnet-folder-"+root.OSOwner)
	if err != nil {
		return nil, ErrAccess
	}
	return openLinuxDirectorySocket(ctx, conn.(*net.UnixConn), root.Path, root.OSOwner)
}

// ServeLoggedInDirectory runs in the owner's systemd user session. The
// installation service can request a root only over its authenticated socket.
func ServeLoggedInDirectory(socket *os.File) error {
	if os.Geteuid() == 0 {
		return ErrAccess
	}
	c, err := packetSocket(socket)
	if err != nil {
		return ErrAccess
	}
	defer func() { _ = c.Close() }()
	peer, err := directorySocketOwner(c)
	if err != nil || peer != "0" || c.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
		return ErrAccess
	}
	buf := make([]byte, 32768)
	n, _, flags, _, err := c.ReadMsgUnix(buf, nil)
	if err != nil || n == 0 || n >= len(buf) || flags&(unix.MSG_TRUNC|unix.MSG_CTRUNC) != 0 {
		return ErrAccess
	}
	path := string(buf[:n])
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return ErrAccess
	}
	fd, err := openExchangeAt(unix.AT_FDCWD, path, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_CLOEXEC | unix.O_DIRECTORY, Resolve: unix.RESOLVE_NO_SYMLINKS})
	if err != nil {
		return ErrAccess
	}
	root := os.NewFile(uintptr(fd), "shared-root")
	defer func() { _ = root.Close() }()
	return ServeLinuxDirectory(socket, root, path)
}
