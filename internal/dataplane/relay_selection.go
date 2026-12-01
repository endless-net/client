package dataplane

import (
	"context"
	"errors"
	"slices"
	"sort"
	"sync"
	"time"

	relay "github.com/endless-net/relay/api/wire"
)

// Measure TCP setup on the same underlay used by the TLS transport. No relay
// credentials are sent until a candidate is selected for an authenticated dial.
func (c RelayConfig) relayConnectTime(ctx context.Context, address string) (time.Duration, error) {
	started := time.Now()
	dialer := c.underlayDialer(0)
	if dialer == nil {
		return 0, ErrRelay
	}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return 0, err
	}
	elapsed := time.Since(started)
	_ = conn.Close()
	return elapsed, nil
}

func chooseRelay(ctx context.Context, edges []relay.Endpoint, selected string, timeout time.Duration,
	measure func(context.Context, string) (time.Duration, error),
	open func(context.Context, string) (*RelayTransport, error),
) (*RelayTransport, error) {
	dial := func(id string) (*RelayTransport, error) {
		attempt, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return open(attempt, id)
	}
	var candidates []relay.Endpoint
	for _, edge := range edges {
		if edge.ID != selected {
			candidates = append(candidates, edge)
			continue
		}
		transport, err := dial(selected)
		if err == nil || ctx.Err() != nil || errors.Is(err, ErrNoAuthority) {
			return transport, err
		}
	}
	if len(candidates) == 1 {
		return dial(candidates[0].ID)
	}

	// A signed map admits at most eight endpoints. Probe them concurrently so
	// one unreachable endpoint costs at most one measurement timeout.
	type measurement struct {
		endpoint relay.Endpoint
		elapsed  time.Duration
		err      error
	}
	results := make([]measurement, len(candidates))
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var wg sync.WaitGroup
	for i, edge := range candidates {
		wg.Go(func() {
			elapsed, err := measure(probeCtx, edge.Addr)
			results[i] = measurement{edge, elapsed, err}
		})
	}
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	results = slices.DeleteFunc(results, func(m measurement) bool { return m.err != nil })
	sort.Slice(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if a.elapsed != b.elapsed {
			return a.elapsed < b.elapsed
		}
		if a.endpoint.Priority != b.endpoint.Priority {
			return a.endpoint.Priority < b.endpoint.Priority
		}
		return a.endpoint.ID < b.endpoint.ID
	})
	for _, m := range results {
		transport, err := dial(m.endpoint.ID)
		if err == nil || ctx.Err() != nil || errors.Is(err, ErrNoAuthority) {
			return transport, err
		}
	}
	return nil, ErrRelay
}
