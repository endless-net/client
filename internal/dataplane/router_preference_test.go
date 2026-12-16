package dataplane

import (
	"bytes"
	"encoding/base64"

	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	c "github.com/endless-net/coordinator/api/enrollment"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestRouterPreference(t *testing.T) {
	f, _, app := peerDNSFixture(t, false)
	snap, _ := f.verified.Snapshot()
	end := snap.MapSignature.IssuedAt.Add(time.Hour)
	snap.Peers[0].EndpointExpiresAt = &end
	app.DomainRouters[0].ExpiresAt = end
	a := app.Connectors[0]
	b := c.ServiceHost{NodeID: "other", PublicKey: base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{27}, 32))}
	second := snap.Peers[0]
	second.ID, second.PublicKey = b.NodeID, b.PublicKey
	second.AllowedIPs = []string{"100.70.0.3/32"}
	snap.Peers = append(snap.Peers, second)
	app.Connectors = append(app.Connectors, b)
	r := app.DomainRouters[0]
	r.Connector = b
	app.DomainRouters = append(app.DomainRouters, r)
	for _, grant := range app.DomainRouters {
		app.Routes = append(app.Routes, c.ApplicationRoute{Connector: grant.Connector, Metric: 1, ExpiresAt: grant.ExpiresAt, CIDRs: []string{"18.235.169.113/32"}})
	}
	snap.Network.Applications[0] = app
	var p routerPreferences
	now := snap.MapSignature.IssuedAt
	status := func(h c.ServiceHost, ms int) *clientv0.PeerTransportStatus {
		at := timestamppb.New(now)
		kind := clientv0.PathKind_PATH_KIND_DIRECT
		return &clientv0.PeerTransportStatus{PeerId: h.NodeID, SelectedPath: kind, CheckedAt: at, SelectedCandidate: &clientv0.PathCandidate{Kind: kind, CheckedAt: at, Rtt: durationpb.New(time.Duration(ms) * time.Millisecond)}}
	}
	check := func(expected c.ServiceHost) {
		t.Helper()
		if p.choice(app.ID) != expected {
			t.Fatal("choice", p.choice(app.ID), expected)
		}
		paths, err := preferredResourcePaths(snap, nil, p.choice)
		if err != nil || len(paths) != 1 || paths[0].Route.Connector != expected {
			t.Fatal("wrong packet route", err, paths)
		}
	}
	p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 80), status(b, 90)}, now)
	check(a)
	if paths, err := preferredResourcePaths(snap, nil, p.choice); err != nil {
		t.Fatal(err)
	} else if keys, err := primaryPrefixes(snap, paths); err != nil || len(keys) != 1 || len(keys[a.PublicKey]) != 1 {
		t.Fatal(keys, err)
	}
	for range 20 {
		now = now.Add(100 * time.Millisecond)
		p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 80), status(b, 70)}, now)
	}
	check(a)
	for range 35 {
		now = now.Add(100 * time.Millisecond)
		p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 100), status(b, 20)}, now)
	}
	check(b)
	for range 35 {
		now = now.Add(100 * time.Millisecond)
		p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 10), status(b, 130)}, now)
	}
	check(b)
	now = now.Add(31 * time.Second)
	p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 10), status(b, 130)}, now)
	check(a)
	p.observe(snap, []*clientv0.PeerTransportStatus{status(b, 130)}, now)
	check(b)
	if paths, err := preferredResourcePaths(snap, nil, p.choice); err != nil {
		t.Fatal(err)
	} else if keys, err := primaryPrefixes(snap, paths); err != nil || len(keys) != 1 || len(keys[b.PublicKey]) != 1 {
		t.Fatal(keys, err)
	}
	// Only the existing connection may benefit from the hold.
	relay := func(h c.ServiceHost) *clientv0.PeerTransportStatus {
		v := status(h, 0)
		v.SelectedPath = clientv0.PathKind_PATH_KIND_RELAY
		v.SelectedCandidate = nil
		return v
	}
	now = now.Add(time.Second)
	p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 1), relay(b)}, now)
	check(b)
	now = now.Add(30 * time.Second)
	p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 1), relay(b)}, now)
	check(a)
	now = now.Add(time.Second)
	p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 0), status(b, 1)}, now)
	check(a)
	now = now.Add(30 * time.Second)
	p.observe(snap, []*clientv0.PeerTransportStatus{status(a, 0), status(b, 1)}, now)
	check(b)
}

func TestRouterPreferenceLossBypassesDebounce(t *testing.T) {
	now := connectivity.ClockSample{Epoch: "boot", Wall: time.Now(), Uptime: time.Second, UpperUptime: time.Second}
	host := c.ServiceHost{NodeID: "peer"}
	proof := resourceObservation{received: now, checked: now.Wall}
	state := resourcePathState{lastResourceSwitch: now, switchedProofs: map[c.ServiceHost]resourceObservation{host: proof}, resourceEvidence: map[c.ServiceHost]resourceObservation{host: proof}}
	if !state.holdSelection(now, time.Second) {
		t.Fatal("unstable")
	}
	delete(state.resourceEvidence, host)
	if state.holdSelection(now, time.Second) {
		t.Fatal("retained lost path")
	}
}

func TestRouterPreferenceNewPathJitter(t *testing.T) {
	m := routeMeasurement{deviation: float64(50 * time.Millisecond)}
	now := time.Now()
	m.add(now, 10*time.Millisecond)
	m.add(now, 100*time.Millisecond)
	if m.mean != float64(10*time.Millisecond) || m.deviation != float64(50*time.Millisecond) {
		t.Fatal(m)
	}
}

func TestRouterPreferenceRelayHold(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		direct  bool
		seconds int
		hold    bool
	}{
		{"", true, 29, true}, {"", true, 30, false}, {"0", true, 0, false}, {"2m", false, 90, true}, {"never", true, 3600, true}, {"never", false, 30, false}, {"-5s", true, 29, true}, {"invalid", true, 30, false},
	} {
		if relayHold(tc.raw, tc.direct, time.Duration(tc.seconds)*time.Second) != tc.hold {
			t.Error(tc)
		}
	}
}
