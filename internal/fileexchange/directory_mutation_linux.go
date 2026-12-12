package fileexchange

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"
)

const beneath = unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV

func changeDirectoryFD(root *os.File, rel string) (*os.File, string, error) {
	fd, e := openExchangeAt(int(root.Fd()), rel, &unix.OpenHow{Flags: unix.O_DIRECTORY | unix.O_PATH | unix.O_CLOEXEC, Resolve: beneath})
	if e != nil {
		return nil, "", ErrAccess
	}
	d := os.NewFile(uintptr(fd), "bound-directory")
	id, e := linuxObjectID(d)
	if e != nil {
		_ = d.Close()
		return nil, "", e
	}
	return d, id, nil
}
func changeFileID(dir *os.File, name string) (string, error) {
	fd, e := openExchangeAt(int(dir.Fd()), name, &unix.OpenHow{Flags: unix.O_PATH | unix.O_CLOEXEC, Resolve: beneath})
	if e != nil {
		return "", e
	}
	f := os.NewFile(uintptr(fd), "bound-file")
	defer func() { _ = f.Close() }()
	if _, _, e = linuxChildVersion(fd); e != nil {
		return "", e
	}
	return linuxObjectID(f)
}

func stageName(token string) (string, error) {
	if len(token) != 32 {
		return "", ErrAccess
	}
	raw, e := hex.DecodeString(token)
	if e != nil || hex.EncodeToString(raw) != token {
		return "", ErrAccess
	}
	// ':' is outside the portable wire-name alphabet.
	return ":endlessnet-" + token, nil
}

func privateStage(src *os.File, name string) (*os.File, error) {
	d, _, e := changeDirectoryFD(src, name)
	if e != nil {
		return nil, e
	}
	var stat unix.Stat_t
	if unix.Fstat(int(d.Fd()), &stat) != nil || stat.Uid != uint32(os.Geteuid()) || stat.Mode&0777 != 0700 {
		_ = d.Close()
		return nil, ErrAccess
	}
	return d, nil
}

func removeEmptyStage(src, stage *os.File, name string) {
	actual, id, e := changeDirectoryFD(src, name)
	if e != nil {
		return
	}
	defer func() { _ = actual.Close() }()
	expected, e := linuxObjectID(stage)
	if e == nil && expected == id {
		_ = unix.Unlinkat(int(src.Fd()), name, unix.AT_REMOVEDIR)
	}
}

func changeLinuxDirectory(ctx context.Context, root *os.File, base, from, to string, want *state.FolderObject) (object state.FolderObject, err error) {
	if !validChangePaths(from, to) {
		return object, ErrAccess
	}
	verified, e := reopenLinuxRoot(root, base)
	if e != nil {
		return object, e
	}
	defer func() { _ = verified.Close() }()
	src, parent, e := changeDirectoryFD(verified, path.Dir(from))
	if e != nil {
		return object, e
	}
	defer func() { _ = src.Close() }()
	object.Parent = parent
	object.Object, e = changeFileID(src, path.Base(from))
	if e != nil {
		return object, ErrAccess
	}
	var dst *os.File
	if to != "" {
		dst, object.DestinationParent, e = changeDirectoryFD(verified, path.Dir(to))
		if e != nil {
			return object, e
		}
		defer func() { _ = dst.Close() }()
		var st unix.Stat_t
		e = unix.Fstatat(int(dst.Fd()), path.Base(to), &st, unix.AT_SYMLINK_NOFOLLOW)
		if e == nil {
			return object, errNameOccupied
		}
		if !errors.Is(e, unix.ENOENT) {
			return object, ErrAccess
		}
	}
	if want == nil {
		var token [16]byte
		if _, e = rand.Read(token[:]); e != nil {
			return object, ErrStorage
		}
		object.Stash = hex.EncodeToString(token[:])
		return object, nil
	}
	object.Stash = want.Stash
	marker, e := stageName(want.Stash)
	if e != nil || *want != object {
		return object, ErrAccess
	}
	return object, withMutationRoot(verified, func() error { return applyCapturedChange(ctx, src, dst, from, to, marker, *want) })
}

func syncChangeDirs(dirs ...*os.File) error {
	for _, d := range dirs {
		fd, e := unix.Openat(int(d.Fd()), ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
		if e != nil {
			return ErrUnconfirmed
		}
		e = unix.Fsync(fd)
		_ = unix.Close(fd)
		if e != nil {
			return ErrUnconfirmed
		}
	}
	return nil
}

func applyCapturedChange(ctx context.Context, src, dst *os.File, from, to, marker string, want state.FolderObject) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	if unix.Mkdirat(int(src.Fd()), marker, 0700) != nil {
		return ErrAccess
	}
	stage, e := privateStage(src, marker)
	if e != nil {
		return ErrAccess
	}
	defer func() { _ = stage.Close() }()
	defer removeEmptyStage(src, stage, marker)
	if e = unix.Renameat2(int(src.Fd()), path.Base(from), int(stage.Fd()), "entry", unix.RENAME_NOREPLACE); e != nil {
		return ErrAccess
	}
	restore := func(reason error) error {
		if unix.Renameat2(int(stage.Fd()), "entry", int(src.Fd()), path.Base(from), unix.RENAME_NOREPLACE) != nil {
			return ErrUnconfirmed
		}
		if e := syncChangeDirs(src, stage); e != nil {
			return e
		}
		return reason
	}
	// Compare the captured object, not the name inspected before rename.
	// A conflicting local replacement is never destroyed or published.
	got, e := changeFileID(stage, "entry")
	if e != nil || got != want.Object {
		return restore(ErrAccess)
	}
	if e = ctx.Err(); e != nil {
		return restore(e)
	}
	if to == "" {
		return syncChangeDirs(src, stage)
	} // keep evidence until the durable delete receipt
	if e = unix.Renameat2(int(stage.Fd()), "entry", int(dst.Fd()), path.Base(to), unix.RENAME_NOREPLACE); e != nil {
		return restore(ErrAccess)
	}
	return syncChangeDirs(src, stage, dst)
}

// Reconcile without replaying a user's command. Restore a captured rename
// that did not reach its destination. Delete evidence is removed only after
// the service has durably confirmed the operation.
func recoverLinuxChange(root *os.File, base, from, to string, want state.FolderObject, cleanup bool) (completed, known bool, err error) {
	if !validChangePaths(from, to) {
		return false, false, ErrAccess
	}
	marker, e := stageName(want.Stash)
	if e != nil {
		return false, false, e
	}
	verified, e := reopenLinuxRoot(root, base)
	if e != nil {
		return false, false, e
	}
	defer func() { _ = verified.Close() }()
	src, id, e := changeDirectoryFD(verified, path.Dir(from))
	if e != nil {
		return false, false, e
	}
	defer func() { _ = src.Close() }()
	if id != want.Parent {
		return false, false, ErrAccess
	}
	if to != "" {
		dst, id, e := changeDirectoryFD(verified, path.Dir(to))
		if e != nil {
			return false, false, e
		}
		defer func() { _ = dst.Close() }()
		if id != want.DestinationParent {
			return false, false, ErrAccess
		}
		got, _ := changeFileID(dst, path.Base(to))
		if got == want.Object {
			return true, true, syncChangeDirs(src, dst)
		}
	}
	stage, e := privateStage(src, marker)
	if e != nil {
		if cleanup && to == "" {
			var st unix.Stat_t
			if errors.Is(unix.Fstatat(int(src.Fd()), marker, &st, unix.AT_SYMLINK_NOFOLLOW), unix.ENOENT) {
				return true, true, syncChangeDirs(src)
			}
			return false, false, ErrUnconfirmed
		}
		got, _ := changeFileID(src, path.Base(from))
		return false, got == want.Object, nil
	}
	defer func() { _ = stage.Close() }()
	got, e := changeFileID(stage, "entry")
	if errors.Is(e, unix.ENOENT) {
		source, _ := changeFileID(src, path.Base(from))
		if (to == "" && cleanup) || source == want.Object {
			e = withMutationRoot(verified, func() error { removeEmptyStage(src, stage, marker); return syncChangeDirs(src) })
			return cleanup, e == nil, e
		}
	}
	if e != nil || got != want.Object {
		return false, false, ErrUnconfirmed
	}
	if to == "" && !cleanup {
		return true, true, syncChangeDirs(src, stage)
	}
	e = withMutationRoot(verified, func() error {
		if to == "" {
			if e := unix.Unlinkat(int(stage.Fd()), "entry", 0); e != nil {
				return ErrStorage
			}
		} else if e := unix.Renameat2(int(stage.Fd()), "entry", int(src.Fd()), path.Base(from), unix.RENAME_NOREPLACE); e != nil {
			return ErrUnconfirmed
		}
		removeEmptyStage(src, stage, marker)
		return syncChangeDirs(src, stage)
	})
	return to == "", e == nil, e
}
