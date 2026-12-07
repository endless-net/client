package dataplane

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
)

var ErrHysteresis = errors.New("working peer path improvement is held")

type peerRouteKind uint8

const (
	peerRouteNone peerRouteKind = iota
	peerRouteRelay
	peerRouteDirect
)

// peerRoute chooses exactly one output per packet. A queue failure never causes
// that same packet to be replayed on another engine. Native stateful ACL remains
// the owner of application grants; this layer enforces pair/path/epoch admission.
type peerRoute struct {
	lease           *connectivity.Lease
	peerID          string
	peerKey         string
	logger          *slog.Logger
	mu              sync.Mutex
	relay           *relayCipher
	direct          *assignedCipher
	directAttemptID string
	relayConfirmed  bool
	kind            peerRouteKind
	epoch           uint64
	selectionEpoch  uint64 // Telemetry window: ignores replacement of an unselected spare.
	hold            *connectivity.OperationBudget
	clock           connectivity.Clock
	profile         string
	generation      uint64
	closed          bool
}

func newPeerRoute(relay *relayCipher, clock connectivity.Clock, profile string, generation uint64) (*peerRoute, error) {
	if relay == nil || clock == nil || profile == "" || generation == 0 {
		return nil, ErrConfiguration
	}
	relay.bind.mu.Lock()
	actual := relay.bind.mapValue.IntentGeneration()
	peerID, peerKey := relay.bind.peer.ID, relay.bind.peer.PublicKey
	relay.bind.mu.Unlock()
	if generation != actual {
		return nil, ErrNoAuthority
	}
	return &peerRoute{lease: relay.bind.lease, peerID: peerID, peerKey: peerKey, relay: relay, clock: clock, profile: profile, generation: generation}, nil
}

func (r *peerRoute) relayReadyLocked() bool {
	return r.relayConfirmed && r.relay != nil && !r.relay.sessionLost.Load() && r.relay.bind.permissions().ExistingFlows && r.relay.bind.mux.transport.Ready()
}

func (r *peerRoute) temporarilyFencedLocked() bool {
	if r.kind == peerRouteDirect && r.direct != nil {
		permission := r.lease.Permissions()
		if permission.Revoked || permission.ClockUnsafe || permission.Inactive {
			return false
		}
		r.direct.bind.mu.Lock()
		m := r.direct.bind.assignment.mapValue
		r.direct.bind.mu.Unlock()
		return !permission.ExistingFlows || !r.lease.AllowsPeerPath(m, r.peerID)
	}
	if r.relay == nil || r.relay.bind.mux.transport.authorityGone() {
		return false
	}
	r.relay.bind.mu.Lock()
	m := r.relay.bind.mapValue
	r.relay.bind.mu.Unlock()
	return !r.lease.Permissions().ExistingFlows || !r.lease.AllowsPeerPath(m, r.peerID)
}

func (r *peerRoute) refreshLocked() {
	if r.closed {
		return
	}
	if r.temporarilyFencedLocked() {
		return
	}
	if r.relay != nil && r.relay.sessionLost.Load() {
		r.relayConfirmed = false
	}
	if r.kind == peerRouteDirect {
		if r.direct != nil {
			if _, err := r.direct.bind.transmitEpoch(); err == nil {
				return
			} else {
				r.logDirectLoss("transmit admission: " + directAttemptReason(err))
			}
			r.direct.withdrawDirect()
		}
		r.selectAfterDirectLossLocked("direct_admission_lost")
		return
	}
	if r.kind == peerRouteRelay && !r.relayReadyLocked() {
		r.advanceLocked(peerRouteNone, "relay_unavailable")
		r.hold = nil
	}
	if r.kind == peerRouteNone && r.relayReadyLocked() {
		r.advanceLocked(peerRouteRelay, "relay_confirmed")
	}
}

func (r *peerRoute) ConfirmRelay(probe *relayHealthProbe) (relayEvidence, error) {
	if probe == nil {
		return relayEvidence{}, ErrNoAuthority
	}
	evidence, err := probe.Evidence()
	if err != nil {
		return relayEvidence{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || probe.channel != r.relay {
		return relayEvidence{}, ErrNoAuthority
	}
	r.relayConfirmed = true
	r.refreshLocked()
	return evidence, nil
}

func (r *peerRoute) canImproveLocked() error {
	r.refreshLocked()
	if r.temporarilyFencedLocked() {
		return ErrNoAuthority
	}
	if r.closed {
		return ErrClosed
	}
	if r.kind == peerRouteNone || r.hold == nil {
		return nil
	}
	_, err := r.hold.Remaining()
	if errors.Is(err, context.DeadlineExceeded) {
		r.hold = nil
		return nil
	}
	if err != nil {
		return err
	}
	return ErrHysteresis
}

func (r *peerRoute) CanImprove() error { r.mu.Lock(); defer r.mu.Unlock(); return r.canImproveLocked() }

// SelectDirect returns the previous retained receiver to the resource owner.
// Validate the handshake outside route.mu. Reserve the channel update lock
// before the route lock so a concurrent map update cannot replace its binding
// between validation and committing the route.
func (r *peerRoute) SelectDirect(token *directActivation) (*assignedCipher, error) {
	return r.selectDirect(token, nil)
}

func (r *peerRoute) selectDirect(token *directActivation, enable func() error) (*assignedCipher, error) {
	if token == nil || token.direct == nil || token.qualified == nil || token.qualified.stability == nil || token.direct.lease != r.lease || token.direct.peerID != r.peerID || token.qualified.stability.assignment.peer.PublicKey != r.peerKey {
		return nil, ErrNoAuthority
	}
	r.mu.Lock()
	if err := r.canImproveLocked(); err != nil {
		r.mu.Unlock()
		return nil, err
	}
	epoch := r.epoch
	previousKind := r.kind
	previous := r.direct
	r.mu.Unlock()
	token.direct.updateMu.Lock()
	defer token.direct.updateMu.Unlock()
	if err := token.check(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.epoch != epoch {
		return nil, connectivity.ErrSourceChanged
	}
	sample, err := r.clock.Sample()
	if err != nil {
		return nil, connectivity.ErrClock
	}
	var hold *connectivity.OperationBudget
	if previousKind != peerRouteNone && (previousKind != peerRouteDirect || previous != token.direct) {
		hold, err = connectivity.NewOperationBudget(r.clock, r.profile, r.generation, sample, 30*time.Second)
		if err != nil {
			return nil, err
		}
	}
	// No fallible work follows activation. Failed selection leaves the current
	// route intact and does not grant transmission on its rejected replacement.
	if err := token.direct.activateChecked(token, enable); err != nil {
		return nil, err
	}
	r.direct = token.direct
	r.directAttemptID = token.commit.CandidateID
	r.advanceLocked(peerRouteDirect, "direct_confirmed")
	r.hold = hold
	if previous == token.direct {
		previous = nil
	}
	return previous, nil
}

// Caller holds r.mu. Epoch also advances when a channel is replaced in place.
func (r *peerRoute) advanceLocked(next peerRouteKind, reason string) {
	previous := r.kind
	if previous != next || reason == "direct_confirmed" {
		r.selectionEpoch++
	}
	r.kind = next
	r.epoch++
	if r.logger != nil {
		names := [...]string{"none", "relay", "direct"}
		r.logger.Info("client.transport.route_changed", "peer_node_id", r.peerID, "generation", r.generation, "epoch", r.epoch, "previous_path", names[previous], "selected_path", names[next], "reason", reason)
	}
}

func (r *peerRoute) logDirectLoss(reason string) {
	if r.kind == peerRouteDirect && r.direct != nil && r.logger != nil {
		r.logger.Warn("client.transport.direct_lost", "peer_node_id", r.direct.peerID, "attempt_id", r.directAttemptID, "reason", reason)
	}
}

// Keep a confirmed, authorized backup in the same route transition. A
// temporary authority fence or an unavailable Relay still yields no output.
func (r *peerRoute) selectAfterDirectLossLocked(reason string) {
	next := peerRouteNone
	if r.relayReadyLocked() {
		next = peerRouteRelay
	}
	r.advanceLocked(next, reason)
	r.hold = nil
}

func (r *peerRoute) FailDirect(channel *assignedCipher, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.direct != channel {
		return
	}
	r.logDirectLoss(reason)
	channel.withdrawDirect()
	if r.kind == peerRouteDirect {
		r.selectAfterDirectLossLocked("direct_failed")
	}
}

func (r *peerRoute) FailRelay(channel *relayCipher) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.relay != channel {
		return
	}
	r.relayConfirmed = false
	if r.kind == peerRouteRelay {
		r.advanceLocked(peerRouteNone, "relay_failed")
		r.hold = nil
	}
}

func (r *peerRoute) ReplaceRelay(channel *relayCipher) error {
	if channel == nil {
		return ErrConfiguration
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	if r.relay == nil {
		if channel.bind.lease != r.lease || channel.bind.peer.ID != r.peerID || channel.bind.peer.PublicKey != r.peerKey || channel.bind.mapValue.IntentGeneration() != r.generation {
			return ErrNoAuthority
		}
		r.relay = channel
		return nil
	}
	if channel.bind.lease != r.relay.bind.lease {
		return ErrNoAuthority
	}
	r.relay.bind.mu.Lock()
	local, peer, account := r.relay.bind.local, r.relay.bind.peer, r.relay.bind.account
	r.relay.bind.mu.Unlock()
	channel.bind.mu.Lock()
	nextLocal, nextPeer, nextAccount := channel.bind.local, channel.bind.peer, channel.bind.account
	nextGeneration := channel.bind.mapValue.IntentGeneration()
	channel.bind.mu.Unlock()
	if local.ID != nextLocal.ID || local.PublicKey != nextLocal.PublicKey || peer.ID != nextPeer.ID || peer.PublicKey != nextPeer.PublicKey || account != nextAccount || r.generation != nextGeneration || r.relay.bind.mux.transport.network != channel.bind.mux.transport.network {
		return ErrNoAuthority
	}
	r.relay = channel
	r.relayConfirmed = false
	next := r.kind
	if next == peerRouteRelay {
		next = peerRouteNone
		r.hold = nil
	}
	r.advanceLocked(next, "relay_replaced")
	return nil
}

func (r *peerRoute) guard(kind peerRouteKind, epoch uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.epoch != epoch || r.kind != kind {
		return false
	}
	if kind == peerRouteRelay {
		return r.relayReadyLocked()
	}
	if kind == peerRouteDirect && r.direct != nil {
		_, err := r.direct.bind.transmitEpoch()
		return err == nil
	}
	return false
}

func (r *peerRoute) Send(raw []byte) error {
	return r.sendChecked(raw, nil)
}

func (r *peerRoute) sendChecked(raw []byte, outer func() bool) error {
	r.mu.Lock()
	r.refreshLocked()
	kind, epoch, relay, direct, closed := r.kind, r.epoch, r.relay, r.direct, r.closed
	r.mu.Unlock()
	if closed {
		return ErrClosed
	}
	guard := func() bool { return r.guard(kind, epoch) && (outer == nil || outer()) }
	switch kind {
	case peerRouteRelay:
		return relay.queueApplication(raw, guard)
	case peerRouteDirect:
		return direct.queueApplication(raw, guard)
	default:
		return ErrNoAuthority
	}
}

func (r *peerRoute) Current() peerRouteKind {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refreshLocked()
	if r.temporarilyFencedLocked() {
		return peerRouteNone
	}
	return r.kind
}

// Invalidate stops output selection; the resource owner closes engines outside
// this mutex and releases their slots only after complete worker shutdown.
func (r *peerRoute) Invalidate() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logDirectLoss("route invalidated")
	r.closed = true
	r.advanceLocked(peerRouteNone, "route_invalidated")
	r.hold = nil
}
