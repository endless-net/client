//go:build linux || windows

package dataplane

import (
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	contract "github.com/endless-net/coordinator/api/enrollment"
)

var dnsFilterPlatform = sync.OnceValue(nativeDNSFilterPlatform)

func compileNativeDNS(m contract.NetworkMapSnapshot, current func(time.Time) bool) (connectivity.DNSRoutes, error) {
	routes, err := connectivity.CompileMapDNS(m, current)
	if err == nil && m.Network.DNSConfig != nil && m.Network.DNSConfig.PublicFilter != nil && !dnsFilterPlatform() {
		routes = routes.WithoutPublicFilter()
	}
	return routes, err
}
