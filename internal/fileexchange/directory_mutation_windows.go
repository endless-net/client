package fileexchange

import (
	"context"
	"errors"
	"os"
	"path"

	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
)

func changeWindowsDirectory(ctx context.Context, base, id, from, to string, want *state.FolderObject) (object state.FolderObject, err error) {
	if !validChangePaths(from, to) {
		return object, ErrAccess
	}
	err = withWindowsDirectory(base, id, path.Dir(from), false, func(srcDir *os.File) error {
		source, e := winObject(srcDir, path.Base(from), windows.DELETE|windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, windows.FILE_SHARE_READ, nil)
		if e != nil {
			return ErrAccess
		}
		defer func() { _ = source.Close() }()
		var info windows.ByHandleFileInformation
		if windows.GetFileInformationByHandle(windows.Handle(source.Fd()), &info) != nil || info.NumberOfLinks != 1 {
			return ErrAccess
		}
		object.Object, e = winObjectID(source, false)
		if e != nil {
			return e
		}
		object.Parent, e = winObjectID(srcDir, true)
		if e != nil {
			return e
		}
		if to == "" {
			if want == nil {
				object.Stash, e = windowsReceiptToken()
				return e
			}
			object.Stash = want.Stash
			if *want != object || !validWindowsReceiptToken(want.Stash) || ctx.Err() != nil {
				return ErrAccess
			}
			return winSetRelativeName(source, srcDir, windowsWriteMarker(want.Stash), windows.FileRenameInformation)
		}
		return withWindowsDirectory(base, id, path.Dir(to), false, func(dstDir *os.File) error {
			object.DestinationParent, e = winObjectID(dstDir, true)
			if e != nil {
				return e
			}
			target, e := winObject(dstDir, path.Base(to), windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, 0, shareAll, nil)
			if e == nil {
				_ = target.Close()
				return errNameOccupied
			}
			if !errors.Is(e, windows.STATUS_OBJECT_NAME_NOT_FOUND) {
				return ErrAccess
			}
			if want == nil {
				return nil
			}
			if *want != object || ctx.Err() != nil {
				return ErrAccess
			}
			return winNameOperation(source, dstDir, path.Base(to), windows.FileRenameInformation)
		})
	})
	return object, err
}
