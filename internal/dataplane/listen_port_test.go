package dataplane

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/tunnel-go/wireguard/conn"
	"github.com/endless-net/tunnel-go/wireguard/device"
)

type faultyPortBind struct {
	*inertBind
	mode          string
	opens, closes int
}

type cachedPortBind struct {
	*inertBind
	busy  uint16
	opens []uint16
}

func (b *cachedPortBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.opens = append(b.opens, port)
	if port != 0 && port == b.busy {
		return nil, 0, errUDPPortUnavailable
	}
	if port == 0 {
		port = 59899
	}
	return b.inertBind.Open(port)
}

func TestSessionListenPortAfterColdStart(t *testing.T) {
	f := newCandidateFixture(t)
	store, backend := hintStoreFixture(t, f)
	runtime := transportHintRuntime{ctx: t.Context(), store: store, lease: f.lease, clock: f.clock,
		profile: f.profile.ID, generation: f.profile.Connection.Generation,
		source: func(context.Context, []byte) (string, error) { return "", ErrNoAuthority }}
	sample, err := f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	const cachedPort = 52888
	if _, err := runtime.operate(t.Context(), f.verified, nil, false, state.DirectUDPBind{Port: cachedPort, ConfirmedAt: sample.Wall}); err != nil {
		t.Fatal(err)
	}
	stored, err := openHintTestStore(t, backend).Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer clearHintStoreKeys(stored)
	profile := stored.Profiles[f.profile.ID]
	for _, tt := range []struct {
		name        string
		fixed, busy uint16
		random      bool
		want        uint16
		attempts    []uint16
	}{
		{name: "reuse saved bind", want: cachedPort, attempts: []uint16{cachedPort}},
		{name: "busy cached port", busy: cachedPort, want: 59899, attempts: []uint16{cachedPort, 0}},
		{name: "explicit port", fixed: 53000, want: 53000, attempts: []uint16{53000}},
		{name: "busy explicit port", fixed: 53000, busy: 53000, attempts: []uint16{53000}},
		{name: "random port skips cache", random: true, want: 59899, attempts: []uint16{0}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bind := &cachedPortBind{inertBind: &inertBind{}, busy: tt.busy}
			socket := &sessionUDP{Bind: bind, preferredPort: preferredSessionPort(profile, tt.random)}
			engine, err := NewEngine(newInertTUN(), socket, 4, tt.fixed, engineLease(t))
			if err != nil {
				t.Fatal(err)
			}
			defer engine.Close()
			snapshot, key := engineMap(t)
			err = engine.apply(t.Context(), snapshot, key)
			if tt.want == 0 {
				if err != ErrEngine {
					t.Fatal("busy explicit port did not fail", err)
				}
			} else if port, portErr := engine.BoundPort(); err != nil || portErr != nil || port != tt.want {
				t.Fatal("wrong bound port", port, err, portErr)
			}
			if !slices.Equal(bind.opens, tt.attempts) {
				t.Fatal("wrong bind attempts", bind.opens)
			}
		})
	}
}

func TestPrimaryConfirmationSavesSharedListenPort(t *testing.T) {
	f := newCandidateFixture(t)
	packets, _ := switchFixture(t, f)
	socket := &sessionUDP{Bind: &inertBind{}}
	const port = 52901
	engine, err := NewEngine(newInertTUN(), socket, 4, port, f.lease)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	if err := engine.Apply(t.Context(), f.verified, f.profile.Keys.WireGuardPrivate); err != nil {
		t.Fatal(err)
	}
	hints := &transportHintRuntime{wake: make(chan struct{}, 1)}
	g := &transportSupervisor{lease: f.lease, current: f.verified, snapshot: f.snapshot, packets: packets, primary: engine,
		config: supervisorConfig{sessionUDP: socket}, hints: hints}
	sample, err := f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	configured := engine.direct.config.Load()
	if len(configured.peers) != 1 {
		t.Fatal("expected a configured primary peer")
	}
	for key, peer := range configured.peers {
		engine.direct.session(key, device.PeerSessionEstablished, true)
		g.publishTransportStatus(sample)
		if hints.port.Port != 0 {
			t.Fatal("engine start or handshake alone saved a port")
		}
		engine.direct.authenticated(key, peer.endpoint, configured, sample.Wall)
	}
	g.publishTransportStatus(sample)
	if hints.port.Port != port || !hints.port.ConfirmedAt.Equal(sample.Wall) {
		t.Fatal("primary Direct confirmation did not record bound UDP port", hints.port)
	}
}

func (b *faultyPortBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.opens++
	fns, actual, err := b.inertBind.Open(port)
	if err != nil {
		return fns, actual, err
	}
	switch b.mode {
	case "ephemeral":
		if port == 0 {
			actual = 51991
		}
	case "different":
		actual++
	case "empty":
		fns = nil
	case "nil-receive":
		fns[0] = nil
	case "error":
		return fns, actual, errors.New("raw bind detail must not escape")
	}
	return fns, actual, nil
}
func (b *faultyPortBind) Close() error { b.closes++; return b.inertBind.Close() }

func TestEngineFixedListenPortIsAcknowledgedAndNotChangedByRefresh(t *testing.T) {
	m, private := engineMap(t)
	bind := &faultyPortBind{inertBind: &inertBind{}}
	e, err := NewEngine(newInertTUN(), bind, 4, 51821, engineLease(t))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if _, err := e.BoundPort(); err != ErrEngine {
		t.Fatal("unopened socket called bound", err)
	}
	if err := e.apply(context.Background(), m, private); err != nil {
		t.Fatal(err)
	}
	if port, err := e.BoundPort(); err != nil || port != 51821 || bind.opens != 1 {
		t.Fatal("configured port not acknowledged", port, err)
	}
	m.Peers[0].Endpoint = "192.0.2.42:51823"
	if err := e.apply(context.Background(), m, private); err != nil || bind.opens != 1 {
		t.Fatal("peer refresh rebound local socket", err)
	}
	e.Close()
	if port, err := e.BoundPort(); err != ErrClosed || port != 0 {
		t.Fatal("closed socket retained receipt", port, err)
	}
}

func TestEngineRejectsUnacknowledgedBindWithoutPortFallback(t *testing.T) {
	for _, mode := range []string{"different", "empty", "nil-receive", "error"} {
		t.Run(mode, func(t *testing.T) {
			tunnel := newInertTUN()
			bind := &faultyPortBind{inertBind: &inertBind{}, mode: mode}
			e, err := NewEngine(tunnel, bind, 4, 51820, engineLease(t))
			if err != nil {
				t.Fatal(err)
			}
			defer e.Close()
			m, private := engineMap(t)
			if err := e.apply(context.Background(), m, private); err != ErrEngine || bind.opens != 1 || bind.closes == 0 {
				t.Fatal("invalid bind receipt accepted/retried", err)
			}
			if _, err := e.BoundPort(); err != ErrClosed {
				t.Fatal("failed bind called listening", err)
			}
			select {
			case <-tunnel.done:
			default:
				t.Fatal("failed bind leaked owned TUN")
			}
		})
	}
}

func TestEngineReportsEphemeralPortThroughMapRefresh(t *testing.T) {
	bind := &faultyPortBind{inertBind: &inertBind{}, mode: "ephemeral"}
	engine, err := NewEngine(newInertTUN(), bind, 4, 0, engineLease(t))
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	snapshot, key := engineMap(t)
	for range 2 {
		if err := engine.apply(t.Context(), snapshot, key); err != nil {
			t.Fatal(err)
		}
		if port, err := engine.BoundPort(); port != 51991 || err != nil || bind.opens != 1 {
			t.Fatalf("port %d, opens %d: %v", port, bind.opens, err)
		}
	}
}
