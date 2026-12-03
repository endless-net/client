package fileexchange

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/endless-net/client/internal/state"

	"golang.org/x/sys/windows"
)

var (
	transactionManager      = windows.NewLazySystemDLL("KtmW32.dll")
	beginFileTransaction    = transactionManager.NewProc("CreateTransaction")
	commitFileTransaction   = transactionManager.NewProc("CommitTransaction")
	rollbackFileTransaction = transactionManager.NewProc("RollbackTransaction")
	transactionFileAPI      = windows.NewLazySystemDLL("kernel32.dll")
	openTransactedFile      = transactionFileAPI.NewProc("CreateFileTransactedW")
)

func openInTransaction(tx windows.Handle, path string, access, creation uint32, sd *windows.SECURITY_DESCRIPTOR) (*os.File, error) {
	name, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return nil, ErrAccess
	}
	var attrs *windows.SecurityAttributes
	if sd != nil {
		attrs = &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	}
	h, _, _ := openTransactedFile.Call(uintptr(unsafe.Pointer(name)), uintptr(access), uintptr(shareAll), uintptr(unsafe.Pointer(attrs)), uintptr(creation), uintptr(windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_ATTRIBUTE_NORMAL), 0, uintptr(tx), 0, 0)
	runtime.KeepAlive(name)
	runtime.KeepAlive(attrs)
	runtime.KeepAlive(sd)
	if windows.Handle(h) == windows.InvalidHandle {
		return nil, ErrAccess
	}
	return os.NewFile(h, "transacted-shared-file"), nil
}

// Secure the entire DOS path during each Win32 call, including ancestors
// above the selected root. The selected root and its parent are also checked
// by identity before committing the transaction.
func lockedWindowsParent(ctx context.Context, base, rootID, rel string, invoke windowsDirectoryCall, fn func(*os.File, string) error) error {
	parentPath := filepath.Join(base, filepath.Dir(filepath.FromSlash(rel)))
	volume := filepath.VolumeName(base) + string(filepath.Separator)
	return invoke(ctx, func() error {
		root, id, e := winDirectory(volume)
		if e != nil {
			return e
		}
		_ = root.Close()
		tail, e := filepath.Rel(volume, parentPath)
		if e != nil || tail == ".." || strings.HasPrefix(tail, ".."+string(filepath.Separator)) {
			return ErrAccess
		}
		return withWindowsDirectory(volume, id, filepath.ToSlash(tail), false, func(parent *os.File) error {
			selected, actual, e := winDirectory(base)
			if e != nil {
				return e
			}
			_ = selected.Close()
			if actual != rootID || ctx.Err() != nil {
				return ErrAccess
			}
			return fn(parent, `\\?\`+parentPath)
		})
	})
}

func prepareWindowsReplacement(ctx context.Context, base, rootID, rel string, invoke windowsDirectoryCall) (*Destination, error) {
	for _, p := range []*windows.LazyProc{beginFileTransaction, commitFileTransaction, rollbackFileTransaction, openTransactedFile} {
		if p.Find() != nil {
			return nil, ErrAccess
		}
	}
	var tx windows.Handle
	var file *os.File
	var parentID, targetID, proofID, token string
	committed := false
	closeFiles := func() {
		if file != nil {
			_ = file.Close()
			file = nil
		}
		if tx != 0 {
			if !committed {
				_, _, _ = rollbackFileTransaction.Call(uintptr(tx))
			}
			_ = windows.CloseHandle(tx)
			tx = 0
		}
	}
	err := lockedWindowsParent(ctx, base, rootID, rel, invoke, func(parent *os.File, full string) error {
		var e error
		parentID, e = winObjectID(parent, true)
		if e != nil {
			return e
		}
		h, _, _ := beginFileTransaction.Call(0, 0, 0, 0, 0, 0, 0)
		if windows.Handle(h) == windows.InvalidHandle {
			return ErrStorage
		}
		tx = windows.Handle(h)
		target := filepath.Join(full, filepath.Base(rel))
		file, e = openInTransaction(tx, target, windows.GENERIC_WRITE|windows.FILE_READ_ATTRIBUTES, windows.OPEN_EXISTING, nil)
		if e != nil {
			return e
		}
		var info windows.ByHandleFileInformation
		if windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info) != nil || info.NumberOfLinks != 1 || info.FileAttributes&windows.FILE_ATTRIBUTE_READONLY != 0 {
			return ErrAccess
		}
		targetID, e = winObjectID(file, false)
		if e != nil {
			return e
		}
		if e = file.Truncate(0); e != nil {
			return ErrAccess
		}
		token, e = windowsReceiptToken()
		if e != nil {
			return e
		}
		sd, e := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;OW)")
		if e != nil {
			return ErrAccess
		}
		marker, e := openInTransaction(tx, filepath.Join(full, windowsWriteMarker(token)), windows.FILE_GENERIC_WRITE|windows.FILE_READ_ATTRIBUTES, windows.CREATE_NEW, sd)
		if e != nil {
			return e
		}
		proofID, e = winObjectID(marker, false)
		_ = marker.Close()
		if e != nil {
			return e
		}
		return nil
	})
	if err != nil {
		closeFiles()
		return nil, err
	}
	return &Destination{ParentID: parentID, CandidateID: targetID, PreviousID: targetID, ProofID: proofID, Stash: token, File: file, Close: closeFiles, Commit: func(ctx context.Context) error {
		return lockedWindowsParent(ctx, base, rootID, rel, invoke, func(parent *os.File, _ string) error {
			id, e := winObjectID(parent, true)
			if e != nil || id != parentID || file == nil {
				return ErrAccess
			}
			if e = file.Close(); e != nil {
				return ErrStorage
			}
			file = nil
			if ctx.Err() != nil {
				return ErrAccess
			}
			ok, _, _ := commitFileTransaction.Call(uintptr(tx))
			if ok == 0 {
				return ErrUnconfirmed
			}
			committed = true
			return nil
		})
	}}, nil
}

func windowsReceiptToken() (string, error) {
	var nonce [16]byte
	if _, e := rand.Read(nonce[:]); e != nil {
		return "", ErrStorage
	}
	return hex.EncodeToString(nonce[:]), nil
}
func validWindowsReceiptToken(token string) bool {
	raw, e := hex.DecodeString(token)
	return e == nil && len(raw) == 16 && hex.EncodeToString(raw) == token
}
func windowsWriteMarker(token string) string { return ".endlessnet-receipt-" + token + "." }

func windowsWriteProof(ctx context.Context, base, rootID, rel string, obj state.FolderObject, cleanup bool, invoke windowsDirectoryCall) (bool, error) {
	if !validWindowsReceiptToken(obj.Stash) || obj.Proof == "" || !validChangePaths(rel, "") {
		return false, ErrAccess
	}
	var seen bool
	e := lockedWindowsParent(ctx, base, rootID, rel, invoke, func(parent *os.File, _ string) error {
		id, e := winObjectID(parent, true)
		if e != nil || id != obj.Parent {
			return ErrAccess
		}
		access := uint32(windows.FILE_READ_ATTRIBUTES)
		if cleanup {
			access |= windows.DELETE
		}
		marker, e := winObject(parent, windowsWriteMarker(obj.Stash), access, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, windows.FILE_SHARE_READ, nil)
		if errors.Is(e, windows.STATUS_OBJECT_NAME_NOT_FOUND) && cleanup {
			return nil
		}
		if e != nil {
			return ErrUnconfirmed
		}
		defer func() { _ = marker.Close() }()
		actual, e := winObjectID(marker, false)
		if e != nil || actual != obj.Proof {
			return ErrUnconfirmed
		}
		seen = true
		if cleanup {
			flags := uint32(windows.FILE_DISPOSITION_DELETE | windows.FILE_DISPOSITION_POSIX_SEMANTICS)
			e = windows.SetFileInformationByHandle(windows.Handle(marker.Fd()), windows.FileDispositionInfoEx, (*byte)(unsafe.Pointer(&flags)), uint32(unsafe.Sizeof(flags)))
		}
		return e
	})
	return seen, e
}
