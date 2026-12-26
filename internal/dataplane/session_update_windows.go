//go:build windows

package dataplane

import (
	"context"
	"errors"
	"maps"
	"net/netip"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func (s *WindowsSession) updateContext(parent context.Context) (context.Context, func(), error) {
	if parent == nil {
		return nil, nil, ErrConfiguration
	}
	ctx, cancel := context.WithTimeout(parent, s.config.ApplyTimeout)
	stop := context.AfterFunc(s.lifetime, cancel)
	finish := func() { stop(); cancel() }
	if err := s.lifetime.Err(); err != nil {
		finish()
		return nil, nil, err
	}
	return ctx, finish, nil
}

type refreshFailure struct {
	step             string
	cause            error
	previous, target uint64
}

func (e refreshFailure) Error() string                  { return e.step }
func (e refreshFailure) Unwrap() error                  { return e.cause }
func (e refreshFailure) MapRevisions() (uint64, uint64) { return e.previous, e.target }
func (e refreshFailure) RefreshStep() string            { return e.step }

func (s *WindowsSession) failUpdate(err error) error {
	s.lease.Revoke()
	s.cancel()
	s.stopped = true
	return errors.Join(err, s.releaseHandles())
}

// Freeze the installed rule set against signed time at the native boundary.
// Preparing the journal and committing WFP can outlast a short-lived grant.
func (s *WindowsSession) installCurrentFilters(ctx context.Context, m connectivity.Map, plan *FilterPlan) error {
	if !plan.nextGrantEnd().IsZero() {
		at, err := s.grantTime(m)
		if err != nil {
			return err
		}
		*plan = plan.currentGrants(at)
	}
	for {
		if err := s.replaceFilters(ctx, m, *plan); err != nil {
			return err
		}
		end := plan.nextGrantEnd()
		if end.IsZero() {
			return nil
		}
		at, err := s.grantTime(m)
		if err != nil {
			return err
		}
		if at.Before(end) {
			return nil
		}
		*plan = plan.currentGrants(at)
	}
}

func (s *WindowsSession) currentFilterPlan(ctx context.Context, m connectivity.Map, luid uint64, index uint32, offline bool) (FilterPlan, error) {
	p, err := s.planFilters(ctx, m, s.id, luid, index, s.config.MaxGrants, s.config.MaxProtected, offline)
	if err != nil {
		return FilterPlan{}, err
	}
	at, err := s.grantTime(m)
	if err != nil {
		return FilterPlan{}, err
	}
	return p.currentGrants(at), nil
}

func (s *WindowsSession) grantTime(m connectivity.Map) (time.Time, error) {
	sample, err := s.clock.Sample()
	if err != nil {
		return time.Time{}, connectivity.ErrClock
	}
	advance, err := m.WallDeadlineAdvance(sample)
	if err != nil {
		return time.Time{}, err
	}
	at := sample.Wall.Add(advance)
	cursor := m.Cursor()
	if cursor == s.grantClockCursor && at.Before(s.grantClockFloor) {
		return time.Time{}, connectivity.ErrClock
	}
	s.grantClockCursor, s.grantClockFloor = cursor, at
	return at, nil
}

// Called under the session lock. Timer callbacks from a replaced map or a
// previous online/offline plan may already be waiting for this lock.
func (s *WindowsSession) cancelGrantExpiry() {
	s.grantTimerEpoch++
	if s.grantTimer != nil {
		s.grantTimer.Stop()
		s.grantTimer = nil
	}
}

// Apply cutoffs already reached before releasing the session lock. A native
// commit can span a second cutoff, so sample again after each removal.
func (s *WindowsSession) scheduleGrantExpiry(ctx context.Context) error {
	s.cancelGrantExpiry()
	for {
		end := s.policy.nextGrantEnd()
		if end.IsZero() {
			return nil
		}
		now, err := s.grantTime(s.current)
		if err != nil {
			return err
		}
		if now.Before(end) {
			epoch := s.grantTimerEpoch
			s.grantTimer = time.AfterFunc(end.Sub(now), func() { s.onGrantTimer(epoch) })
			return nil
		}
		next := s.policy.currentGrants(now)
		if err := s.replaceFilters(ctx, s.current, next); err != nil {
			return err
		}
		s.policy = next
	}
}

func (s *WindowsSession) onGrantTimer(epoch uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if epoch != s.grantTimerEpoch || s.stopped || s.lifetime.Err() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(s.lifetime, s.config.ApplyTimeout)
	defer cancel()
	ctx = withAdapterCause(ctx, "grant_expiry", s.id, s.current.Cursor().Revision.Network)
	if err := s.scheduleGrantExpiry(ctx); err != nil {
		err = s.failUpdate(err)
		if report := s.config.ReportFailure; report != nil {
			report(s.generation, "apply_grant_expiry", err)
		}
	}
}

func (s *WindowsSession) retainedPlan(ctx context.Context, m connectivity.Map, j state.ResourceJournal, offline bool) (FilterPlan, error) {
	row, err := s.identity(j.Adapter.LUID)
	if err != nil {
		return FilterPlan{}, adapterError(err)
	}
	if row.Index == 0 || adapterProof(row) != j.Adapter.Fingerprint {
		return FilterPlan{}, ErrAdapterOwnership
	}
	p, err := s.currentFilterPlan(ctx, m, j.Adapter.LUID, row.Index, offline)
	if err != nil {
		return FilterPlan{}, err
	}
	if err := p.retainDomainGuards(s.policy); err != nil {
		return FilterPlan{}, err
	}
	p, err = p.RetainIPGuards(j)
	if err != nil {
		return FilterPlan{}, err
	}
	// A previously removed route may no longer have a journal row, while its
	// deny remains until full session teardown. Retain that native scope too.
	for scope := range s.policy.scopes {
		if err := p.protect(scope.field, scope.address); err != nil {
			return FilterPlan{}, err
		}
	}
	p.canonicalize()
	if len(s.policy.direct) == 0 || m.Denied() {
		return p, nil
	}
	snapshot, err := m.Snapshot()
	if err != nil {
		return FilterPlan{}, err
	}
	sample, err := s.clock.Sample()
	if err != nil {
		return FilterPlan{}, connectivity.ErrClock
	}
	peers := make(map[string]coordinator.Peer, len(snapshot.Peers))
	for _, peer := range snapshot.Peers {
		peers[peer.ID] = peer
	}
	for luid, previous := range s.policy.direct {
		a := previous.assignment
		peer, ok := peers[a.peer.ID]
		if !ok {
			continue
		}
		current, err := signedPeerAssignment(m, s.lease, snapshot, peer, a.offer.Profile.ID, sample.Wall)
		if err != nil || !current.keepPair(a.localEndpoint, a.peerEndpoint) || !a.sameProbe(current) {
			continue
		}
		identity, err := s.identity(luid)
		if err != nil || identity.GUID != previous.adapter || identity.LUID != luid || identity.Index != previous.index {
			return FilterPlan{}, ErrAdapterOwnership
		}
		next, err := p.withConfirmedPeer(current, identity, offline)
		if errors.Is(err, ErrNoAuthority) {
			continue
		}
		if err != nil {
			return FilterPlan{}, err
		}
		p = next
	}
	return p, nil
}

// Refresh and Offline are delivered by one serialized authority worker; Stop
// may run concurrently and revokes the Lease before waiting for either method.
// Unchanged peers retain their actual WG objects and established sessions.
func (s *WindowsSession) Refresh(parent context.Context, m connectivity.Map) (err error) {
	if m.Denied() {
		s.lease.Revoke()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if parent == nil {
		return ErrConfiguration
	}
	if s.stopped || s.engine == nil {
		return ErrClosed
	}
	if s.config.ManagedSettings && m.CandidateSerial() == 0 {
		m, err = s.managedMap(parent, m)
		if err != nil {
			return s.failUpdate(err)
		}
	}
	return s.refreshLocked(parent, m.RetainDomainRoutes(s.current, s.lease), false)
}

func (s *WindowsSession) refreshLocked(parent context.Context, m connectivity.Map, localChange bool) error {
	return s.refreshProjection(parent, m, localChange, false, nil)
}
func (s *WindowsSession) refreshProjection(parent context.Context, m connectivity.Map, localChange, localDNS bool, mutated *bool) (err error) {
	steps := diagnostics.Start(parent, "map.refresh", "preflight", "generation", s.generation, "network_revision", m.Cursor().Revision.Network)
	defer func() { steps.End(err) }()
	if s.stopped || s.engine == nil {
		return ErrClosed
	}
	if m.CandidateSerial() != 0 {
		if m.Cursor() == s.current.Cursor() && s.supervisor != nil {
			s.supervisor.Update(m)
		}
		return nil
	}
	if !localChange && m.Cursor() == s.current.Cursor() {
		return connectivity.ErrReplay
	}
	sourceEpoch := s.sourceEpoch(parent)
	if localChange && !localDNS {
		s.lease.PausePackets(true)
	} else if !localChange {
		s.lease.PauseForApply(m)
	}
	previous := s.current.Cursor().Revision.Network
	steps.Next("context")
	defer func() {
		if err != nil {
			// Capture the original operation before teardown can add cleanup errors.
			failure := refreshFailure{step: steps.Stage, cause: err, previous: previous, target: m.Cursor().Revision.Network}
			if report := s.config.ReportFailure; report != nil {
				report(s.generation, "map.refresh."+steps.Stage, failure)
			}
			if localDNS {
				err = failure
				return
			}
			err = s.failUpdate(failure)
		}
	}()
	ctx, finish, err := s.updateContext(parent)
	if err != nil {
		return err
	}
	defer finish()
	source := "map_refresh"
	if localDNS {
		source = "domain_routes"
	} else if localChange {
		source = "settings"
	}
	ctx = withAdapterCause(ctx, source, s.id, m.Cursor().Revision.Network)
	steps.Next("profile")
	p, err := s.profile(ctx, m, false)
	if err != nil {
		return err
	}
	defer clear(p.Keys.WireGuardPrivate)
	if !localChange {
		steps.Next("persist_cursor")
		if err := connectivity.PersistCursor(ctx, s.store, s.generation, m); err != nil {
			return err
		}
		steps.Next("confirm_lease")
		if err := s.lease.Confirm(m); err != nil {
			return err
		}
	}
	if !localChange && s.current.SameTunnelConfiguration(m) && s.directAssignmentsCurrent(m) {
		steps.Next("refresh_paths")
		if err := s.refreshObservedPaths(ctx, m, p.Keys.WireGuardPrivate, true); err != nil {
			return err
		}
		steps.Next("activation_fence")
		if err := s.activationFence(ctx, m); err != nil {
			return err
		}
		if s.dns != nil {
			steps.Next("compile_dns")
			snapshot, err := m.Snapshot()
			if err != nil {
				return err
			}
			routes, err := compileNativeDNS(snapshot, func(end time.Time) bool { return s.lease.GrantDeadlineCurrent(m, end) })
			if err != nil {
				return err
			}
			if !m.Restrictions().DeclineDNS && snapshot.Network.DNSConfig != nil && snapshot.Network.DNSConfig.PublicFilter != nil && dnsFilterPlatform() {
				if err := s.effectiveDNS(ctx, nil, s.dns); err != nil {
					s.finishDNS(s.beginDNS(snapshot), false, err)
					return dnsStepFailure{err, "effective_dns"}
				}
			}
			s.dns.proxy.unconfirmed.Store(false)
			if m.Restrictions().DeclineDNS {
				routes = routes.PrivateGuards(connectivity.MapDNSConfig(snapshot))
			}
			s.dns.proxy.routes.Store(&routes)
			s.dns.authority.Store(&m)
			s.finishDNS(s.beginDNS(snapshot), m.Restrictions().DeclineDNS, nil)
		}
		return s.finishMapRefresh(ctx, m, sourceEpoch, steps)
	}
	steps.Next("plan_addresses_and_routes")
	ipPlan, err := PrepareIPPlan(m, s.id, s.tunnel.Record().LUID, s.config.RouteMetric, s.config.MaxPeers)
	if err != nil {
		return err
	}
	if ipPlan.exit {
		steps.Next("pin_outer")
		if s.outer == nil {
			return ErrConfiguration
		}
		if err := s.outer.pin(); err != nil {
			return err
		}
	}
	steps.Next("read_journal")
	j, err := s.change(ctx, m, func(*state.ResourceJournal) error { return nil })
	if err != nil {
		return err
	}
	steps.Next("inspect_address")
	a, desired := ipPlan.Prepared()
	if len(j.Addresses) != 1 || j.Addresses[0].Prefix != a.Prefix || j.Addresses[0].Phase != state.EffectApplied {
		return ErrIPConflict
	}
	effect, err := s.ip.InspectAddress(ctx, ipPlan, j.Addresses[0])
	if err != nil {
		return err
	}
	if !effect.Ready {
		return ErrIPConflict
	}
	steps.Next("record_address")
	j, err = s.change(ctx, m, func(j *state.ResourceJournal) error { j.Addresses[0] = effect.Record; return nil })
	if err != nil {
		return err
	}
	steps.Next("verify_routes")
	if err := s.ip.Preflight(ctx, ipPlan, *j); err != nil {
		return err
	}
	steps.Next("plan_filters")
	plan, err := s.retainedPlan(ctx, m, *j, false)
	if err != nil {
		return err
	}
	// Atomic replacement retains unchanged permit IDs. An intermediate deny-all
	// would reauthorize/terminate unchanged TCP flows, so it is not used here.
	steps.Next("install_filters")
	if mutated != nil {
		*mutated = true
	}
	if err := s.installCurrentFilters(ctx, m, &plan); err != nil {
		return err
	}
	if err := s.syncDomain6(ctx, ipPlan); err != nil {
		return err
	}
	steps.Next("retire_direct_routes")
	if err := s.retireUnconfirmedDirectRoutes(ctx, plan, *j); err != nil {
		return err
	}
	wanted := make(map[string]state.RouteRecord, len(desired))
	for _, r := range desired {
		wanted[r.Destination] = r
	}
	removedResource := false
	for _, old := range j.Routes {
		if _, keep := wanted[old.Destination]; keep {
			steps.Next("inspect_route")
			if old.Phase != state.EffectApplied {
				return ErrIPOwnership
			}
			if err := s.ip.inspectRoute(ctx, ipPlan, old); err != nil {
				return err
			}
			continue
		}
		steps.Next("journal_removal")
		removing := old
		removing.Phase = state.EffectRemoving
		_, err = s.change(ctx, m, func(j *state.ResourceJournal) error {
			for i, r := range j.Routes {
				if r.Destination == old.Destination {
					j.Routes[i] = removing
					return nil
				}
			}
			return state.ErrStale
		})
		if err != nil {
			return err
		}
		steps.Next("remove_route")
		if err := s.ip.RemoveRoute(ctx, ipPlan, removing); err != nil {
			return err
		}
		steps.Next("record_removal")
		removedResource = removedResource || old.Resource
		j, err = s.change(ctx, m, func(j *state.ResourceJournal) error {
			for i, r := range j.Routes {
				if r.Destination == old.Destination {
					j.Routes = append(j.Routes[:i], j.Routes[i+1:]...)
					return nil
				}
			}
			return state.ErrStale
		})
		if err != nil {
			return err
		}
	}
	for _, route := range desired {
		found := false
		for _, old := range j.Routes {
			if old.Destination == route.Destination {
				found = true
				break
			}
		}
		if found {
			continue
		}
		steps.Next("journal_addition")
		j, err = s.change(ctx, m, func(j *state.ResourceJournal) error { j.Routes = append(j.Routes, route); return nil })
		if err != nil {
			return err
		}
		steps.Next("create_route")
		receipt, err := s.ip.CreateRoute(ctx, ipPlan, route, *j)
		if err != nil {
			return err
		}
		steps.Next("record_route")
		j, err = s.change(ctx, m, func(j *state.ResourceJournal) error {
			for i, r := range j.Routes {
				if r.Destination == route.Destination {
					j.Routes[i] = receipt
					return nil
				}
			}
			return state.ErrStale
		})
		if err != nil {
			return err
		}
	}
	steps.Next("reload_profile")
	current, err := s.profile(ctx, m, true)
	if err != nil {
		return err
	}
	defer clear(current.Keys.WireGuardPrivate)
	steps.Next("refresh_paths")
	if err := s.refreshObservedPaths(ctx, m, current.Keys.WireGuardPrivate, false); err != nil {
		return err
	}
	// Release journal-only guards after deletion and WireGuard replacement.
	// retainedPlan also carries DNS packet denies beyond this second pass.
	if removedResource {
		steps.Next("replan_filters")
		plan, err = s.retainedPlan(ctx, m, *j, false)
		if err != nil {
			return err
		}
		steps.Next("install_filters")
		if err := s.installCurrentFilters(ctx, m, &plan); err != nil {
			return err
		}
	}
	if !localDNS {
		steps.Next("apply_dns")
		if err := s.applyDNS(ctx, m); err != nil {
			return err
		}
	}
	steps.Next("activation_fence")
	if err := s.activationFence(ctx, m); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.policy = plan
	if localChange {
		s.current = m
		steps.Next("schedule_expiry")
		if err := s.scheduleGrantExpiry(ctx); err != nil {
			return err
		}
		s.publishAppliedView()
		if localDNS {
			s.supervisor.Update(m)
			return nil
		}
		s.lease.PausePackets(false)
		return nil
	}
	return s.finishMapRefresh(ctx, m, sourceEpoch, steps)
}

func (s *WindowsSession) finishMapRefresh(ctx context.Context, m connectivity.Map, sourceEpoch uint64, steps *diagnostics.Steps) error {
	s.current = m
	steps.Next("schedule_expiry")
	if err := s.scheduleGrantExpiry(ctx); err != nil {
		return err
	}
	s.publishAppliedView()
	if s.supervisor != nil {
		s.supervisor.Update(m)
	}
	steps.Next("resume_source")
	resumed, err := s.resumeSource(sourceEpoch)
	if err != nil {
		return err
	}
	if !resumed {
		return nil
	}
	steps.Next("verify_lease")
	if !s.lease.Permissions().NewFlows {
		return connectivity.ErrExpired
	}
	steps.Next("record_applied")
	return connectivity.RecordAppliedMap(ctx, s.store, s.generation, m)
}

// Pair candidates can have advanced independently of the previous full map.
func (s *WindowsSession) directAssignmentsCurrent(m connectivity.Map) bool {
	if len(s.policy.direct) == 0 {
		return true
	}
	sample, err := s.clock.Sample()
	if err != nil {
		return false
	}
	for _, direct := range s.policy.direct {
		a := direct.assignment
		next, err := newCandidateAssignment(m, s.lease, a.peer.ID, a.offer.Profile.ID, sample.Wall)
		if err != nil || !next.keepPair(a.localEndpoint, a.peerEndpoint) || !a.sameProbe(next) {
			return false
		}
	}
	return true
}

func (s *WindowsSession) Offline(ctx context.Context) error {
	if ctx == nil {
		return ErrConfiguration
	}
	s.lease.Unavailable()
	return ctx.Err()
}

func (s *WindowsSession) refreshObservedPaths(ctx context.Context, m connectivity.Map, key []byte, unchanged bool) error {
	snapshot, err := m.Snapshot()
	if err != nil {
		return err
	}
	sample, err := s.clock.Sample()
	if err != nil {
		return err
	}
	paths, err := observedResourcePaths(snapshot, s.resourceEvidence, sample, s.packets)
	if err != nil {
		return err
	}
	if m.Restrictions().DeclineRoutes {
		paths = nil
	}
	if err := s.packets.updatePaths(m, paths); err != nil {
		return err
	}
	if unchanged && s.engine.samePrimaryBindings(snapshot, paths) {
		return nil
	}
	return s.engine.applyPaths(ctx, snapshot, key, paths)
}

func (e *Engine) samePrimaryBindings(snapshot coordinator.NetworkMapSnapshot, paths []connectivity.ResourcePath) bool {
	next := primaryPathBindings(snapshot, paths, prefixesForResourcePaths(paths))
	e.mu.Lock()
	defer e.mu.Unlock()
	return !e.closed && maps.Equal(e.bindings, next)
}

func (s *WindowsSession) installDomain(ctx context.Context, observed connectivity.Map, a coordinator.Application, r coordinator.DomainRouter, name string, ips []netip.Addr) error {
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
		if err := s.refreshProjection(ctx, next, true, true, &mutated); err != nil {
			// Planning failures have not touched the live policy. If native
			// application began, restore the previous projection before continuing.
			if mutated {
				rollback, cancel := context.WithTimeout(s.lifetime, s.config.ApplyTimeout)
				defer cancel()
				if undo := s.refreshProjection(rollback, previous, true, true, nil); undo != nil {
					return s.failUpdate(errors.Join(err, undo))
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
