package dataplane

import (
	"context"
	"time"

	"github.com/endless-net/client/internal/connectivity"
)

func waitAndroidLeaseEnd(ctx context.Context, lease *connectivity.Lease, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Refresh pauses packet I/O while installing the map. Only a
			// terminal lease state should tear down the tunnel.
			p := lease.Permissions()
			if p.Inactive || p.Revoked || p.ClockUnsafe {
				return
			}
		}
	}
}
