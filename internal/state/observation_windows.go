package state

import (
	"io"
	"os"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Keep one handle that denies in-place writes but permits atomic replacement.
// Reopen the name under the same directory and state.lock on each observation.
// The old file ID cannot be recycled while its handle is held.
type pinnedStateFile struct {
	file     *os.File
	identity fileIdentity
	size     uint64
	version  ObservationVersion
}

// FILE_ID_INFO uses the complete 128-bit identifier, including on ReFS.
type fileIdentity struct {
	volume uint64
	id     [16]byte
}

type pinnedSlot struct {
	windowsSlot
	pin *pinnedStateFile
}

func (s pinnedSlot) Read(limit int64) ([]byte, error) {
	size := s.pin.size
	return readSizedSlot(io.NewSectionReader(s.pin.file, 0, limit+1), size, limit)
}

func (s windowsSlot) observation() (Slot, *ObservationVersion, error) {
	start := time.Now()
	if err := checkServiceThread(); err != nil {
		return nil, nil, err
	}
	b := s.backend
	name, err := windows.NewNTUnicodeString("state.bin")
	if err != nil {
		return nil, nil, ErrCorrupt
	}
	attrs := windows.OBJECT_ATTRIBUTES{RootDirectory: windows.Handle(b.directory.Fd()), ObjectName: name, Attributes: windows.OBJ_CASE_INSENSITIVE}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&handle, windows.FILE_GENERIC_READ|windows.SYNCHRONIZE, &attrs, &status, nil, windows.FILE_ATTRIBUTE_NORMAL,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_DELETE, windows.FILE_OPEN,
		windows.FILE_NON_DIRECTORY_FILE|windows.FILE_SYNCHRONOUS_IO_NONALERT|windows.FILE_OPEN_REPARSE_POINT, 0, 0)
	runtime.KeepAlive(name)
	runtime.KeepAlive(b.directory)
	if err == windows.STATUS_OBJECT_NAME_NOT_FOUND {
		return nil, nil, b.accessFailure(s.ctx, "open_observation", err, ErrMissing, start)
	}
	if err != nil {
		return nil, nil, b.accessFailure(s.ctx, "open_observation", err, openFailure(err), start)
	}
	f := os.NewFile(uintptr(handle), "state.bin")
	var info windows.ByHandleFileInformation
	if err := b.checkInfo(f, false, &info); err != nil {
		_ = f.Close()
		return nil, nil, b.accessFailure(s.ctx, "check_observation", err, ErrCorrupt, start)
	}
	var identity fileIdentity
	if windows.GetFileInformationByHandleEx(handle, windows.FileIdInfo, (*byte)(unsafe.Pointer(&identity)), uint32(unsafe.Sizeof(identity))) != nil || identity.id == [16]byte{} {
		_ = f.Close()
		if err := b.releasePin(); err != nil {
			return nil, nil, ErrCorrupt
		}
		return s, nil, nil
	}
	size := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
	if old := b.pin; old != nil && old.identity == identity && old.size == size {
		if err = f.Close(); err != nil {
			return nil, nil, ErrCorrupt
		}
	} else {
		if b.releasePin() != nil {
			_ = f.Close()
			return nil, nil, ErrCorrupt
		}
		b.pin = &pinnedStateFile{file: f, identity: identity, size: size}
	}
	return pinnedSlot{s, b.pin}, &b.pin.version, nil
}
