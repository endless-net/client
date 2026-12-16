package connectivity

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"time"
	"weak"

	coordinator "github.com/endless-net/coordinator/api/enrollment"

	"github.com/endless-net/client/internal/state"
)

var ErrClock = errors.New("connectivity clock unsafe")
var ErrExpired = errors.New("connectivity authority expired")
var ErrSourceChanged = errors.New("newer connectivity source state pending")

type Permission struct {
	NewFlows, ExistingFlows        bool
	Inactive, Revoked, ClockUnsafe bool
	ExpiresAt                      time.Time
}

// Lease must be consulted at the packet boundary, not only by a background
// timer. Thus a scheduler delay/resume cannot let an expired flow send first.
// Flow tracking and native deny/teardown remain separate dataplane obligations.
type Lease struct {
	preferences                    *state.Store
	mu                             sync.Mutex
	ctx                            context.Context
	clock                          Clock
	profileID                      string
	generation                     uint64
	last                           ClockSample
	cursor                         *state.MapCursor
	current                        Map
	active, online, revoked, fault bool
	paused                         bool
	operation                      *OperationBudget
	continuingApply                *state.MapCursor
	prior                          map[weak.Pointer[coordinator.MapSignature]]struct{}
	sourceEpoch                    uint64
	sourceBlocked                  bool
	sourceChanged                  chan struct{}
	observed                       state.MapCursor
	peerPaths                      map[string]peerPathLease
	resourceSince                  state.MapCursor
	staticSince                    state.MapCursor
	domainAddresses                map[netip.Addr]domainAddress
	retainedSince                  map[domainRouteKey]state.MapCursor
	peerDomainSince                map[string]state.MapCursor
	resourceNetwork                string
	resourceApplications           []coordinator.Application
}

// NewProfileLease uses the active profile's local transport preference. Peer
// admission and packet permissions continue to use only verified authority.
func NewProfileLease(ctx context.Context, clock Clock, profileID string, generation uint64, store *state.Store) (*Lease, error) {
	l, err := NewLease(ctx, clock, profileID, generation)
	if err == nil {
		l.preferences = store
	}
	return l, err
}

func (l *Lease) LazyConnectionsEnabled(accountDefault bool) bool {
	if l.preferences != nil {
		return l.preferences.LazyConnectionsEnabled(l.profileID, accountDefault)
	}
	return accountDefault
}

func (*Lease) String() string   { return "[private connectivity lease]" }
func (*Lease) GoString() string { return "[private connectivity lease]" }

func NewLease(ctx context.Context, clock Clock, profileID string, generation uint64) (*Lease, error) {
	if ctx == nil || ctx.Err() != nil || clock == nil || !identifier(profileID) || generation == 0 {
		return nil, ErrConfig
	}
	sample, err := clock.Sample()
	if err != nil || !sample.valid() {
		return nil, ErrClock
	}
	return &Lease{ctx: ctx, clock: clock, profileID: profileID, generation: generation, last: sample, sourceChanged: make(chan struct{})}, nil
}

func (l *Lease) sample() (ClockSample, error) {
	if l.fault {
		return ClockSample{}, ErrClock
	}
	s, err := l.clock.Sample()
	if err != nil || !s.valid() || s.Epoch != l.last.Epoch || s.Uptime < l.last.UpperUptime || s.Wall.Before(l.last.Wall) {
		l.fault = true
		l.active = false
		l.online = false
		return ClockSample{}, ErrClock
	}
	l.last = s
	return s, nil
}

// Confirm accepts only the immutable verifier result for this intent. Reusing
// that result anchors to its original receipt sample, never to this call time.
func (l *Lease) Confirm(m Map) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx.Err() != nil {
		l.active = false
		l.online = false
		return l.ctx.Err()
	}
	if m.snapshot.MapSignature == nil || m.profileID != l.profileID || m.generation != l.generation || !m.verified.valid() {
		return ErrMap
	}
	if l.revoked {
		return ErrRevoked
	}
	cursor := m.Cursor()
	if l.cursor != nil {
		if cursor.Revision.Network < l.cursor.Revision.Network {
			return ErrMapRevisionRollback
		}
		if cursor.IssuedAt.Before(l.cursor.IssuedAt) {
			return ErrMapIssueRollback
		}
		if cursor.PayloadHash == l.cursor.PayloadHash {
			if l.revoked {
				return ErrRevoked
			}
			return ErrReplay
		}
		if cursor.Revision == l.cursor.Revision && !cursor.IssuedAt.After(l.cursor.IssuedAt) {
			return ErrMapContentConflict
		}
	}
	if m.Denied() {
		l.cursor = &cursor
		l.current = m
		l.revoked = true
		l.active = false
		l.online = false
		return ErrRevoked
	}
	now, err := l.sample()
	if err != nil {
		return err
	}
	if m.verified.Epoch != now.Epoch || m.verified.Uptime > now.UpperUptime || m.verified.Wall.After(now.Wall) {
		l.fault = true
		l.active = false
		l.online = false
		return ErrClock
	}
	_, err = m.timeProof.upper(m.verified)
	if err != nil {
		return err
	}
	l.observePeers(m)
	if l.continuingApply != nil && *l.continuingApply == cursor && l.canContinue(m) {
		if l.prior == nil {
			l.prior = make(map[weak.Pointer[coordinator.MapSignature]]struct{})
		}
		for prior := range l.prior {
			if prior.Value() == nil {
				delete(l.prior, prior)
			}
		}
		l.prior[weak.Make(l.current.snapshot.MapSignature)] = struct{}{}
	} else {
		clear(l.prior)
	}
	l.continuingApply = nil
	l.cursor = &cursor
	l.current = m
	l.active = true
	l.online = true
	l.revoked = false
	return nil
}

// Unavailable records loss of the control stream. Applied peer ACLs remain in force.
func (l *Lease) Unavailable() { l.mu.Lock(); l.online = false; l.mu.Unlock() }

func (l *Lease) Revoke() {
	l.mu.Lock()
	l.revoked = true
	l.active = false
	l.online = false
	l.mu.Unlock()
}

// PausePackets quiesces native policy transitions. Resuming never creates or
// renews a grant: original cursor/deadline, offline mode and terminal fences stay.
func (l *Lease) PausePackets(paused bool) {
	l.mu.Lock()
	if l.paused != paused {
		l.signalSourceChange()
	}
	l.paused = paused
	l.mu.Unlock()
}

// BlockSource closes the packet gate independently of native apply's pause.
// I/O callbacks must not wait for an in-flight native mutation to do this.
func (l *Lease) BlockSource() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.blockSource()
}

func (l *Lease) canContinue(m Map) bool {
	return l.active && !l.paused && !l.sourceBlocked && l.current.continuesWith(m)
}

func (l *Lease) MapEpoch(m Map) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.observePeers(m)
	if l.canContinue(m) {
		return l.sourceEpoch
	}
	return l.blockSource()
}

func (l *Lease) PauseForApply(m Map) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.observePeers(m)
	if l.canContinue(m) {
		cursor := m.Cursor()
		l.continuingApply = &cursor
		return
	}
	l.continuingApply = nil
	if !l.paused {
		l.paused = true
		l.signalSourceChange()
	}
}

func (l *Lease) blockSource() uint64 {
	l.continuingApply = nil
	clear(l.prior)
	if l.sourceEpoch == ^uint64(0) {
		l.fault = true
		l.active = false
	} else {
		l.sourceEpoch++
	}
	l.sourceBlocked = true
	l.online = false
	l.signalSourceChange()
	return l.sourceEpoch
}
func (l *Lease) SourceSignal() (uint64, <-chan struct{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.sourceEpoch, l.sourceChanged
}
func (l *Lease) EndSourceTransition(epoch uint64) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.revoked || l.ctx.Err() != nil {
		return ErrRevoked
	}
	if l.fault {
		return ErrClock
	}
	if l.sourceEpoch != epoch {
		return ErrSourceChanged
	}
	if !l.sourceBlocked {
		return nil
	}
	l.sourceBlocked = false
	l.signalSourceChange()
	return nil
}

func (l *Lease) GuardOperation(b *OperationBudget) error {
	if err := b.CheckBinding(l.profileID, l.generation); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.operation != nil || !b.Active() || b.receipt.Epoch != l.last.Epoch {
		return ErrConfig
	}
	l.operation = b
	return nil
}

func (l *Lease) Permissions() Permission {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx.Err() != nil {
		l.active = false
		l.online = false
	}
	if l.operation != nil {
		if err := l.operation.Check(); err != nil {
			l.active = false
			l.online = false
			if errors.Is(err, ErrClock) {
				l.fault = true
			}
		}
	}
	var end time.Time
	if !l.fault {
		now, err := l.sample()
		node := l.current.snapshot.Node
		if err == nil && l.active && node.KeyExpiryEnabled && node.KeyExpiresAt != nil {
			end = *node.KeyExpiresAt
			advance, proofErr := l.current.WallDeadlineAdvance(now)
			if proofErr != nil || !now.Wall.Add(advance).Before(end) {
				l.active = false
			}
		}
	}
	allowed := l.active && !l.revoked && !l.fault && !l.paused && !l.sourceBlocked
	return Permission{Inactive: !l.active, NewFlows: allowed, ExistingFlows: allowed, Revoked: l.revoked, ClockUnsafe: l.fault, ExpiresAt: end}
}

func (l *Lease) Permit(existing bool) bool {
	p := l.Permissions()
	if existing {
		return p.ExistingFlows
	}
	return p.NewFlows
}

// MatchesMap binds an adapter to this intent's most recently confirmed map.
// It is not a traffic grant; every I/O still checks Permissions.
func (l *Lease) MatchesMap(m Map) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.cursor != nil && l.profileID == m.profileID && l.generation == m.generation && *l.cursor == m.Cursor()
}

// AllowsPathMap recognizes the current map and compatible earlier maps.
// A peer operation must also pass its individual grant fence.
func (l *Lease) AllowsPathMap(m Map) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.matchesMap(m)
}

func (l *Lease) matchesMap(m Map) bool {
	if l.cursor == nil || l.profileID != m.profileID || l.generation != m.generation {
		return false
	}
	cursor := m.Cursor()
	if *l.cursor == cursor {
		return true
	}
	_, ok := l.prior[weak.Make(m.snapshot.MapSignature)]
	return ok
}

// ExpiryCurrent checks a deadline in a verified map. The verifier already
// checked issuance. Both wall time and the server upper bound limit expiry.
func (l *Lease) ExpiryCurrent(m Map, expires, wall time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.matchesMap(m) {
		return false
	}
	if *l.cursor != m.Cursor() && !l.expiryCurrent(m.timeProof, expires, wall) {
		return false
	}
	return l.expiryCurrent(l.current.timeProof, expires, wall)
}

// OriginalExpiryCurrent retains the time bound for an already-issued Relay
// credential as maps change. It provides no permission to use an old map.
func (l *Lease) OriginalExpiryCurrent(m Map, expires, wall time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if m.snapshot.MapSignature == nil || m.denied || l.profileID != m.profileID || l.generation != m.generation || l.last.Epoch != m.verified.Epoch {
		return false
	}
	return l.expiryCurrent(m.timeProof, expires, wall)
}

func (l *Lease) expiryCurrent(proof mapTimeAuthority, expires, wall time.Time) bool {
	if l.fault || l.revoked || l.ctx.Err() != nil || wall.IsZero() || !wall.Before(expires) {
		return false
	}
	if proof.serverTime.IsZero() {
		return true
	}
	sample, err := l.sample()
	if err != nil {
		return false
	}
	upper, err := proof.upper(sample)
	return err == nil && upper.Before(expires) && sample.Wall.Before(expires)
}

// GrantDeadlineCurrent keeps a queued packet bound to the time proof under
// which it was classified, including across a renewal of the same policy.
// Packet delivery also checks the current map, lease and route epoch.
func (l *Lease) GrantDeadlineCurrent(m Map, end time.Time) bool {
	return l.GrantTimeRemaining(m, end) > 0
}

func (l *Lease) GrantTimeRemaining(m Map, end time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.active || l.revoked || l.ctx.Err() != nil || m.denied || m.profileID != l.profileID || m.generation != l.generation {
		return 0
	}
	sample, err := l.sample()
	if err != nil {
		return 0
	}
	advance, err := m.WallDeadlineAdvance(sample)
	if err != nil {
		return 0
	}
	return max(0, end.Sub(sample.Wall.Add(advance)))
}

// CurrentMap returns only the last immutable verifier result accepted by this
// intent. It grants no traffic: expiry, revocation and source/native fences
// still require Permissions. Snapshot remains detached from the sealed result.
func (l *Lease) CurrentMap() Map {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.current
}
