package dataplane

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"log/slog"
	"maps"
	"math/big"
	"net/netip"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type directSearch struct {
	mixedLAN          bool
	improving         bool
	sweeps            []*pairSweep
	swept             bool
	nominated         bool
	attemptID         string
	pairCursor        uint32
	lastPairFailure   connectivity.ClockSample
	activationFailure string
	parent            *probeCycle
	child             *probeCycle
	candidate         *assignedCipher
	negotiation       *candidateNegotiation
	order             []string
	tried             map[string]bool
	seen              map[string]bool
	pairFailures      map[string]uint64
	traffic           map[string]*probeWireBudget
	rx, finished      bool
	hintEpoch         uint64
	hintBudget        *probeAttempt
	hintReady         bool
	hintPriorityDone  bool
	resumeFirst       bool
	hintContext       string
	hintSaved         bool
	hintPair          hintedDirectPair
	hintActive        bool
}

func randomCandidateID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", ErrEngine
	}
	return hex.EncodeToString(raw), nil
}

const directRetryCapFailures = 7

func directRetryDelay(failures uint32) time.Duration {
	if failures >= 3 {
		return time.Duration(min(failures, directRetryCapFailures)-2) * 6 * time.Minute
	}
	if failures < 2 {
		return 15 * time.Second
	}
	const base = 30 * time.Second
	const lower = 24 * time.Second
	value, err := rand.Int(rand.Reader, big.NewInt(int64(base-lower)+1))
	if err != nil {
		return base
	}
	return lower + time.Duration(value.Int64())
}

func (g *transportSupervisor) peerPlan(p *supervisedRelay) *coordinator.PeerTransportPlan {
	return g.peerPlanByID(p.scope.peerID)
}

func (g *transportSupervisor) peerPlanByID(id string) *coordinator.PeerTransportPlan {
	for _, peer := range g.snapshot.Peers {
		if peer.ID == id {
			return peer.Transport
		}
	}
	return nil
}

func (g *transportSupervisor) offers(p *supervisedRelay) []coordinator.TransportProfileOffer {
	if plan := g.peerPlan(p); plan != nil {
		return plan.Profiles
	}
	return nil
}

func (g *transportSupervisor) startSearch(p *supervisedRelay) error {
	if p.search != nil {
		return nil
	}
	if p.retryBlocked {
		return connectivity.ErrClock
	}
	if !g.lease.Permissions().NewFlows || g.signalPath() == nil || !g.lease.MatchesMap(g.current) {
		return ErrNoAuthority
	}
	if !slices.ContainsFunc(g.offers(p), hasEndpointPair) {
		return ErrNoAuthority
	}
	if p.profileSet == nil {
		g.refreshProfileSet(p)
	}
	if p.cooldown != nil {
		if _, err := p.cooldown.Remaining(); !errors.Is(err, context.DeadlineExceeded) {
			return ErrNoAuthority
		}
	}
	if err := p.route.CanImprove(); err != nil {
		return err
	}
	improving := p.route.Current() == peerRouteDirect
	if !improving && p.directCycle != nil {
		p.directCycle.cancel()
		p.directHealth, p.directCycle = nil, nil
	}
	id, err := randomCandidateID()
	if err != nil {
		return err
	}
	parent, err := newTimedProbeCycle(g.ctx, g.clock, g.profile, g.generation, id, true)
	if err != nil {
		return err
	}
	parent.budget = g.budget
	parent.wire.logger = g.budget.logger
	s := &directSearch{parent: parent, tried: make(map[string]bool), seen: make(map[string]bool), traffic: make(map[string]*probeWireBudget)}
	s.improving = improving
	s.mixedLAN = g.config.sessionUDP != nil && mixedLANOffers(g.offers(p))
	s.order = g.profileOrder(p)
	if p.resumeProfile != "" {
		s.resumeFirst = true
		if p.spare != nil && len(s.order) > 0 {
			s.order = append([]string{s.order[0]}, preferProfile(s.order[1:], p.resumeProfile)...)
		} else {
			s.order = preferProfile(s.order, p.resumeProfile)
		}
	}
	p.resumeProfile = ""
	p.search, p.cooldown = s, nil
	if g.hints != nil {
		s.hintBudget, err = parent.attemptFor("hint-priority", 3*time.Second)
		if err != nil {
			parent.cancel()
			p.search = nil
			return err
		}
		s.hintEpoch = g.hints.request(g.current)
	}
	return nil
}

func (g *transportSupervisor) profileOrder(p *supervisedRelay) []string {
	offers := append([]coordinator.TransportProfileOffer(nil), g.offers(p)...)
	sort.Slice(offers, func(i, j int) bool {
		if offers[i].Profile.Engine != offers[j].Profile.Engine {
			return offers[i].Profile.Engine == transport.WireGuard
		}
		return offers[i].Profile.ID < offers[j].Profile.ID
	})
	var order []string
	if p.spare != nil {
		for _, offer := range offers {
			if offer.Profile.ID == p.spare.profileID {
				order = append(order, p.spare.profileID)
			}
		}
	}
	for _, offer := range offers {
		if p.spare == nil || offer.Profile.ID != p.spare.profileID {
			order = append(order, offer.Profile.ID)
		}
	}
	return order
}

// Signed offers contain validated address:port strings. Ordering an endpoint
// list differently on a map renewal does not create a new network path.
type directProfileState struct {
	digest, local, remote string
}

func endpointSetKey(endpoints []string) string {
	ordered := slices.Clone(endpoints)
	slices.Sort(ordered)
	return strings.Join(slices.Compact(ordered), " ")
}

func (g *transportSupervisor) refreshProfileSet(p *supervisedRelay) {
	next := make(map[string]directProfileState)
	for _, offer := range g.offers(p) {
		next[offer.Profile.ID] = directProfileState{offer.Digest, endpointSetKey(offer.LocalEndpoints), endpointSetKey(offer.PeerEndpoints)}
	}
	for id := range p.nextPair {
		if p.profileSet[id] != next[id] {
			if g.budget != nil && g.budget.logger != nil {
				prior, current := p.profileSet[id], next[id]
				g.budget.logger.Info("client.transport.pair_cursor_reset",
					"peer_node_id", p.scope.peerID, "profile_id", id, "previous_cursor", p.nextPair[id],
					"previous_local_candidates", prior.local, "local_candidates", current.local,
					"previous_peer_candidates", prior.remote, "peer_candidates", current.remote,
					"profile_changed", prior.digest != current.digest)
			}
			delete(p.nextPair, id)
		}
	}
	previous := p.profileSet
	p.profileSet = next
	if previous == nil || maps.Equal(previous, next) {
		return
	}
	p.cooldown, p.failures, p.resumeProfile = nil, 0, ""
	if s := p.search; s != nil && !s.finished {
		s.order = g.profileOrder(p)
		s.mixedLAN = g.config.sessionUDP != nil && mixedLANOffers(g.offers(p))
		s.stopSweeps()
		for id, profile := range next {
			if previous[id] != profile {
				delete(s.tried, id)
			}
		}
		// Keep parent, seen and traffic: replacing profiles cannot extend
		// the current search or replenish A when it returns after A->B->A.
	}
}

// A candidate ID covers one endpoint-pair attempt, including its control
// retransmissions and stability probes. Only its terminal outcome is logged.
func (g *transportSupervisor) logDirectAttempt(p *supervisedRelay, id, reason string) {
	if g.budget == nil {
		return
	}
	logDirectResult(g.budget.logger, p.scope.peerID, id, "candidate", reason)
}

func logDirectResult(logger *slog.Logger, peer, id, path, reason string) {
	if logger == nil {
		return
	}
	logger = logger.With("peer_node_id", peer, "attempt_id", id, "path", path)
	if reason == "" {
		logger.Info("client.transport.direct_attempt", "outcome", "success")
	} else {
		logger.Warn("client.transport.direct_attempt", "outcome", "failure", "reason", reason)
	}
}

func directAttemptReason(err error) string {
	// Only emit owner-defined errors. Native errors may contain endpoint data.
	for _, known := range []error{errDirectSource, errDirectConfirmation, context.DeadlineExceeded, context.Canceled, ErrProbeBudget, ErrTransportCapacity, ErrNoAuthority, ErrEngine, ErrConfiguration, ErrPacketIO, ErrClosed, connectivity.ErrClock, ErrDirectPath, ErrHysteresis, ErrRelay, ErrRelayPeer, ErrIPConflict, connectivity.ErrSourceChanged} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	return "transport operation failed"
}

func (g *transportSupervisor) endDirectAttempt(p *supervisedRelay, reason string) {
	s := p.search
	if s.attemptID == "" {
		return
	}
	if reason != "" && s.activationFailure != "" {
		reason = s.activationFailure
	}
	if n := s.negotiation; n != nil && g.budget.logger != nil {
		stage := "awaiting_prepare"
		switch {
		case n.acknowledgedCommit != nil:
			stage = "committed"
		case n.commit != nil || n.pendingCommit != nil:
			stage = "awaiting_commit_confirmation"
		case n.probe != nil:
			stage = "udp_probe"
		case n.prepare != nil:
			stage = "awaiting_prepared"
		}
		n.direct.bind.mu.Lock()
		verifiedPeer := n.direct.bind.reflexive.wire
		n.direct.bind.mu.Unlock()
		logger := g.budget.logger.With("profile_id", n.direct.profileID, "local_endpoint", n.assignment.localEndpoint, "peer_endpoint", n.assignment.peerEndpoint, "stage", stage, "initiator", n.initiator,
			"initiator_opens_first", n.initiatorOpensFirst(), "pair_ordinal", n.assignment.index,
			"local_candidates", len(n.assignment.offer.LocalEndpoints), "peer_candidates", len(n.assignment.offer.PeerEndpoints),
			"udp_proof", negotiationHasProof(n), "peer_reflexive_verified", verifiedPeer.IsValid())
		if verifiedPeer.IsValid() {
			logger = logger.With("verified_peer_endpoint", verifiedPeer.String())
		}
		logger = n.cycle.udp.withFields(logger)
		logDirectResult(logger, p.scope.peerID, s.attemptID, "candidate", reason)
	} else {
		g.logDirectAttempt(p, s.attemptID, reason)
	}
	s.attemptID, s.activationFailure = "", ""
}

func (g *transportSupervisor) finishSearch(p *supervisedRelay, failed bool, reason string) {
	s := p.search
	if s == nil {
		return
	}
	g.endDirectAttempt(p, reason)
	if s.improving && failed {
		p.lanBackoff = true
	}
	if failed && !s.improving && s.candidate != nil {
		p.resumeProfile = s.candidate.profileID
		g.forgetCandidateHint(s, s.candidate)
	}
	if failed && !s.improving && s.candidate == nil {
		for _, id := range s.order {
			if !s.tried[id] {
				p.resumeProfile = id
				break
			}
		}
	}
	if s.candidate != nil && s.candidate != p.direct && s.candidate != p.spare {
		if s.rx {
			if p.direct == nil {
				if _, err := g.budget.promote(s.candidate.reservation); err == nil {
					p.direct = s.candidate
				} else {
					s.candidate.Close()
				}
			} else if p.spare == nil {
				p.spare = s.candidate
			} else {
				s.candidate.Close()
			}
		} else {
			s.candidate.Close()
		}
	}
	s.stopSweeps()
	s.parent.cancel()
	p.search = nil
	if failed {
		p.failures = min(p.failures+1, uint32(directRetryCapFailures))
		if sample, err := g.clock.Sample(); err == nil {
			var err error
			p.cooldown, err = connectivity.NewRetryDelay(g.clock, g.profile, g.generation, sample, directRetryDelay(p.failures))
			p.retryBlocked = err != nil
		}
	}
}

func (g *transportSupervisor) releaseCandidate(p *supervisedRelay, failed bool, reason string) {
	s := p.search
	if s == nil {
		return
	}
	g.endDirectAttempt(p, reason)
	s.nominated = false
	if s.child != nil {
		s.child.cancel()
	}
	if c := s.candidate; c != nil {
		if failed {
			s.lastPairFailure, _ = g.clock.Sample()
			if s.pairFailures == nil {
				s.pairFailures = make(map[string]uint64)
			}
			s.pairFailures[c.profileID]++
			g.forgetCandidateHint(s, c)
		}
		if failed && s.hintActive {
			// The priority trial did not move the ordinary cursor.
			delete(s.tried, c.profileID)
		} else if failed {
			c.bind.mu.Lock()
			offer := c.bind.assignment.offer
			c.bind.mu.Unlock()
			if s.pairFailures[c.profileID] < 2*uint64(len(offer.LocalEndpoints))*uint64(len(offer.PeerEndpoints)) {
				delete(s.tried, c.profileID)
				// Give other mutual profiles a turn before retrying this one.
				if i := slices.Index(s.order, c.profileID); i >= 0 {
					s.order = append(slices.Delete(s.order, i, i+1), c.profileID)
				}
			}
		}
		if failed && c == p.spare {
			p.spare = nil
			c.Close()
		}
		if c == p.direct {
			if failed {
				p.route.FailDirect(c, reason)
			}
		} else if c != p.spare {
			c.Close()
		}
	}
	s.child, s.candidate, s.negotiation = nil, nil, nil
	s.rx, s.finished, s.hintActive = false, false, false
}

// Capture the peer's connected Relay transport. Routed adapters recheck it
// at activation since port advertisement can precede the probe by a map update.
func (g *transportSupervisor) kernelForPeer(p *supervisedRelay) kernelPreparer {
	prepare := g.budget.kernel
	if prepare == nil {
		return nil
	}
	var relay *RelayTransport
	if p.channel != nil && p.channel.bind != nil && p.channel.bind.mux != nil {
		relay = p.channel.bind.mux.transport
	}
	if runtime.GOOS == "windows" {
		plan := g.peerPlan(p)
		if plan == nil || !relay.permitsProbeRoute(plan.LocalProbeIPv4, plan.PeerProbeIPv4) {
			return nil
		}
	}
	if g.config.hostKernel != nil {
		prepare = g.config.hostKernel
	}
	return relay.bindKernelPreparer(prepare)
}

func (relay *RelayTransport) bindKernelPreparer(prepare kernelPreparer) kernelPreparer {
	return func(ctx context.Context, cfg directCipherConfig, channel *assignedCipher, port *packetPort) (directPeerEngine, error) {
		cfg.relay = relay
		return prepare(ctx, cfg, channel, port)
	}
}

func (g *transportSupervisor) prepareCandidate(p *supervisedRelay, offer coordinator.TransportProfileOffer, id string) (result error) {
	defer func() {
		if result != nil && !errors.Is(result, ErrTransportCapacity) {
			g.logDirectAttempt(p, id, "prepare: "+directAttemptReason(result))
		}
	}()
	path := g.signalPath()
	if path == nil || !hasEndpointPair(offer) {
		return ErrNoAuthority
	}
	sourceSignal := g.lease.PeerSignal(p.scope.peerID)
	defer func() {
		if result != nil {
			select {
			case <-sourceSignal:
				// Upstream may wrap a bind's authority fence as an engine
				// error. Even a pause/resume completed before we return is a
				// source transition, not evidence against this protocol.
				result = ErrNoAuthority
			default:
			}
		}
	}()
	s := p.search
	if s == nil || s.parent.check() != nil || s.seen[id] || len(s.seen) >= maxProbeEntries {
		return ErrNoAuthority
	}
	if p.spare != nil && p.spare.profileID != offer.Profile.ID {
		return ErrTransportCapacity
	}
	child, err := s.parent.child(id)
	if err != nil {
		return err
	}
	if s.traffic == nil {
		s.traffic = make(map[string]*probeWireBudget)
	}
	if previous := s.traffic[offer.Profile.ID]; previous != nil {
		if previous.consumed() == maxProbeTrafficBytes {
			child.cancel()
			return ErrProbeBudget
		}
		child.wire = previous
	} else {
		s.traffic[offer.Profile.ID] = child.wire
	}
	rawID, err := hex.DecodeString(id)
	if err != nil || len(rawID) != 16 {
		child.cancel()
		return ErrConfiguration
	}
	index := binary.BigEndian.Uint32(rawID[:4])
	var c *assignedCipher
	for _, existing := range []*assignedCipher{p.spare, p.direct} {
		if existing != nil && existing.profileID == offer.Profile.ID {
			// Probing another endpoint can reconfigure the bind. Keep the
			// selected output intact until a separate candidate qualifies.
			p.route.mu.Lock()
			selected := p.route.kind == peerRouteDirect && p.route.direct == existing
			p.route.mu.Unlock()
			if selected {
				continue
			}
			c = existing
			break
		}
	}
	if c == nil {
		sink, err := g.packets.Sink(g.current, p.scope.peerID)
		if err != nil {
			child.cancel()
			return err
		}
		var factory func(uint16) (candidateSocket, error)
		if g.config.sessionUDP != nil {
			factory = g.config.sessionUDP.openChannel
		}
		if g.config.listenCandidate != nil {
			factory = func(port uint16) (candidateSocket, error) {
				return g.config.listenCandidate(p.scope.peerID, offer.Profile.ID, port)
			}
		}
		c, err = g.budget.newAssigned(g.ctx, g.current, g.lease, p.scope.peerID, offer.Profile.ID, g.private, g.config.mtu, g.clock, sink, factory, g.kernelForPeer(p), 0, index)
		if err != nil {
			child.cancel()
			return err
		}
	}
	// The authenticated candidate ID carries the initiator's ordinal. The signed
	// offers and ordered node identities define both ends without an address hint.
	err = c.updatePair(g.ctx, g.current, &index)
	if err != nil {
		child.cancel()
		if c != p.direct && c != p.spare {
			c.Close()
		}
		return err
	}
	child.onEvidence = g.notify
	n, err := newSignaledNegotiation(c, child, path.Send)
	if err != nil {
		child.cancel()
		if c != p.direct && c != p.spare {
			c.Close()
		}
		return err
	}
	s.child, s.candidate, s.negotiation = child, c, n
	c.bind.mu.Lock()
	s.rx = c.bind.receiveConfirmed
	c.bind.mu.Unlock()
	if !g.listenersFit() {
		g.releaseCandidate(p, false, "listener capacity exhausted")
		return ErrTransportCapacity
	}
	s.attemptID = id
	s.seen[id], s.tried[offer.Profile.ID] = true, true
	g.publishListeners()
	return nil
}

func (g *transportSupervisor) updateDirect(p *supervisedRelay, value connectivity.Map) bool {
	seen := make(map[*assignedCipher]bool)
	channels := []*assignedCipher{p.direct, p.spare}
	if p.search != nil {
		channels = append(channels, p.search.candidate)
	}
	for _, c := range channels {
		if c == nil || seen[c] {
			continue
		}
		seen[c] = true
		c.bind.mu.Lock()
		previous := c.bind.assignment
		c.bind.mu.Unlock()
		if err := c.Update(g.ctx, value); err != nil {
			if !g.mapAvailable(value) {
				return false
			}
			p.route.FailDirect(c, "map update: "+directAttemptReason(err))
			if p.search != nil && p.search.candidate == c {
				g.releaseCandidate(p, false, "map update: "+directAttemptReason(err))
			}
			if c == p.direct {
				p.direct = nil
			}
			if c == p.spare {
				p.spare = nil
			}
			c.Close()
			continue
		}
		c.bind.mu.Lock()
		current := c.bind.assignment
		c.bind.mu.Unlock()
		if !previous.sameProbe(current) {
			if previous.localEndpoint != current.localEndpoint || previous.peerEndpoint != current.peerEndpoint {
				if g.budget != nil && g.budget.logger != nil {
					g.budget.logger.Info("client.transport.candidate_pair_changed",
						"peer_node_id", c.peerID, "profile_id", c.profileID,
						"previous_local_endpoint", previous.localEndpoint, "previous_peer_endpoint", previous.peerEndpoint,
						"local_endpoint", current.localEndpoint, "peer_endpoint", current.peerEndpoint,
						"previous_local_still_offered", slices.Contains(current.offer.LocalEndpoints, previous.localEndpoint),
						"previous_peer_still_offered", slices.Contains(current.offer.PeerEndpoints, previous.peerEndpoint),
						"network_revision", current.plan.Revision.Network)
				}
				p.route.FailDirect(c, "selected endpoint changed")
			}
			if p.directHealth != nil && p.directHealth.channel == c {
				p.directCycle.cancel()
				p.directHealth, p.directCycle = nil, nil
				p.lastDirect = connectivity.ClockSample{}
			}
			if p.search != nil && p.search.candidate == c && p.search.finished {
				g.finishSearch(p, false, "assignment changed")
			}
		}
	}
	return true
}

// A true result asks the supervisor to retry an authenticated PREPARE when
// local capacity becomes available.
func (g *transportSupervisor) handlePeerControl(p *supervisedRelay, value transport.Control) bool {
	plan := g.peerPlan(p)
	if plan == nil || !g.lease.AllowsPeerPath(g.current, p.scope.peerID) || !signalMatchesPlan(*plan, value, true) || value.NetworkRevision > plan.Revision.Network {
		return false
	}
	if value.Kind == transport.Prepare {
		if p.scope.localID < p.scope.peerID {
			return false
		}
		if g.startSearch(p) != nil {
			return false
		}
		s := p.search
		if raw, err := transport.MarshalControl(value); err != nil || s.parent.charge(len(raw)) != nil {
			return false
		}
		if s.negotiation == nil || s.child.id != value.CandidateID || s.candidate.profileID != profileForDigest(g.offers(p), value.ProfileDigest) {
			if s.seen[value.CandidateID] {
				return false
			}
			var offer *coordinator.TransportProfileOffer
			for _, candidate := range g.offers(p) {
				if candidate.Digest == value.ProfileDigest {
					copy := candidate
					offer = &copy
					break
				}
			}
			if offer == nil {
				return false
			}
			// The peer may already be in its next cycle while our original
			// parent is still active. A new CID gets fresh proofs, but shares
			// the profile's remaining bytes and our original parent deadline.
			// A new authenticated prepare abandons only an unqualified candidate.
			// A receive-qualified uncertainty is retained by finishSearch.
			if s.rx && s.candidate != p.direct && s.candidate != p.spare {
				return false
			}
			if s.candidate != nil && !s.rx {
				g.forgetCandidateHint(s, s.candidate)
			}
			g.releaseCandidate(p, false, "superseded by peer")
			if err := g.prepareCandidate(p, *offer, value.CandidateID); err != nil {
				return errors.Is(err, ErrTransportCapacity)
			}
		}
	}
	if p.search == nil || p.search.negotiation == nil {
		return false
	}
	if err := p.search.negotiation.Handle(value); err != nil {
		if errors.Is(err, ErrProbeBudget) && !p.search.finished {
			g.finishBudgetLimitedTrial(p)
			return false
		}
		if value.Kind == transport.Prepare && errors.Is(err, ErrTransportCapacity) {
			return true
		}
	}
	g.collectNegotiation(p)
	return false
}

type pendingDirectPrepare struct {
	value              transport.Control
	epoch              string
	expiresAt, retryAt time.Duration
}

func (g *transportSupervisor) acceptPeerControl(p *supervisedRelay, value transport.Control, now connectivity.ClockSample) {
	retry := g.handlePeerControl(p, value)
	if value.Kind != transport.Prepare {
		return
	}
	if !retry {
		p.pendingPrepare = nil
		return
	}
	if p.pendingPrepare == nil || !sameControl(p.pendingPrepare.value, value) {
		p.pendingPrepare = &pendingDirectPrepare{
			value: value, epoch: now.Epoch, expiresAt: now.Uptime + directAttemptTimeout, retryAt: now.UpperUptime + 250*time.Millisecond,
		}
	}
}

func (g *transportSupervisor) retryDirectPrepares(now connectivity.ClockSample) {
	for _, p := range g.peers {
		pending := p.pendingPrepare
		if pending == nil {
			continue
		}
		if now.Epoch != pending.epoch || now.UpperUptime >= pending.expiresAt {
			p.pendingPrepare = nil
		} else if now.Uptime >= pending.retryAt {
			pending.retryAt = now.UpperUptime + 250*time.Millisecond
			if !g.handlePeerControl(p, pending.value) {
				p.pendingPrepare = nil
			}
		}
	}
}

func profileForDigest(offers []coordinator.TransportProfileOffer, digest string) string {
	for _, offer := range offers {
		if offer.Digest == digest {
			return offer.Profile.ID
		}
	}
	return ""
}

func (g *transportSupervisor) collectNegotiation(p *supervisedRelay) {
	s := p.search
	if s == nil || s.negotiation == nil || s.finished {
		return
	}
	n := s.negotiation
	if grant, err := n.TakeReceiveGrant(); err == nil {
		if s.candidate.AllowReceive(grant) == nil {
			s.rx = true
		} else if !grant.used.Load() {
			n.receiveGrantTaken = false
		}
	}
	activation, err := n.TakeActivation()
	if err != nil {
		return
	}
	selectDirect := g.config.selectDirect
	if selectDirect == nil {
		selectDirect = (*peerRoute).SelectDirect
	}
	if _, err := selectDirect(p.route, activation); err != nil {
		s.activationFailure = "route selection: " + directAttemptReason(err)
		if !activation.used.Load() {
			n.activationTaken = false
		}
		return
	}
	c := s.candidate
	if _, err := g.budget.promote(c.reservation); err != nil {
		s.activationFailure = "promotion: " + directAttemptReason(err)
		p.route.FailDirect(c, s.activationFailure)
		return
	}
	if !p.fallback {
		if err := g.packets.SetRoute(p.scope.peerID, p.route); err != nil {
			s.activationFailure = "route installation: " + directAttemptReason(err)
			p.route.FailDirect(c, s.activationFailure)
			return
		}
	}
	p.lanBackoff = false
	if p.direct != nil && p.direct != c {
		if p.directCycle != nil {
			p.directCycle.cancel()
			p.directHealth, p.directCycle = nil, nil
		}
		p.direct.Close()
	}
	if p.spare != nil && p.spare != c {
		p.spare.Close()
	}
	p.direct, p.spare, p.fallback = c, nil, true
	p.checkedDirect, p.directRTT = activation.qualified.stability.last, activation.qualified.stability.lastRTT
	p.recordProbe(peerRouteDirect, p.checkedDirect, nil, true)
	p.lastDirect = p.checkedDirect
	p.directHint = g.recordCandidateHint(s, c)
	p.failures, p.cooldown = 0, nil
	s.finished, s.rx = true, true
	s.stopSweeps()
	g.endDirectAttempt(p, "")
}

// A local quota is inconclusive. The initiator already advanced its cursor
// when opening this candidate; retry the same ordinal under the next ledger.
func (g *transportSupervisor) finishBudgetLimitedTrial(p *supervisedRelay) {
	s := p.search
	n := s.negotiation
	if n.initiator && !s.nominated && !s.hintActive {
		p.nextPair[n.direct.profileID] = s.pairCursor
	}
	g.finishSearch(p, true, "probe budget exhausted")
}

func negotiationHasProof(n *candidateNegotiation) bool {
	n.history.mu.Lock()
	defer n.history.mu.Unlock()
	return len(n.history.seen) != 0
}

func (g *transportSupervisor) tickSearch(p *supervisedRelay) {
	s := p.search
	if s == nil {
		return
	}
	if err := s.parent.check(); err != nil {
		g.finishSearch(p, !s.finished, "search: "+directAttemptReason(err))
		return
	}
	if g.waitForHintPriority(p) {
		return
	}
	// Lightweight nominations may shorten normal search, but they must
	// not supersede the remembered pair before its fresh trial finishes.
	if !s.hintActive {
		g.checkPairSweeps(p)
	}
	if s.candidate == nil {
		if p.scope.localID > p.scope.peerID || s.improving || s.waitForLAN() {
			return
		}
		for _, id := range s.order {
			if s.tried[id] {
				continue
			}
			for _, offer := range g.offers(p) {
				if offer.Profile.ID != id || !hasEndpointPair(offer) {
					continue
				}
				candidate, err := randomCandidateID()
				if err != nil {
					return
				}
				if p.nextPair == nil {
					p.nextPair = make(map[string]uint32)
				}
				cursor := p.nextPair[id]
				ordinal := preferredPairOrdinal(offer, cursor)
				if s.hintPair.matches(offer, ordinal) {
					cursor++
					p.nextPair[id] = cursor
					ordinal = preferredPairOrdinal(offer, cursor)
				}
				// A failed opening can leave a short-lived NAT mapping for
				// this tuple. Let it go quiet before reversing the order.
				if cursor%2 == 1 && !s.lastPairFailure.Wall.IsZero() {
					sample, err := g.clock.Sample()
					if err != nil || !negotiationDue(sample, s.lastPairFailure, 3*time.Second) {
						return
					}
				}
				candidate = candidateIDWithOrdinal(candidate, ordinal)
				if err := g.prepareCandidate(p, offer, candidate); err != nil {
					// A map handoff can fence I/O while the pinned device is
					// opening. That is not a failed transport experiment and
					// must not exhaust this profile before its first probe.
					if errors.Is(err, ErrNoAuthority) || !g.lease.Permissions().NewFlows || !g.lease.MatchesMap(g.current) {
						return
					}
					if errors.Is(err, ErrProbeBudget) {
						g.finishSearch(p, true, "probe budget exhausted")
						p.resumeProfile = id
						return
					}
					if errors.Is(err, ErrTransportCapacity) {
						return
					}
					p.nextPair[id]++
					s.tried[id] = true
					continue
				}
				s.pairCursor = cursor
				p.nextPair[id]++
				break
			}
			if s.candidate != nil {
				break
			}
			s.tried[id] = true
		}
		if s.candidate == nil {
			for _, sweep := range s.sweeps {
				if sweep.active() {
					return
				}
			}
			g.finishSearch(p, true, "profiles exhausted")
			return
		}
	}
	if s.finished {
		if p.direct == s.candidate && p.route.Current() == peerRouteDirect {
			s.negotiation.retryCommitted()
			if !s.hintSaved && p.directHint == nil {
				p.directHint = g.recordCandidateHint(s, s.candidate)
			}
		}
		return
	}
	n := s.negotiation
	var attemptErr error
	if n.probe != nil {
		attemptErr = n.probe.attempt.check()
	} else if n.prepareBudget != nil {
		attemptErr = n.prepareBudget.check()
	}
	if errors.Is(attemptErr, ErrProbeBudget) {
		g.finishBudgetLimitedTrial(p)
		return
	}
	if attemptErr != nil && !negotiationHasProof(n) {
		g.releaseCandidate(p, true, "probe: "+directAttemptReason(attemptErr))
		return
	}
	if err := n.Tick(); errors.Is(err, ErrProbeBudget) {
		g.finishBudgetLimitedTrial(p)
		return
	} else if err != nil && !errors.Is(err, ErrTransportCapacity) && !errors.Is(err, ErrNoAuthority) {
		g.releaseCandidate(p, true, "negotiation: "+directAttemptReason(err))
		return
	}
	g.collectNegotiation(p)
}

func (g *transportSupervisor) tickDirect(now connectivity.ClockSample) {
	ids := make([]string, 0, len(g.peers))
	for id := range g.peers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	start := sort.Search(len(ids), func(i int) bool { return ids[i] > g.directCursor })
	for i := range ids {
		id := ids[(start+i)%len(ids)]
		p := g.peers[id]
		if !g.lease.Permissions().NewFlows || !g.lease.MatchesMap(g.current) {
			continue
		}
		g.healthDirect(p, now)
		// Negotiation uses the Coordinator stream while Relay opens independently.
		// Both ends of a multi-pair round open their signed UDP paths.
		selected := p.route.Current()
		if selected != peerRouteDirect {
			g.stopLANImprovement(p)
		}
		if selected == peerRouteNone {
			g.wakeDirectInitiator(p, time.Now())
		}
		if selected != peerRouteDirect && p.search != nil && p.search.finished && p.route.CanImprove() == nil {
			// A lost route must not wait for the old commit replay window
			// before starting (or accepting) a fresh candidate.
			g.finishSearch(p, false, "")
		}
		parallel := g.config.sessionUDP != nil && multipleEndpointPairs(g.offers(p))
		if (p.scope.localID < p.scope.peerID || parallel) && p.search == nil && g.signalPath() != nil && (selected != peerRouteDirect || g.canSeekLAN(p)) {
			_ = g.startSearch(p)
		}
		hadCandidate := p.search != nil && p.search.candidate != nil
		g.tickSearch(p)
		if !hadCandidate && p.search != nil && p.search.candidate != nil {
			g.directCursor = id
		}
	}
}

func (g *transportSupervisor) healthDirect(p *supervisedRelay, now connectivity.ClockSample) {
	if p.directHealth != nil {
		if evidence, err := p.directHealth.Evidence(); err == nil {
			g.logDirectProbe(p.directHealth, "confirmed", nil, evidence.RTT)
			p.checkedDirect, p.directRTT = evidence.At, evidence.RTT
			p.recordProbe(peerRouteDirect, evidence.At, nil, true)
			p.directCycle.cancel()
			p.directHealth, p.directCycle = nil, nil
			p.lastDirect = now
		} else if attemptErr := p.directHealth.attempt.check(); errors.Is(attemptErr, ErrProbeBudget) {
			g.logDirectProbe(p.directHealth, "suppressed", attemptErr, 0)
			// This was a locally suppressed check, not a failed network path.
			// Keep the last proof timestamp and selected application channel.
			p.directCycle.cancel()
			p.directHealth, p.directCycle = nil, nil
			p.lastDirect = now
		} else if attemptErr != nil {
			p.recordProbe(peerRouteDirect, now, attemptErr, p.directHealth.wasQueued())
			g.logDirectProbe(p.directHealth, "failed", attemptErr, 0)
			// A single lost exchange can coincide with a map handoff at either
			// peer. Recheck the selected channel once under the original cycle
			// budget. A fresh nonce prevents a late Echo from masking a loss.
			if errors.Is(attemptErr, context.DeadlineExceeded) && p.directHealth.attempt.sequence == 1 &&
				p.route.Current() == peerRouteDirect && p.directCycle.check() == nil {
				if next, retryErr := p.directHealth.channel.BeginProbe(p.directCycle, p.directCycle.id); retryErr == nil {
					p.directHealth = next
					p.lastDirect = now
					g.logDirectProbe(next, "retry_started", nil, 0)
					g.watchDirectHealth(next)
					if err := next.Send(); err != nil {
						g.logDirectProbe(next, "send_failed", err, 0)
						next.attempt.abort(err)
					}
					return
				}
			}
			g.forgetSelectedHint(p)
			p.route.FailDirect(p.directHealth.channel, "health check: "+directAttemptReason(attemptErr))
			p.directCycle.cancel()
			p.directHealth, p.directCycle = nil, nil
			p.cooldown, p.failures = nil, 0
		} else if negotiationDue(now, p.lastDirect, negotiationRetry) {
			// Retry the same nonce under the original deadline and byte budget.
			p.lastDirect = now
			err := p.directHealth.Send()
			g.logDirectProbe(p.directHealth, "retransmit", err, 0)
		}
	}
	// After activation the search retains its transcript for duplicate Commit
	// replies. That retention must not suspend health checks on the live path.
	if p.direct == nil || (p.search != nil && !p.search.finished && !p.search.improving) || p.route.Current() != peerRouteDirect || p.directHealth != nil || !negotiationDue(now, p.lastDirect, g.config.probeInterval) {
		return
	}
	if err := p.direct.serviceReady(); err != nil {
		p.lastDirect = now
		return
	}
	id, err := randomCandidateID()
	if err != nil {
		return
	}
	cycle, err := newTimedProbeCycle(g.ctx, g.clock, g.profile, g.generation, id, true)
	if err != nil {
		return
	}
	cycle.budget = g.budget
	cycle.wire.logger = g.budget.logger
	if p.search != nil && p.search.candidate == p.direct {
		cycle.wire = p.search.child.wire
	}
	probe, err := p.direct.BeginProbe(cycle, id)
	if err != nil {
		cycle.cancel()
		return
	}
	p.directHealth, p.directCycle = probe, cycle
	p.lastDirect = now
	g.logDirectProbe(probe, "started", nil, 0)
	g.watchDirectHealth(probe)
	if err := probe.Send(); err != nil {
		g.logDirectProbe(probe, "send_failed", err, 0)
		if !errors.Is(err, ErrProbeBudget) {
			g.forgetSelectedHint(p)
			p.route.FailDirect(p.direct, "health send: "+directAttemptReason(err))
		}
		p.lastDirect = now
		cycle.cancel()
		p.directHealth, p.directCycle = nil, nil
	}
}

func (g *transportSupervisor) logDirectProbe(probe *pathChallenge, stage string, err error, rtt time.Duration) {
	if g.budget == nil || g.budget.logger == nil {
		return
	}
	fields := []any{"stage", stage, "peer_node_id", probe.channel.peerID, "generation", g.generation, "probe_id", probe.request.CandidateID, "probe_number", probe.attempt.sequence}
	if err != nil {
		g.budget.logger.Warn("client.transport.direct_health", append(fields, "reason", directAttemptReason(err))...)
		return
	}
	if stage == "confirmed" {
		fields = append(fields, "rtt_us", rtt.Microseconds())
	}
	g.budget.logger.Info("client.transport.direct_health", fields...)
}

func (g *transportSupervisor) watchDirectHealth(probe *pathChallenge) {
	g.waiters.Add(1)
	go func() {
		defer g.waiters.Done()
		select {
		case <-probe.done:
		case <-probe.attempt.ctx.Done():
		case <-g.ctx.Done():
		}
		g.notify()
	}()
}

func preferProfile(order []string, profile string) []string {
	for i, id := range order {
		if id == profile {
			result := make([]string, 0, len(order))
			result = append(result, id)
			result = append(result, order[:i]...)
			return append(result, order[i+1:]...)
		}
	}
	return order
}

func (g *transportSupervisor) candidateHintKey(s *directSearch, c *assignedCipher) *state.TransportHintKey {
	if g.hints == nil || s == nil || !transport.ValidDigest(s.hintContext) {
		return nil
	}
	sample, err := g.clock.Sample()
	if err != nil {
		return nil
	}
	keys, _, err := hintKeys(g.current, g.profile, s.hintContext, sample.Wall)
	if err != nil {
		return nil
	}
	for _, key := range keys {
		if key.PeerNodeID == c.peerID && key.TransportProfileID == c.profileID {
			return &key
		}
	}
	return nil
}

func (g *transportSupervisor) recordCandidateHint(s *directSearch, c *assignedCipher) *state.TransportHintKey {
	if g.hints == nil || s.hintSaved || s.negotiation == nil {
		return nil
	}
	history := s.negotiation.history
	history.mu.Lock()
	success := state.TransportHint{SucceededAt: history.last.Wall, ExpiresAt: history.last.Wall.Add(state.TransportHintTTL), RTT: history.worstRTT, StableSpan: min(history.last.Uptime-history.first.UpperUptime, history.last.Wall.Sub(history.first.Wall)), SuccessfulProbes: uint32(len(history.seen))}
	history.mu.Unlock()
	var port uint16
	c.bind.mu.Lock()
	success.Route.ConfirmedPeer = c.bind.reflexive.wire
	if channel, ok := c.bind.socket.(*sessionChannel); ok {
		port = channel.port
	}
	c.bind.mu.Unlock()
	g.rememberDirectPort(port, success.SucceededAt)
	key := g.candidateHintKey(s, c)
	if key == nil {
		return nil
	}
	success.Key = *key
	assignment := s.negotiation.assignment
	success.Route.Local, _ = netip.ParseAddrPort(assignment.localEndpoint)
	success.Route.Peer, _ = netip.ParseAddrPort(assignment.peerEndpoint)
	success.Route.InitiatorOpensFirst = s.negotiation.initiatorOpensFirst()
	if !success.Route.ConfirmedPeer.IsValid() {
		success.Route.ConfirmedPeer = success.Route.Peer
	}
	g.hints.change(*key, &success)
	s.hintSaved = true
	return key
}

func (g *transportSupervisor) forgetCandidateHint(s *directSearch, c *assignedCipher) {
	if key := g.candidateHintKey(s, c); key != nil {
		g.hints.change(*key, nil)
	}
}

func (g *transportSupervisor) forgetSelectedHint(p *supervisedRelay) {
	if g.hints != nil && p.directHint != nil {
		g.hints.change(*p.directHint, nil)
		p.directHint = nil
	}
}
