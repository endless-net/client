package dataplane

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/androidvpn"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// AndroidRelayConfig connects the Android VPN descriptor to the existing Relay
// actor. The caller must own the OS VPN and the active local connection intent.
type AndroidRelayConfig struct {
	Preferences   *state.Store
	Managed       *androidvpn.InboundPolicy
	MTU           int
	Clock         connectivity.Clock
	Relay         RelayConfig
	ProbeInterval time.Duration
	RetryInterval time.Duration
}

// AndroidRelay owns the packet path and its lease for one applied map. A map
// change requiring different OS routes must replace this session.
type AndroidRelay struct {
	stop       context.CancelFunc
	lease      *connectivity.Lease
	packet     *packetSwitch
	filtered   *androidvpn.FilteredTunnel
	primary    *Engine
	supervisor *transportSupervisor
	bridge     *androidvpn.Bridge
	closeOnce  sync.Once
	closeErr   error
}

func OpenAndroidRelay(
	parent context.Context,
	value connectivity.Map,
	profile state.Profile,
	device *androidvpn.Tunnel,
	bridge *androidvpn.Bridge,
	resources *TransportResources,
	config AndroidRelayConfig,
) (*AndroidRelay, error) {
	if parent == nil || device == nil || bridge == nil {
		return nil, ErrConfiguration
	}
	ctx, stop := context.WithCancel(parent)
	session := &AndroidRelay{stop: stop, bridge: bridge}
	fail := func(err error) (*AndroidRelay, error) {
		if session.packet == nil {
			_ = device.Close()
		}
		return nil, errors.Join(err, session.Close())
	}

	generation := value.IntentGeneration()
	mtu, _ := device.MTU()
	if config.Clock == nil || mtu != config.MTU || resources == nil || resources.budget == nil {
		return fail(ErrConfiguration)
	}
	if profile.Attempt == nil || profile.Attempt.Phase != enrollment.Registered ||
		profile.Attempt.Uncertain || profile.Attempt.NodeID == "" || value.Denied() {
		return fail(ErrNoAuthority)
	}
	if err := value.CheckBinding(profile, generation); err != nil {
		return fail(err)
	}
	cursor := value.Cursor()
	if profile.Connection.MapCursor == nil || *profile.Connection.MapCursor != cursor {
		return fail(state.ErrStale)
	}
	snapshot, err := value.Snapshot()
	if err != nil {
		return fail(err)
	}
	if snapshot.Node.ID != profile.Attempt.NodeID || snapshot.Network.ID != profile.Attempt.NetworkID ||
		snapshot.Network.AccountID != profile.Attempt.AccountID || len(snapshot.Relays) == 0 {
		return fail(ErrConfiguration)
	}

	session.lease, err = connectivity.NewProfileLease(ctx, config.Clock, profile.ID, generation, config.Preferences)
	if err != nil {
		return fail(err)
	}
	if err := session.lease.Confirm(value); err != nil {
		return fail(err)
	}
	filtered, err := androidvpn.NewFilteredTunnel(device, value, session.lease, config.Clock)
	if err != nil {
		return fail(err)
	}
	session.filtered = filtered
	if err := filtered.BindPolicy(config.Managed, value); err != nil {
		return fail(err)
	}
	maxPeers := resources.budget.maxPeers
	session.packet, err = newPacketSwitch(ctx, filtered, session.lease, value, config.MTU, maxPeers)
	if err != nil {
		return fail(err)
	}

	// Keep the primary engine without peers. Application traffic only leaves
	// through Relay routes admitted by the transport supervisor.
	session.primary, err = NewEngine(wireGuardPort{session.packet.primary}, bridge.WireGuardBind(), maxPeers, 0, session.lease)
	if err != nil {
		return fail(err)
	}
	primaryMap := snapshot
	primaryMap.Peers = nil
	if err := session.primary.applyPaths(ctx, primaryMap, profile.Keys.WireGuardPrivate, nil); err != nil {
		return fail(err)
	}
	config.Relay.UnderlayDialer = bridge.Dialer
	session.supervisor, err = newTransportSupervisor(ctx, value, session.lease, config.Clock, profile.ID,
		generation, profile.Keys.WireGuardPrivate, resources.budget, session.packet, session.primary,
		supervisorConfig{relay: config.Relay, probeInterval: config.ProbeInterval, retry: config.RetryInterval,
			mtu: config.MTU, maxPeers: maxPeers}, nil)
	if err != nil {
		return fail(err)
	}
	go session.watchLease(ctx, config.ProbeInterval)
	return session, nil
}

// Endpoint reports a real owned UDP socket. The advertisement proposes only
// the WireGuard profile and contributes no Direct candidates.
func (s *AndroidRelay) Endpoint(ctx context.Context, generation uint64) (netip.AddrPort, coordinator.TransportAdvertisement, error) {
	ad := coordinator.TransportAdvertisement{
		IntentGeneration: generation,
		Capabilities: transport.Capabilities{Version: transport.Version, Engines: []transport.Capability{
			{Engine: transport.WireGuard, ProtocolVersion: "1", ProfileVersion: transport.Version, CryptoSuite: transport.HybridSuite},
		}},
		Endpoints: []coordinator.TransportEndpoint{},
		ProposedProfiles: []transport.Profile{
			{Version: transport.Version, ID: transport.WireGuard, Revision: 1, Engine: transport.WireGuard, ProtocolVersion: "1", Prelude: []transport.Datagram{}, CryptoSuite: transport.HybridSuite},
		},
	}
	if err := coordinator.ValidateTransportAdvertisement(ad); err != nil {
		return netip.AddrPort{}, ad, err
	}
	port, err := s.primary.BoundPort()
	if err != nil {
		return netip.AddrPort{}, ad, err
	}
	// UDP connect determines the underlay source without sending a datagram.
	probe, err := s.bridge.Dialer(2*time.Second).DialContext(ctx, "udp4", "192.0.2.1:9")
	if err != nil {
		return netip.AddrPort{}, ad, err
	}
	defer probe.Close()
	address, ok := probe.LocalAddr().(*net.UDPAddr)
	if !ok {
		return netip.AddrPort{}, ad, ErrConfiguration
	}
	source := address.AddrPort().Addr().Unmap()
	if !source.Is4() || !source.IsGlobalUnicast() {
		return netip.AddrPort{}, ad, ErrConfiguration
	}
	return netip.AddrPortFrom(source, port), ad, nil
}

func (s *AndroidRelay) Refresh(value connectivity.Map) error {
	s.lease.PausePackets(true)
	if err := s.lease.Confirm(value); err != nil {
		return err
	}
	if err := s.filtered.UpdateMap(value, s.lease); err != nil {
		return err
	}
	if err := s.packet.Update(value); err != nil {
		return err
	}
	s.supervisor.Update(value)
	s.lease.PausePackets(false)
	return nil
}

// RefreshCandidates updates pair addresses without extending the map lease
// or applying native routes from a candidate-only record.
func (s *AndroidRelay) RefreshCandidates(value connectivity.Map) {
	if value.CandidateSerial() != 0 && s.lease.MatchesMap(value) {
		s.supervisor.Update(value)
	}
}

func (s *AndroidRelay) watchLease(ctx context.Context, interval time.Duration) {
	defer s.Close()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !s.lease.Permissions().ExistingFlows {
				return
			}

		}
	}
}

func (s *AndroidRelay) Close() error {
	s.closeOnce.Do(func() {
		s.stop()
		if s.lease != nil {
			s.lease.Revoke()
		}
		if s.filtered != nil {
			s.filtered.DropPolicy()
		}
		if s.supervisor != nil {
			s.supervisor.Close()
		}
		if s.primary != nil {
			s.primary.Close()
		}
		if s.packet != nil {
			s.closeErr = s.packet.Close()
		}
		s.closeErr = errors.Join(s.closeErr, s.bridge.Close())
	})
	return s.closeErr
}
