package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/endless-net/client/internal/fileexchange"
	"golang.org/x/sys/unix"
)

func runSelectedDirectory() error {
	if os.Geteuid() == 0 {
		return errSelection
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 32768))
	if err != nil || len(raw) == 0 || len(raw) > 32767 {
		return errSelection
	}
	socket, root := os.NewFile(3, "owner"), os.NewFile(4, "selected-root")
	defer func() { _ = socket.Close(); _ = root.Close() }()
	return fileexchange.ServeLinuxDirectory(socket, root, string(raw))
}

func shareLinuxDirectory(args []string, root *os.File, path string) error {
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return errSelection
	}
	owner, service := os.NewFile(uintptr(pair[0]), "owner"), os.NewFile(uintptr(pair[1]), "service")
	defer func() { _ = owner.Close(); _ = service.Close() }()
	cmd := exec.CommandContext(context.Background(), "/proc/self/exe", "--list-selected-directory")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.ExtraFiles = []*os.File{owner, root}
	cmd.Stdin = strings.NewReader(path)
	if err = cmd.Start(); err != nil {
		return errSelection
	}
	go func() { _ = cmd.Wait() }()
	return bridgeSelection(args, service)
}
