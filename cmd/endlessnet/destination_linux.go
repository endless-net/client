package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/endless-net/client/internal/fileexchange"
	"golang.org/x/sys/unix"
)

func runSelectedPublisher() error {
	if os.Geteuid() == 0 {
		return errSelection
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, 32768))
	if err != nil || len(data) == 0 || len(data) > 32767 {
		return errSelection
	}
	socket, parent, candidate := os.NewFile(3, "decision"), os.NewFile(4, "parent"), os.NewFile(5, "candidate")
	defer func() { _ = socket.Close(); _ = parent.Close(); _ = candidate.Close() }()
	return fileexchange.ServeLinuxCandidate(socket, parent, candidate, string(data))
}

func acceptLinuxSelection(args []string) error {
	if len(args) < 4 || len(args) > 5 {
		return errors.New("использование: endlessnet files accept ID ПУТЬ [ID_КОМАНДЫ]")
	}
	if os.Geteuid() == 0 {
		return errors.New("выберите место сохранения из своей учётной записи ОС")
	}
	path, err := filepath.Abs(args[3])
	if err != nil {
		return errSelection
	}
	args[3] = path
	return bindLinuxDestination(args, path)
}
func bindLinuxDestination(args []string, path string) error {
	if os.Geteuid() == 0 {
		return errors.New("выберите место сохранения из своей учётной записи ОС")
	}
	parent, temp, err := fileexchange.LinuxCandidate(path)
	if err != nil {
		return errors.New("требуется свободное имя в доступной для записи папке")
	}
	defer func() { _ = parent.Close(); _ = temp.Close() }()
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return errSelection
	}
	owner, service := os.NewFile(uintptr(pair[0]), "owner"), os.NewFile(uintptr(pair[1]), "file-service")
	defer func() { _ = owner.Close(); _ = service.Close() }()
	// The user's helper can finish a previously accepted save after the CLI
	// exits. Closing the service capability aborts an unpublished candidate.
	cmd := exec.CommandContext(context.Background(), "/proc/self/exe", "--publish-selected")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.ExtraFiles = []*os.File{owner, parent, temp}
	cmd.Stdin = strings.NewReader(path)
	if err = cmd.Start(); err != nil {
		return errSelection
	}
	go func() { _ = cmd.Wait() }()
	return bridgeSelection(args, service)
}
