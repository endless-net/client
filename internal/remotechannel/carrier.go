//go:build windows || linux

package remotechannel

import (
	"context"
	"net"
	"net/netip"

	"github.com/endless-net/client/internal/connectivity"
)

func ListenCarrier(ctx context.Context, local netip.Addr) (net.Listener, error) {
	if !local.Is4() || !local.IsGlobalUnicast() {
		return nil, errChannel
	}
	lc := net.ListenConfig{Control: protectCarrierSocket}
	return lc.Listen(ctx, "tcp4", netip.AddrPortFrom(local, connectivity.RemoteCarrierPort).String())
}

func DialCarrier(ctx context.Context, path connectivity.RemotePeerPath, service uint16) (net.Conn, error) {
	return dialCarrier(ctx, path, service, func(ctx context.Context, local, peer netip.AddrPort) (net.Conn, error) {
		dialer := net.Dialer{LocalAddr: net.TCPAddrFromAddrPort(local), Control: protectCarrierSocket}
		return dialer.DialContext(ctx, "tcp4", peer.String())
	})
}

func dialCarrier(ctx context.Context, path connectivity.RemotePeerPath, service uint16, dial func(context.Context, netip.AddrPort, netip.AddrPort) (net.Conn, error)) (net.Conn, error) {
	if service == 0 || path.BindTCP == nil || path.Node == "" || !path.Local.Is4() || !path.Remote.Is4() || path.Local == path.Remote ||
		!path.Local.IsGlobalUnicast() || !path.Remote.IsGlobalUnicast() {
		return nil, errChannel
	}
	// The caller holds its permit for the full stream. Recheck before dialing
	// so that no attachment starts if the grant was fenced in the meantime.
	permit, ok := path.BindTCP(service)
	if !ok || permit == nil {
		return nil, errChannel
	}
	defer permit.Close()
	if permit.Remaining() <= 0 {
		return nil, errChannel
	}
	conn, err := dial(ctx, netip.AddrPortFrom(path.Local, 0), netip.AddrPortFrom(path.Remote, connectivity.RemoteCarrierPort))
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, errChannel
	}
	if !path.Matches(conn) || permit.Remaining() <= 0 {
		_ = conn.Close()
		return nil, errChannel
	}
	return conn, nil
}
