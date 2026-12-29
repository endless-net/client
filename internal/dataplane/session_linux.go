package dataplane

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/publicationproxy"
	"google.golang.org/protobuf/proto"

	"github.com/endless-net/client/internal/underlay"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/tunnel-go/wireguard/conn"
	"github.com/google/uuid"
)

type LinuxSessionConfig struct {
	RelayedSwitchDelay                     string
	signals                                negotiationSignals
	ReportSTUNBinding                      func(string)
	Publication                            *publicationproxy.LinuxRuntime
	FlowCapacity, FlowDumpBytes            int
	MTU, MaxPeers, MaxGrants, MaxProtected int
	ListenPort                             uint16
	RandomListenPort                       bool
	Relay                                  RelayConfig
	ProbeInterval, RetryInterval           time.Duration
}

type LinuxSession struct {
	observed atomic.Pointer[appliedView]
	dnsObservation
	dns               linuxSessionDNS
	stopMu            sync.Mutex
	mu                sync.Mutex
	ctx               context.Context
	cancel            context.CancelFunc
	store             *state.Store
	ledger            state.LinuxNetworkLedger
	clock             connectivity.Clock
	lease             *connectivity.Lease
	config            LinuxSessionConfig
	resources         *TransportResources
	profile           string
	generation        uint64
	identity          linuxFilterIdentity
	forward           *forwardWatch
	receipt           state.LinuxNetworkReceipt
	advertisements    chan struct{}
	lanAddresses      []netip.Addr
	link              *linuxLink
	packets           *packetSwitch
	engine            *Engine
	supervisor        *transportSupervisor
	operation         *connectivity.OperationBudget
	current           connectivity.Map
	policy            linuxFilterPlan
	retained          []netip.Addr
	prepared, stopped bool
	drainedPackets    *packetSwitch
	flows             connectivity.FlowMonitor
	publication       *publicationproxy.LinuxWorker
	resourcePathState
}

func NewLinuxSession(parent context.Context, store *state.Store, ledger state.LinuxNetworkLedger, clock connectivity.Clock, profile string, generation uint64, config LinuxSessionConfig, resources *TransportResources) (*LinuxSession, error) {
	if parent == nil || store == nil || resources == nil || resources.budget == nil ||
		config.MTU < 576 || config.MTU > 1500 || config.MaxPeers <= 0 || config.MaxGrants <= 0 ||
		config.MaxProtected <= 0 || config.ProbeInterval <= 0 ||
		config.RetryInterval <= 0 || config.Relay.Validate() != nil {
		return nil, ErrConfiguration
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, ErrConfiguration
	}
	name := "en" + strings.ReplaceAll(id.String(), "-", "")[:12]
	zone := binary.BigEndian.Uint16(id[6:8]) | 0x8000
	mark := linuxSessionMark(id)
	ctx, cancel := context.WithCancel(parent)
	lease, err := connectivity.NewProfileLease(ctx, clock, profile, generation, store)
	if err != nil {
		cancel()
		return nil, err
	}
	return &LinuxSession{
		ctx: ctx, cancel: cancel, store: store, ledger: ledger, clock: clock, lease: lease,
		config: config, resources: resources, profile: profile, generation: generation,
		identity:       linuxFilterIdentity{table: name, tunnel: name, owner: id.String(), zone: zone, mark: mark},
		receipt:        state.LinuxNetworkReceipt{Table: name, Owner: id.String()},
		advertisements: make(chan struct{}, 1),
	}, nil
}

func (s *LinuxSession) FlowMonitor() *connectivity.FlowMonitor { return &s.flows }

func (*LinuxSession) String() string   { return "[Linux connectivity session]" }
func (*LinuxSession) GoString() string { return "[Linux connectivity session]" }

func (s *LinuxSession) Start(ctx context.Context, value connectivity.Map) error {
	return s.apply(ctx, value, true)
}

func (s *LinuxSession) Restore(ctx context.Context, value connectivity.Map) error {
	// A retained cursor is replay protection, not permission to recreate a link.
	return s.Start(ctx, value)
}

func (s *LinuxSession) Refresh(ctx context.Context, value connectivity.Map) error {
	return s.apply(ctx, value, false)
}

func (s *LinuxSession) apply(ctx context.Context, value connectivity.Map, first bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyLocked(ctx, value.RetainDomainRoutes(s.current, s.lease), first, false, nil)
}

func (s *LinuxSession) applyLocked(ctx context.Context, value connectivity.Map, first, localDNS bool, mutated *bool) (retErr error) {
	steps := diagnostics.Start(ctx, "map.apply", "preflight", "generation", s.generation, "network_revision", value.Cursor().Revision.Network, "first", first)
	defer func() { steps.End(retErr) }()
	if s.stopped || first != (s.engine == nil) {
		return ErrClosed
	}
	if first {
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
			s.supervisor.Update(value)
		}
		return nil
	}
	if !first && !localDNS && s.current.Cursor() == value.Cursor() {
		return connectivity.ErrReplay
	}
	if !localDNS {
		s.lease.PauseForApply(value)
	}
	defer func() {
		if retErr != nil && !localDNS {
			s.lease.Revoke()
		}
	}()
	if value.Denied() {
		return connectivity.ErrDenied
	}
	if s.publication != nil && !s.publication.Matches(value) {
		steps.Next("publication_stop")
		if err := s.publication.Stop(ctx); err != nil {
			return err
		}
		s.publication = nil
	}
	steps.Next("profile")
	profile, err := s.profileForMap(ctx, value, false)
	if err != nil {
		return err
	}
	defer clear(profile.Keys.WireGuardPrivate)
	if !localDNS {
		steps.Next("persist_cursor")
		if err := connectivity.PersistCursor(ctx, s.store, s.generation, value); err != nil {
			return err
		}
		steps.Next("confirm_lease")
		if err := s.lease.Confirm(value); err != nil {
			return err
		}
	}
	steps.Next("snapshot")
	snapshot, err := value.Snapshot()
	if err != nil || len(snapshot.Peers) > s.config.MaxPeers {
		return ErrConfiguration
	}
	steps.Next("prepare_filter")
	native, err := value.NativeSnapshot()
	if err != nil {
		return err
	}
	policy, err := prepareLinuxFilter(value.WithOfflineRouteGuards(native), s.config.MaxGrants, s.config.MaxProtected)
	if err != nil {
		return err
	}
	if err := policy.retainDomainGuards(s.policy, s.config.MaxProtected); err != nil {
		return err
	}
	if value.Restrictions().BlockInbound {
		policy.remoteIngress = nil
	}
	// Keep old destination guards through route removal. There is no interval
	// during which a protected address can fall through to a foreign route.
	steps.Next("plan_routes")
	paths, err := mapResourcePaths(native)
	if err != nil {
		return err
	}
	destinations := linuxRouteDestinations(policy.protected[1:], paths)
	sample, err := s.clock.Sample()
	if err != nil {
		return err
	}
	paths, err = observedResourcePaths(snapshot, s.resourceEvidence, sample, s.packets)
	if err != nil {
		return err
	}
	s.retained = append(slices.Clone(s.policy.protected), policy.protected...)
	if first {
		steps.Next("prepare_ledger")
		if err := s.ledger.Prepare(ctx, s.receipt); err != nil {
			return err
		}
		s.prepared = true
		steps.Next("install_deny_filter")
		if err := s.filters(ctx, value, &policy, true, linuxDeny); err != nil {
			return err
		}
		steps.Next("open_link")
		s.link, err = openLinuxLink(ctx, s.identity.tunnel, s.config.MTU)
		if err != nil {
			return err
		}
	} else {
		transition := policy.transitionFrom(s.policy, s.lease.AllowsPathMap(s.current))
		steps.Next("transition_filter")
		if mutated != nil {
			*mutated = true
		}
		if err := s.filters(ctx, value, &transition, false, linuxOnline); err != nil {
			return err
		}
		policy.deadlineAdvance = transition.deadlineAdvance
	}
	steps.Next("configure_addresses_and_routes")
	if err := s.link.configure(ctx, policy.address, destinations); err != nil {
		return err
	}
	_, transit6 := policy.domain6Routes()
	if err := s.forwardIPv6(ctx, ipv6Conf, transit6); err != nil {
		return err
	}
	if err := s.link.configureDomain6(ctx, policy); err != nil {
		return err
	}
	steps.Next("configure_exit")
	if err := s.configureExit(ctx, policy); err != nil {
		return err
	}
	if policy.transitCount > 0 {
		steps.Next("configure_forwarding")
		if err := s.link.routerForwarding(true); err != nil {
			return err
		}
	}
	if first {
		steps.Next("start_transport")
		if err := s.startTransport(ctx, value, profile, paths); err != nil {
			return err
		}
	} else {
		steps.Next("update_packet_paths")
		if err := s.packets.updatePaths(value, paths); err != nil {
			return err
		}
		steps.Next("apply_peer_paths")
		if err := s.engine.applyPaths(ctx, snapshot, profile.Keys.WireGuardPrivate, paths); err != nil {
			return err
		}
		steps.Next("update_supervisor")
		s.supervisor.Update(value)
	}
	var pending *clientv0.DnsApplication
	hasDNS := connectivity.MapDNSConfig(snapshot) != nil
	if !localDNS && (hasDNS || s.dns.proxy != nil) {
		pending = s.beginDNS(snapshot)
	}
	if !localDNS {
		steps.Next("apply_dns")
		if err := s.applyDNS(ctx, value, snapshot); err != nil {
			s.finishDNS(pending, !hasDNS, err)
			return err
		}
	}
	steps.Next("check_profile")
	fenced, err := s.profileForMap(ctx, value, true)
	if err != nil {
		s.finishDNS(pending, !hasDNS, err)
		return err
	}
	clear(fenced.Keys.WireGuardPrivate)
	s.finishDNS(pending, !hasDNS, nil)
	steps.Next("activate_filter")
	if err := s.filters(ctx, value, &policy, false, linuxOnline); err != nil {
		return err
	}
	s.current, s.policy = value, policy
	if first && s.config.FlowCapacity > 0 && s.config.FlowDumpBytes > 0 {
		go s.observeFilter()
	}
	s.observed.Store(&appliedView{value, s.engine, s.packets, s.supervisor})
	if localDNS {
		return nil
	}
	expected, ok := ctx.Value(sourceEpochKey{}).(uint64)
	if !ok {
		expected, _ = s.lease.SourceSignal()
	}
	if err := s.lease.EndSourceTransition(expected); errors.Is(err, connectivity.ErrSourceChanged) {
		return nil
	} else if err != nil {
		return err
	}
	s.lease.PausePackets(false)
	if !s.lease.Permissions().NewFlows {
		return connectivity.ErrExpired
	}
	if s.config.Publication != nil && s.publication == nil {
		s.publication, err = s.config.Publication.Start(s.ctx, s.lease, s.link.index, s.link.address)
		if err != nil {
			return err
		}
		s.supervisor.setPublicationPeers(s.publication.WarmPeers)
	}
	return connectivity.RecordAppliedMap(ctx, s.store, s.generation, value)
}

// WireGuard reopens its UDP sockets when the bind changes. Mark every new
// socket before the engine can send a handshake or expose a receiver.
type linuxUnderlayBind struct{ conn.Bind }

func (b linuxUnderlayBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	receivers, actual, err := b.Bind.Open(port)
	if err != nil {
		return nil, 0, err
	}
	if err := b.SetMark(underlay.Mark); err != nil {
		return nil, 0, errors.Join(err, b.Close())
	}
	return receivers, actual, nil
}

func (s *LinuxSession) startTransport(ctx context.Context, value connectivity.Map, profile state.Profile, paths []connectivity.ResourcePath) error {
	reservation, err := s.resources.budget.reserve(s.lease, "", enginePrimary)
	if err != nil {
		return err
	}
	s.packets, err = newPacketSwitch(s.ctx, s.link.device, s.lease, value, s.config.MTU, s.config.MaxPeers)
	if err != nil {
		reservation.release()
		return err
	}
	s.packets.preference.relayDelay = s.config.RelayedSwitchDelay
	s.packets.enablePeerDNS(s.installDomain)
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
	if err := s.engine.applyPaths(ctx, snapshot, profile.Keys.WireGuardPrivate, paths); err != nil {
		return err
	}
	s.supervisor, err = newTransportSupervisor(s.ctx, value, s.lease, s.clock, s.profile, s.generation, profile.Keys.WireGuardPrivate,
		s.resources.budget, s.packets, s.engine, supervisorConfig{sessionUDP: socket, signals: s.config.signals,
			hostKernel: s.prepareHostCandidate, selectDirect: s.selectHostDirect, hintStore: s.store, networkContext: linuxTransportContext,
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

func (s *LinuxSession) profileForMap(ctx context.Context, value connectivity.Map, checkCursor bool) (state.Profile, error) {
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

// Stage the socket grant before its routes. Session locking serializes the
// firewall transaction and route changes with signed map and offline updates.
func (s *LinuxSession) installPeerProbe(ctx context.Context, socket *linuxProbeSocket, relay *RelayTransport) error {
	if !s.mu.TryLock() {
		return connectivity.ErrSourceChanged
	}
	defer s.mu.Unlock()
	if s.stopped || s.link == nil || socket == nil || socket.conn == nil {
		return ErrClosed
	}
	b := socket.binding
	if !relay.permitsProbeRoute(b.local.String(), b.peer.String()) {
		return ErrIPConflict
	}
	if _, exists := s.link.probes[b.peer]; exists {
		return ErrIPConflict
	}
	original := b.assignment
	epoch, changed := s.lease.SourceSignal()
	if original == nil || original.lease != s.lease || epoch != b.sourceEpoch {
		return ErrNoAuthority
	}
	sample, err := s.clock.Sample()
	if err != nil {
		return err
	}
	a, err := newCandidateAssignment(s.current, s.lease, original.peer.ID, original.offer.Profile.ID, sample.Wall)
	if err != nil || !a.keepPair(original.localEndpoint, original.peerEndpoint) || !original.sameProbe(a) {
		return ErrNoAuthority
	}
	iface, err := net.InterfaceByIndex(socket.index)
	if err != nil || iface.Name != b.device {
		return ErrAdapterOwnership
	}
	if _, err := ownedLinuxPeer(ctx, iface, s.identity.owner); err != nil {
		return err
	}
	policy := s.policy
	policy.probes = []linuxProbeBinding{b}
	if err = s.filters(ctx, s.current, &policy, false, linuxOnline); err == nil {
		err = s.link.addProbeRoute(ctx, b)
	}
	if err == nil && canFinishPreparation(ctx, s.clock, a, changed) && relay.permitsProbeRoute(b.local.String(), b.peer.String()) {
		return nil
	}
	if err == nil {
		err = ErrNoAuthority
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	// Remove any route first while both addresses are still protected. A
	// failure leaves the session fenced for owner-ledger recovery.
	if current, ok := s.link.probes[b.peer]; ok && current == b {
		if removeErr := s.link.removeProbeRoute(cleanup, b); removeErr != nil {
			s.lease.Revoke()
			return errors.Join(err, removeErr, s.filters(cleanup, s.current, &s.policy, false, linuxDeny))
		}
	}
	if restoreErr := s.filters(cleanup, s.current, &s.policy, false, s.peerFilterMode()); restoreErr != nil {
		s.lease.Revoke()
		return errors.Join(err, restoreErr, s.filters(cleanup, s.current, &s.policy, false, linuxDeny))
	}
	return err
}

func (s *LinuxSession) peerFilterMode() linuxFilterMode {
	perm := s.lease.Permissions()
	if !perm.ExistingFlows {
		return linuxDeny
	}
	if !perm.NewFlows {
		return linuxExisting
	}
	return linuxOnline
}

func (s *LinuxSession) filters(ctx context.Context, value connectivity.Map, policy *linuxFilterPlan, install bool, mode linuxFilterMode) error {
	handle, err := linuxNFTLookup(ctx, s.receipt)
	if err != nil || (handle == 0) != install {
		return ErrPolicyOwnership
	}
	if mode != linuxDeny {
		sample, err := s.clock.Sample()
		if err != nil {
			return err
		}
		advance, err := value.WallDeadlineAdvance(sample)
		if err != nil {
			return err
		}
		policy.deadlineAdvance = max(policy.deadlineAdvance, advance)
	}
	// Probe and route bindings describe this installation only.
	effective := *policy
	var authorityErr error
	retained := s.retained
	if s.link != nil && len(s.link.probes) > 0 {
		snapshot, snapshotErr := value.Snapshot()
		sample, clockErr := s.clock.Sample()
		authorityErr = errors.Join(snapshotErr, clockErr)
		if mode == linuxDeny || authorityErr != nil {
			retained = slices.Clone(retained)
			for _, binding := range s.link.probes {
				retained = append(retained, binding.local, binding.peer)
			}
			mode = linuxDeny
		} else {
			retained = s.link.applyPeerBindings(&effective, retained, value, snapshot, s.lease, sample.Wall)
		}
	}
	transaction, err := effective.transaction(s.identity, install, mode, retained)
	if err != nil {
		return err
	}
	transit := mode != linuxDeny && effective.transitCount > 0
	if transit && s.forward == nil {
		if !s.receipt.Forward {
			next := s.receipt
			next.Forward = true
			if err := s.ledger.Replace(ctx, s.receipt, next); err != nil {
				return err
			}
			s.receipt = next
		}
		// Subscribe before inspecting the host to close the startup race.
		s.forward, err = watchForward()
		if err != nil {
			return err
		}
	}
	// Enable the passthrough while the earlier hook still denies transit.
	// On retirement reverse the order so a host error cannot delay revocation.
	if transit {
		if err := syncForward(ctx, s.receipt, true); err != nil {
			return err
		}
	}
	err = linuxNFTApply(ctx, transaction)
	if !transit && s.forward != nil {
		s.stopForwardWatch()
		err = errors.Join(err, syncForward(ctx, s.receipt, false))
	}
	return errors.Join(authorityErr, err)
}

// Keep installed addresses protected until their routes are removed. Restore
// per-device permissions only for the same pair in the newly verified map.
func (l *linuxLink) applyPeerBindings(policy *linuxFilterPlan, retained []netip.Addr, value connectivity.Map, snapshot coordinator.NetworkMapSnapshot, lease *connectivity.Lease, now time.Time) []netip.Addr {
	peers := make(map[string]coordinator.Peer, len(snapshot.Peers))
	for _, peer := range snapshot.Peers {
		peers[peer.ID] = peer
	}
	retained = slices.Clone(retained)
	epoch, _ := lease.SourceSignal()
	for _, binding := range l.probes {
		retained = append(retained, binding.local, binding.peer)
		original := binding.assignment
		if original == nil || original.lease != lease || binding.sourceEpoch != epoch {
			continue
		}
		peer, ok := peers[original.peer.ID]
		if !ok {
			continue
		}
		current, err := signedPeerAssignment(value, lease, snapshot, peer, original.offer.Profile.ID, now)
		if err != nil || !current.keepPair(original.localEndpoint, original.peerEndpoint) || !original.sameProbe(current) {
			continue
		}
		policy.probes = append(policy.probes, binding)
		_, ip, err := current.addresses()
		if iface, ok := l.direct[ip]; err == nil && ok && iface.Name == binding.device {
			if policy.direct == nil {
				policy.direct = make(map[netip.Addr]string)
			}
			policy.direct[ip] = iface.Name
		}
	}
	return retained
}

func (s *LinuxSession) Offline(ctx context.Context) error {
	if ctx == nil {
		return ErrConfiguration
	}
	s.lease.Unavailable()
	return ctx.Err()
}

func (s *LinuxSession) Stop(ctx context.Context) (retErr error) {
	s.lease.Revoke()
	s.cancel()
	s.stopMu.Lock()
	defer s.stopMu.Unlock()
	steps := diagnostics.Start(ctx, "connection.stop", "detach", "generation", s.generation)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	s.stopped = true
	s.stopForwardWatch()
	s.observed.Store(nil)
	supervisor := s.supervisor
	s.supervisor = nil
	s.mu.Unlock()
	if supervisor != nil {
		steps.Next("stop_supervisor")
		supervisor.Close()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var publicationErr error
	if s.publication != nil {
		steps.Next("stop_publication")
		publicationErr = s.publication.Stop(ctx)
		steps.End(publicationErr)
	}
	if s.engine != nil {
		steps.Next("stop_engine")
		s.engine.Close()
		s.engine = nil
	}
	var closeErr error
	if s.packets != nil {
		steps.Next("close_packets")
		closeErr = s.packets.Close()
		if closeErr == nil {
			s.drainedPackets = s.packets
		}
		s.packets, s.link = nil, nil
	} else if s.link != nil {
		steps.Next("close_link")
		closeErr = s.link.device.Close()
		s.link = nil
	}
	steps.End(closeErr)
	if prior := s.dnsResult.Load(); prior != nil {
		// Removing the owned TUN also removes its resolved link configuration.
		steps.Next("verify_dns_removal")
		interfaces, err := net.Interfaces()
		for _, iface := range interfaces {
			if iface.Name == s.identity.tunnel {
				err = ErrAdapterOwnership
				break
			}
		}
		closeErr = errors.Join(closeErr, err)
		if closeErr == nil {
			closeErr = waitResolvedRemoval(ctx, s.receipt)
			if closeErr == nil {
				steps.Next("stop_dns")
				s.dns.stop()
			}
		}
		steps.End(closeErr)
		s.finishDNS(prior, true, closeErr)
	}
	if s.prepared {
		steps.Next("cleanup_network")
		if err := CleanLinuxNetwork(ctx, s.ledger); err != nil {
			return err
		}
		s.prepared = false
		steps.End(nil)
	}
	return errors.Join(publicationErr, closeErr)
}

func (s *LinuxSession) CheckDNSFilterPath(ctx context.Context, m connectivity.Map) error {
	if !dnsFilterPlatform() {
		return connectivity.ErrDNSUnsupported
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.lease.MatchesMap(m) || s.dns.proxy == nil {
		return connectivity.ErrSourceChanged
	}
	err := s.verifyDNS(ctx)
	s.dns.proxy.unconfirmed.Store(err != nil)
	return err
}

func (s *LinuxSession) DNSFilterCurrent(m connectivity.Map, end time.Time) bool {
	return dnsFilterPlatform() && s.lease.MatchesMap(m) && s.lease.GrantDeadlineCurrent(m, end)
}

func (s *LinuxSession) verifyDNS(ctx context.Context) error {
	if err := checkResolvedStub(); err != nil {
		return err
	}
	if err := checkResolvedDomains(ctx, s.link.index, s.dns.domains, s.dns.proxy.routes.Load()); err != nil {
		return err
	}
	current, err := readResolvedLink(ctx, s.link.index)
	if err != nil || current != s.dns.installed {
		return errors.Join(ErrIPConflict, err)
	}
	return nil
}

func (s *LinuxSession) CheckReady(ctx context.Context) error {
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
	if s.publication != nil {
		if err := s.publication.Err(); err != nil {
			return err
		}
	}
	profile, err := s.profileForMap(ctx, s.current, true)
	clear(profile.Keys.WireGuardPrivate)
	if err != nil {
		return err
	}
	if err := s.link.verify(ctx); err != nil {
		return err
	}
	if s.dns.proxy != nil {
		if err := s.verifyDNS(ctx); err != nil {
			return err
		}
	}
	if handle, err := linuxNFTLookup(ctx, s.receipt); err != nil || handle == 0 {
		return ErrPolicyOwnership
	}
	_, err = s.engine.BoundPort()
	return err
}

func (s *LinuxSession) UnderlayChanged() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stopped {
		underlayMoved(s.supervisor, s.dns.proxy)
	}
}

func (s *LinuxSession) CheckNetwork(ctx context.Context) (retErr error) {
	steps := diagnostics.Start(ctx, "network.verify", "preflight", "generation", s.generation)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return ErrClosed
	}
	steps.Next("verify_link")
	if err := s.link.verify(ctx); err != nil {
		return s.probeOwnershipFailure(err)
	}
	if s.policy.transitCount > 0 {
		steps.Next("verify_router_forwarding")
		if err := s.link.routerForwarding(false); err != nil {
			s.lease.Revoke()
			return err
		}
	}
	steps.Next("verify_nft_table")
	handle, err := linuxNFTLookup(ctx, s.receipt)
	if err != nil {
		return s.probeOwnershipFailure(err)
	}
	if handle == 0 {
		s.lease.Revoke()
		return ErrPolicyOwnership
	}
	if s.forward != nil {
		steps.Next("reconcile_forward")
		if err := s.reconcileForward(ctx); err != nil {
			s.lease.Revoke()
			return err
		}
	}
	if s.supervisor != nil {
		steps.Next("check_underlay")
		addresses, err := s.underlayAddresses()
		if err != nil {
			return errors.Join(ErrNetworkInventory, err)
		} else if !slices.Equal(addresses, s.lanAddresses) {
			if socket := s.supervisor.config.sessionUDP; socket != nil {
				socket.networkChanged(s.lanAddresses, addresses)
				s.supervisor.notify()
			}
			s.lanAddresses = addresses
			select {
			case s.advertisements <- struct{}{}:
			default:
			}
		}
	}
	return nil
}

func (s *LinuxSession) ProbePaths(ctx context.Context) (retErr error) {
	steps := diagnostics.StartProbe(ctx, s.generation)
	defer func() { steps.End(retErr) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	steps.Next("check_packet_io")
	if err := s.packets.Err(); err != nil {
		return err
	}
	if s.policy.transitCount > 0 {
		steps.Next("verify_router_forwarding")
		if err := s.link.routerForwarding(false); err != nil {
			s.lease.Revoke()
			return err
		}
	}
	steps.Next("probe_direct")
	if err := s.engine.ProbeDirect(ctx); err != nil {
		return err
	}
	steps.Next("reconcile_resource_routes")
	return s.reconcileResourcePaths(ctx)
}

func (s *LinuxSession) probeOwnershipFailure(err error) error {
	// A cancelled inventory read has no ownership result. The next probe
	// checks again under the existing lease and its original expiry.
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		s.lease.Revoke()
	}
	return err
}

func (s *LinuxSession) BoundPort() (uint16, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return 0, ErrClosed
	}
	return s.engine.BoundPort()
}

func (s *LinuxSession) TransportAdvertisement(addr netip.Addr, sources *state.EndpointSources) (coordinator.TransportAdvertisement, error) {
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

func (s *LinuxSession) AdvertisementSignal() <-chan struct{} { return s.advertisements }
func (s *LinuxSession) MapEpoch(m connectivity.Map) uint64   { return s.lease.MapEpoch(m) }
func (s *LinuxSession) BlockSource() uint64                  { return s.lease.BlockSource() }
func (s *LinuxSession) RevokeSource()                        { s.lease.Revoke(); s.cancel() }

func (s *LinuxSession) RemotePeer(p state.Profile, ref connectivity.RemotePeerSelector) (connectivity.RemotePeerPath, bool) {
	return s.observed.Load().remotePeer(p, ref)
}

func (s *LinuxSession) ConnectionLocal() connectivity.LocalObservation {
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

// WireGuard reopens its UDP sockets when the bind changes. Mark every new
// socket before the engine can send a handshake or expose a receiver.

func linuxRouteDestinations(peers []netip.Addr, paths []connectivity.ResourcePath) []netip.Prefix {
	destinations := make([]netip.Prefix, 0, len(peers)+len(paths))
	for _, peer := range peers {
		destinations = append(destinations, netip.PrefixFrom(peer, 32))
	}
	for _, path := range paths {
		if path.Prefix.Addr().Is4() && path.Prefix.Bits() != 0 {
			destinations = append(destinations, path.Prefix)
		}
	}
	slices.SortFunc(destinations, func(a, b netip.Prefix) int { return a.Compare(b) })
	return slices.Compact(destinations)
}

func (s *LinuxSession) reconcileResourcePaths(ctx context.Context) error {
	if len(s.policy.activeResources) == 0 {
		return nil
	}
	m, err := s.current.Snapshot()
	if err != nil {
		return err
	}
	sample, err := s.clock.Sample()
	if err != nil {
		return err
	}
	return s.reconcile(m, sample, s.config.ProbeInterval, s.supervisor.transportStatuses(s.current), s.packets, s.current, func(paths []connectivity.ResourcePath) error {
		profile, err := s.profileForMap(ctx, s.current, true)
		if err != nil {
			return err
		}
		defer clear(profile.Keys.WireGuardPrivate)
		return s.engine.applyPaths(ctx, m, profile.Keys.WireGuardPrivate, paths)
	})
}

func (s *LinuxSession) VerifyDirectPathStopped(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stopped || s.prepared || s.drainedPackets == nil || s.engine != nil || s.link != nil || s.identity.tunnel == "" {
		return ErrAdapterOwnership
	}
	select {
	case <-s.drainedPackets.done:
	default:
		return ErrAdapterOwnership
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return err
	}
	for _, iface := range interfaces {
		if iface.Name == s.identity.tunnel {
			return ErrAdapterOwnership
		}
	}
	return ctx.Err()
}

func (s *LinuxSession) underlayAddresses() ([]netip.Addr, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	return linuxUnderlayIPv4(interfaces, s.identity.tunnel, dumpIPv4Addresses)
}

func (s *LinuxSession) installDomain(ctx context.Context, observed connectivity.Map, a coordinator.Application, r coordinator.DomainRouter, name string, ips []netip.Addr) error {
	for !s.mu.TryLock() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
	defer s.mu.Unlock()
	if s.stopped || ctx.Err() != nil || s.current.Cursor() != observed.Cursor() || !s.lease.DomainCurrent(observed, a.ID) || !s.lease.Permissions().NewFlows || !s.lease.GrantDeadlineCurrent(observed, r.ExpiresAt) {
		return ErrNoAuthority
	}
	next, changed, err := s.current.WithNamedDomainAnswer(a.ID, a.PolicyHash, r.Connector, name, ips)
	if err != nil {
		return err
	}
	if changed {
		snap, err := next.Snapshot()
		if err != nil {
			return err
		}
		if r.Connector.NodeID != snap.Node.ID {
			foreign, err := s.foreignNetworks(ctx)
			if err != nil {
				return err
			}
			next, err = next.WithLocalConflicts(ips, foreign)
			if err != nil {
				return err
			}
		}
		sample, err := s.clock.Sample()
		if err != nil {
			return err
		}
		if err := s.noteDNSPath(next, r.Connector, sample); err != nil {
			return err
		}
		previous := s.current
		var mutated bool
		if err := s.applyLocked(ctx, next, false, true, &mutated); err != nil {
			if mutated {
				rollback, cancel := context.WithTimeout(s.ctx, peerLookupTimeout)
				defer cancel()
				if undo := s.applyLocked(rollback, previous, false, true, nil); undo != nil {
					s.lease.Revoke()
					return errors.Join(err, undo)
				}
			}
			return err
		}
	}
	if !changed {
		s.current = next
	}
	if err := s.supervisor.waitDomainRoutes(ctx, s.current); err != nil {
		return err
	}
	if !s.lease.DomainCurrent(s.current, a.ID) || !s.lease.GrantDeadlineCurrent(s.current, r.ExpiresAt) || !s.lease.Permissions().NewFlows {
		return ErrNoAuthority
	}
	return nil
}
