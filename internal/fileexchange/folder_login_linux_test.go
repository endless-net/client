package fileexchange

import (
	"context"
	"net"
	"os"
	"slices"
	"testing"

	"golang.org/x/sys/unix"
)

func TestWrongLoginSocketNeverReceivesFolderPath(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	server := os.NewFile(uintptr(fds[0]), "login-helper")
	service := os.NewFile(uintptr(fds[1]), "client")
	defer func() { _ = server.Close(); _ = service.Close() }()
	conn, err := net.FileConn(service)
	if err != nil {
		t.Fatal(err)
	}
	_ = service.Close()
	dir, err := openLinuxDirectorySocket(t.Context(), conn.(*net.UnixConn), "/private-folder", "not-the-session-uid")
	if dir != nil || err == nil {
		t.Fatal("foreign helper accepted")
	}
	buf := make([]byte, 64)
	n, _, e := unix.Recvfrom(int(server.Fd()), buf, unix.MSG_DONTWAIT)
	if e != nil || n != 0 {
		t.Fatal("saved path disclosed or socket retained", n, e)
	}
}

func TestFolderLoginRequiresAnAuthenticatedSessionOfExactUID(t *testing.T) {
	for _, tc := range []struct {
		name, owner, sessions string
		want                  bool
	}{
		{"before login", "1000", "", false},
		{"lingering manager", "1000", "User=1000\nClass=manager\nState=active", false},
		{"other user", "1000", "User=1001\nClass=user\nState=active", false},
		{"logged out", "1000", "Class=user\nUser=1000\nState=closing", false},
		{"unrelated manager and user", "1000", "User=1000\nClass=manager\nState=active\n\nUser=1001\nClass=user\nState=active", false},
		{"headless login", "1000", "User=1000\nClass=manager\nState=active\n\nClass=user\nUser=1000\nState=online", true},
		{"local login", "1000", "User=1000\nState=active\nClass=user", true},
		{"system", "0", "User=0\nClass=user\nState=active", false},
		{"malformed identity", "01000", "User=01000\nClass=user\nState=online", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := func(_ context.Context, args ...string) ([]byte, error) {
				switch {
				case slices.Equal(args, []string{"show-user", "--property=Sessions", "--value", "--", tc.owner}):
					if tc.sessions == "" {
						return nil, nil
					}
					return []byte("c2 5\n"), nil
				case slices.Equal(args, []string{"show-session", "--property=User", "--property=Class", "--property=State", "--", "c2", "5"}):
					return []byte(tc.sessions), nil
				default:
					t.Fatalf("unexpected logind query: %q", args)
					return nil, nil
				}
			}
			if got := loggedInFolderOwner(t.Context(), tc.owner, query); got != tc.want {
				t.Fatalf("login = %v, want %v", got, tc.want)
			}
		})
	}
}
