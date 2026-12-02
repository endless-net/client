package dataplane

import (
	"context"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
)

func TestDirectHintPairStartsFreshSearch(t *testing.T) {
	for _, scenario := range []struct {
		name        string
		local       string
		reconnect   bool
		reboot      bool
		hintApplies bool
	}{
		{"reconnect with new port", "192.0.2.10:52821", true, false, true},
		{"cold start with new STUN mapping", "192.0.2.11:53821", false, true, true},
		{"cold start with no analogous mapping", "10.0.2.10:52821", false, true, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			f := newCandidateFixture(t)
			store, backend := hintStoreFixture(t, f)
			const localLAN = "10.0.1.10:52821"
			const announcedPeer = "192.0.2.20:51820"
			const currentPeer = "192.0.2.30:51832"
			contextDigest := strings.Repeat("1", 64)
			sample, err := f.clock.Sample()
			if err != nil {
				t.Fatal(err)
			}
			keys, _, err := hintKeys(f.verified, f.profile.ID, contextDigest, sample.Wall)
			if err != nil || len(keys) != 1 {
				t.Fatal("missing permitted profile", err)
			}
			hint := state.TransportHint{
				Key: keys[0], SucceededAt: sample.Wall, ExpiresAt: sample.Wall.Add(state.TransportHintTTL),
				StableSpan: 5 * time.Second, SuccessfulProbes: 3,
				Route: state.TransportHintRoute{
					Local: netip.MustParseAddrPort("192.0.2.10:51821"), Peer: netip.MustParseAddrPort(announcedPeer),
					ConfirmedPeer: netip.MustParseAddrPort("192.0.2.30:51831"), InitiatorOpensFirst: true,
				},
			}
			stored, err := store.Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer clearHintStoreKeys(stored)
			err = store.Update(t.Context(), stored.Revision, func(next *state.State) error {
				return next.RecordTransportSuccess(hint, sample.Wall)
			})
			if err != nil {
				t.Fatal(err)
			}
			if scenario.reconnect {
				for i, intent := range []state.DesiredIntent{state.IntentDisconnected, state.IntentConnected} {
					current, err := store.Load(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					defer clearHintStoreKeys(current)
					err = store.Update(t.Context(), current.Revision, func(next *state.State) error {
						profile := next.Profiles[f.profile.ID]
						_, err := profile.Connection.AcceptIntent(intent, sample.Wall.Add(time.Duration(i+1)*time.Second))
						f.profile.Connection = profile.Connection
						return err
					})
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			if scenario.reboot {
				store = openHintTestStore(t, backend)
				f.clock = &probeClock{sample: connectivity.ClockSample{
					Wall: sample.Wall.Add(3 * time.Second), Uptime: time.Second, UpperUptime: time.Second, Epoch: "test-reboot",
				}}
			} else {
				f.clock.advance(3*time.Second, 3*time.Second)
			}
			generation := f.profile.Connection.Generation
			f.lease, err = connectivity.NewLease(t.Context(), f.clock, f.profile.ID, generation)
			if err != nil {
				t.Fatal(err)
			}
			plan := f.snapshot.Peers[0].Transport
			localTransport := f.snapshot.Node.Transport
			f.snapshot.Peers[0].Transport, f.snapshot.Node.Transport = nil, nil
			f.refresh(t, nil)
			source := func(context.Context, []byte) (string, error) { return contextDigest, nil }
			bootstrap := transportHintRuntime{ctx: t.Context(), store: store, lease: f.lease, clock: f.clock,
				profile: f.profile.ID, generation: generation, source: source}
			result, err := bootstrap.operate(t.Context(), f.verified, nil, false, state.DirectUDPBind{})
			if err != nil || len(result.preferred) != 0 {
				t.Fatal("startup map made an unoffered route eligible", err)
			}
			previous := f.verified.Cursor()
			f.snapshot.Peers[0].Transport, f.snapshot.Node.Transport = plan, localTransport
			f.snapshot.Revision.Network++
			f.snapshot.Network.Revision++
			f.clock.advance(time.Millisecond, time.Millisecond)
			offer := &plan.Profiles[0]
			f.snapshot.Node.Transport.IntentGeneration, plan.LocalIntentGeneration = generation, generation
			localAd := f.snapshot.Node.Transport.Endpoints[0]
			f.snapshot.Node.Transport.Endpoints = append(f.snapshot.Node.Transport.Endpoints, localAd)
			f.snapshot.Node.Transport.Endpoints[0].Endpoint, f.snapshot.Node.Transport.Endpoints[1].Endpoint = localLAN, scenario.local
			peerAd := plan.PeerAdvertisement.Endpoints[0]
			peerAd.Endpoint = currentPeer
			plan.PeerAdvertisement.Endpoints = append(plan.PeerAdvertisement.Endpoints, peerAd)
			offer.LocalEndpoints, offer.PeerEndpoints = []string{localLAN, scenario.local}, []string{announcedPeer, currentPeer}
			f.refresh(t, &previous)

			packets, _ := switchFixture(t, f)
			budget, err := newTransportBudget(1)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			g := &transportSupervisor{
				ctx: ctx, current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock,
				profile: f.profile.ID, generation: generation, private: f.profile.Keys.WireGuardPrivate, packets: packets, budget: budget,
				config: supervisorConfig{signals: testSignalPath{}, mtu: 576, listenCandidate: func(_, _ string, _ uint16) (candidateSocket, error) {
					return &searchSocket{newCandidateSocketFixture(), netip.MustParseAddrPort(scenario.local)}, nil
				}},
			}
			g.hints = newTransportHintRuntime(ctx, store, f.clock, f.lease, f.profile.ID, generation, g.private, source, func() {})
			defer func() { cancel(); <-g.hints.done }()
			p := &supervisedRelay{route: &peerRoute{}, scope: packets.pairs["peer"]}
			if err := g.startSearch(p); err != nil {
				t.Fatal(err)
			}
			defer g.finishSearch(p, false, "test cleanup")
			deadline := time.Now().Add(time.Second)
			for {
				_, ready := g.hints.lookup(p.search.hintEpoch, f.verified)
				if ready {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("hint lookup did not finish")
				}
				time.Sleep(time.Millisecond)
			}
			g.tickSearch(p)
			s := p.search
			if s == nil || s.negotiation == nil || s.hintActive != scenario.hintApplies || p.route.Current() == peerRouteDirect {
				t.Fatal("unexpected first trial or Direct selected without fresh proof")
			}
			if !scenario.hintApplies {
				if want := preferredPairOrdinal(*offer, 0); s.negotiation.assignment.index != want {
					t.Fatal("stale hint displaced normal enumeration")
				}
				return
			}
			if a := s.negotiation.assignment; a.localEndpoint != scenario.local || a.peerEndpoint != currentPeer || !s.negotiation.initiatorOpensFirst() {
				t.Fatal("first trial did not reconstruct the confirmed pair and opening order", a.index)
			}
			wantPort := netip.MustParseAddrPort(scenario.local).Port()
			s.candidate.bind.mu.Lock()
			actualPort := s.candidate.bind.port
			s.candidate.bind.mu.Unlock()
			if actualPort != wantPort || p.nextPair[offer.Profile.ID] != 0 {
				t.Fatal("cached trial reused the old socket or advanced the regular cursor")
			}
			for i := uint32(0); i < 2*uint32(len(offer.LocalEndpoints)*len(offer.PeerEndpoints)); i++ {
				ordinal := preferredPairOrdinal(*offer, i)
				if s.hintPair.matches(*offer, ordinal) {
					continue
				}
				g.releaseCandidate(p, true, "simulated probe failure")
				f.clock.advance(3*time.Second, 3*time.Second)
				g.tickSearch(p)
				if s.negotiation == nil || s.hintActive || s.negotiation.assignment.index != ordinal {
					t.Fatalf("ordinary enumeration after failure did not reach ordinal %d", ordinal)
				}
			}
			g.releaseCandidate(p, true, "simulated probe failure")
			g.tickSearch(p)
			if p.search != nil {
				t.Fatal("search repeated a fully tried pair")
			}
		})
	}
}
