//go:build windows

package fileexchange

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
)

const shareAll = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE

func winObject(dir *os.File, name string, access, disposition, options, share uint32, sd *windows.SECURITY_DESCRIPTOR) (*os.File, error) {
	n, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return nil, err
	}
	oa := windows.OBJECT_ATTRIBUTES{ObjectName: n, RootDirectory: windows.Handle(dir.Fd()), Attributes: windows.OBJ_CASE_INSENSITIVE | windows.OBJ_DONT_REPARSE, SecurityDescriptor: sd}
	oa.Length = uint32(unsafe.Sizeof(oa))
	var h windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&h, access|windows.SYNCHRONIZE, &oa, &status, nil, windows.FILE_ATTRIBUTE_NORMAL, share, disposition, options|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	runtime.KeepAlive(dir)
	runtime.KeepAlive(sd)
	runtime.KeepAlive(n)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), "selected-object"), nil
}

func winObjectID(f *os.File, directory bool) (string, error) {
	h := windows.Handle(f.Fd())
	var info windows.ByHandleFileInformation
	var id [32]byte
	kind, err := windows.GetFileType(h)
	if err != nil || kind != windows.FILE_TYPE_DISK || windows.GetFileInformationByHandle(h, &info) != nil ||
		info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DEVICE) != 0 ||
		(info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory ||
		windows.GetFileInformationByHandleEx(h, windows.FileIdInfo, &id[0], 24) != nil {
		return "", ErrAccess
	}
	binary.LittleEndian.PutUint32(id[24:], info.CreationTime.LowDateTime)
	binary.LittleEndian.PutUint32(id[28:], info.CreationTime.HighDateTime)
	return hex.EncodeToString(id[:]), nil
}

// Resolve one component at a time from a local drive; an open handle anchors
// each lookup even if a directory entry is replaced concurrently.
func winParent(path string) (*os.File, string, error) {
	if !ValidName(filepath.Base(path)) || filepath.Clean(path) != path {
		return nil, "", ErrAccess
	}
	return winDirectory(filepath.Dir(path))
}

func winDirectory(path string) (*os.File, string, error) {
	return winDirectoryAccess(path, 0, shareAll)
}

func winDirectoryAccess(path string, extra uint32, share uint32) (*os.File, string, error) {
	vol := filepath.VolumeName(path)
	if len(vol) != 2 || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, "", ErrAccess
	}
	root := vol + string(filepath.Separator)
	rootName, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return nil, "", ErrAccess
	}
	drive := windows.GetDriveType(rootName)
	if drive != windows.DRIVE_FIXED && drive != windows.DRIVE_REMOVABLE {
		return nil, "", ErrAccess
	}
	access := uint32(windows.FILE_READ_ATTRIBUTES | windows.FILE_TRAVERSE)
	rootAccess := access
	if root == path {
		rootAccess |= extra
	}
	h, err := windows.CreateFile(rootName, rootAccess, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, "", ErrAccess
	}
	dir := os.NewFile(uintptr(h), "selected-directory")
	parent := strings.TrimPrefix(path, root)
	if parent != "" {
		parts := strings.Split(parent, string(filepath.Separator))
		for i, part := range parts {
			if !ValidName(part) {
				_ = dir.Close()
				return nil, "", ErrAccess
			}
			wanted := access
			if i == len(parts)-1 {
				wanted |= extra
			}
			next, e := winObject(dir, part, wanted, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE, share, nil)
			_ = dir.Close()
			if e != nil {
				return nil, "", ErrAccess
			}
			dir = next
			if _, e = winObjectID(dir, true); e != nil {
				_ = dir.Close()
				return nil, "", e
			}
		}
	}
	id, err := winObjectID(dir, true)
	if err != nil {
		_ = dir.Close()
		return nil, "", err
	}
	return dir, id, nil
}

// FILE_LINK_INFORMATION with ReplaceIfExists false, relative to the selected
// directory. Linking from the existing handle avoids reopening the temporary
// name. Closing the handle removes the delete-on-close link.
func winLink(file, dir *os.File, name string) error {
	const fileLinkInformation = 11
	return winNameOperation(file, dir, name, fileLinkInformation)
}

func winNameOperation(file, dir *os.File, name string, class uint32) error {
	if !ValidName(name) {
		return ErrAccess
	}
	return winSetRelativeName(file, dir, name, class)
}

func winSetRelativeName(file, dir *os.File, name string, class uint32) error {
	var info struct {
		Replace uint32
		Root    windows.Handle
		Length  uint32
		Name    [256]uint16
	}
	utf, err := windows.UTF16FromString(name)
	if err != nil || len(utf) > len(info.Name) {
		return ErrAccess
	}
	info.Root = windows.Handle(dir.Fd())
	info.Length = uint32(2 * (len(utf) - 1))
	copy(info.Name[:], utf)
	var status windows.IO_STATUS_BLOCK
	err = windows.NtSetInformationFile(windows.Handle(file.Fd()), &status, (*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), class)
	runtime.KeepAlive(file)
	runtime.KeepAlive(dir)
	if errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		return errNameOccupied
	}
	if err != nil {
		return ErrStorage
	}
	return nil
}

func OpenWindowsDestination(ctx context.Context, owner localipc.Principal, path string) (dest *Destination, err error) {
	var parent, candidate *os.File
	defer func() {
		if err != nil {
			if candidate != nil {
				_ = candidate.Close()
			}
			if parent != nil {
				_ = parent.Close()
			}
		}
	}()
	var pid, cid string
	name := filepath.Base(path)
	err = localipc.SelectFileAsCaller(ctx, owner, func() error {
		var e error
		parent, pid, e = winParent(path)
		if e != nil {
			return e
		}
		exists, e := winObject(parent, name, windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, shareAll, nil)
		if e == nil {
			_ = exists.Close()
			return ErrAccess
		}
		if !errors.Is(e, windows.STATUS_OBJECT_NAME_NOT_FOUND) {
			return ErrAccess
		}
		sd, e := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;" + owner.SID + ")")
		if e != nil {
			return ErrAccess
		}
		candidate, e = winObject(parent, ".endlessnet-"+rand.Text(), windows.FILE_GENERIC_WRITE|windows.FILE_READ_ATTRIBUTES|windows.DELETE, windows.FILE_CREATE,
			windows.FILE_NON_DIRECTORY_FILE|windows.FILE_DELETE_ON_CLOSE|windows.FILE_WRITE_THROUGH, 0, sd)
		if e != nil {
			return ErrStorage
		}
		cid, e = winObjectID(candidate, false)
		return e
	})
	if err != nil {
		return nil, err
	}
	commit, release, err := localipc.BindDestinationCommit(ctx, owner, func() error { return winLink(candidate, parent, name) })
	if err != nil {
		return nil, err
	}
	return &Destination{File: candidate, ParentID: pid, CandidateID: cid,
		Commit: func(ctx context.Context) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return commit()
		},
		Close: func() { release(); _ = candidate.Close(); _ = parent.Close() }}, nil
}

func RecoverWindowsDestination(r state.FileReceipt) (bool, error) {
	dir, id, err := winParent(r.Destination)
	if err != nil {
		return false, err
	}
	defer func() { _ = dir.Close() }()
	if id != r.DestinationParent {
		return false, ErrAccess
	}
	f, err := winObject(dir, filepath.Base(r.Destination), windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, shareAll, nil)
	if err != nil {
		return false, ErrStorage
	}
	defer func() { _ = f.Close() }()
	id, err = winObjectID(f, false)
	return id == r.Publication, err
}
