package managedsettings

import (
	"context"
	"encoding/binary"
	"errors"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const machinePolicyRoot = `SOFTWARE\Policies`
const machinePolicyKey = machinePolicyRoot + `\EndlessNet\Client`

// ReadMachine reads the complete machine assignment. Only a successful lookup
// establishing absence can remove a lock; other registry errors reach the caller.
func ReadMachine(ctx context.Context) (*Assignment, error) {
	return readRegistry(ctx, registry.LOCAL_MACHINE, machinePolicyKey)
}

func readRegistry(ctx context.Context, root registry.Key, path string) (*Assignment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key, err := registry.OpenKey(root, path, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = key.Close() }()
	raw := make([]byte, 2*(maxPolicyBytes+1))
	n, kind, err := key.GetValue("Settings", raw)
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return nil, nil
	}
	if errors.Is(err, windows.ERROR_MORE_DATA) {
		return nil, ErrInvalid
	}
	if err != nil {
		return nil, err
	}
	if kind != registry.SZ || n < 2 || n%2 != 0 || n > len(raw) || binary.LittleEndian.Uint16(raw[n-2:n]) != 0 {
		return nil, ErrInvalid
	}
	units := make([]uint16, n/2-1)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(raw[2*i:])
		if units[i] == 0 {
			return nil, ErrInvalid
		}
	}
	return Parse([]byte(string(utf16.Decode(units))), false)
}

// WatchMachine arms the parent before the first read so creating or removing
// the product key and an update racing the initial snapshot are observed.
func WatchMachine(ctx context.Context, reconcile func(context.Context)) error {
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, machinePolicyRoot, registry.NOTIFY|registry.WOW64_64KEY)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	changed, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(changed) }()
	cancelled, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(cancelled) }()
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = windows.SetEvent(cancelled)
		close(done)
	})
	defer func() {
		if !stop() {
			<-done
		}
	}()
	for ctx.Err() == nil {
		// A thread-agnostic registration survives Go runtime thread switches.
		const filter = windows.REG_NOTIFY_CHANGE_NAME | windows.REG_NOTIFY_CHANGE_LAST_SET | windows.REG_NOTIFY_THREAD_AGNOSTIC
		if err := windows.RegNotifyChangeKeyValue(windows.Handle(root), true, filter, changed, true); err != nil {
			return err
		}
		reconcile(ctx)
		if _, err := windows.WaitForMultipleObjects([]windows.Handle{cancelled, changed}, false, windows.INFINITE); err != nil {
			return err
		}
	}
	return ctx.Err()
}
