package dataplane

import (
	"net/netip"
	"slices"
	"testing"
	"time"
)

func TestBindingTimeoutKeepsUnexpiredMapping(t *testing.T) {
	server := netip.MustParseAddrPort("192.0.2.1:3478")
	mapping := netip.MustParseAddrPort("198.51.100.8:47994")
	now := time.Now()
	var outcomes []string
	socket := sessionUDP{port: 60633, server: server, public: mapping, observed: now.Add(-5 * time.Second), requested: now.Add(-4 * time.Second), transaction: stunTransaction{server: server}, reportBinding: func(outcome string) { outcomes = append(outcomes, outcome) }}
	socket.discover(server)
	socket.discover(server)
	if !slices.Equal(outcomes, []string{"timeout"}) || socket.mapping() != mapping || socket.port != 60633 {
		t.Fatal("timeout changed unexpired mapping, port or repeated diagnostic")
	}
	socket.observed = now.Add(-30 * time.Second)
	if socket.mapping().IsValid() {
		t.Fatal("expired mapping remained eligible")
	}
}
