package fileexchange

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path"

	"golang.org/x/sys/windows"
)

type windowsDirectoryCall func(context.Context, func() error) error

func prepareWindowsSharedWrite(ctx context.Context, base, rootID, sid, rel string, replace bool, invoke windowsDirectoryCall) (*Destination, error) {
	if !validChangePaths(rel, "") {
		return nil, ErrAccess
	}
	if replace {
		return prepareWindowsReplacement(ctx, base, rootID, rel, invoke)
	}
	name := path.Base(rel)
	parentPath := path.Dir(rel)
	var parentID, candidateID string
	var candidate *os.File
	openParent := func(ctx context.Context, fn func(*os.File) error) error {
		return invoke(ctx, func() error { return withWindowsDirectory(base, rootID, parentPath, false, fn) })
	}
	err := openParent(ctx, func(parent *os.File) error {
		var e error
		parentID, e = winObjectID(parent, true)
		if e != nil {
			return e
		}
		file, e := winObject(parent, name, windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, 0, shareAll, nil)
		if e == nil {
			_ = file.Close()
			return errNameOccupied
		}
		if !errors.Is(e, windows.STATUS_OBJECT_NAME_NOT_FOUND) {
			return ErrAccess
		}
		sd, e := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;" + sid + ")")
		if e != nil {
			return ErrAccess
		}
		candidate, e = winObject(parent, ".endlessnet-"+rand.Text()+".", windows.FILE_GENERIC_WRITE|windows.FILE_READ_ATTRIBUTES|windows.DELETE, windows.FILE_CREATE, windows.FILE_NON_DIRECTORY_FILE|windows.FILE_DELETE_ON_CLOSE|windows.FILE_WRITE_THROUGH, 0, sd)
		if e != nil {
			return ErrStorage
		}
		candidateID, e = winObjectID(candidate, false)
		return e
	})
	if err != nil {
		if candidate != nil {
			_ = candidate.Close()
		}
		return nil, err
	}
	return &Destination{ParentID: parentID, CandidateID: candidateID, File: candidate, Close: func() { _ = candidate.Close() }, Commit: func(ctx context.Context) error {
		return openParent(ctx, func(parent *os.File) error {
			id, e := winObjectID(parent, true)
			if e != nil || id != parentID || ctx.Err() != nil {
				return ErrAccess
			}
			return winLink(candidate, parent, name)
		})
	}}, nil
}
