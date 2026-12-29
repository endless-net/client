//go:build windows

package dataplane

import (
	"context"
	"errors"
	"strings"

	"github.com/endless-net/client/internal/diagnostics"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// A registration can remain in SetupAPI after the Wintun device is gone.
// Keep the full bounded inventory check, then query current presence. Neither
// inventory opens a tunnel, adopts it or removes any device.
func windowsAdapterPresent(ctx context.Context, key windows.GUID, limit int) (bool, error) {
	return checkWintunPresence(ctx, key, limit, wintunInventory)
}

func checkWintunPresence(ctx context.Context, key windows.GUID, limit int, scan func(context.Context, windows.GUID, int, windows.DIGCF) (bool, error)) (bool, error) {
	if ctx == nil || key == (windows.GUID{}) || limit <= 0 {
		return false, ErrConfiguration
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	installed, err := scan(ctx, key, limit, 0)
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	present, err := scan(ctx, key, limit, windows.DIGCF_PRESENT)
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if installed && !present {
		diagnostics.Event(ctx, "windows.adapter.presence", "phantom", nil, "interface_guid", strings.ToLower(strings.Trim(key.String(), "{}")))
	}
	return present, nil
}

func wintunInventory(ctx context.Context, key windows.GUID, limit int, flags windows.DIGCF) (present bool, result error) {
	netClass := windows.GUID{Data1: 0x4d36e972, Data2: 0xe325, Data3: 0x11ce, Data4: [8]byte{0xbf, 0xc1, 0x08, 0x00, 0x2b, 0xe1, 0x03, 0x18}}
	set, err := windows.SetupDiGetClassDevsEx(&netClass, `SWD\WINTUN`, 0, flags, 0, "")
	if err != nil {
		return false, errors.Join(ErrAdapterUncertain, adapterError(err))
	}
	defer func() {
		if set.Close() != nil {
			present, result = false, errors.Join(result, ErrAdapterUncertain)
		}
	}()
	for i := 0; i <= limit; i++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		device, err := set.EnumDeviceInfo(i)
		if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
			return present, ctx.Err()
		}
		if err != nil {
			return false, errors.Join(ErrAdapterUncertain, adapterError(err))
		}
		if i == limit {
			return false, ErrAdapterLimit
		}
		handle, err := set.OpenDevRegKey(device, windows.DICS_FLAG_GLOBAL, 0, windows.DIREG_DRV, windows.KEY_QUERY_VALUE)
		if err != nil {
			return false, errors.Join(ErrAdapterUncertain, adapterError(err))
		}
		value, _, readErr := registry.Key(handle).GetStringValue("NetCfgInstanceID")
		closeErr := registry.Key(handle).Close()
		if readErr != nil || closeErr != nil {
			return false, ErrAdapterUncertain
		}
		id, err := windows.GUIDFromString(value)
		if err != nil || id == (windows.GUID{}) {
			return false, ErrAdapterUncertain
		}
		if id == key {
			if present {
				return false, ErrAdapterUncertain
			}
			present = true
		}
	}
	return false, ErrAdapterLimit
}
