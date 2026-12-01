package dataplane

import (
	"context"
	"errors"
	"net"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	relay "github.com/endless-net/relay/api/wire"
)

func TestRelaySelectionMeasuresOnlyWithoutAReachableSelection(t *testing.T) {
	edges := []relay.Endpoint{{ID: "far", Addr: "far"}, {ID: "near", Addr: "near"}, {ID: "middle", Addr: "middle"}}
	delay := map[string]time.Duration{"far": 90 * time.Millisecond, "near": 5 * time.Millisecond, "middle": 20 * time.Millisecond}
	for _, test := range []struct {
		name, selected, failed string
		dials                  []string
		probes                 int32
	}{
		{"initial nearest", "", "", []string{"near"}, 3},
		{"renewal sticks even if another is closer", "middle", "", []string{"middle"}, 0},
		{"failed selection triggers fresh ranking", "near", "near", []string{"near", "middle"}, 2},
		{"removed selection triggers fresh ranking", "removed", "", []string{"near"}, 3},
		{"fast TCP but unavailable relay service", "", "near", []string{"near", "middle"}, 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			var probes atomic.Int32
			var dials []string
			ready := new(RelayTransport)
			transport, err := chooseRelay(t.Context(), edges, test.selected, time.Second,
				func(_ context.Context, addr string) (time.Duration, error) { probes.Add(1); return delay[addr], nil },
				func(_ context.Context, id string) (*RelayTransport, error) {
					dials = append(dials, id)
					if id == test.failed {
						return nil, ErrRelay
					}
					return ready, nil
				})
			if err != nil || transport != ready || !slices.Equal(dials, test.dials) || probes.Load() != test.probes {
				t.Fatalf("dials=%v probes=%d err=%v", dials, probes.Load(), err)
			}
		})
	}
}

func TestRelayMeasurementUsesConfiguredUnderlay(t *testing.T) {
	blocked := errors.New("socket rejected by underlay")
	config := RelayConfig{UnderlayDialer: func(time.Duration) *net.Dialer {
		return &net.Dialer{Control: func(string, string, syscall.RawConn) error { return blocked }}
	}}
	_, err := config.relayConnectTime(t.Context(), "127.0.0.1:1")
	if !errors.Is(err, blocked) {
		t.Fatalf("measurement bypassed configured underlay: %v", err)
	}
}
