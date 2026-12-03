package fileexchange

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/unix"
)

func writableLinuxChild(parent *os.File, name string) (string, error) {
	fd, e := unix.Openat2(int(parent.Fd()), name, &unix.OpenHow{Flags: unix.O_PATH | unix.O_CLOEXEC, Resolve: beneath})
	if e != nil {
		return "", ErrAccess
	}
	original := os.NewFile(uintptr(fd), "original-shared-file")
	defer func() { _ = original.Close() }()
	if _, _, e = linuxChildVersion(fd); e != nil {
		return "", ErrAccess
	}
	checked, e := unix.Open("/proc/self/fd/"+strconv.Itoa(fd), unix.O_WRONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if e != nil {
		return "", ErrAccess
	}
	_ = unix.Close(checked)
	return linuxObjectID(original)
}
func linuxWriteTarget(root *os.File, base, rel string) (state.FolderObject, error) {
	var obj state.FolderObject
	if !validChangePaths(rel, "") {
		return obj, ErrAccess
	}
	anchor, e := reopenLinuxRoot(root, base)
	if e != nil {
		return obj, e
	}
	defer func() { _ = anchor.Close() }()
	d, id, e := changeDirectoryFD(anchor, path.Dir(rel))
	if e != nil {
		return obj, e
	}
	defer func() { _ = d.Close() }()
	obj.Parent = id
	obj.Object, e = writableLinuxChild(d, path.Base(rel))
	return obj, e
}
func replaceStash(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:16])
}

// RENAME_EXCHANGE requires two existing entries and never follows either.
// Keep the displaced file until the durable owner receipt permits cleanup.
func exchangeLinuxFile(parent *os.File, name string, temp *os.File, previous string, until time.Time) error {
	candidate, e := linuxObjectID(temp)
	if e != nil {
		return e
	}
	marker, e := stageName(replaceStash(candidate))
	if e != nil {
		return e
	}
	if unix.Mkdirat(int(parent.Fd()), marker, 0700) != nil {
		return ErrAccess
	}
	stage, e := privateStage(parent, marker)
	if e != nil {
		return e
	}
	defer func() { _ = stage.Close() }()
	defer removeEmptyStage(parent, stage, marker)
	stagefd, pfd := int(stage.Fd()), int(parent.Fd())
	from := "/proc/self/fd/" + strconv.Itoa(int(temp.Fd()))
	if unix.Linkat(unix.AT_FDCWD, from, stagefd, "entry", unix.AT_SYMLINK_FOLLOW) != nil {
		return ErrStorage
	}
	discard := func() error {
		id, e := changeFileID(stage, "entry")
		if e != nil || id != candidate || unix.Unlinkat(stagefd, "entry", 0) != nil {
			return ErrUnconfirmed
		}
		return ErrAccess
	}
	current, e := writableLinuxChild(parent, name)
	if e != nil || current != previous || !time.Now().Before(until) {
		return discard()
	}
	if unix.Renameat2(stagefd, "entry", pfd, name, unix.RENAME_EXCHANGE) != nil {
		return discard()
	}
	old, e := changeFileID(stage, "entry")
	if e == nil && old == previous {
		return syncChangeDirs(parent, stage)
	}
	// Restore only while our candidate still occupies the requested name.
	published, e := changeFileID(parent, name)
	if e != nil || published != candidate || unix.Renameat2(stagefd, "entry", pfd, name, unix.RENAME_EXCHANGE) != nil {
		return ErrUnconfirmed
	}
	return discard()
}

// The operation has already been fenced in the OS helper. A private link to
// the candidate alongside the unchanged original proves the exchange did
// not commit. Remove only that candidate or its still-empty staging folder.
func discardLinuxSharedWrite(root *os.File, base, rel string, obj state.FolderObject) (bool, error) {
	if obj.Previous == "" || obj.Stash != replaceStash(obj.Object) || !validChangePaths(rel, "") {
		return false, ErrAccess
	}
	anchor, e := reopenLinuxRoot(root, base)
	if e != nil {
		return false, e
	}
	defer func() { _ = anchor.Close() }()
	d, id, e := changeDirectoryFD(anchor, path.Dir(rel))
	if e != nil {
		return false, e
	}
	defer func() { _ = d.Close() }()
	if id != obj.Parent {
		return false, ErrAccess
	}
	current, e := changeFileID(d, path.Base(rel))
	if e != nil || current != obj.Previous {
		return false, ErrUnconfirmed
	}
	marker, _ := stageName(obj.Stash)
	stage, e := privateStage(d, marker)
	if e != nil {
		return false, e
	}
	defer func() { _ = stage.Close() }()
	e = withMutationRoot(anchor, func() error {
		candidate, e := changeFileID(stage, "entry")
		if e == nil && candidate == obj.Object {
			if unix.Unlinkat(int(stage.Fd()), "entry", 0) != nil {
				return ErrStorage
			}
		} else if !errors.Is(e, unix.ENOENT) {
			return ErrUnconfirmed
		}
		removeEmptyStage(d, stage, marker)
		return syncChangeDirs(d, stage)
	})
	return e == nil, e
}
