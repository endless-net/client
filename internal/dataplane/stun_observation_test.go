package dataplane

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"log/slog"
	"net/netip"
	"slices"
	"testing"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestBindingTimeoutKeepsUnexpiredMapping(t *testing.T) {
	server := netip.MustParseAddrPort("192.0.2.1:3478")
	mapping := netip.MustParseAddrPort("198.51.100.8:47994")
	now := time.Now()
	observation := &stunObservation{public: mapping, observed: now.Add(-5 * time.Second), requested: now.Add(-4 * time.Second), transaction: stunTransaction{server: server}}
	var logs bytes.Buffer
	var outcomes []string
	socket := sessionUDP{logger: slog.New(slog.NewJSONHandler(&logs, nil)), port: 60633, discoveries: map[netip.AddrPort]*stunObservation{server: observation}, reportBinding: func(outcome string) { outcomes = append(outcomes, outcome) }}
	socket.discover(server)
	socket.discover(server)
	if !slices.Equal(outcomes, []string{"timeout"}) || !slices.Equal(socket.mappings(), []netip.AddrPort{mapping}) || socket.port != 60633 {
		t.Fatal("timeout changed unexpired mapping, port or repeated diagnostic")
	}
	observation.observed = now.Add(-stunMappingTTL)
	if logs.Len() != 0 {
		t.Fatal("unexpired mapping reported as removed")
	}
	if len(socket.mappings()) != 0 {
		t.Fatal("expired mapping remained eligible")
	}
	socket.mappings()
	socket.discover()
	var event map[string]any
	if err := json.Unmarshal(logs.Bytes(), &event); err != nil {
		t.Fatalf("expected one expiry event: %v", err)
	}
	if event["reason"] != "expired" || event["mapped_endpoint"] != mapping.String() || event["stun_server"] != server.String() {
		t.Fatal(event)
	}
}

func TestPublishAllSTUNMappingsFromMap(t *testing.T) {
	f := newCandidateFixture(t)
	servers := []coordinator.STUNEndpoint{
		{ID: "first", Addr: "192.0.2.1:3478"},
		{ID: "second", Addr: "192.0.2.2:3478"},
		{ID: "third", Addr: "192.0.2.3:3478"},
	}
	f.snapshot.STUNEndpoints = servers
	cursor := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.refresh(t, &cursor)
	snap, err := f.verified.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	bind := &packetBind{inertBind: &inertBind{}}
	socket := &sessionUDP{Bind: bind, port: 58707}
	g := transportSupervisor{config: supervisorConfig{sessionUDP: socket}, applied: true, current: f.verified, snapshot: snap, lease: f.lease, clock: f.clock, generation: 1}
	g.discoverSTUN()
	if len(bind.sent) != len(servers) {
		t.Fatalf("sent %d Binding requests for %d servers", len(bind.sent), len(servers))
	}
	mappings := []netip.AddrPort{
		netip.MustParseAddrPort("198.51.100.1:1297"),
		netip.MustParseAddrPort("203.0.113.2:58707"),
		netip.MustParseAddrPort("198.51.100.1:1297"),
	}
	for i := len(servers) - 1; i >= 0; i-- {
		endpoint, err := bind.ParseEndpoint(servers[i].Addr)
		if err != nil {
			t.Fatal(err)
		}
		var reply [32]byte
		copy(reply[:20], bind.sent[i])
		binary.BigEndian.PutUint16(reply[:2], 0x0101)
		binary.BigEndian.PutUint16(reply[2:4], 12)
		binary.BigEndian.PutUint16(reply[20:22], 0x0020)
		binary.BigEndian.PutUint16(reply[22:24], 8)
		reply[25] = 1
		binary.BigEndian.PutUint16(reply[26:28], mappings[i].Port()^0x2112)
		ip := mappings[i].Addr().As4()
		binary.BigEndian.PutUint32(reply[28:], binary.BigEndian.Uint32(ip[:])^0x2112a442)
		if !socket.acceptSTUN(endpoint, reply[:]) {
			t.Fatalf("unrecognized reply from %s", servers[i].Addr)
		}
	}
	g.publishListeners()
	ad := g.advertisement()
	if len(ad.Endpoints) != 2 || ad.Endpoints[0].Endpoint != mappings[0].String() || ad.Endpoints[1].Endpoint != mappings[1].String() {
		t.Fatalf("unexpected published endpoints: %v", ad.Endpoints)
	}
}

func TestDirectMappedSourceSurvivesSupervisorMapHandoff(t *testing.T) {
	f := newCandidateFixture(t)
	server := netip.MustParseAddrPort("192.0.2.1:3478")
	public := netip.MustParseAddrPort("198.51.100.1:1297")
	source := netip.MustParseAddr("192.0.2.9")
	f.snapshot.STUNEndpoints = []coordinator.STUNEndpoint{{ID: "first", Addr: server.String()}}
	cursor := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.refresh(t, &cursor)
	socket := &sessionUDP{port: 58707, discoveries: map[netip.AddrPort]*stunObservation{
		server: {public: public, mappedSource: source, requested: time.Now(), observed: time.Now()},
	}}
	channel := &sessionChannel{session: socket, port: socket.port}
	g := transportSupervisor{config: supervisorConfig{sessionUDP: socket}, current: f.verified, applied: true, lease: f.lease}
	cursor = f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.refresh(t, &cursor)
	g.discoverSTUN()
	if channel.source(public) != source {
		t.Fatal("confirmed NAT source lost before the supervisor adopted the next map")
	}
	g.current = f.verified
	var err error
	g.snapshot, err = g.current.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	g.discoverSTUN()
	if channel.source(public) != source {
		t.Fatal("unchanged STUN server lost its mapping")
	}
	g.snapshot.STUNEndpoints = nil
	g.discoverSTUN()
	if channel.source(public).IsValid() {
		t.Fatal("withdrawn STUN server retained its mapping")
	}
}
