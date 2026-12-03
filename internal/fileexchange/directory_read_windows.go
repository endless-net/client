package fileexchange

import (
	"fmt"
	"os"
	"path"

	"golang.org/x/sys/windows"
)

func readWindowsDirectoryPart(base, identity, rel string, offset uint64, length uint32) (part ReadPart, err error) {
	name := path.Base(rel)
	if !ValidName(name) || path.Clean(rel) != rel || path.IsAbs(rel) {
		return part, ErrAccess
	}
	err = withWindowsDirectory(base, identity, path.Dir(rel), false, func(dir *os.File) error {
		file, e := winObject(dir, name, windows.FILE_GENERIC_READ, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, windows.FILE_SHARE_READ, nil)
		if e != nil {
			return ErrAccess
		}
		defer func() { _ = file.Close() }()
		id, e := winObjectID(file, false)
		if e != nil {
			return ErrAccess
		}
		var info windows.ByHandleFileInformation
		if windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info) != nil || info.NumberOfLinks != 1 {
			return ErrAccess
		}
		size := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
		version := fmt.Sprintf("%s:%x:%x:%x", id, size, info.LastWriteTime.HighDateTime, info.LastWriteTime.LowDateTime)
		part, e = readRegularPart(file, size, version, offset, length)
		return e
	})
	return part, err
}
