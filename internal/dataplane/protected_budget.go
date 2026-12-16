package dataplane

import (
	"net/netip"

	c "github.com/endless-net/coordinator/api/enrollment"
)

// DNS host routes are derived locally and charged to the native grant
// budget. They do not consume static peer and signed resource slots.
func peerHostGuards(snapshot c.NetworkMapSnapshot) map[netip.Prefix]bool {
	var guards map[netip.Prefix]bool
	for _, a := range snapshot.Network.Applications {
		if len(a.DomainRouters) == 0 {
			continue
		}
		for _, r := range a.Routes {
			for _, raw := range r.CIDRs {
				if p, err := netip.ParsePrefix(raw); err == nil && p.IsSingleIP() && !p.Addr().Is4In6() {
					if guards == nil {
						guards = map[netip.Prefix]bool{}
					}
					guards[p] = true
				}
			}
		}
	}
	return guards
}

// Allow the local address, a full set of peers and retained guards from
// the previous map during replacement. Resource guards share this budget.
const DefaultMaxProtected = 1024
