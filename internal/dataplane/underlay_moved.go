//go:build windows || (linux && !android) || darwin

package dataplane

// A gateway move invalidates cached DNS and NAT observations even if the
// local addresses remain unchanged. Caller holds the session lock.
func underlayMoved(g *transportSupervisor, proxy *sessionDNSProxy) {
	if proxy != nil {
		if r := proxy.routes.Load(); r != nil {
			r.ResetServerHealth()
		}
	}
	if g != nil {
		if socket := g.config.sessionUDP; socket != nil {
			socket.mu.Lock()
			socket.clearMappings("network_changed")
			socket.mu.Unlock()
		}
		g.moved.Store(true)
		g.notify()
	}
}
