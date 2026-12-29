//go:build windows

package dataplane

import (
	"context"
	"errors"
	"net/netip"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	clientv0 "github.com/endless-net/client/api/client/v0"

	"github.com/endless-net/client/internal/underlay"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/tunnel-go/wireguard/conn"
	"github.com/google/uuid"
	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
	"google.golang.org/protobuf/proto"
)

type WindowsSessionConfig struct {
	RelayedSwitchDelay                                                 string
	ManagedSettings                                                    bool
	ReportSTUNBinding                                                  func(string)
	ReportFailure                                                      func(uint64, string, error)
	MaxPeers, MaxGrants, MaxProtected, MaxInventoryRows, MaxInterfaces int
	MTU                                                                int
	ListenPort                                                         uint16
	RandomListenPort                                                   bool
	RouteMetric                                                        uint32
	DADPollInterval, TransactionWait, ApplyTimeout                     time.Duration
	RelayDialTimeout, RelayIOTimeout, RelayHeartbeatInterval           time.Duration
	ProbeInterval, RelayRetryInterval                                  time.Duration
}

func (c WindowsSessionConfig) Validate() error {
	if (RelayConfig{DialTimeout: c.RelayDialTimeout, IOTimeout: c.RelayIOTimeout, HeartbeatInterval: c.RelayHeartbeatInterval, Now: time.Now}).Validate() != nil || c.ProbeInterval < time.Millisecond || c.ProbeInterval > 30*time.Second || c.RelayRetryInterval < time.Millisecond || c.RelayRetryInterval > 30*time.Second {
		return ErrConfiguration
	}
	if c.MaxPeers <= 0 || c.MaxGrants <= 0 || c.MaxProtected <= 0 || c.MaxInventoryRows <= 0 || c.MaxInterfaces <= 0 || c.MTU < 576 || c.MTU > relayMTUMax || c.DADPollInterval <= 0 || c.ApplyTimeout <= 0 || c.ApplyTimeout > 30*time.Second || c.TransactionWait <= 0 || c.TransactionWait%time.Millisecond != 0 || c.TransactionWait/time.Millisecond > time.Duration(1<<32-1) {
		return ErrConfiguration
	}
	return nil
}

// WindowsSession is one intent's resource owner. A successful Start means local
// application and an acknowledged listener, never a peer handshake/Connected UI.
// Refresh/offline delivery and the daemon worker are separate lifecycle steps.
type WindowsSession struct {
	domain6          netip.Prefix
	releaseUnderlay  func()
	lanInterfaces    map[netip.Addr]uint32
	weakSendOwned    bool
	mu               sync.Mutex
	observed         atomic.Pointer[appliedView]
	store            *state.Store
	profileID, id    string
	generation       uint64
	config           WindowsSessionConfig
	lease            *connectivity.Lease
	resources        *TransportResources
	primary          *engineReservation
	lifetime         context.Context
	created          connectivity.ClockSample
	clock            connectivity.Clock
	operation        *connectivity.OperationBudget
	cancel           context.CancelFunc
	ip               *WindowsIP
	cleanup          *WindowsCleanup
	tunnel           *WindowsTUN
	filters          *WindowsFilters
	engine           *Engine
	packets          *packetSwitch
	supervisor       *transportSupervisor
	dns              *windowsDNSAssignment
	dnsUncertain     *windowsDNSAssignment
	adsChanged       chan struct{}
	started, stopped bool
	resourcePathState
	current          connectivity.Map
	policy           FilterPlan
	grantTimer       *time.Timer
	grantTimerEpoch  uint64
	grantClockCursor state.MapCursor
	grantClockFloor  time.Time
	createTUN        func(context.Context, state.AdapterRecord, int, AdapterJournalWriter) (*WindowsTUN, error)
	makeFilters      func(string, time.Duration, GuardJournalWriter) (*WindowsFilters, error)
	planFilters      func(context.Context, connectivity.Map, string, uint64, uint32, int, int, bool) (FilterPlan, error)
	identity         func(uint64) (adapterIdentity, error)
	setMTU           func(context.Context, state.AdapterRecord, int) error
	makeBind         func() conn.Bind
	networkContext   func(context.Context, []byte) (string, error)
	outer            *windowsOuterBind
	readSearch       func(windows.GUID) ([]string, error)
	writeSearch      func(windows.GUID, []string) error
	dnsObservation
	effectiveDNS func(context.Context, *windowsDNSAssignment, *windowsDNSAssignment) error
	flows        connectivity.FlowMonitor
}

func (s *WindowsSession) FlowMonitor() *connectivity.FlowMonitor { return &s.flows }

func (*WindowsSession) String() string   { return "[Windows connectivity session]" }
func (*WindowsSession) GoString() string { return "[Windows connectivity session]" }

// NewWindowsSession binds authority to the daemon worker's lifetime, not an IPC
// request or UI window. Start receives its own finite operation context.
func NewWindowsSession(parent context.Context, store *state.Store, clock connectivity.Clock, profileID string, generation uint64, config WindowsSessionConfig, resources *TransportResources) (*WindowsSession, error) {
	if parent == nil || store == nil || clock == nil || generation == 0 || config.Validate() != nil || resources == nil || resources.budget == nil || resources.budget.maxPeers != config.MaxPeers {
		return nil, ErrConfiguration
	}
	cleanup, err := NewWindowsCleanup(store, WindowsCleanupConfig{MaxInventoryRows: config.MaxInventoryRows, MaxInterfaces: config.MaxInterfaces, MaxProtected: config.MaxProtected, TransactionWait: config.TransactionWait, PollInterval: config.DADPollInterval, ReportFailure: config.ReportFailure})
	if err != nil {
		return nil, err
	}
	factory, err := NewWindowsTUNFactory(config.MaxInterfaces)
	if err != nil {
		return nil, err
	}
	ip, err := NewWindowsIP(config.MaxInventoryRows)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, ErrConfiguration
	}
	lifetime, cancel := context.WithCancel(parent)
	created, err := clock.Sample()
	if err != nil {
		cancel()
		return nil, err
	}
	lease, err := connectivity.NewProfileLease(lifetime, clock, profileID, generation, store)
	if err != nil {
		cancel()
		return nil, err
	}
	return &WindowsSession{readSearch: readWindowsSearch, writeSearch: writeWindowsSearch, effectiveDNS: verifyWindowsDNSPolicy, store: store, profileID: profileID, id: id.String(), generation: generation, config: config, lease: lease, resources: resources, lifetime: lifetime, created: created, clock: clock, cancel: cancel, ip: ip, cleanup: cleanup, adsChanged: make(chan struct{}, 1), createTUN: factory.Create, makeFilters: NewWindowsFilters, planFilters: PrepareFilterPlan, identity: nativeTUNAPI{}.identity, setMTU: setOwnedMTU, makeBind: func() conn.Bind { return &networkBind{} }, networkContext: func(ctx context.Context, key []byte) (string, error) {
		return windowsTransportContext(ctx, key, config.MaxInventoryRows, config.MaxInterfaces)
	}}, nil
}

func clearSessionKeys(value state.State) {
	for _, p := range value.Profiles {
		clear(p.Keys.WireGuardPrivate)
		clear(p.Keys.IdentityPrivate)
	}
}

func (s *WindowsSession) profile(ctx context.Context, m connectivity.Map, cursor bool) (state.Profile, error) {
	value, err := s.store.Load(ctx)
	if err != nil {
		return state.Profile{}, err
	}
	p, ok := value.Profiles[s.profileID]
	if !ok || value.ActiveProfileID != s.profileID {
		clearSessionKeys(value)
		return state.Profile{}, state.ErrStale
	}
	if err := m.CheckBinding(p, s.generation); err != nil {
		clearSessionKeys(value)
		return state.Profile{}, err
	}
	if cursor && (p.Connection.MapCursor == nil || *p.Connection.MapCursor != m.Cursor()) {
		clearSessionKeys(value)
		return state.Profile{}, state.ErrStale
	}
	// Keep only the selected WG key until synchronous engine application.
	clear(p.Keys.IdentityPrivate)
	for id, other := range value.Profiles {
		if id != s.profileID {
			clear(other.Keys.IdentityPrivate)
			clear(other.Keys.WireGuardPrivate)
		}
	}
	return p, nil
}

var errJournalUnchanged = errors.New("native resource journal unchanged")

func (s *WindowsSession) change(ctx context.Context, m connectivity.Map, fn func(*state.ResourceJournal) error) (*state.ResourceJournal, error) {
	var journal state.ResourceJournal
	err := s.store.UpdateCurrent(ctx, func(value *state.State) error {
		p, ok := value.Profiles[s.profileID]
		if !ok || value.ActiveProfileID != s.profileID {
			return state.ErrStale
		}
		if err := m.CheckBinding(p, s.generation); err != nil {
			return err
		}
		j := p.Connection.Journal
		if p.Connection.MapCursor == nil || *p.Connection.MapCursor != m.Cursor() || j == nil || j.ID != s.id || j.Generation != s.generation || j.Adapter == nil || j.Adapter.Phase != state.EffectApplied {
			return state.ErrStale
		}
		before := copyJournal(*j)
		if err := fn(j); err != nil {
			return err
		}
		journal = copyJournal(*j)
		if reflect.DeepEqual(before, journal) {
			return errJournalUnchanged
		}
		value.Profiles[s.profileID] = p
		return nil
	})
	if err != nil && !errors.Is(err, errJournalUnchanged) {
		return nil, err
	}
	return &journal, nil
}

func (s *WindowsSession) replaceFilters(ctx context.Context, m connectivity.Map, plan FilterPlan) error {
	_, err := s.change(ctx, m, func(j *state.ResourceJournal) error {
		known := make(map[string]bool, len(j.Filters))
		desired := make(map[string]bool)
		for _, r := range plan.Records() {
			desired[r.Key] = true
		}
		for i, r := range j.Filters {
			known[r.Key] = true
			if !desired[r.Key] {
				j.Filters[i].Phase = state.EffectRemoving
			}
		}
		for _, r := range plan.Records() {
			if !known[r.Key] {
				j.Filters = append(j.Filters, r)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	receipts, err := s.filters.Replace(ctx, plan)
	if err != nil {
		return err
	}
	_, err = s.change(ctx, m, func(j *state.ResourceJournal) error {
		wanted := make(map[string]bool, len(receipts))
		for _, receipt := range receipts {
			wanted[receipt.Key] = true
			found := false
			for i, old := range j.Filters {
				if old.Key == receipt.Key {
					j.Filters[i] = receipt
					found = true
					break
				}
			}
			if !found {
				return state.ErrStale
			}
		}
		kept := make([]state.FilterRecord, 0, len(receipts))
		for _, r := range j.Filters {
			if wanted[r.Key] {
				kept = append(kept, r)
			} else if r.Phase != state.EffectRemoving {
				return state.ErrStale
			}
		}
		j.Filters = kept
		return nil
	})
	return err
}

// Start applies the initial verified map once. SDK errors are terminal for the
// session; no mutation retries occur. Stop uses a separate bounded context to
// reconcile the retained journal, including when this method's context expired.
func (s *WindowsSession) Start(ctx context.Context, m connectivity.Map) error {
	return s.start(ctx, m, false, s.created)
}

// Restore requires a fresh verifier receipt after this session's creation and
// an explicit <=30s deadline accepted by the daemon's restart reconciliation.
// It preserves the old durable intent/generation and never renews an old grant.
func (s *WindowsSession) Restore(ctx context.Context, m connectivity.Map) error {
	return s.start(ctx, m, true, s.created)
}

// RestoreFromStream accepts an already queued, verified map from the ongoing
// subscription when rebuilding local resources in the same intent generation.
func (s *WindowsSession) RestoreFromStream(ctx context.Context, m connectivity.Map, streamStart connectivity.ClockSample) error {
	return s.start(ctx, m, true, streamStart)
}

func (s *WindowsSession) start(ctx context.Context, m connectivity.Map, restore bool, freshSince connectivity.ClockSample) (err error) {
	steps := diagnostics.Start(ctx, "map.apply", "apply_preflight", "generation", s.generation, "network_revision", m.Cursor().Revision.Network, "restore", restore)
	defer func() { steps.End(err) }()
	var applyErr, releaseErr error
	defer func() {
		if report := s.config.ReportFailure; report != nil && err != nil {
			if applyErr == nil {
				applyErr = err
			}
			report(s.generation, steps.Stage, applyErr)
			if releaseErr != nil {
				report(s.generation, "cleanup_release_handles", releaseErr)
			}
		}
	}()
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil || s.started || s.stopped {
		return ErrConfiguration
	}
	s.started = true
	s.lease.PausePackets(true)
	operation, cancelOperation := context.WithCancel(ctx)
	defer cancelOperation()
	stopCancellation := context.AfterFunc(s.lifetime, cancelOperation)
	defer stopCancellation()
	defer func() {
		if err != nil {
			applyErr = err
			s.lease.Revoke()
			s.cancel()
			s.stopped = true
			releaseErr = s.releaseHandles()
			err = errors.Join(err, releaseErr)
		}
	}()
	if err := s.lifetime.Err(); err != nil {
		return err
	}
	sourceEpoch := s.sourceEpoch(ctx)
	if s.config.ManagedSettings {
		m, err = s.managedMap(ctx, m)
		if err != nil {
			return err
		}
	}
	p, err := s.profile(operation, m, false)
	if err != nil {
		return err
	}
	defer clear(p.Keys.WireGuardPrivate)
	if p.Connection.Journal != nil {
		return ErrAdapterCleanupRequired
	}
	budget, budgetErr := connectivity.OperationFromContext(ctx)
	if budgetErr != nil {
		return budgetErr
	}
	if err := budget.CheckBinding(s.profileID, s.generation); err != nil {
		return err
	}
	if !budget.Active() {
		return connectivity.ErrConfig
	}
	if !restore {
		r := p.Connection.Request
		if r == nil || r.ClockEpoch == "" || !budget.MatchesReceipt(connectivity.ClockSample{Wall: p.Connection.AcceptedAt, Epoch: r.ClockEpoch, Uptime: r.Uptime, UpperUptime: r.UpperUptime}, 30*time.Second) {
			return connectivity.ErrConfig
		}
	}
	if err := s.lease.GuardOperation(budget); err != nil {
		return err
	}
	s.operation = budget
	deadline := p.Connection.Deadline
	if restore {
		requested, bounded := ctx.Deadline()
		if !bounded || time.Until(requested) > 30*time.Second || !m.FreshSince(freshSince) {
			return ErrConfiguration
		}
		deadline = requested
	}
	apply, cancel := context.WithDeadline(operation, deadline)
	source := "start"
	if restore {
		source = "restore"
	}
	apply = withAdapterCause(apply, source, s.id, m.Cursor().Revision.Network)
	defer cancel()
	if err := connectivity.CheckOperation(apply); err != nil {
		return err
	}
	if err := connectivity.PersistCursor(apply, s.store, s.generation, m); err != nil {
		return err
	}
	if err := s.lease.Confirm(m); err != nil {
		return err
	}
	// Reserve before the first native effect. An old generation whose workers
	// have not stopped must still occupy its slot, even after lease revocation.
	steps.Next("apply_engine_reserve")
	s.primary, err = s.resources.budget.reserve(s.lease, "", enginePrimary)
	if err != nil {
		return err
	}
	steps.Next("apply_adapter_create")
	prepared, err := PreparedWindowsAdapter(s.id)
	if err != nil {
		return err
	}
	s.tunnel, err = s.createTUN(apply, prepared, s.config.MTU, func(ctx context.Context, record state.AdapterRecord) error {
		return s.store.RecordAdapterCreation(ctx, s.profileID, s.generation, record)
	})
	if err != nil {
		return err
	}
	record := s.tunnel.Record()
	steps.Next("apply_adapter_identity")
	row, err := s.identity(record.LUID)
	if err != nil {
		return adapterError(err)
	}
	if row.Index == 0 || adapterProof(row) != record.Fingerprint {
		return ErrAdapterOwnership
	}
	s.releaseUnderlay = underlay.ExcludeTunnel(record.LUID, row.GUID)
	steps.Next("apply_adapter_mtu")
	if err := s.setMTU(apply, record, s.config.MTU); err != nil {
		return err
	}
	steps.Next("apply_ip_plan")
	ipPlan, err := PrepareIPPlan(m, s.id, record.LUID, s.config.RouteMetric, s.config.MaxPeers)
	if err != nil {
		return err
	}
	s.outer = &windowsOuterBind{Bind: s.makeBind(), index: underlay.InterfaceIndex}
	if s.outer.Bind == nil {
		return ErrConfiguration
	}
	if ipPlan.exit {
		if err := s.outer.pin(); err != nil {
			return err
		}
	}
	steps.Next("apply_wfp_plan")
	plan, err := s.currentFilterPlan(apply, m, record.LUID, row.Index, false)
	if err != nil {
		return err
	}
	steps.Next("apply_journal")
	j, err := s.change(apply, m, func(*state.ResourceJournal) error { return nil })
	if err != nil {
		return err
	}
	steps.Next("apply_ip_preflight")
	if err := s.ip.Preflight(apply, ipPlan, *j); err != nil {
		return err
	}
	steps.Next("apply_wfp_open")
	s.filters, err = s.makeFilters(s.id, s.config.TransactionWait, func(ctx context.Context, records []state.FilterRecord) error {
		return s.store.RecordPreparedGuardIDs(ctx, s.profileID, s.id, s.generation, records)
	})
	if err != nil {
		return err
	}
	// Denies exist before any protected address or /32 route reaches Windows.
	steps.Next("apply_wfp_deny")
	if err := s.replaceFilters(apply, m, plan.DenyAllTraffic()); err != nil {
		return err
	}
	a, routes := ipPlan.Prepared()
	steps.Next("apply_journal")
	j, err = s.change(apply, m, func(j *state.ResourceJournal) error {
		j.Addresses = []state.AddressRecord{a}
		j.Routes = routes
		return nil
	})
	if err != nil {
		return err
	}
	steps.Next("apply_address")
	effect, err := s.ip.CreateAddress(apply, ipPlan, *j)
	if err != nil {
		return err
	}
	for {
		steps.Next("apply_journal")
		j, err = s.change(apply, m, func(j *state.ResourceJournal) error { j.Addresses[0] = effect.Record; return nil })
		if err != nil {
			return err
		}
		if effect.Ready {
			break
		}
		steps.Next("apply_address_ready")
		timer := time.NewTimer(s.config.DADPollInterval)
		select {
		case <-apply.Done():
			timer.Stop()
			return apply.Err()
		case <-timer.C:
		}
		effect, err = s.ip.InspectAddress(apply, ipPlan, effect.Record)
		if err != nil {
			return err
		}
	}
	for i, route := range routes {
		steps.Next("apply_route")
		receipt, err := s.ip.CreateRoute(apply, ipPlan, route, *j)
		if err != nil {
			return err
		}
		steps.Next("apply_journal")
		j, err = s.change(apply, m, func(j *state.ResourceJournal) error { j.Routes[i] = receipt; return nil })
		if err != nil {
			return err
		}
	}
	steps.Next("apply_wfp_policy")
	if err := s.installCurrentFilters(apply, m, &plan); err != nil {
		return err
	}
	current, err := s.profile(apply, m, true)
	if err != nil {
		return err
	}
	defer clear(current.Keys.WireGuardPrivate)
	// Pause keeps the original receipt deadline running during native work.
	// No second Confirm can extend it after expensive native operations.
	if s.lease.Permissions().ClockUnsafe {
		return connectivity.ErrClock
	}
	steps.Next("apply_engine")
	s.packets, err = newPacketSwitch(s.lifetime, s.tunnel, s.lease, m, s.config.MTU, s.config.MaxPeers)
	if err != nil {
		return err
	}
	s.packets.preference.relayDelay = s.config.RelayedSwitchDelay
	s.packets.enablePeerDNS(s.installDomain)
	s.packets.flows.Store(&s.flows)
	socket := &sessionUDP{Bind: s.outer, reportBinding: s.config.ReportSTUNBinding, logger: s.resources.budget.logger,
		preferredPort: preferredSessionPort(current, s.config.RandomListenPort)}
	s.engine, err = NewEngine(wireGuardPort{s.packets.primary}, socket, s.config.MaxPeers, s.config.ListenPort, s.lease)
	if err != nil {
		return err
	}
	s.engine.reservation, s.primary = s.primary, nil
	s.engine.direct.logger = s.resources.budget.logger
	if err := s.refreshObservedPaths(apply, m, current.Keys.WireGuardPrivate, false); err != nil {
		return err
	}
	if _, err := s.engine.BoundPort(); err != nil {
		return err
	}
	steps.Next("apply_dns")
	if err := s.applyDNS(apply, m); err != nil {
		return err
	}
	steps.Next("apply_activation")
	if err := s.activationFence(apply, m); err != nil {
		return err
	}
	if err := connectivity.CheckOperation(apply); err != nil {
		return err
	}
	s.current, s.policy = m, plan
	if _, native := s.filters.api.(*nativeFilterAPI); native {
		go s.observeWFP()
	}
	steps.Next("apply_transport")
	s.supervisor, err = newTransportSupervisor(s.lifetime, m, s.lease, s.clock, s.profileID, s.generation, current.Keys.WireGuardPrivate, s.resources.budget, s.packets, s.engine, supervisorConfig{sessionUDP: socket, relay: RelayConfig{DialTimeout: s.config.RelayDialTimeout, IOTimeout: s.config.RelayIOTimeout, HeartbeatInterval: s.config.RelayHeartbeatInterval, Now: func() time.Time {
		sample, err := s.clock.Sample()
		if err != nil {
			return time.Time{}
		}
		return sample.Wall
	}}, probeInterval: s.config.ProbeInterval, retry: s.config.RelayRetryInterval, mtu: s.config.MTU, maxPeers: s.config.MaxPeers, selectDirect: s.selectDirect, hintStore: s.store, networkContext: s.networkContext, advertise: func() {
		select {
		case s.adsChanged <- struct{}{}:
		default:
		}
	}}, nil)
	if err != nil {
		return err
	}
	if err := s.scheduleGrantExpiry(apply); err != nil {
		return err
	}
	s.publishAppliedView()
	resumed, err := s.resumeSource(sourceEpoch)
	if err != nil {
		return err
	}
	if !resumed {
		return nil
	}
	if !s.lease.Permissions().NewFlows {
		return connectivity.ErrExpired
	}
	return connectivity.RecordAppliedMap(apply, s.store, s.generation, m)
}

func (s *WindowsSession) activationFence(ctx context.Context, m connectivity.Map) error {
	p, err := s.profile(ctx, m, true)
	if err != nil {
		return err
	}
	clear(p.Keys.WireGuardPrivate)

	if err := s.checkSessionAddress(ctx, p.Connection.Journal); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.lease.Revoke()
		return err
	}
	return nil
}

func (s *WindowsSession) checkSessionAddress(ctx context.Context, j *state.ResourceJournal) error {
	if j == nil || j.ID != s.id || j.Generation != s.generation || j.Adapter == nil ||
		j.Adapter.Phase != state.EffectApplied || j.Adapter.LUID != s.tunnel.Record().LUID ||
		len(j.Addresses) != 1 || j.Addresses[0].Phase != state.EffectApplied {
		return state.ErrStale
	}
	address := j.Addresses[0]
	plan, err := PrepareIPCleanup(s.id, j.Adapter.LUID, address.Prefix)
	if err != nil {
		return err
	}
	effect, err := s.ip.InspectAddress(ctx, plan, address)
	if err != nil {
		return err
	}
	if !effect.Ready {
		return ErrIPConflict
	}
	return ctx.Err()
}

func (s *WindowsSession) releaseHandles() error {
	s.observed.Store(nil)
	var err error
	// With no engine constructed there are no workers to wait for, including
	// when native cleanup itself fails. Engine owns the slot after transfer.
	if s.primary != nil {
		s.primary.release()
		s.primary = nil
	}
	// Remove dynamic exceptions before closing the adapter, preventing recycled
	// interface identities from inheriting this process's old permits.
	if s.filters != nil {
		if err := s.filters.ReleaseForRecovery(); err != nil {
			return err
		}
	}
	if s.engine != nil {
		if s.supervisor != nil {
			s.supervisor.Close()
		}
		s.engine.Close()
	}
	if s.packets != nil {
		err = errors.Join(err, s.packets.Close())
	}
	if s.tunnel != nil {
		err = errors.Join(err, adapterWrite(s.lifetime, s.id, "close", s.tunnel.Close))
	}
	return err
}

func (s *WindowsSession) Stop(ctx context.Context) (err error) {
	s.lease.Revoke() // before waiting for an in-flight Start's native call
	s.cancel()
	steps := diagnostics.Start(ctx, "connection.stop", "mark_journal", "generation", s.generation, "interface_guid", s.id)
	defer func() { steps.End(err) }()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	if prior := s.dnsResult.Load(); prior != nil && (s.dns != nil || s.dnsUncertain != nil) {
		pending := proto.CloneOf(prior)
		pending.State = clientv0.DnsApplyState_DNS_APPLY_STATE_PENDING
		pending.Failure = clientv0.DnsApplyFailure_DNS_APPLY_FAILURE_UNSPECIFIED
		s.dnsResult.Store(pending)
		defer func() { s.finishDNS(pending, true, err) }()
	}
	var markErr error
	if ctx == nil {
		markErr = ErrConfiguration
	} else {
		value, err := s.store.Load(ctx)
		if err != nil {
			markErr = err
		} else {
			j, err := selectedJournal(value, s.profileID, s.id, s.generation)
			if err != nil {
				markErr = err
			} else if j != nil {
				_, markErr = s.cleanup.change(ctx, s.profileID, *j, markJournalRemoving)
			}
			clearSessionKeys(value)
		}
	}
	steps.End(markErr)
	steps.Next("release_handles")
	releaseErr := s.releaseHandles()
	steps.End(releaseErr)
	if s.config.ReportFailure != nil {
		if markErr != nil {
			s.config.ReportFailure(s.generation, "cleanup_journal", markErr)
		}
		if releaseErr != nil {
			s.config.ReportFailure(s.generation, "cleanup_release_handles", releaseErr)
		}
	}
	if err := errors.Join(markErr, releaseErr); err != nil {
		return err
	}
	steps.Next("cleanup_network")
	if err := s.cleanup.Run(ctx, s.profileID, s.id, s.generation); err != nil {
		return err
	}
	if s.releaseUnderlay != nil {
		steps.Next("release_underlay")
		s.releaseUnderlay()
		s.releaseUnderlay = nil
	}
	return nil
}

func (s *WindowsSession) BoundPort() (uint16, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.engine == nil {
		return 0, ErrClosed
	}
	return s.engine.BoundPort()
}

func setOwnedMTU(ctx context.Context, record state.AdapterRecord, mtu int) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	row, err := (nativeTUNAPI{}).identity(record.LUID)
	if err != nil {
		return adapterError(err)
	}
	if adapterProof(row) != record.Fingerprint {
		return ErrAdapterOwnership
	}
	ip, err := winipcfg.LUID(record.LUID).IPInterface(windows.AF_INET)
	if err != nil {
		return ipError(err)
	}
	if ip == nil {
		return ErrIPUncertain
	}
	oldMTU := ip.NLMTU
	ip.NLMTU, ip.SitePrefixLength = uint32(mtu), 0
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := adapterWrite(ctx, record.ID, "mtu", ip.Set, "before", oldMTU, "after", mtu); err != nil {
		return errors.Join(ErrIPUncertain, ipError(err))
	}
	actual, err := winipcfg.LUID(record.LUID).IPInterface(windows.AF_INET)
	if err != nil || actual == nil || actual.InterfaceLUID != winipcfg.LUID(record.LUID) || actual.Family != windows.AF_INET || actual.NLMTU != uint32(mtu) || ctx.Err() != nil {
		return ErrIPUncertain
	}
	return nil
}

func (s *WindowsSession) VerifyDirectPathStopped(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stopped || s.packets == nil || s.tunnel == nil || s.cleanup == nil || s.cleanup.adapter == nil {
		return ErrAdapterUncertain
	}
	select {
	case <-s.packets.done:
	default:
		return ErrAdapterUncertain
	}
	if err := s.packets.Close(); err != nil {
		return err
	}
	return s.cleanup.adapter.ConfirmAbsent(ctx, s.tunnel.Record())
}
