package dataplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	relaywire "github.com/endless-net/relay/api/wire"
	"github.com/endless-net/tunnel-go/wireguard/conn"
	"github.com/endless-net/tunnel-go/wireguard/device"
)

func reverseSearchFixture(t *testing.T, a *candidateFixture) *candidateFixture {
	t.Helper()
	return reverseSearchPeer(t, a, a.snapshot.Peers[0], bytes.Repeat([]byte{84}, 32))
}

func reverseSearchPeer(t *testing.T, a *candidateFixture, remote coordinator.Peer, private []byte) *candidateFixture {
	t.Helper()
	var profile state.Profile
	raw, _ := json.Marshal(a.profile)
	if err := json.Unmarshal(raw, &profile); err != nil {
		t.Fatal(err)
	}
	keys, err := state.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	keys.WireGuardPrivate = private
	profile.Keys = keys
	fingerprint, err := keys.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	profile.Attempt.DeviceKeyHash, profile.Attempt.NodeID = fingerprint, remote.ID
	profile.Connection.Generation = remote.Transport.PeerAdvertisement.IntentGeneration
	b := &candidateFixture{clock: a.clock, profile: profile, mapKey: a.mapKey, trust: a.trust}
	local := a.snapshot.Node
	localAd := remote.Transport.PeerAdvertisement
	node := coordinator.Node{ID: remote.ID, NetworkID: "network", PublicKey: remote.PublicKey, AssignedIP: strings.TrimSuffix(remote.AllowedIPs[0], "/32"), ApprovalState: "approved", Status: "online", EndpointExpiresAt: remote.EndpointExpiresAt, Transport: &localAd}
	peer := coordinator.Peer{ID: local.ID, NetworkID: "network", PublicKey: local.PublicKey, Endpoint: "192.0.2.10:51821", EndpointGeneration: 1, EndpointExpiresAt: local.EndpointExpiresAt, AllowedIPs: []string{"100.70.0.1/32"}, ACLRestricted: true, ACLGrants: []coordinator.ACLGrant{{DestinationCIDRs: []string{"100.70.0.1/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 443}}}}}
	peer.Transport = &coordinator.PeerTransportPlan{Version: coordinator.PeerTransportPlanVersion, Availability: remote.Transport.Availability, AccountID: "account", NetworkID: "network", LocalProbeIPv4: remote.Transport.PeerProbeIPv4, PeerProbeIPv4: remote.Transport.LocalProbeIPv4, LocalNodeID: node.ID, LocalPublicKey: node.PublicKey, PeerNodeID: peer.ID, PeerPublicKey: peer.PublicKey, LocalIntentGeneration: profile.Connection.Generation, Revision: a.snapshot.Revision, IssuedAt: remote.Transport.IssuedAt, ExpiresAt: remote.Transport.ExpiresAt, PeerAdvertisement: *local.Transport, Profiles: append([]coordinator.TransportProfileOffer(nil), remote.Transport.Profiles...)}
	peer.Transport.PeerAdvertisement.Endpoints = []coordinator.TransportEndpoint{}
	for i := range peer.Transport.Profiles {
		offer := &peer.Transport.Profiles[i]
		offer.LocalEndpoints, offer.PeerEndpoints = offer.PeerEndpoints, offer.LocalEndpoints
		for _, ep := range local.Transport.Endpoints {
			if ep.ProfileID == offer.Profile.ID && ep.ProfileDigest == offer.Digest {
				peer.Transport.PeerAdvertisement.Endpoints = append(peer.Transport.PeerAdvertisement.Endpoints, ep)
			}
		}
	}
	b.snapshot = coordinator.NetworkMapSnapshot{Revision: a.snapshot.Revision, Network: a.snapshot.Network, Node: node, Peers: []coordinator.Peer{peer}}
	b.lease, err = connectivity.NewLease(t.Context(), b.clock, profile.ID, profile.Connection.Generation)
	if err != nil {
		t.Fatal(err)
	}
	b.refresh(t, nil)
	return b
}

type searchSocket struct {
	*candidateSocketFixture
	address netip.AddrPort
}

func (s *searchSocket) LocalAddr() net.Addr { return net.UDPAddrFromAddrPort(s.address) }

func TestTwoSupervisorsRecoverDirectWithActualAWGAfterFilteredWG(t *testing.T) {
	testTwoSupervisorsRecoverDirect(t, true, false, 0)
}

func TestDirectOverSecondLANAddressWithHealthyPrimary(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	testTwoSupervisorsThroughSelection(t, false, false, 0, backend, backend, false, nil, true)
}

func TestTwoSupervisorsRecoverDirectWithActualWG(t *testing.T) {
	testTwoSupervisorsRecoverDirect(t, false, false, 0)
}

func TestTwoSupervisorsPreferRememberedAWGAndStillProbeFresh(t *testing.T) {
	testTwoSupervisorsRecoverDirect(t, false, true, 0)
}

func TestTwoSupervisorsRecoverAWGDuringGlobalRevisionChurn(t *testing.T) {
	testTwoSupervisorsRecoverDirect(t, true, false, 2*time.Second)
}

func TestTwoSupervisorsRecoverRelayAndAWGWhenRevisionFasterThanRTT(t *testing.T) {
	testTwoSupervisorsRecoverDirect(t, true, false, 100*time.Millisecond)
}

func testTwoSupervisorsRecoverDirect(t *testing.T, filterWG, preferAWG bool, revisionInterval time.Duration) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	testTwoSupervisorsWithBudget(t, filterWG, preferAWG, revisionInterval, backend, backend)
}

type searchTestBackend struct {
	makeBudget func(int) (*transportBudget, error)
	expected   directPeerEngine
}

func productionSearchTestBudget(maxPeers int) (*transportBudget, error) {
	resources, err := NewTransportResources(maxPeers, nil)
	if err != nil {
		return nil, err
	}
	return resources.budget, nil
}

func testTwoSupervisorsWithBudget(t *testing.T, filterWG, preferAWG bool, revisionInterval time.Duration, firstBackend, secondBackend searchTestBackend) {
	t.Helper()
	testTwoSupervisorsThroughSelection(t, filterWG, preferAWG, revisionInterval, firstBackend, secondBackend, false, nil, false)
}

func sendNativeRoutedUDP(t *testing.T, remote *switchTUN) *net.UDPConn {
	t.Helper()
	udp, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(100, 70, 0, 2), Port: 443})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = udp.Close() })
	if _, err := udp.Write([]byte("selected-native-route")); err != nil {
		t.Fatal(err)
	}
	select {
	case packet := <-remote.output:
		if len(packet) < 28 || [4]byte(packet[12:16]) != [4]byte{100, 70, 0, 1} || !bytes.Equal(packet[28:], []byte("selected-native-route")) {
			t.Fatal("incorrect routed application packet at remote peer")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("selected native route failed to deliver application data")
	}
	return udp
}

type searchRouteFixture struct {
	refresh        func(connectivity.Map)
	verifyFallback func(*net.UDPConn)
}

func testTwoSupervisorsThroughSelection(t *testing.T, filterWG, preferAWG bool, revisionInterval time.Duration, firstBackend, secondBackend searchTestBackend, rejectRoute bool, setupRoute func(*testing.T, *candidateFixture, *supervisorConfig) searchRouteFixture, multipleLAN bool) {
	t.Helper()
	testDirectSelectionNetwork(t, filterWG, preferAWG, revisionInterval, firstBackend, secondBackend, rejectRoute, setupRoute, multipleLAN, nil)
}

type testSignalPath struct{ incoming, remote chan transport.Control }

func (s testSignalPath) Receive() <-chan transport.Control { return s.incoming }
func (s testSignalPath) Send(c transport.Control) error {
	select {
	case s.remote <- c:
		return nil
	default:
		return ErrTransportCapacity
	}
}

type testDropFirstCommitted struct {
	negotiationSignals
	dropped *atomic.Bool
}

func (s testDropFirstCommitted) Send(c transport.Control) error {
	if c.Kind == transport.Committed && s.dropped.CompareAndSwap(false, true) {
		return nil // The Coordinator call appeared successful to the sender.
	}
	return s.negotiationSignals.Send(c)
}

func TestDirectConnectsWithRelayUnavailable(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	exerciseDirectSelection(t, false, false, 0, backend, backend, false, nil, false, nil, directTestRelayUnavailable)
}

func TestLazyDirectWakesInitiatorAndDeliversSingleDatagram(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	t.Run("larger node starts after lost Wake", func(t *testing.T) {
		exerciseDirectSelection(t, false, false, 0, backend, backend, false, nil, false, nil, directTestLazyResponder)
	})
	t.Run("smaller node starts with Prepare", func(t *testing.T) {
		exerciseDirectSelection(t, false, false, 0, backend, backend, false, nil, false, nil, directTestLazyInitiator)
	})
}

type testLoseFirstWake struct {
	negotiationSignals
	lost *atomic.Bool
}

func (s testLoseFirstWake) Send(c transport.Control) error {
	if c.Kind == transport.Wake && s.lost.CompareAndSwap(false, true) {
		return connectivity.ErrUnavailable
	}
	return s.negotiationSignals.Send(c)
}

func TestTwoSupervisorsSelectDirectAfterLostCommitted(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	exerciseDirectSelection(t, false, false, 0, backend, backend, false, nil, false, nil, directTestLostCommitted)
}

func TestTwoSupervisorsRecoverAfterOnlyResponderLeavesDirect(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	exerciseDirectSelection(t, false, false, 0, backend, backend, false, nil, false, nil, directTestOneSidedLoss)
}

func testDirectSelectionNetwork(t *testing.T, filterWG, preferAWG bool, revisionInterval time.Duration, firstBackend, secondBackend searchTestBackend, rejectRoute bool, setupRoute func(*testing.T, *candidateFixture, *supervisorConfig) searchRouteFixture, multipleLAN bool, nat *fi2TestNAT) {
	exerciseDirectSelection(t, filterWG, preferAWG, revisionInterval, firstBackend, secondBackend, rejectRoute, setupRoute, multipleLAN, nat, directTestDefault)
}

type directTestScenario uint8

const (
	directTestDefault directTestScenario = iota
	directTestRelayUnavailable
	directTestOneSidedLoss
	directTestLostCommitted
	directTestLazyResponder
	directTestLazyInitiator
	directTestHairpin
	directTestLateLAN
)

func exerciseDirectSelection(t *testing.T, filterWG, preferAWG bool, revisionInterval time.Duration, firstBackend, secondBackend searchTestBackend, rejectRoute bool, setupRoute func(*testing.T, *candidateFixture, *supervisorConfig) searchRouteFixture, multipleLAN bool, nat *fi2TestNAT, scenario directTestScenario) {
	t.Helper()
	hairpin := scenario == directTestHairpin || scenario == directTestLateLAN
	var lanOpen atomic.Bool
	lanOpen.Store(scenario != directTestLateLAN)
	public := func(addr netip.AddrPort) netip.AddrPort {
		return netip.AddrPortFrom(netip.MustParseAddr("192.0.2.1"), addr.Port())
	}
	followerStarts := scenario == directTestLazyResponder
	lazy := followerStarts || scenario == directTestLazyInitiator
	relayOffline := scenario == directTestRelayUnavailable || scenario == directTestLostCommitted || lazy
	var wakeLost atomic.Bool
	qualified := make(chan string, 2)
	a := newCandidateFixture(t)
	var hostRoute searchRouteFixture
	if setupRoute != nil {
		a.clock.startRealTime()
		grant := &a.snapshot.Peers[0].ACLGrants[0]
		grant.AllowedPorts = append(grant.AllowedPorts, coordinator.ACLPort{Protocol: "udp", Port: 443})
	}
	caps := TransportCapabilities()
	a.snapshot.Node.Transport.Capabilities = caps
	a.snapshot.Node.Transport.Endpoints = []coordinator.TransportEndpoint{}
	a.snapshot.Peers[0].Transport.PeerAdvertisement.Capabilities = caps
	a.snapshot.Peers[0].Transport.PeerAdvertisement.Endpoints = []coordinator.TransportEndpoint{}
	profiles := []transport.Profile{cipherProfile(transport.WireGuard), cipherProfile(transport.AmneziaWG)}
	profiles[0].ID, profiles[1].ID = "plain", "obfuscated"
	if multipleLAN || nat != nil || hairpin {
		profiles = profiles[:1]
	}
	var offers []coordinator.TransportProfileOffer
	for _, profile := range profiles {
		digest, err := transport.ProfileDigest(profile)
		if err != nil {
			t.Fatal(err)
		}
		offers = append(offers, coordinator.TransportProfileOffer{Profile: profile, Digest: digest, LocalEndpoints: []string{}, PeerEndpoints: []string{}})
	}
	a.snapshot.Peers[0].Transport.LocalProbeIPv4 = "172.20.4.10"
	a.snapshot.Peers[0].Transport.PeerProbeIPv4 = "172.20.4.11"
	a.snapshot.Peers[0].Transport.Profiles = offers
	previous := a.verified.Cursor()
	a.clock.advance(time.Millisecond, time.Millisecond)
	a.snapshot.Revision.Network++
	a.snapshot.Network.Revision++
	a.refresh(t, &previous)
	b := reverseSearchFixture(t, a)
	if hairpin {
		b.snapshot.Peers[0].IngressACLGrants = a.snapshot.Peers[0].ACLGrants
		a.snapshot.Peers[0].IngressACLGrants = b.snapshot.Peers[0].ACLGrants
	}
	// Relay remains authorized throughout initial qualification, Direct recovery
	// and fallback. Credential expiry is a separate failure mode.
	transportPlanTTL := 2 * time.Minute
	if hairpin {
		transportPlanTTL = 5 * time.Minute
	}
	stunServer := netip.MustParseAddrPort("192.0.2.77:3478")
	discoveryTTL := transportPlanTTL + time.Minute
	for _, f := range []*candidateFixture{a, b} {
		if lazy {
			f.snapshot.Network.ClientSettings = &coordinator.MapClientSettings{SourceRevision: 2, LazyConnectionsEnabled: true}
		}
		if hairpin {
			f.snapshot.STUNEndpoints = []coordinator.STUNEndpoint{{ID: "test", Addr: stunServer.String()}}
		}
		f.planTTL = transportPlanTTL
		sample, _ := f.clock.Sample()
		discoveryExpiry := sample.Wall.Add(discoveryTTL)
		f.snapshot.Node.EndpointExpiresAt = &discoveryExpiry
		f.snapshot.Peers[0].EndpointExpiresAt = &discoveryExpiry
		f.withRelayLifetime(t, "relay.example:443", transportPlanTTL)
	}
	// Open the Relay transports only after Wintun DAD and initial WFP setup.
	// Their heartbeat and socket deadlines start as soon as Open returns.
	var routeConfig supervisorConfig
	if setupRoute != nil {
		hostRoute = setupRoute(t, a, &routeConfig)
	}
	offlineConfig := RelayConfig{DialTimeout: time.Second, IOTimeout: 2 * time.Second, HeartbeatInterval: time.Second, Now: time.Now}
	first, second := &RelayTransport{config: offlineConfig}, &RelayTransport{config: offlineConfig}
	if !relayOffline {
		var firstFrames, secondFrames <-chan *relaywire.ClientFrame
		var injectFirst, injectSecond func(string, []byte)
		first, _, firstFrames, injectFirst = relayPipeFixtureFor(t, a)
		second, _, secondFrames, injectSecond = relayPipeFixtureFor(t, b)
		bridge := func(source *RelayTransport, frames <-chan *relaywire.ClientFrame, inject func(string, []byte), node string) {
			go func() {
				for {
					select {
					case <-source.done:
						return
					case <-t.Context().Done():
						return
					case frame := <-frames:
						if revisionInterval > 0 && revisionInterval < time.Second {
							time.Sleep(3 * revisionInterval / 2)
						}
						inject(node, frame.Payload)
					}
				}
			}()
		}
		bridge(first, firstFrames, injectSecond, "node")
		bridge(second, secondFrames, injectFirst, "peer")
	}
	var networkMu sync.Mutex
	sockets := make(map[string]*searchSocket)
	var plainWrites, obfuscatedWrites, failedLANWrites int
	blockDirect := false
	stores := make(map[string]*state.Store)
	contextDigest := strings.Repeat("9", 64)
	windowsAddr := netip.MustParseAddrPort("192.0.2.10:20001")
	serverAddr := netip.MustParseAddrPort("192.0.2.20:21001")
	if multipleLAN || hairpin {
		windowsAddr = netip.MustParseAddrPort("10.1.0.10:20001")
		serverAddr = netip.MustParseAddrPort("10.1.0.20:21001")
	}
	listen := func(node string) func(string, string, uint16) (candidateSocket, error) {
		return func(_, profile string, _ uint16) (candidateSocket, error) {
			address := windowsAddr
			other := "peer"
			if node == "peer" {
				address = serverAddr
				other = "node"
			}
			networkMu.Lock()
			socket := &searchSocket{newCandidateSocketFixture(), address}
			sockets[node+"/"+profile] = socket
			networkMu.Unlock()
			inFlight := make(chan struct{}, portQueueFrames)
			socket.forward = func(packet candidateDatagram) error {
				networkMu.Lock()
				if multipleLAN && packet.address.Addr() == netip.MustParseAddr("10.0.0.20") {
					failedLANWrites++
				}
				if profile == "plain" {
					plainWrites++
					if filterWG {
						networkMu.Unlock()
						return nil
					}
				} else {
					obfuscatedWrites++
				}
				networkMu.Unlock()
				deliver := func() {
					networkMu.Lock()
					target := sockets[other+"/"+profile]
					blocked := blockDirect
					networkMu.Unlock()
					if blocked || target == nil || packet.address != target.address {
						return
					}
					select {
					case target.reads <- candidateDatagram{packet.raw, address}:
					case <-target.done:
					case <-t.Context().Done():
					default: // UDP receive-buffer overflow drops, never blocks Send.
					}
				}
				if revisionInterval > 0 && revisionInterval < time.Second {
					select {
					case inFlight <- struct{}{}:
					default:
						return nil
					}
					go func() {
						defer func() { <-inFlight }()
						timer := time.NewTimer(3 * revisionInterval / 2)
						defer timer.Stop()
						select {
						case <-timer.C:
							deliver()
						case <-socket.done:
						case <-t.Context().Done():
						}
					}()
				} else {
					deliver()
				}
				return nil
			}
			return socket, nil
		}
	}
	inboxes := map[netip.AddrPort]chan peerDatagram{windowsAddr: make(chan peerDatagram, 64), serverAddr: make(chan peerDatagram, 64)}
	signalA, signalB := make(chan transport.Control, 64), make(chan transport.Control, 64)
	var failedA, failedB atomic.Bool
	var droppedCommitted atomic.Bool
	start := func(f *candidateFixture, connection *RelayTransport, backend searchTestBackend) (*transportSupervisor, *packetSwitch, *switchTUN) {
		store, _ := hintStoreFixture(t, f)
		stores[f.snapshot.Node.ID] = store
		if preferAWG || filterWG || hairpin {
			sample, _ := f.clock.Sample()
			keys, _, err := hintKeys(f.verified, f.profile.ID, contextDigest, sample.Wall)
			if err != nil {
				t.Fatal(err)
			}
			v, err := store.Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer clearHintStoreKeys(v)
			if err := store.Update(t.Context(), v.Revision, func(next *state.State) error {
				for _, key := range keys {
					if hairpin || preferAWG && key.Engine == transport.AmneziaWG || filterWG && key.Engine == transport.WireGuard {
						h := state.TransportHint{Key: key, SucceededAt: sample.Wall, ExpiresAt: sample.Wall.Add(state.TransportHintTTL), StableSpan: 5 * time.Second, SuccessfulProbes: 3}
						if preferAWG || hairpin {
							local, peer := windowsAddr, serverAddr
							if f == b {
								local, peer = peer, local
							}
							if hairpin {
								local, peer = public(local), public(peer)
							}
							h.Route = state.TransportHintRoute{Local: local, Peer: peer, ConfirmedPeer: peer}
						}
						return next.RecordTransportSuccess(h, sample.Wall)
					}
				}
				return state.ErrCorrupt
			}); err != nil {
				t.Fatal(err)
			}
		}
		packets, native := switchFixture(t, f)
		budget, err := backend.makeBudget(1)
		if err != nil {
			t.Fatal(err)
		}
		if relayOffline {
			budget.logger = slog.New(slog.NewTextHandler(t.Output(), nil))
		}
		slot, err := budget.reserve(f.lease, "", enginePrimary)
		if err != nil {
			t.Fatal(err)
		}
		port := uint16(20001)
		if f == b {
			port = 21001
		}
		shared := &sessionUDP{Bind: &inertBind{}}
		if nat != nil || multipleLAN || hairpin {
			local, remote := windowsAddr, serverAddr
			if f == b {
				local, remote = remote, local
			}
			shared.Bind = &translatedBind{send: func(raw []byte, to netip.AddrPort, src netip.Addr) {
				networkMu.Lock()
				defer networkMu.Unlock()
				if blockDirect || src != local.Addr() {
					return
				}
				from, deliver := local, to == remote
				if hairpin {
					if to == public(remote) {
						from, deliver = public(local), true
					} else {
						deliver = deliver && lanOpen.Load()
					}
				} else if nat != nil {
					from, deliver = nat.route(local, to, windowsAddr, serverAddr)
				} else if !deliver {
					failedLANWrites++
				}
				if deliver {
					select {
					case inboxes[remote] <- peerDatagram{bytes.Clone(raw), from}:
					default:
					}
				}
			}}
			go func() {
				for {
					select {
					case <-t.Context().Done():
						return
					case packet := <-inboxes[local]:
						ep := &networkEndpoint{StdNetEndpoint: conn.StdNetEndpoint{AddrPort: packet.from}, source: local.Addr()}
						shared.deliverPeer(ep, packet.raw)
					}
				}
			}()
		}
		primary, err := NewEngine(wireGuardPort{packets.primary}, shared, 1, port, f.lease)
		if err != nil {
			t.Fatal(err)
		}
		primary.reservation = slot
		t.Cleanup(primary.Close)
		if err := primary.Apply(t.Context(), f.verified, f.profile.Keys.WireGuardPrivate); err != nil {
			t.Fatal(err)
		}
		if hairpin {
			// Apply opens the shared socket. Seed STUN only after its initial reset.
			local := windowsAddr
			if f == b {
				local = serverAddr
			}
			shared.mu.Lock()
			shared.discoveries = map[netip.AddrPort]*stunObservation{stunServer: {requested: time.Now(), public: public(local), mappedSource: local.Addr(), observed: time.Now()}}
			shared.mu.Unlock()
		}
		if multipleLAN {
			// A usable primary route must keep serving while the pair qualifies
			// the advertised profile on its other LAN address.
			configured := primary.direct.config.Load()
			if len(configured.peers) != 1 {
				t.Fatal("expected a primary peer")
			}
			for key, peer := range configured.peers {
				primary.direct.session(key, device.PeerSessionEstablished, true)
				primary.direct.authenticated(key, peer.endpoint, configured, time.Now())
			}
		}
		config := supervisorConfig{relay: connection.config, probeInterval: time.Millisecond, retry: time.Second, mtu: 576, maxPeers: 1, sessionUDP: shared, listenCandidate: listen(f.snapshot.Node.ID), hintStore: store, networkContext: func(context.Context, []byte) (string, error) { return contextDigest, nil }}
		config.signals = testSignalPath{signalA, signalB}
		if f == b {
			config.signals = testSignalPath{signalB, signalA}
			if followerStarts {
				config.signals = testLoseFirstWake{config.signals, &wakeLost}
			}
		}
		if scenario == directTestLostCommitted {
			config.signals = testDropFirstCommitted{config.signals, &droppedCommitted}
		}
		if nat != nil || hairpin {
			config.listenCandidate = nil
		}
		if setupRoute != nil && f == a {
			config.selectDirect = routeConfig.selectDirect
			config.hostKernel = routeConfig.hostKernel
		}
		if rejectRoute {
			node := f.snapshot.Node.ID
			var once sync.Once
			config.selectDirect = func(route *peerRoute, activation *directActivation) (*assignedCipher, error) {
				if err := activation.check(); err != nil {
					return nil, err
				}
				if activation.commit.ProfileDigest == offers[0].Digest && reflect.TypeOf(activation.direct.cipher) == reflect.TypeOf(backend.expected) {
					once.Do(func() { qualified <- node })
				}
				return nil, ErrIPConflict
			}
		}
		g, err := newTransportSupervisor(t.Context(), f.verified, f.lease, f.clock, f.profile.ID, f.profile.Connection.Generation, f.profile.Keys.WireGuardPrivate, budget, packets, primary, config, func(context.Context, connectivity.Map, string) (*RelayTransport, error) {
			if relayOffline {
				if f == a {
					failedA.Store(true)
				} else {
					failedB.Store(true)
				}
				return nil, connectivity.ErrUnavailable
			}
			return connection, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(g.Close)
		return g, packets, native
	}
	lastAdvance := time.Now()
	ga, pa, na := start(a, first, firstBackend)
	gb, pb, nb := start(b, second, secondBackend)
	lastAds := ""
	withdrawnLAN := false
	var lastMapAt time.Duration
	globalChanges := 0
	update := func() {
		adA := ga.advertisement(windowsAddr.Addr())
		adB := gb.advertisement(serverAddr.Addr())
		if multipleLAN {
			if withdrawnLAN {
				adB = gb.advertisement(netip.MustParseAddr("10.0.0.20"))
			} else {
				adB = gb.advertisement(netip.MustParseAddr("10.0.0.20"), serverAddr.Addr())
			}
		}
		raw, _ := json.Marshal([]coordinator.TransportAdvertisement{adA, adB})
		sample, _ := a.clock.Sample()
		renewal := revisionInterval > 0 && sample.Uptime-lastMapAt >= revisionInterval
		if string(raw) == lastAds && !renewal {
			return
		}
		if string(raw) == lastAds {
			globalChanges++
		}
		lastMapAt = sample.Uptime
		lastAds = string(raw)
		for i, f := range []*candidateFixture{a, b} {
			local, remote := adA, adB
			if i == 1 {
				local, remote = adB, adA
			}
			f.snapshot.Node.Transport = &local
			plan := f.snapshot.Peers[0].Transport
			plan.PeerAdvertisement = remote
			plan.PeerAdvertisement.ProposedProfiles = nil
			for j := range plan.Profiles {
				offer := &plan.Profiles[j]
				offer.LocalEndpoints = coordinator.ProfileEndpoints(local, offer.Profile.ID, offer.Digest)
				offer.PeerEndpoints = coordinator.ProfileEndpoints(remote, offer.Profile.ID, offer.Digest)
			}
			previous := f.verified.Cursor()
			f.snapshot.Revision.Network++
			f.snapshot.Network.Revision++
			sample, _ := f.clock.Sample()
			discoveryExpiry := sample.Wall.Add(discoveryTTL)
			f.snapshot.Node.EndpointExpiresAt = &discoveryExpiry
			f.snapshot.Peers[0].EndpointExpiresAt = &discoveryExpiry
			f.verify(t, &previous)
		}
		epochs := [2]uint64{a.lease.MapEpoch(a.verified), b.lease.MapEpoch(b.verified)}
		for _, f := range []*candidateFixture{a, b} {
			f.lease.PauseForApply(f.verified)
			if err := f.lease.Confirm(f.verified); err != nil {
				t.Fatal(err)
			}
		}
		if err := pa.Update(a.verified); err != nil {
			t.Fatalf("native map update failed: %v Relay connected=%v/%v status=%v/%v", err, first.connected(), second.connected(), ga.transportStatuses(a.verified), gb.transportStatuses(b.verified))
		}
		if err := pb.Update(b.verified); err != nil {
			t.Fatal(err)
		}
		if hostRoute.refresh != nil {
			hostRoute.refresh(a.verified)
		}
		ga.Update(a.verified)
		gb.Update(b.verified)
		for i, f := range []*candidateFixture{a, b} {
			if err := f.lease.EndSourceTransition(epochs[i]); err != nil {
				t.Fatal(err)
			}
		}
		a.lease.PausePackets(false)
		b.lease.PausePackets(false)
	}
	// Drive wall/counter time together at real speed, including initial crypto
	// construction. The first initiation may arrive before the other peer bind;
	// the owner must retry within the same production recovery bound.
	readyDeadline := time.NewTimer(30 * time.Second)
	defer readyDeadline.Stop()
	readyTick := time.NewTicker(time.Millisecond)
	defer readyTick.Stop()
	stageStart, lastProgress := time.Now(), time.Now()
	resources := func(g *transportSupervisor) (int, int) {
		g.budget.mu.Lock()
		defer g.budget.mu.Unlock()
		return len(g.budget.engines), len(g.budget.probes)
	}
	if !multipleLAN && !relayOffline {
		for ga.outputChoices()["peer"] == peerRouteNone || gb.outputChoices()["node"] == peerRouteNone {
			now := time.Now()
			elapsed := now.Sub(lastAdvance)
			lastAdvance = now
			if setupRoute == nil {
				a.clock.advance(elapsed, elapsed)
			}
			update()
			if time.Since(lastProgress) >= 5*time.Second {
				ea, pra := resources(ga)
				eb, prb := resources(gb)
				t.Logf("engines/probes=%d/%d %d/%d", ea, pra, eb, prb)
				t.Logf("waiting for first usable path: connected=%v/%v status=%v/%v", first.connected(), second.connected(), ga.transportStatuses(a.verified), gb.transportStatuses(b.verified))
				lastProgress = time.Now()
			}
			ga.notify()
			gb.notify()
			select {
			case <-readyDeadline.C:
				t.Fatalf("initial authenticated paths did not become ready: A=%v B=%v connected=%v/%v permissions=%v/%v", ga.transportStatuses(a.verified), gb.transportStatuses(b.verified), first.connected(), second.connected(), a.lease.Permissions(), b.lease.Permissions())
			case <-readyTick.C:
			}
		}
		t.Logf("initial paths ready after %s", time.Since(stageStart))
		initialPayload := cipherIPv4("100.70.0.1", "100.70.0.2", 6)
		na.input <- initialPayload
		select {
		case got := <-nb.output:
			if !bytes.Equal(got, initialPayload) {
				t.Fatal("initial path changed payload during candidate preparation")
			}
		case <-time.After(time.Second):
			t.Fatal("background candidates interrupted the selected path")
		}
	}
	lastAdvance = time.Now()
	selectionWait := 25 * time.Second
	if filterWG {
		// A fully filtered protocol can consume a Direct attempt before
		// the peer starts qualifying the next transport profile.
		selectionWait = directSearchTimeout
	}
	if multipleLAN || nat != nil {
		selectionWait = 90 * time.Second
	} // Includes bounded cooldown between discovery cycles.
	selectionDeadline := time.Now().Add(selectionWait)
	sender, receiver := na, nb
	trigger := cipherIPv4("100.70.0.1", "100.70.0.2", 42)
	if followerStarts {
		sender, receiver = nb, na
		trigger = cipherIPv4("100.70.0.2", "100.70.0.1", 42)
	}
	triggerSent := false
	for time.Now().Before(selectionDeadline) {
		now := time.Now()
		elapsed := now.Sub(lastAdvance)
		lastAdvance = now
		if setupRoute == nil {
			a.clock.advance(elapsed, elapsed)
		}
		update()
		if lazy && !triggerSent && slices.ContainsFunc(b.snapshot.Peers[0].Transport.Profiles, hasEndpointPair) {
			if a.snapshot.Node.ID >= b.snapshot.Node.ID || len(ga.outputChoices()) != 0 || len(gb.outputChoices()) != 0 {
				t.Fatal("expected dormant pair with distinct initiator and responder roles")
			}
			sender.input <- trigger
			triggerSent = true
		}
		if time.Since(lastProgress) >= 5*time.Second {
			t.Logf("waiting for Direct: connected=%v/%v status=%v/%v", first.connected(), second.connected(), ga.transportStatuses(a.verified), gb.transportStatuses(b.verified))
			ea, pra := resources(ga)
			eb, prb := resources(gb)
			networkMu.Lock()
			t.Logf("Direct engines/probes=%d/%d %d/%d writes=%d/%d", ea, pra, eb, prb, plainWrites, obfuscatedWrites)
			networkMu.Unlock()
			t.Logf("listeners=%d/%d", len(ga.advertisement(windowsAddr.Addr()).Endpoints), len(gb.advertisement(serverAddr.Addr()).Endpoints))
			lastProgress = time.Now()
		}
		ga.notify()
		gb.notify()
		if rejectRoute && len(qualified) == 2 {
			if ga.outputChoices()["peer"] != peerRouteRelay || gb.outputChoices()["node"] != peerRouteRelay {
				t.Fatal("native route rejection displaced a confirmed Relay")
			}
			proof := cipherIPv4("100.70.0.2", "100.70.0.1", 31)
			nb.input <- proof
			select {
			case got := <-na.output:
				if !bytes.Equal(got, proof) {
					t.Fatal("Relay payload changed after route rejection")
				}
			case <-time.After(time.Second):
				t.Fatal("confirmed Relay failed after native route rejection")
			}
			return
		}
		statusA, statusB := ga.transportStatuses(a.verified), gb.transportStatuses(b.verified)
		if scenario == directTestOneSidedLoss {
			pb.mu.Lock()
			route := pb.routes[a.snapshot.Node.ID]
			pb.mu.Unlock()
			if route != nil {
				route.mu.Lock()
				standby := route.relayReadyLocked()
				route.mu.Unlock()
				if !standby {
					time.Sleep(10 * time.Millisecond)
					continue
				}
			}
		}
		if ga.outputChoices()["peer"] == peerRouteDirect && gb.outputChoices()["node"] == peerRouteDirect && len(statusA) == 1 && len(statusB) == 1 && statusA[0].SelectedPath == clientv0.PathKind_PATH_KIND_DIRECT && statusB[0].SelectedPath == clientv0.PathKind_PATH_KIND_DIRECT {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if ga.outputChoices()["peer"] != peerRouteDirect || gb.outputChoices()["node"] != peerRouteDirect {
		if rejectRoute {
			t.Fatalf("validated route commits from %d/2 expected engines, A=%v B=%v", len(qualified), ga.transportStatuses(a.verified), gb.transportStatuses(b.verified))
		}
		t.Fatalf("Direct recovery did not finish: choices A=%v B=%v", ga.outputChoices(), gb.outputChoices())
	}
	if lazy {
		if !triggerSent || followerStarts != wakeLost.Load() {
			t.Fatal("fixture did not exercise the expected signaling and single application send")
		}
		select {
		case got := <-receiver.output:
			if !bytes.Equal(got, trigger) {
				t.Fatal("trigger datagram changed")
			}
		case <-time.After(time.Second):
			t.Fatal("direct path did not deliver the original datagram")
		}
	}
	if rejectRoute {
		t.Fatal("Direct was selected despite route rejection")
	}
	if rejectRoute {
		t.Fatal("Direct was selected despite route rejection")
	}
	if revisionInterval > 0 && globalChanges < 2 {
		t.Fatal("scenario did not exercise frequent unrelated map updates")
	}
	networkMu.Lock()
	if nat != nil && !nat.reflexive && !nat.responderBehindNAT && (!nat.remapped || !nat.recovered) {
		networkMu.Unlock()
		t.Fatal("Direct selected without recovering the peer-first NAT mapping")
	}
	if nat != nil && nat.responderBehindNAT && (nat.remapped || nat.mapped != serverAddr.Port()) {
		networkMu.Unlock()
		t.Fatal("responder-first order did not preserve the mapping")
	}
	filtered, missedLAN := plainWrites, failedLANWrites
	networkMu.Unlock()
	if multipleLAN && missedLAN == 0 {
		t.Fatal("unreachable first LAN was never tried")
	}
	if filterWG && filtered == 0 {
		t.Fatal("plain WG was not attempted before AWG")
	}
	if preferAWG && filtered != 0 {
		t.Fatal("remembered AWG did not precede unfiltered WG")
	}
	for i, g := range []*transportSupervisor{ga, gb} {
		value := a.verified
		if i == 1 {
			value = b.verified
		}
		status := g.transportStatuses(value)
		engine, version, profile := transport.WireGuard, "1", "plain"
		if filterWG || preferAWG {
			engine, version, profile = transport.AmneziaWG, "3.1", "obfuscated"
		}
		if len(status) != 1 || status[0].SelectedPath != clientv0.PathKind_PATH_KIND_DIRECT || status[0].Engine != engine || status[0].ProtocolVersion != version || status[0].TransportProfileId != profile || status[0].CheckedAt == nil {
			t.Fatal("actual selected profile was not publicly observed", status)
		}
		if setupRoute == nil && (status[0].RequestedCryptoSuite != transport.HybridSuite || status[0].EstablishedCryptoSuite != transport.HybridSuite) {
			t.Fatal("Direct lacks confirmed hybrid session", status)
		}
		status[0].Engine = "mutated by reader"
		if g.transportStatuses(value)[0].Engine != engine {
			t.Fatal("status reader mutated actor state")
		}
	}
	for _, f := range []*candidateFixture{a, b} {
		deadline := time.Now().Add(time.Second)
		for {
			v, err := stores[f.snapshot.Node.ID].Load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			count, fresh := len(v.TransportHints), false
			if count == 1 {
				h := v.TransportHints[0]
				fresh = h.Key.PeerNodeID != f.snapshot.Node.ID && h.Key.ContextDigest == contextDigest && h.SuccessfulProbes >= 3 && h.StableSpan >= 5*time.Second && h.SucceededAt.After(f.profile.Connection.AcceptedAt.Add(5*time.Second))
				if fresh {
					if !h.Route.Local.IsValid() || !h.Route.Peer.IsValid() || !h.Route.ConfirmedPeer.IsValid() {
						t.Error("selected qualification did not persist its endpoints")
					}
					if nat != nil && nat.reflexive && f == b && (h.Route.Peer != windowsAddr || h.Route.ConfirmedPeer != netip.MustParseAddrPort("198.51.100.71:4534")) {
						t.Error("cache did not distinguish the confirmed peer-reflexive endpoint from the signed candidate")
					}
					if nat != nil {
						local := windowsAddr
						if f == b {
							local = serverAddr
						}
						port := v.Profiles[f.profile.ID].LastDirectUDPBind
						fresh = port.Port == local.Port() && !port.ConfirmedAt.IsZero()
					}
				}
			}
			clearHintStoreKeys(v)
			if fresh {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("selected fresh Direct success was not durably recorded", count)
			}
			time.Sleep(time.Millisecond)
		}
	}
	var nativeApp *net.UDPConn
	if setupRoute != nil {
		nativeApp = sendNativeRoutedUDP(t, nb)
	} else {
		raw := cipherIPv4("100.70.0.1", "100.70.0.2", 9)
		na.input <- raw
		select {
		case got := <-nb.output:
			if !bytes.Equal(got, raw) || len(pa.primary.queue) != 0 {
				t.Fatal("selected Direct payload changed or duplicated through primary")
			}
		case <-time.After(time.Second):
			t.Fatal("selected AWG did not deliver native plaintext")
		}
		reverse := cipherIPv4("100.70.0.2", "100.70.0.1", 10)
		nb.input <- reverse
		select {
		case got := <-na.output:
			if !bytes.Equal(got, reverse) || len(pb.primary.queue) != 0 {
				t.Fatal("reverse Direct payload changed or duplicated")
			}
		case <-time.After(time.Second):
			t.Fatal("reverse selected AWG path failed")
		}
	}
	offer := offers[0]
	if filterWG || preferAWG {
		offer = offers[1]
	}
	selected := checkSelectedPeerEngine(t, pa, a.snapshot.Node.ID, b.snapshot.Node.ID, offer, firstBackend.expected)
	remoteSelected := checkSelectedPeerEngine(t, pb, b.snapshot.Node.ID, a.snapshot.Node.ID, offer, secondBackend.expected)
	if hairpin {
		check := func(c *assignedCipher, want netip.AddrPort) {
			t.Helper()
			c.bind.mu.Lock()
			defer c.bind.mu.Unlock()
			wire := c.bind.reflexive.wire
			if !wire.IsValid() {
				wire = netip.MustParseAddrPort(c.bind.assignment.peerEndpoint)
			}
			if wire != want {
				t.Fatalf("selected %s, want %s", wire, want)
			}
		}
		if scenario == directTestHairpin {
			check(selected, serverAddr)
			check(remoteSelected, windowsAddr)
			return
		}
		check(selected, public(serverAddr))
		check(remoteSelected, public(windowsAddr))
		const left, right = "100.70.0.1", "100.70.0.2"
		segment := func(src, dst *switchTUN, raw []byte) {
			t.Helper()
			src.input <- raw
			select {
			case got := <-dst.output:
				if !bytes.Equal(raw, got) {
					t.Fatal("TCP segment changed across Direct paths")
				}
			case <-time.After(time.Second):
				t.Fatalf("TCP segment dropped across Direct paths: flags=%x seq=%x", raw[33], raw[24:28])
			}
		}
		// Establish the flow on hairpin NAT. Continue with the same sequence
		// numbers and ports on LAN, without a second SYN.
		segment(na, nb, testTCPSegment(left, right, 12000, 443, 0x02, 100, 0, ""))
		segment(nb, na, testTCPSegment(right, left, 443, 12000, 0x12, 300, 101, ""))
		segment(na, nb, testTCPSegment(left, right, 12000, 443, 0x10, 101, 301, ""))
		segment(na, nb, testTCPSegment(left, right, 12000, 443, 0x18, 101, 301, "request"))
		lanOpen.Store(true)
		pa.mu.Lock()
		ra := pa.routes["peer"]
		pa.mu.Unlock()
		pb.mu.Lock()
		rb := pb.routes["node"]
		pb.mu.Unlock()
		replaced := func(r *peerRoute, prev *assignedCipher) bool {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.kind != peerRouteDirect {
				t.Fatal("lost working Direct during improvement")
			}
			return r.direct != prev
		}
		deadline := time.Now().Add(15 * time.Second)
		for !replaced(ra, selected) || !replaced(rb, remoteSelected) {
			if time.Now().After(deadline) {
				t.Fatalf("LAN upgrade timeout %v %v", ga.transportStatuses(a.verified), gb.transportStatuses(b.verified))
			}
			a.clock.advance(250*time.Millisecond, 250*time.Millisecond)
			time.Sleep(10 * time.Millisecond)
		}
		check(checkSelectedPeerEngine(t, pa, "node", "peer", offer, firstBackend.expected), serverAddr)
		check(checkSelectedPeerEngine(t, pb, "peer", "node", offer, secondBackend.expected), windowsAddr)
		segment(nb, na, testTCPSegment(right, left, 443, 12000, 0x18, 301, 108, "reply"))
		segment(na, nb, testTCPSegment(left, right, 12000, 443, 0x10, 108, 306, ""))
		raw := cipherIPv4("100.70.0.1", "100.70.0.2", 11)
		na.input <- raw
		select {
		case got := <-nb.output:
			if !bytes.Equal(raw, got) {
				t.Fatal("changed payload after LAN upgrade")
			}
		case <-time.After(time.Second):
			t.Fatal("no payload after LAN upgrade")
		}
		return
	}
	if relayOffline {
		if !failedA.Load() || !failedB.Load() {
			t.Fatal("expected parallel Relay dial attempts on both peers")
		}
		if scenario == directTestLostCommitted && !droppedCommitted.Load() {
			t.Fatal("test did not lose the first COMMITTED")
		}
		return
	}
	if nat != nil && nat.reflexive {
		remoteSelected.bind.mu.Lock()
		wire := remoteSelected.bind.reflexive.wire
		remoteSelected.bind.mu.Unlock()
		if wire != netip.MustParseAddrPort("198.51.100.71:4534") {
			t.Fatalf("selected wire address %v", wire)
		}
	}
	if scenario == directTestOneSidedLoss {
		// The larger node cannot initiate. Leave UDP intact so the old
		// path would look healthy indefinitely if its receiver still echoed.
		pb.mu.Lock()
		route := pb.routes[a.snapshot.Node.ID]
		pb.mu.Unlock()
		route.FailDirect(remoteSelected, "simulated responder route loss")
		if route.Current() != peerRouteRelay || ga.outputChoices()["peer"] != peerRouteDirect {
			t.Fatal("expected one-sided fallback before health checks")
		}
	} else {
		// Drop both directions at the simulated network boundary.
		networkMu.Lock()
		blockDirect = true
		networkMu.Unlock()
	}
	withdrawnLAN = multipleLAN
	lastAdvance = time.Now()
	until := lastAdvance.Add(2*directAttemptTimeout + 10*time.Second)
	for ga.outputChoices()["peer"] != peerRouteRelay || gb.outputChoices()["node"] != peerRouteRelay {
		now := time.Now()
		if now.After(until) {
			t.Fatalf("blocked Direct did not fall back to Relay: A=%v B=%v", ga.transportStatuses(a.verified), gb.transportStatuses(b.verified))
		}
		elapsed := now.Sub(lastAdvance)
		lastAdvance = now
		if setupRoute == nil {
			// Advance the fixture clock across both unanswered health probes.
			a.clock.advance(4*elapsed, 4*elapsed)
		}
		update()
		ga.notify()
		gb.notify()
		time.Sleep(5 * time.Millisecond)
	}
	if setupRoute != nil {
		select {
		case <-selected.done:
		case <-time.After(6 * time.Second):
			t.Fatal("native route owner did not finish retirement after Direct loss")
		}
		hostRoute.verifyFallback(nativeApp)
	}
	if setupRoute == nil {
		for i, g := range []*transportSupervisor{ga, gb} {
			value := a.verified
			if i == 1 {
				value = b.verified
			}
			deadline := time.Now().Add(time.Second)
			for {
				status := g.transportStatuses(value)
				if len(status) == 1 && status[0].SelectedPath == clientv0.PathKind_PATH_KIND_RELAY &&
					status[0].RequestedCryptoSuite == transport.HybridSuite && status[0].EstablishedCryptoSuite == transport.HybridSuite {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("Relay lacks fresh hybrid session after Direct loss", status)
				}
				g.notify()
				time.Sleep(time.Millisecond)
			}
		}
	}
	forwardRelay := cipherIPv4("100.70.0.1", "100.70.0.2", 21)
	reverseRelay := cipherIPv4("100.70.0.2", "100.70.0.1", 22)
	na.input <- forwardRelay
	nb.input <- reverseRelay
	for _, direction := range []struct {
		receiver *switchTUN
		want     []byte
	}{{nb, forwardRelay}, {na, reverseRelay}} {
		select {
		case got := <-direction.receiver.output:
			if !bytes.Equal(got, direction.want) {
				t.Fatal("incorrect application packet after Direct loss")
			}
		case <-time.After(time.Second):
			t.Fatal("Relay did not carry new application traffic after Direct loss")
		}
	}
	if multipleLAN || scenario == directTestOneSidedLoss {
		withdrawnLAN = false
		networkMu.Lock()
		blockDirect = false
		networkMu.Unlock()
		until := time.Now().Add(90 * time.Second)
		lastAdvance = time.Now()
		for ga.outputChoices()["peer"] != peerRouteDirect || gb.outputChoices()["node"] != peerRouteDirect {
			now := time.Now()
			if now.After(until) {
				t.Fatal("Direct did not recover after the working address returned")
			}
			elapsed := now.Sub(lastAdvance)
			lastAdvance = now
			a.clock.advance(elapsed, elapsed)
			update()
			ga.notify()
			gb.notify()
			time.Sleep(10 * time.Millisecond)
		}
		na.input <- forwardRelay
		select {
		case got := <-nb.output:
			if !bytes.Equal(got, forwardRelay) {
				t.Fatal("restored Direct changed the payload")
			}
		case <-time.After(time.Second):
			t.Fatal("restored Direct did not carry application traffic")
		}
	}
	// Cipher peer proof is verified above; native app ACL classification is
	// outside this memory TUN fixture and is not claimed by this test.
}

// Read the engine on the route that delivered the application traffic.
// A prepared candidate or a protocol name alone cannot establish this.
func checkSelectedPeerEngine(t *testing.T, packets *packetSwitch, local, peer string, offer coordinator.TransportProfileOffer, expected directPeerEngine) *assignedCipher {
	t.Helper()
	packets.mu.Lock()
	route := packets.routes[peer]
	packets.mu.Unlock()
	if route == nil {
		t.Fatalf("missing output route for %s -> %s", local, peer)
	}
	route.mu.Lock()
	defer route.mu.Unlock()
	if route.closed || route.kind != peerRouteDirect || route.direct == nil || route.temporarilyFencedLocked() {
		t.Fatalf("no selected Direct channel for %s -> %s", local, peer)
	}
	channel := route.direct
	channel.bind.mu.Lock()
	defer channel.bind.mu.Unlock()
	a := channel.bind.assignment
	if !channel.bind.transmitConfirmed || a.local.ID != local || a.peer.ID != peer || a.offer.Digest != offer.Digest || reflect.TypeOf(channel.cipher) != reflect.TypeOf(expected) {
		t.Fatalf("selected route mismatch: %s -> %s digest=%s engine=%T", a.local.ID, a.peer.ID, a.offer.Digest, channel.cipher)
	}
	t.Logf("selected Direct %s -> %s protocol=%s/%s digest=%s implementation=%T", local, peer, offer.Profile.Engine, offer.Profile.ProtocolVersion, a.offer.Digest, channel.cipher)
	return channel
}

func TestSearchChildrenKeepOriginalCounterDeadlineAcrossProfiles(t *testing.T) {
	f := newCandidateFixture(t)
	parent, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "search")
	if err != nil {
		t.Fatal(err)
	}
	defer parent.cancel()
	first, err := parent.child("first")
	if err != nil {
		t.Fatal(err)
	}
	defer first.cancel()
	f.clock.advance(29*time.Second, 29*time.Second)
	second, err := parent.child("second")
	if err != nil {
		t.Fatal(err)
	}
	defer second.cancel()
	probe, err := second.attempt("own-new-nonce")
	if err != nil {
		t.Fatal(err)
	}
	remaining, err := probe.timer.Remaining()
	if err != nil || remaining > time.Second {
		t.Fatal("new profile renewed the original cycle", remaining, err)
	}
	f.clock.advance(time.Second, time.Second)
	if second.check() == nil || probe.check() == nil {
		t.Fatal("child or attempt survived original parent deadline")
	}
	for _, tc := range []struct {
		failures           uint32
		minDelay, maxDelay time.Duration
	}{
		{1, 15 * time.Second, 15 * time.Second},
		{2, 24 * time.Second, 30 * time.Second},
		{3, 6 * time.Minute, 6 * time.Minute},
		{4, 12 * time.Minute, 12 * time.Minute},
		{5, 18 * time.Minute, 18 * time.Minute},
		{6, 24 * time.Minute, 24 * time.Minute},
		{7, 30 * time.Minute, 30 * time.Minute},
		{8, 30 * time.Minute, 30 * time.Minute},
	} {
		for range 8 {
			delay := directRetryDelay(tc.failures)
			if delay < tc.minDelay || delay > tc.maxDelay {
				t.Fatal("unexpected retry delay", tc.failures, delay)
			}
		}
	}
}

func TestMapPauseDuringCandidateOpenDoesNotExhaustProfile(t *testing.T) {
	f := newCandidateFixture(t)
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := budget.newCycle(t.Context(), f.clock, f.profile.ID, 1, "search")
	if err != nil {
		t.Fatal(err)
	}
	defer parent.cancel()
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, private: f.profile.Keys.WireGuardPrivate, packets: packets, budget: budget, config: supervisorConfig{signals: testSignalPath{}, mtu: 576}}
	g.config.listenCandidate = func(_, _ string, _ uint16) (candidateSocket, error) {
		f.lease.PausePackets(true)
		return newCandidateSocketFixture(), nil
	}
	s := &directSearch{parent: parent, order: []string{"fixture-profile"}, tried: make(map[string]bool), seen: make(map[string]bool)}
	p := &supervisedRelay{scope: packetBinding{peerID: "peer"}, search: s}
	g.tickSearch(p)
	if p.search != s || s.candidate != nil || s.tried["fixture-profile"] || len(budget.engines) != 0 {
		t.Fatal("a policy pause consumed the untested profile or leaked its engine")
	}
	f.lease.PausePackets(false)
}

func TestCompletedSourcePauseDoesNotConsumeUntestedProfile(t *testing.T) {
	f := newCandidateFixture(t)
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := budget.newCycle(t.Context(), f.clock, f.profile.ID, 1, "search")
	if err != nil {
		t.Fatal(err)
	}
	defer parent.cancel()
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, private: f.profile.Keys.WireGuardPrivate, packets: packets, budget: budget, config: supervisorConfig{signals: testSignalPath{}, mtu: 576}}
	g.config.listenCandidate = func(_, _ string, _ uint16) (candidateSocket, error) {
		f.lease.PausePackets(true)
		f.lease.PausePackets(false)
		return nil, ErrPacketIO
	}
	s := &directSearch{parent: parent, order: []string{"fixture-profile"}, tried: make(map[string]bool), seen: make(map[string]bool)}
	p := &supervisedRelay{scope: packetBinding{peerID: "peer"}, search: s}
	g.tickSearch(p)
	if p.search != s || s.candidate != nil || s.tried["fixture-profile"] || len(budget.engines) != 0 {
		t.Fatal("completed source handoff was misclassified as a protocol failure")
	}
}

func TestHintPriorityWaitCannotConsumeWholeDirectSearchCycle(t *testing.T) {
	f := newCandidateFixture(t)
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := budget.newCycle(t.Context(), f.clock, f.profile.ID, 1, "search")
	if err != nil {
		t.Fatal(err)
	}
	defer parent.cancel()
	wait, err := parent.attempt("hint-priority")
	if err != nil {
		t.Fatal(err)
	}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, private: f.profile.Keys.WireGuardPrivate, packets: packets, budget: budget, hints: &transportHintRuntime{}, config: supervisorConfig{signals: testSignalPath{}, mtu: 576}}
	opened := false
	g.config.listenCandidate = func(_, _ string, _ uint16) (candidateSocket, error) {
		opened = true
		f.lease.PausePackets(true)
		return nil, ErrPacketIO
	}
	s := &directSearch{parent: parent, hintEpoch: 1, hintBudget: wait, order: []string{"fixture-profile"}, tried: make(map[string]bool), seen: make(map[string]bool)}
	p := &supervisedRelay{scope: packetBinding{peerID: "peer"}, search: s}
	g.tickSearch(p)
	if opened {
		t.Fatal("fresh priority lookup was not given its bounded wait")
	}
	f.clock.advance(3*time.Second, 3*time.Second)
	g.tickSearch(p)
	if !opened || p.search != s || s.hintReady || s.tried["fixture-profile"] {
		t.Fatal("unavailable hint priority blocked independent fresh Direct probes")
	}
	f.lease.PausePackets(false)
	if remaining, err := parent.remaining(); err != nil || remaining > 27*time.Second {
		t.Fatal("hint wait renewed the original search budget", remaining, err)
	}
}

func TestFailedSameProfileCandidateKeepsSelectedDirect(t *testing.T) {
	n, f, _ := activatedNegotiation(t)
	route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	route.kind, route.direct = peerRouteDirect, n.direct
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	p := &supervisedRelay{route: route, channel: n.relay, direct: n.direct, scope: packets.pairs["peer"]}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, budget: budget, packets: packets, private: f.profile.Keys.WireGuardPrivate, peers: map[string]*supervisedRelay{"peer": p}, config: supervisorConfig{signals: testSignalPath{}, mtu: 1280, listenCandidate: func(string, string, uint16) (candidateSocket, error) { return newCandidateSocketFixture(), nil }}}
	if err := g.startSearch(p); err != nil {
		t.Fatal(err)
	}
	defer g.finishSearch(p, false, "fixture cleanup")
	if err := g.prepareCandidate(p, n.assignment.offer, "012233445566778899aabbccddeeff00"); err != nil {
		t.Fatal(err)
	}
	if p.search.candidate == n.direct {
		t.Fatal("search reconfigured the selected channel")
	}
	g.releaseCandidate(p, true, "fixture cleanup")
	local, peer, err := n.assignment.addresses()
	if err != nil {
		t.Fatal(err)
	}
	if err := route.Send(cipherIPv4(local.String(), peer.String(), 1)); err != nil {
		t.Fatal("failed candidate interrupted the selected path", err)
	}
}

func TestMapPauseDoesNotDestroyRetainedDirectCandidate(t *testing.T) {
	f := newCandidateFixture(t)
	c, err := buildAssignedCipher(t.Context(), f.verified, f.lease, "peer", "fixture-profile", f.profile.Keys.WireGuardPrivate, 576, f.clock, func([]byte) error { return nil }, func(uint16) (candidateSocket, error) { return newCandidateSocketFixture(), nil })
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, lease: f.lease}
	p := &supervisedRelay{direct: c}
	f.lease.PausePackets(true)
	if g.updateDirect(p, f.verified) || p.direct != c {
		t.Fatal("temporary fence destroyed candidate")
	}
	f.lease.PausePackets(false)
	if !g.updateDirect(p, f.verified) || p.direct != c {
		t.Fatal("current assignment was not retried after resume")
	}
}

func TestFollowerWaitsForPrepareBeforeStartingSearchDeadline(t *testing.T) {
	n, f := negotiationFixture(t, true)
	route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	route.relayConfirmed = true
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	p := &supervisedRelay{channel: n.relay, route: route, scope: packetBinding{localID: "node", peerID: "aaa-peer"}}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, budget: budget, peers: map[string]*supervisedRelay{"aaa-peer": p}}
	sample, err := f.clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	g.tickDirect(sample)
	if p.search != nil || p.cooldown != nil {
		t.Fatal("local tick started responder search without PREPARE")
	}
}

func TestFollowerAcceptsNextInitiatorCycleWithoutRenewingProfileAllowance(t *testing.T) {
	n, f := negotiationFixture(t, true)
	route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	route.relayConfirmed = true // Authenticated-event fixture, not path evidence.
	parent, err := newProbeCycle(t.Context(), f.clock, f.profile.ID, 1, "follower-parent")
	if err != nil {
		t.Fatal(err)
	}
	defer parent.cancel()
	n.cycle.parent = parent
	if err := n.cycle.charge(100); err != nil {
		t.Fatal(err)
	}
	wire := n.cycle.wire
	oldProbe, err := n.direct.BeginProbe(n.cycle, n.cycle.id)
	if err != nil {
		t.Fatal(err)
	}
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	s := &directSearch{parent: parent, child: n.cycle, candidate: n.direct, negotiation: n.candidateNegotiation, tried: map[string]bool{n.direct.profileID: true}, seen: map[string]bool{n.cycle.id: true}, traffic: map[string]*probeWireBudget{n.direct.profileID: wire}}
	p := &supervisedRelay{channel: n.relay, route: route, scope: packetBinding{localID: "node", peerID: "aaa-peer"}, search: s}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, private: f.profile.Keys.WireGuardPrivate, packets: packets, budget: budget, config: supervisorConfig{signals: testSignalPath{}, mtu: 576, listenCandidate: func(string, string, uint16) (candidateSocket, error) { return newCandidateSocketFixture(), nil }}}
	defer g.releaseCandidate(p, false, "fixture cleanup")
	f.clock.advance(15*time.Second, 15*time.Second)
	value := followerPrepare(t, n, 89)
	value.CandidateID = strings.Repeat("b", 32)
	g.handlePeerControl(p, value)
	if p.search != s || s.parent != parent || s.child == nil || s.child == n.cycle || s.child.id != value.CandidateID || !s.seen[value.CandidateID] || s.child.wire != wire || wire.consumed() <= 100 {
		t.Fatal("a new initiator cycle was rejected or renewed the follower allowance")
	}
	if oldProbe.attempt.check() == nil || len(s.negotiation.history.seen) != 0 {
		t.Fatal("new candidate inherited old nonce or qualification")
	}
	if remaining, err := parent.remaining(); err != nil || remaining > 15*time.Second {
		t.Fatal("peer CID renewed parent deadline", remaining, err)
	}
	current := s.child
	replay := value
	replay.CandidateID = n.cycle.id
	g.handlePeerControl(p, replay)
	if s.child != current {
		t.Fatal("replayed CID replaced a newer trial")
	}
	wire.mu.Lock()
	wire.used = maxProbeTrafficBytes
	wire.mu.Unlock()
	value.CandidateID = strings.Repeat("c", 32)
	g.handlePeerControl(p, value)
	if s.candidate != nil || s.seen[value.CandidateID] || wire.consumed() != maxProbeTrafficBytes || len(budget.engines) != 0 {
		t.Fatal("fresh peer CID reset exhausted bytes or allocated another engine")
	}
}

func TestSearchResumesUnfinishedLastProfileBeforeRepeatingFailedProfiles(t *testing.T) {
	n, f := negotiationFixture(t, false)
	plain := cipherProfile(transport.WireGuard)
	plain.ID = "plain-first"
	digest, err := transport.ProfileDigest(plain)
	if err != nil {
		t.Fatal(err)
	}
	capability := transport.Capability{Engine: transport.WireGuard, ProtocolVersion: "1", ProfileVersion: transport.Version, CryptoSuite: transport.HybridSuite}
	f.snapshot.Node.Transport.Capabilities.Engines = append(f.snapshot.Node.Transport.Capabilities.Engines, capability)
	f.snapshot.Peers[0].Transport.PeerAdvertisement.Capabilities.Engines = append(f.snapshot.Peers[0].Transport.PeerAdvertisement.Capabilities.Engines, capability)
	f.snapshot.Peers[0].Transport.Profiles = append(f.snapshot.Peers[0].Transport.Profiles, coordinator.TransportProfileOffer{Profile: plain, Digest: digest, LocalEndpoints: []string{}, PeerEndpoints: []string{}})
	cursor := f.verified.Cursor()
	f.clock.advance(time.Millisecond, time.Millisecond)
	f.snapshot.Revision.Network++
	f.snapshot.Network.Revision = f.snapshot.Revision.Network
	f.refresh(t, &cursor)
	if err := n.relay.bind.mux.Update(f.verified); err != nil {
		t.Fatal(err)
	}
	route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	s := &directSearch{parent: n.cycle, child: n.cycle, candidate: n.direct, negotiation: n.candidateNegotiation, order: []string{plain.ID, n.direct.profileID}, tried: map[string]bool{plain.ID: true, n.direct.profileID: true}}
	p := &supervisedRelay{channel: n.relay, route: route, scope: packetBinding{localID: "node", peerID: "peer"}, search: s}
	g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, budget: budget, config: supervisorConfig{signals: testSignalPath{}}}
	// Earlier LAN combinations consumed the first cycle's probe budget.
	g.refreshProfileSet(p)
	p.nextPair = map[string]uint32{n.direct.profileID: 3}
	g.finishSearch(p, true, "fixture cleanup")
	f.clock.advance(15*time.Second, 15*time.Second)
	if err := g.startSearch(p); err != nil {
		t.Fatal(err)
	}
	defer g.finishSearch(p, false, "fixture cleanup")
	if p.nextPair[n.direct.profileID] != 3 {
		t.Fatal("next cycle restarted the LAN pair search")
	}
	if p.search.parent == n.cycle || len(p.search.order) != 2 || p.search.order[0] != n.direct.profileID || len(p.search.tried) != 0 {
		t.Fatal("unfinished last profile starved behind already failed profiles or inherited old trial state")
	}
}

func TestDeferredPrepareUsesReleasedCapacityWithoutRenewingDeadline(t *testing.T) {
	n, f := negotiationFixture(t, true)
	route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	route.relayConfirmed = true
	packets, _ := switchFixture(t, f)
	budget, err := newTransportBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, peer := range []string{"busy-a", "busy-b"} {
		slot, err := budget.reserve(f.lease, peer, engineTransient)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(slot.release)
	}
	p := &supervisedRelay{route: route, scope: packetBinding{localID: "node", peerID: "aaa-peer"}}
	g := &transportSupervisor{
		ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease,
		clock: f.clock, profile: f.profile.ID, generation: 1, private: f.profile.Keys.WireGuardPrivate,
		packets: packets, budget: budget, peers: map[string]*supervisedRelay{p.scope.peerID: p},
		config: supervisorConfig{signals: testSignalPath{remote: make(chan transport.Control, 1)}, mtu: 576, listenCandidate: func(string, string, uint16) (candidateSocket, error) {
			return newCandidateSocketFixture(), nil
		}},
	}
	t.Cleanup(func() { g.finishSearch(p, false, "fixture cleanup") })
	prepare := followerPrepare(t, n, 89)
	prepare.CandidateID = strings.Repeat("b", 32)
	now, _ := f.clock.Sample()
	g.acceptPeerControl(p, prepare, now)
	pending := p.pendingPrepare
	if pending == nil || p.search.candidate != nil {
		t.Fatal("PREPARE should wait for a transient slot")
	}
	f.clock.advance(time.Second, time.Second)
	now, _ = f.clock.Sample()
	g.acceptPeerControl(p, prepare, now)
	if p.pendingPrepare != pending {
		t.Fatal("duplicate PREPARE renewed the queued receipt")
	}
	for slot := range budget.engines {
		slot.release()
		break
	}
	g.retryDirectPrepares(now)
	if p.pendingPrepare != nil || p.search.child == nil || p.search.child.id != prepare.CandidateID || p.search.negotiation.remotePrepare == nil {
		t.Fatalf("queued PREPARE did not use the released slot: pending=%t child=%t engines=%d", p.pendingPrepare != nil, p.search.child != nil, len(budget.engines))
	}
}

func TestEndpointPairOrderAndRetention(t *testing.T) {
	f := newCandidateFixture(t)
	offer := f.snapshot.Peers[0].Transport.Profiles[0]
	offer.LocalEndpoints = []string{"10.0.0.1:2", "172.16.0.1:2", "192.168.0.1:2"}
	offer.PeerEndpoints = []string{"10.0.0.2:3", "192.168.0.2:3"}
	a := candidateAssignment{offer: offer}
	a.plan.LocalNodeID, a.plan.PeerNodeID = "a", "b"
	b := a
	b.plan.LocalNodeID, b.plan.PeerNodeID = "b", "a"
	b.offer.LocalEndpoints, b.offer.PeerEndpoints = offer.PeerEndpoints, offer.LocalEndpoints
	seen := map[[2]string]bool{}
	for i := uint32(0); i < 6; i++ {
		a.selectPair(i)
		b.selectPair(i)
		pair := [2]string{a.localEndpoint, a.peerEndpoint}
		if seen[pair] || pair != [2]string{b.peerEndpoint, b.localEndpoint} {
			t.Fatal("candidate repeated or oriented differently", i)
		}
		seen[pair] = true
	}
	original := [2]string{a.localEndpoint, a.peerEndpoint}
	a.offer.LocalEndpoints = a.offer.LocalEndpoints[1:]
	if !a.keepPair(original[0], original[1]) {
		t.Fatal("unrelated withdrawal discarded a working pair")
	}
	a.offer.PeerEndpoints = a.offer.PeerEndpoints[:1]
	if a.keepPair(original[0], original[1]) {
		t.Fatal("withdrawn endpoint retained")
	}
}

func TestDirectOverSecondLANAddress(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	testTwoSupervisorsThroughSelection(t, false, false, 0, backend, backend, false, nil, true)
}

func TestPreferredEndpointPairsPreserveSignedOrdinalsAndOpeningOrder(t *testing.T) {
	a := candidateAssignment{}
	a.offer.LocalEndpoints = []string{"172.16.0.1:2", "185.1.1.1:2", "192.168.0.1:2"}
	a.offer.PeerEndpoints = []string{"185.1.1.2:3", "192.168.0.2:3", "66.1.1.2:3"}
	a.plan.LocalNodeID, a.plan.PeerNodeID = "a", "b"
	want := []uint32{3, 12, 5, 14, 4, 13, 0, 9, 2, 11, 1, 10, 6, 15, 8, 17, 7, 16}
	for cursor := uint32(0); cursor < 2*uint32(len(want)); cursor++ {
		pass, offset := cursor/uint32(len(want)), cursor%uint32(len(want))
		got := preferredPairOrdinal(a.offer, cursor)
		if got != pass*uint32(len(want))+want[offset] {
			t.Fatalf("cursor %d picked wire ordinal %d", cursor, got)
		}
	}
}

func TestNextCycleRetriesBudgetLimitedEndpointPair(t *testing.T) {
	for _, remaining := range []int{0, 1} {
		t.Run(fmt.Sprintf("remaining_%d", remaining), func(t *testing.T) {
			n, f := negotiationFixture(t, false)
			plan := f.snapshot.Peers[0].Transport
			extra := plan.PeerAdvertisement.Endpoints[0]
			extra.Endpoint = "192.0.2.21:51820"
			plan.PeerAdvertisement.Endpoints = append(plan.PeerAdvertisement.Endpoints, extra)
			offer := &plan.Profiles[0]
			offer.PeerEndpoints = append(offer.PeerEndpoints, extra.Endpoint)
			cursor := f.verified.Cursor()
			f.clock.advance(time.Millisecond, time.Millisecond)
			f.snapshot.Revision.Network++
			f.snapshot.Network.Revision++
			f.refresh(t, &cursor)
			if err := n.relay.bind.mux.Update(f.verified); err != nil {
				t.Fatal(err)
			}
			packets, _ := switchFixture(t, f)
			budget, err := newTransportBudget(1)
			if err != nil {
				t.Fatal(err)
			}
			route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
			if err != nil {
				t.Fatal(err)
			}
			g := &transportSupervisor{ctx: t.Context(), current: f.verified, snapshot: f.snapshot, lease: f.lease, clock: f.clock, profile: f.profile.ID, generation: 1, private: f.profile.Keys.WireGuardPrivate, packets: packets, budget: budget, config: supervisorConfig{signals: testSignalPath{}, mtu: 1280, listenCandidate: func(string, string, uint16) (candidateSocket, error) { return newCandidateSocketFixture(), nil }}}
			p := &supervisedRelay{channel: n.relay, route: route, scope: packets.pairs["peer"]}
			if err := g.startSearch(p); err != nil {
				t.Fatal(err)
			}
			profile := offer.Profile.ID
			p.nextPair = map[string]uint32{profile: 2}
			p.search.traffic[profile] = &probeWireBudget{used: maxProbeTrafficBytes - remaining}
			g.tickSearch(p)
			if p.search != nil || p.nextPair[profile] != 2 || p.resumeProfile != profile {
				t.Fatalf("lost unfinished pair: cursor=%d resume=%q", p.nextPair[profile], p.resumeProfile)
			}
			f.clock.advance(15*time.Second, 15*time.Second)
			if err := g.startSearch(p); err != nil {
				t.Fatal(err)
			}
			defer g.finishSearch(p, false, "fixture cleanup")
			g.tickSearch(p)
			if p.search == nil || p.search.negotiation == nil {
				t.Fatal("next cycle did not prepare a candidate")
			}
			resumed := p.search.negotiation
			if resumed.assignment.index != 1 || resumed.assignment.peerEndpoint != extra.Endpoint || resumed.prepare == nil || p.search.traffic[profile].consumed() == 0 {
				t.Fatal("next cycle did not start a fresh prepare for the unfinished pair")
			}
		})
	}
}

func TestDirectAttemptJournal(t *testing.T) {
	for _, confirmed := range []bool{false, true} {
		t.Run(fmt.Sprint(confirmed), func(t *testing.T) {
			n, f := qualifiedNegotiation(t)
			budget, err := newTransportBudget(1)
			if err != nil {
				t.Fatal(err)
			}
			var logs bytes.Buffer
			budget.logger = slog.New(slog.NewJSONHandler(&logs, nil))
			n.direct.reservation, err = budget.reserve(f.lease, "peer", engineTransient)
			if err != nil {
				t.Fatal(err)
			}
			route, err := newPeerRoute(n.relay, f.clock, f.profile.ID, 1)
			if err != nil {
				t.Fatal(err)
			}
			g := &transportSupervisor{budget: budget, clock: f.clock}
			p := &supervisedRelay{scope: packetBinding{peerID: "peer"}, route: route, fallback: true, search: &directSearch{candidate: n.direct, parent: n.cycle, negotiation: n.candidateNegotiation, attemptID: n.cycle.id}}
			if confirmed {
				if err := n.Handle(replyControl(*n.commit, transport.Committed)); err != nil {
					t.Fatal(err)
				}
				g.collectNegotiation(p)
				g.collectNegotiation(p)
			}
			g.finishSearch(p, false, "relay retired")
			var event map[string]any
			if err := json.Unmarshal(logs.Bytes(), &event); err != nil {
				t.Fatalf("expected one record: %v, %s", err, &logs)
			}
			stamp, _ := event["time"].(string)
			if _, err := time.Parse(time.RFC3339Nano, stamp); err != nil {
				t.Fatal(err)
			}
			if event["local_endpoint"] != n.assignment.localEndpoint || event["peer_endpoint"] != n.assignment.peerEndpoint || event["profile_id"] != n.direct.profileID {
				t.Fatal(event)
			}
			if event["msg"] != "client.transport.direct_attempt" || event["attempt_id"] != n.cycle.id || event["peer_node_id"] != "peer" {
				t.Fatal(event)
			}
			if confirmed && (event["outcome"] != "success" || event["reason"] != nil || event["stage"] != "committed") ||
				!confirmed && (event["outcome"] != "failure" || event["reason"] != "relay retired" || event["stage"] != "awaiting_commit_confirmation") {
				t.Fatal(event)
			}
			if confirmed {
				logs.Reset()
				route.logger = budget.logger
				route.FailDirect(n.direct, "selected endpoint changed")
				entries := json.NewDecoder(&logs)
				var loss map[string]any
				if err := entries.Decode(&loss); err != nil || loss["msg"] != "client.transport.direct_lost" || loss["attempt_id"] != n.cycle.id {
					t.Fatalf("route loss did not identify original selection: %v (%v)", loss, err)
				}
				var change map[string]any
				if err := entries.Decode(&change); err != nil || change["msg"] != "client.transport.route_changed" || change["previous_path"] != "direct" || change["selected_path"] != "none" || change["reason"] != "direct_failed" {
					t.Fatalf("missing route transition: %v (%v)", change, err)
				}
			}
		})
	}
}
