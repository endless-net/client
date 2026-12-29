package app

import (
	"context"
	"errors"

	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

func windowsNetwork(rows, interfaces int) networkSource {
	return networkSource{snapshot: func(context.Context) (string, error) { return underlaySnapshot(rows, interfaces) }, subscribe: subscribeWindows}
}

func subscribeWindows(e *networkEvents) (func() error, error) {
	link, err := winipcfg.RegisterInterfaceChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibIPInterfaceRow) { e.signal(false) })
	if err != nil {
		return nil, err
	}
	addr, err := winipcfg.RegisterUnicastAddressChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibUnicastIPAddressRow) { e.signal(false) })
	if err != nil {
		return nil, errors.Join(err, link.Unregister())
	}
	route, err := winipcfg.RegisterRouteChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibIPforwardRow2) { e.signal(false) })
	if err != nil {
		return nil, errors.Join(err, addr.Unregister(), link.Unregister())
	}
	return func() error { return errors.Join(route.Unregister(), addr.Unregister(), link.Unregister()) }, nil
}
