package fileexchange

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
)

func withWindowsDirectory(path, id, relative string, list bool, fn func(*os.File) error) error {
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
	const traverse = windows.FILE_TRAVERSE | windows.FILE_READ_ATTRIBUTES
	access := uint32(0)
	if relative == "." && list {
		access = windows.FILE_LIST_DIRECTORY
	}
	root, actual, err := winDirectoryAccess(path, access, share)
	if err != nil {
		return err
	}
	held := []*os.File{root}
	defer func() {
		for _, d := range held {
			_ = d.Close()
		}
	}()
	if actual != id {
		return ErrAccess
	}
	dir := root
	if relative != "." {
		parts := strings.Split(relative, "/")
		for i, part := range parts {
			if !ValidName(part) {
				return ErrAccess
			}
			wanted := uint32(traverse)
			if i == len(parts)-1 && list {
				wanted |= windows.FILE_LIST_DIRECTORY
			}
			next, e := winObject(dir, part, wanted, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE, share, nil)
			if e != nil {
				return ErrAccess
			}
			held = append(held, next)
			if _, e = winObjectID(next, true); e != nil {
				return e
			}
			dir = next
		}
	}
	return fn(dir)
}

func listWindowsDirectory(ctx context.Context, path, id, relative, after string, limit int) (entries []*ipc.SharedFolderEntry, err error) {
	err = withWindowsDirectory(path, id, relative, true, func(dir *os.File) error {
		const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
		var e error
		entries, e = collectChildren(ctx, dir, after, limit, func(name string) (*ipc.SharedFolderEntry, error) {
			child, e := winObject(dir, name, windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, 0, share, nil)
			if e != nil {
				return nil, nil
			}
			defer func() { _ = child.Close() }()
			var info windows.ByHandleFileInformation
			if windows.GetFileInformationByHandle(windows.Handle(child.Fd()), &info) != nil {
				return nil, ErrStorage
			}
			folder := info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0
			if _, e = winObjectID(child, folder); e != nil || !folder && info.NumberOfLinks != 1 {
				return nil, nil
			}
			entry := &ipc.SharedFolderEntry{Name: name, Directory: folder}
			if !folder {
				entry.SizeBytes = uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
			}
			return entry, nil
		})
		return e
	})
	return entries, err
}

func OpenWindowsSharedRoot(ctx context.Context, owner localipc.Principal, path string) (*Directory, error) {
	return windowsSharedDirectory(ctx, owner.SID, path, func(access func() error) (func() error, func(), error) {
		return localipc.BindDirectoryAccess(ctx, owner, access)
	})
}

func RestoreLoggedInDirectory(ctx context.Context, root state.FolderRoot) (*Directory, error) {
	return windowsSharedDirectory(ctx, root.OSOwner, root.Path, func(access func() error) (func() error, func(), error) {
		return localipc.BindLoggedInDirectory(ctx, root.OSOwner, access)
	})
}

func windowsSharedDirectory(ctx context.Context, sid, path string, bind func(func() error) (func() error, func(), error)) (*Directory, error) {
	var mu sync.Mutex
	var selected func() error
	run, release, err := bind(func() error { return selected() })
	if err != nil {
		return nil, err
	}
	closed := false
	invoke := func(ctx context.Context, fn func() error) error {
		mu.Lock()
		defer mu.Unlock()
		if closed || ctx.Err() != nil {
			return ErrAccess
		}
		selected = fn
		defer func() { selected = nil }()
		return run()
	}
	var id string
	err = invoke(ctx, func() error {
		dir, actual, e := winDirectory(path)
		if e != nil {
			return e
		}
		id = actual
		return dir.Close()
	})
	if err != nil {
		release()
		return nil, err
	}
	return &Directory{Identity: id, OSOwner: sid,
		Drain: func(ctx context.Context, _ string) error { return ctx.Err() },
		PrepareWrite: func(ctx context.Context, _ string, rel string, replace bool) (*Destination, error) {
			return prepareWindowsSharedWrite(ctx, path, id, sid, rel, replace, invoke)
		},
		CleanWrite: func(ctx context.Context, rel string, obj state.FolderObject) error {
			_, e := windowsWriteProof(ctx, path, id, rel, obj, true, invoke)
			return e
		},
		RecoverWrite: func(ctx context.Context, rel string, obj state.FolderObject) (bool, error) {
			if obj.Proof != "" {
				return windowsWriteProof(ctx, path, id, rel, obj, false, invoke)
			}
			var found bool
			e := invoke(ctx, func() error {
				return withWindowsDirectory(path, id, filepath.ToSlash(filepath.Dir(rel)), false, func(parent *os.File) error {
					pid, e := winObjectID(parent, true)
					if e != nil || pid != obj.Parent {
						return ErrAccess
					}
					f, e := winObject(parent, filepath.Base(rel), windows.FILE_READ_ATTRIBUTES, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, shareAll, nil)
					if e != nil {
						return ErrStorage
					}
					defer func() { _ = f.Close() }()
					actual, e := winObjectID(f, false)
					found = e == nil && actual == obj.Object
					return e
				})
			})
			return found, e
		},
		RecoverChange: func(ctx context.Context, from, to string, want state.FolderObject, cleanup bool) (bool, bool, error) {
			if to == "" && want.Stash != "" {
				proof := want
				proof.Proof = want.Object
				found, e := windowsWriteProof(ctx, path, id, from, proof, cleanup, invoke)
				if cleanup {
					return e == nil, e == nil, e
				}
				if e == nil && found {
					return true, true, nil
				}
			}
			if cleanup {
				return true, true, nil
			}
			var completed, known bool
			e := invoke(ctx, func() error {
				if to != "" {
					found, e := changeWindowsDirectory(ctx, path, id, to, "", nil)
					if e == nil && found.Object == want.Object && found.Parent == want.DestinationParent {
						completed, known = true, true
						return nil
					}
				}
				found, e := changeWindowsDirectory(ctx, path, id, from, "", nil)
				known = e == nil && found.Object == want.Object && found.Parent == want.Parent
				return nil
			})
			return completed, known, e
		},
		Change: func(ctx context.Context, from, to string, want *state.FolderObject) (out state.FolderObject, err error) {
			err = invoke(ctx, func() error { var e error; out, e = changeWindowsDirectory(ctx, path, id, from, to, want); return e })
			return out, err
		},
		List: func(ctx context.Context, rel, after string, limit int) (entries []*ipc.SharedFolderEntry, err error) {
			err = invoke(ctx, func() error {
				var e error
				entries, e = listWindowsDirectory(ctx, path, id, rel, after, limit)
				return e
			})
			return entries, err
		},
		Read: func(ctx context.Context, rel string, offset uint64, length uint32) (part ReadPart, err error) {
			err = invoke(ctx, func() error { var e error; part, e = readWindowsDirectoryPart(path, id, rel, offset, length); return e })
			return part, err
		}, Close: func() { mu.Lock(); defer mu.Unlock(); closed = true; release() }}, nil
}
