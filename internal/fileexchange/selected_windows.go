//go:build windows

package fileexchange

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	"github.com/endless-net/client/internal/localipc"
	"golang.org/x/sys/windows"
)

// OpenWindowsSource obtains a read-only disk handle while Windows enforces
// the selected caller's ACL and integrity level. No process-token fallback.
func OpenWindowsSource(ctx context.Context, owner localipc.Principal, path string) (*os.File, string, uint64, error) {
	if len(filepath.VolumeName(path)) != 2 || !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.Contains(path[2:], ":") {
		return nil, "", 0, ErrAccess
	}
	var file *os.File
	var identity string
	var size uint64
	err := localipc.SelectFileAsCaller(ctx, owner, func() error {
		dir, _, e := winParent(path)
		if e != nil {
			return ErrAccess
		}
		defer func() { _ = dir.Close() }()
		var err error
		file, err = winObject(dir, filepath.Base(path), windows.FILE_GENERIC_READ, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE|windows.FILE_SEQUENTIAL_ONLY, windows.FILE_SHARE_READ, nil)
		if err != nil {
			return ErrAccess
		}
		h := windows.Handle(file.Fd())
		kind, err := windows.GetFileType(h)
		var meta windows.ByHandleFileInformation
		var id [24]byte // FILE_ID_INFO: volume serial and 128-bit file ID.
		if err != nil || kind != windows.FILE_TYPE_DISK || windows.GetFileInformationByHandle(h, &meta) != nil ||
			meta.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DEVICE) != 0 ||
			windows.GetFileInformationByHandleEx(h, windows.FileIdInfo, &id[0], uint32(len(id))) != nil {
			return ErrAccess
		}
		identity = hex.EncodeToString(id[:])
		size = uint64(meta.FileSizeHigh)<<32 | uint64(meta.FileSizeLow)
		return ctx.Err()
	})
	if err != nil {
		if file != nil {
			_ = file.Close()
		}
		return nil, "", 0, err
	}
	return file, identity, size, nil
}
