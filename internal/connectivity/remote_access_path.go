package connectivity

import (
	"net"
	"net/netip"
	"time"

	"github.com/endless-net/client/internal/state"
)

// RemoteCarrierPort belongs to the two Client services on the registered
// overlay. Both ends authorize the actual SSH/RDP port independently.
const RemoteCarrierPort uint16 = 56467

// The Ubuntu listener sets this socket mark before bind. A derived nft input
// rule can therefore select this service even during listener restarts.
const RemoteSocketMark = 0x454e021

// The source selects a target Node. The accepting service resolves the source
// from the overlay address on the connection it actually received.
type RemotePeerSelector struct {
	TargetNode string
	SourceIP   netip.Addr
}

type RemotePaths interface {
	RemotePeer(state.Profile, RemotePeerSelector) (RemotePeerPath, bool)
}

type RemotePeerPath struct {
	Node          string
	Local, Remote netip.Addr
	BindOwner     func(port uint16) (RemoteTCPPermit, bool)
	BindTCP       func(port uint16) (RemoteTCPPermit, bool)
}

type RemoteTCPPermit interface {
	// Remaining returns zero after a fence. A caller caps its own I/O
	// deadline even when no further bytes arrive to trigger a policy check.
	Remaining() time.Duration
	Close()
}

func SocketIP(addr net.Addr) netip.Addr {
	tcp, ok := addr.(*net.TCPAddr)
	if !ok || tcp == nil {
		return netip.Addr{}
	}
	return tcp.AddrPort().Addr().Unmap()
}

func (p RemotePeerPath) Matches(c net.Conn) bool {
	return c != nil && p.Node != "" && p.Local.Is4() && p.Remote.Is4() && p.Local != p.Remote &&
		SocketIP(c.LocalAddr()) == p.Local && SocketIP(c.RemoteAddr()) == p.Remote
}
