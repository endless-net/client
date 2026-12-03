package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/headless"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
)

var openPlatform = headless.OpenLinux

const platformHelp = "\nsudo endlessnet check-updates — проверить обновление через APT"

func platformCommand(args []string) (bool, error) {
	if len(args) == 1 && args[0] == "--restore-shared-directory" {
		return true, fileexchange.ServeLoggedInDirectory(os.Stdin)
	}
	if len(args) == 1 && args[0] == "--list-selected-directory" {
		return true, runSelectedDirectory()
	}
	if len(args) == 1 && args[0] == "--publish-selected" {
		return true, runSelectedPublisher()
	}
	if len(args) >= 4 && args[0] == "--selected-file" && (args[2] == "files" && (args[3] == "send" || args[3] == "accept") || args[2] == "folders" && (args[3] == "set" || args[3] == "get" || args[3] == "put")) && os.Geteuid() == 0 {
		source, err := receiveSelection(args[1])
		if err != nil {
			return true, err
		}
		openPlatform = func(ctx context.Context, digest [32]byte) (*grpc.ClientConn, error) {
			return headless.OpenLinuxWithSource(ctx, digest, source)
		}
		os.Args = append([]string{os.Args[0]}, args[2:]...)
		return false, nil
	}
	if len(args) >= 2 && args[0] == "folders" && args[1] == "put" {
		r, e := headless.ParseFolderWrite(args[2:])
		if e != nil {
			return true, e
		}
		path, e := filepath.Abs(r.GetWrite().LocalSource)
		if e != nil {
			return true, errSelection
		}
		call := []string{"folders", "put", "-grant", r.GrantId, "-revision", strconv.FormatUint(r.GrantRevision, 10), "-from", path, "-id", r.OperationId}
		if r.GetWrite().Replace {
			call = append(call, "-replace")
		}
		call = append(call, "--", strings.Join(r.Path.Components, "/"))
		return true, bindLinuxSource(call, path)
	}
	if len(args) >= 2 && args[0] == "folders" && args[1] == "get" {
		r, e := headless.ParseFolderRead(args[2:])
		if e != nil {
			return true, e
		}
		path, e := filepath.Abs(r.GetRead().LocalDestination)
		if e != nil {
			return true, errSelection
		}
		call := []string{"folders", "get", "-grant", r.GrantId, "-revision", strconv.FormatUint(r.GrantRevision, 10), "-to", path, "-id", r.OperationId, "--"}
		return true, bindLinuxDestination(append(call, r.Path.Components...), path)
	}
	if len(args) >= 2 && args[0] == "folders" && args[1] == "set" {
		r, err := headless.ParseFolderSet(args[2:])
		if err != nil {
			return true, err
		}
		if r.LocalFolder == "" {
			return false, nil
		}
		if os.Geteuid() == 0 {
			return true, errors.New("выберите папку из своей учётной записи ОС")
		}
		path, e := filepath.Abs(r.LocalFolder)
		if e != nil {
			return true, errSelection
		}
		fd, e := unix.Openat2(unix.AT_FDCWD, path, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_CLOEXEC | unix.O_DIRECTORY, Resolve: unix.RESOLVE_NO_SYMLINKS})
		if e != nil {
			return true, errors.New("не удалось открыть выбранную папку")
		}
		f := os.NewFile(uintptr(fd), "folder")
		defer func() { _ = f.Close() }()
		return true, shareLinuxDirectory(append(args, "-path", path, "-folder", r.FolderId, "-grant", r.GrantId, "-command", r.CommandId), f, path)
	}
	if len(args) >= 2 && args[0] == "files" && args[1] == "accept" {
		return true, acceptLinuxSelection(args)
	}
	if len(args) >= 2 && args[0] == "files" && args[1] == "send" {
		if len(args) < 5 || len(args) > 6 {
			return true, errors.New(headless.FileHelp)
		}
		path, err := filepath.Abs(args[4])
		if err != nil {
			return true, errors.New("не удалось выбрать исходный файл")
		}
		args[4] = path
		return true, bindLinuxSource(args, path)
	}
	if len(args) != 1 || args[0] != "check-updates" {
		return false, nil
	}
	const helper = "/usr/libexec/endlessnet-client/check-updates"
	if unix.Exec(helper, []string{helper, args[0]}, os.Environ()) != nil {
		return true, errors.New("не найдена команда обновления установленного пакета Client")
	}
	return true, nil
}

func bindLinuxSource(args []string, path string) error {
	if os.Geteuid() == 0 {
		return errors.New("выберите исходный файл из своей учётной записи ОС")
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return errors.New("не удалось открыть исходный файл")
	}
	source := os.NewFile(uintptr(fd), "selected-source")
	defer func() { _ = source.Close() }()
	st, err := source.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 1<<30 {
		return errors.New("выберите обычный файл размером до 1 ГиБ")
	}
	return bridgeSelection(args, source)
}
