package dataplane

import (
	"net/netip"
	"slices"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// Each group is shared by the connectors that can serve the same destination
// within one application. A connector added for failover does not acquire its
// own activity timestamp, so a group can still become idle.
type resourceWakeGroup map[string]time.Time

func resourceWakeGroups(m coordinator.NetworkMapSnapshot) (map[string][]resourceWakeGroup, error) {
	overlay, _ := netip.ParsePrefix(m.Network.CIDR)
	local := coordinator.ServiceHost{NodeID: m.Node.ID, PublicKey: m.Node.PublicKey}
	groups := make(map[string][]resourceWakeGroup)
	for _, app := range m.Network.Applications {
		if len(app.Routes) < 2 || slices.Contains(app.Connectors, local) {
			continue
		}
		byPrefix := make(map[netip.Prefix]resourceWakeGroup)
		for _, route := range app.Routes {
			if !route.ExpiresAt.After(m.MapSignature.IssuedAt) {
				continue
			}
			prefixes, err := connectivity.RouteDestinations(app, route, overlay)
			if err != nil {
				return nil, ErrConfiguration
			}
			for _, prefix := range prefixes {
				group := byPrefix[prefix]
				if group == nil {
					group = make(resourceWakeGroup)
					byPrefix[prefix] = group
				}
				group[route.Connector.NodeID] = route.ExpiresAt
			}
		}
		for _, group := range byPrefix {
			if len(group) < 2 {
				continue
			}
			for id := range group {
				groups[id] = append(groups[id], group)
			}
		}
	}
	return groups, nil
}
