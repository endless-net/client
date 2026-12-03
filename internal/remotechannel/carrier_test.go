//go:build windows || linux

package remotechannel

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
)

type carrierPermit struct {
	left   time.Duration
	closed bool
}

func (p *carrierPermit) Remaining() time.Duration { return p.left }
func (p *carrierPermit) Close()                   { p.closed = true }

type carrierSocket struct {
	*memorySocket
	local, peer netip.AddrPort
}

func (s *carrierSocket) LocalAddr() net.Addr  { return net.TCPAddrFromAddrPort(s.local) }
func (s *carrierSocket) RemoteAddr() net.Addr { return net.TCPAddrFromAddrPort(s.peer) }

func TestRemoteCarrierDialsOnlyTheRegisteredPair(t *testing.T) {
	for _, service := range []uint16{2222, 3390} {
		for _, scenario := range []string{"allowed", "denied", "revoked during dial", "wrong socket"} {
			t.Run(scenario, func(t *testing.T) {
				local, peer := netip.MustParseAddr("100.64.0.1"), netip.MustParseAddr("100.64.0.2")
				permit := &carrierPermit{left: time.Minute}
				path := connectivity.RemotePeerPath{Node: "target", Local: local, Remote: peer, BindTCP: func(port uint16) (connectivity.RemoteTCPPermit, bool) {
					if port != service {
						t.Fatal("checked transport instead of service", port)
					}
					return permit, scenario != "denied"
				}}
				calls := 0
				var socket *carrierSocket
				conn, err := dialCarrier(t.Context(), path, service, func(_ context.Context, a, b netip.AddrPort) (net.Conn, error) {
					calls++
					if a != netip.AddrPortFrom(local, 0) || b != netip.AddrPortFrom(peer, connectivity.RemoteCarrierPort) {
						t.Fatal("incorrect dial addresses")
					}
					if scenario == "revoked during dial" {
						permit.left = 0
					}
					if scenario == "wrong socket" {
						b = netip.MustParseAddrPort("100.64.0.3:56467")
					}
					socket = &carrierSocket{newMemorySocket(), a, b}
					return socket, nil
				})
				switch scenario {
				case "allowed":
					if err != nil || conn != socket || !permit.closed {
						t.Fatal("permitted dial", err)
					}
				case "denied":
					if err == nil || calls != 0 {
						t.Fatal("unauthorized dial")
					}
				default:
					if err == nil || conn != nil || !permit.closed {
						t.Fatal("unsafe connection")
					}
					select {
					case <-socket.done:
					default:
						t.Fatal("unsafe socket retained")
					}
				}
			})
		}
	}
}
