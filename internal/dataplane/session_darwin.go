package dataplane

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/androidvpn"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"google.golang.org/protobuf/proto"
)

type DarwinSessionConfig struct {
	RelayedSwitchDelay           string
	ReportSTUNBinding            func(string)
	MTU, MaxPeers                int
	ListenPort                   uint16
	RandomListenPort             bool
	Relay                        RelayConfig
	ProbeInterval, RetryInterval time.Duration
}

type DarwinSession struct {
	observed atomic.Pointer[appliedView]
	dnsObservation
	filtered       *androidvpn.FilteredTunnel
	inbound        androidvpn.InboundPolicy
	dns            darwinDNS
	mu             sync.Mutex
	ctx            context.Context
	cancel         context.CancelFunc
	store          *state.Store
	clock          connectivity.Clock
	lease          *connectivity.Lease
	config         DarwinSessionConfig
	resources      *TransportResources
	profile        string
	generation     uint64
	advertisements chan struct{}
	lanAddresses   []netip.Addr
	link           *darwinLink
	packets        *packetSwitch
	engine         *Engine
	supervisor     *transportSupervisor
	operation      *connectivity.OperationBudget
	current        connectivity.Map
	stopped        bool
}

func NewDarwinSession(parent context.Context, store *state.Store, clock connectivity.Clock, profile string, generation uint64, config DarwinSessionConfig, resources *TransportResources) (*DarwinSession, error) {
	if parent == nil || store == nil || resources == nil || resources.budget == nil ||
		config.MTU < 576 || config.MTU > 1500 || config.MaxPeers <= 0 ||
		config.ProbeInterval <= 0 ||
		config.RetryInterval <= 0 || config.Relay.Validate() != nil {
		return nil, ErrConfiguration
	}

	ctx, cancel := context.WithCancel(parent)
	lease, err := connectivity.NewProfileLease(ctx, clock, profile, generation, store)
	if err != nil {
		cancel()
		return nil, err
	}
	return &DarwinSession{
		ctx: ctx, cancel: cancel, store: store, clock: clock, lease: lease,
		config: config, resources: resources, profile: profile, generation: generation,
		advertisements: make(chan struct{}, 1),
	}, nil
}
func (s *DarwinSession) Start(ctx context.Context, value connectivity.Map) error {
	return s.apply(ctx, value, true)
}

func (s *DarwinSession) Restore(ctx context.Context, value connectivity.Map) error {
	// A retained cursor is replay protection, not permission to recreate a link.
	return s.Start(ctx, value)
}

func (s *DarwinSession) Refresh(ctx context.Context, value connectivity.Map) error {
	return s.apply(ctx, value, false)
}

func (s *DarwinSession) apply(ctx context.Context, value connectivity.Map, first bool) (retErr error) {
	steps := diagnostics.Start(ctx, "map.apply", "preflight", "generation", s.generation, "network_revision", value.Cursor().Revision.Network, "first", first)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || first != (s.engine == nil) {
		return ErrClosed
	}
	if first {
		steps.Next("guard_operation")
		operation, err := connectivity.OperationFromContext(ctx)
		if err != nil {
			return err
		}
		if err := s.lease.GuardOperation(operation); err != nil {
			return err
		}
		s.operation = operation
	}
	if value.CandidateSerial() != 0 {
		if !first && s.current.Cursor() == value.Cursor() && s.supervisor != nil {
			steps.Next("update_supervisor")
			s.supervisor.Update(value)
		}
		return nil
	}
	steps.Next("validate_map")
	if !first && s.current.Cursor() == value.Cursor() {
		return connectivity.ErrReplay
	}
	s.lease.PauseForApply(value)
	defer func() {
		if retErr != nil {
			s.lease.Revoke()
		}
	}()
	if value.Denied() {
		return connectivity.ErrDenied
	}

	steps.Next("profile")
	profile, err := s.profileForMap(ctx, value, false)
	if err != nil {
		return err
	}
	defer clear(profile.Keys.WireGuardPrivate)
	steps.Next("snapshot")
	snapshot, err := value.Snapshot()
	if err != nil || len(snapshot.Peers) > s.config.MaxPeers {
		return ErrConfiguration
	}
	steps.Next("persist_cursor")
	if err = connectivity.PersistCursor(ctx, s.store, s.generation, value); err != nil {
		return err
	}
	steps.Next("confirm_lease")
	if err = s.lease.Confirm(value); err != nil {
		return err
	}
	if first {
		steps.Next("open_link")
		s.link, err = openDarwinLink(ctx, snapshot.Node.AssignedIP, s.config.MTU)
		if err != nil {
			return err
		}
		steps.Next("prepare_filter")
		s.filtered, err = androidvpn.NewFilteredTunnel(s.link, value, s.lease, s.clock)
		if err != nil {
			return err
		}
		steps.Next("activate_filter")
		if err = s.filtered.BindPolicy(&s.inbound, value); err != nil {
			return err
		}
	} else {
		steps.Next("update_filter")
		if err = s.filtered.UpdateMap(value, s.lease); err != nil {
			return err
		}
	}
	steps.Next("configure_addresses_and_routes")
	if err = s.link.apply(ctx, value.WithOfflineRouteGuards(snapshot)); err != nil {
		return err
	}
	if first {
		steps.Next("start_transport")
		if err = s.startTransport(ctx, value, profile, nil); err != nil {
			return err
		}
	} else {
		steps.Next("update_packet_paths")
		if err = s.packets.Update(value); err != nil {
			return err
		}
		steps.Next("update_supervisor")
		s.supervisor.Update(value)
	}
	if connectivity.MapDNSConfig(snapshot) != nil || s.dns.proxy != nil {
		steps.Next("apply_dns")
		pending := s.beginDNS(snapshot)
		err = s.setDNS(ctx, value, snapshot)
		s.finishDNS(pending, connectivity.MapDNSConfig(snapshot) == nil, err)
		if err != nil {
			return err
		}
	}
	steps.Next("check_profile")
	fenced, err := s.profileForMap(ctx, value, true)
	clear(fenced.Keys.WireGuardPrivate)
	if err != nil {
		return err
	}
	steps.Next("activation_fence")
	s.current = value
	s.observed.Store(&appliedView{value, s.engine, s.packets, s.supervisor})
	expected, ok := ctx.Value(sourceEpochKey{}).(uint64)
	if !ok {
		expected, _ = s.lease.SourceSignal()
	}
	if err := s.lease.EndSourceTransition(expected); errors.Is(err, connectivity.ErrSourceChanged) {
		steps.End(err)
		return nil
	} else if err != nil {
		return err
	}
	s.lease.PausePackets(false)
	if !s.lease.Permissions().NewFlows {
		return connectivity.ErrExpired
	}

	steps.Next("record_applied")
	return connectivity.RecordAppliedMap(ctx, s.store, s.generation, value)
}
func (s *DarwinSession) startTransport(ctx context.Context, value connectivity.Map, profile state.Profile, paths []connectivity.ResourcePath) error {
	reservation, err := s.resources.budget.reserve(s.lease, "", enginePrimary)
	if err != nil {
		return err
	}
	s.packets, err = newPacketSwitch(s.ctx, s.filtered, s.lease, value, s.config.MTU, s.config.MaxPeers)
	if err != nil {
		reservation.release()
		return err
	}
	s.packets.preference.relayDelay = s.config.RelayedSwitchDelay
	socket := &sessionUDP{Bind: &networkBind{}, reportBinding: s.config.ReportSTUNBinding, logger: s.resources.budget.logger,
		preferredPort: preferredSessionPort(profile, s.config.RandomListenPort)}
	s.engine, err = NewEngine(wireGuardPort{s.packets.primary}, socket, s.config.MaxPeers, s.config.ListenPort, s.lease)
	if err != nil {
		reservation.release()
		return err
	}
	s.engine.reservation = reservation
	s.engine.direct.logger = s.resources.budget.logger
	snapshot, err := value.Snapshot()
	if err != nil {
		return err
	}
	if err := s.packets.updatePaths(value, paths); err != nil {
		return err
	}
	snapshot.Peers = nil
	if err := s.engine.applyPaths(ctx, snapshot, profile.Keys.WireGuardPrivate, paths); err != nil {
		return err
	}
	s.supervisor, err = newTransportSupervisor(s.ctx, value, s.lease, s.clock, s.profile, s.generation, profile.Keys.WireGuardPrivate,
		s.resources.budget, s.packets, s.engine, supervisorConfig{sessionUDP: socket,
			relay: s.config.Relay, probeInterval: s.config.ProbeInterval, retry: s.config.RetryInterval,
			mtu: s.config.MTU, maxPeers: s.config.MaxPeers, advertise: func() {
				select {
				case s.advertisements <- struct{}{}:
				default:
				}
			},
		}, nil)
	return err
}

func (s *DarwinSession) profileForMap(ctx context.Context, value connectivity.Map, checkCursor bool) (state.Profile, error) {
	view, err := s.store.Load(ctx)
	if err != nil {
		return state.Profile{}, err
	}
	profile, ok := view.Profiles[s.profile]
	for id, p := range view.Profiles {
		clear(p.Keys.IdentityPrivate)
		if id != s.profile {
			clear(p.Keys.WireGuardPrivate)
		}
	}
	if !ok || view.ActiveProfileID != s.profile || profile.Connection == nil {
		clear(profile.Keys.WireGuardPrivate)
		return state.Profile{}, state.ErrStale
	}
	if err := value.CheckBinding(profile, s.generation); err != nil {
		clear(profile.Keys.WireGuardPrivate)
		return state.Profile{}, err
	}
	if checkCursor && (profile.Connection.MapCursor == nil || *profile.Connection.MapCursor != value.Cursor()) {
		clear(profile.Keys.WireGuardPrivate)
		return state.Profile{}, state.ErrStale
	}
	return profile, nil
}

func (s *DarwinSession) Offline(ctx context.Context) error {
	if ctx == nil {
		return ErrConfiguration
	}
	s.lease.Unavailable()
	return ctx.Err()
}

func (s *DarwinSession) Stop(ctx context.Context) (retErr error) {
	s.RevokeSource()
	steps := diagnostics.Start(ctx, "connection.stop", "detach", "generation", s.generation)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return nil
	}
	s.stopped = true
	s.observed.Store(nil)
	steps.Next("stop_dns")
	s.dns.stop()
	if s.supervisor != nil {
		steps.Next("stop_supervisor")
		s.supervisor.Close()
	}
	if s.engine != nil {
		steps.Next("stop_engine")
		s.engine.Close()
		s.engine = nil
	}
	if s.filtered != nil {
		steps.Next("drop_policy")
		s.filtered.DropPolicy()
	}
	if s.packets != nil {
		steps.Next("close_packets")
		return s.packets.Close()
	}
	if s.link != nil {
		steps.Next("close_link")
		return s.link.Close()
	}
	return nil
}
func (s *DarwinSession) CheckReady(ctx context.Context) error {
	operation, err := connectivity.OperationFromContext(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.engine == nil {
		return ErrClosed
	}
	if operation != s.operation || !operation.Active() {
		return ErrNoAuthority
	}
	if expected, ok := ctx.Value(sourceEpochKey{}).(uint64); ok {
		if actual, _ := s.lease.SourceSignal(); actual != expected {
			return connectivity.ErrSourceChanged
		}
	}
	if !s.lease.Permissions().NewFlows {
		return ErrNoAuthority
	}
	if err := s.packets.Err(); err != nil {
		return err
	}

	p, err := s.profileForMap(ctx, s.current, true)
	clear(p.Keys.WireGuardPrivate)
	if err != nil {
		return err
	}
	if err = s.verify(); err != nil {
		return err
	}
	_, err = s.engine.BoundPort()
	return err
}
func (s *DarwinSession) verify() error {
	if err := s.packets.Err(); err != nil {
		return err
	}
	if !s.dns.alive() {
		return ErrPolicyOwnership
	}
	return s.link.verify()
}
func (s *DarwinSession) UnderlayChanged() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stopped {
		underlayMoved(s.supervisor, s.dns.proxy)
	}
}

func (s *DarwinSession) CheckNetwork(ctx context.Context) (retErr error) {
	steps := diagnostics.Start(ctx, "network.verify", "preflight", "generation", s.generation)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return ErrClosed
	}
	steps.Next("verify_link")
	if err := s.verify(); err != nil {
		s.lease.Revoke()
		return err
	}
	steps.Next("check_underlay")
	addresses, err := s.underlayAddresses()
	if err != nil {
		return errors.Join(ErrNetworkInventory, err)
	}
	if !slices.Equal(s.lanAddresses, addresses) {
		if s.supervisor != nil && s.supervisor.config.sessionUDP != nil {
			s.supervisor.config.sessionUDP.networkChanged(s.lanAddresses, addresses)
			s.supervisor.notify()
		}
		s.lanAddresses = addresses
		select {
		case s.advertisements <- struct{}{}:
		default:
		}
	}
	return nil
}

func (s *DarwinSession) ProbePaths(ctx context.Context) (retErr error) {
	steps := diagnostics.StartProbe(ctx, s.generation)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return ErrClosed
	}
	steps.Next("check_packet_io")
	if err := s.packets.Err(); err != nil {
		s.lease.Revoke()
		return err
	}
	steps.Next("check_resolver")
	if !s.dns.alive() {
		s.lease.Revoke()
		return ErrPolicyOwnership
	}
	steps.Next("probe_direct")
	return s.engine.ProbeDirect(ctx)
}

func (s *DarwinSession) underlayAddresses() ([]netip.Addr, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	addresses := make([]netip.Addr, 0)
	for _, iface := range interfaces {
		if iface.Index == s.link.index || iface.Flags&net.FlagUp == 0 || iface.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		rows, err := iface.Addrs()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			prefix, err := netip.ParsePrefix(row.String())
			if err == nil && prefix.Addr().Is4() && prefix.Addr().IsGlobalUnicast() {
				addresses = append(addresses, prefix.Addr())
			}
		}
	}
	slices.SortFunc(addresses, netip.Addr.Compare)
	return slices.Compact(addresses), nil
}

func DarwinUnderlay(ctx context.Context) (netip.Addr, error) {
	dialer := net.Dialer{Timeout: time.Second}
	conn, err := dialer.DialContext(ctx, "udp4", "192.0.2.1:9")
	if err != nil {
		return netip.Addr{}, err
	}
	defer func() { _ = conn.Close() }()
	addr := conn.LocalAddr().(*net.UDPAddr).AddrPort().Addr().Unmap()
	if !addr.Is4() || !addr.IsGlobalUnicast() {
		return netip.Addr{}, ErrConfiguration
	}
	return addr, nil
}
func (s *DarwinSession) BoundPort() (uint16, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return 0, ErrClosed
	}
	return s.engine.BoundPort()
}

func (s *DarwinSession) TransportAdvertisement(addr netip.Addr, sources *state.EndpointSources) (coordinator.TransportAdvertisement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.supervisor == nil {
		return coordinator.TransportAdvertisement{}, ErrClosed
	}
	if s.lanAddresses == nil {
		addresses, err := s.underlayAddresses()
		if err != nil {
			return coordinator.TransportAdvertisement{}, err
		}
		s.lanAddresses = addresses
	}
	addresses := s.lanAddresses
	listeners := s.supervisor.advertisedListeners()
	ad := listenerAdvertisement(s.generation, listeners, addresses...)
	if sources != nil {
		*sources = listenerSources(listeners, addresses)
	}
	if !announcementFits(ad) {
		return coordinator.TransportAdvertisement{}, ErrTransportCapacity
	}
	return ad, nil
}

func (s *DarwinSession) AdvertisementSignal() <-chan struct{} { return s.advertisements }
func (s *DarwinSession) MapEpoch(m connectivity.Map) uint64   { return s.lease.MapEpoch(m) }
func (s *DarwinSession) BlockSource() uint64                  { return s.lease.BlockSource() }
func (s *DarwinSession) RevokeSource()                        { s.lease.Revoke(); s.cancel() }

func (s *DarwinSession) ConnectionLocal() connectivity.LocalObservation {
	if !s.mu.TryLock() {
		local := connectivity.LocalObservation{Permission: s.lease.Permissions()}
		if view := s.observed.Load(); view != nil {
			local = transportObservation(view.value, s.lease, view.engine, view.packets, view.supervisor, false)
		}
		local.DNS = proto.CloneOf(s.dnsResult.Load())
		return local
	}
	defer s.mu.Unlock()
	local := transportObservation(s.current, s.lease, s.engine, s.packets, s.supervisor, s.lease.Permissions().NewFlows)
	local.DNS = proto.CloneOf(s.dnsResult.Load())
	return local
}
