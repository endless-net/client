package dataplane

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
)

// Local runtime quotas apply independently of the peer's SDK version.
const (
	maxProbeTrafficBytes = 2 * 1024 * 1024
	maxProbeEntries      = 2048
)

var ErrProbeBudget = errors.New("transport probe budget exhausted")

const directAttemptTimeout = 15 * time.Second
const directSearchTimeout = 120 * time.Second

// probeCycle is one candidate's frozen cycle receipt, independent of the accepted
// Connect budget. Its parent is the supervisor's shared search-cycle context.
// New signatures or repeated control messages cannot renew either deadline.
type probeCycle struct {
	directSearch bool
	udp          attemptUDP
	onEvidence   func()
	mu           sync.Mutex
	ctx          context.Context
	cancel       context.CancelFunc
	clock        connectivity.Clock
	timer        *connectivity.OperationBudget
	profile      string
	generation   uint64
	id           string
	wire         *probeWireBudget
	failure      error
	attempts     map[string]*probeAttempt
	budget       *transportBudget
	parent       *probeCycle
}

// One profile's traffic allowance within a frozen peer search. Candidate IDs
// and crypto objects may change; neither can renew this byte allowance.
type probeWireBudget struct {
	logger   *slog.Logger
	reported bool
	mu       sync.Mutex
	used     int
}

// Callers hold mu across the capacity check and the debit. Confirmed paths
// may need to reserve both the search ledger and a maintenance window.
func (b *probeWireBudget) fitsLocked(size int) bool {
	if size <= maxProbeTrafficBytes-b.used {
		return true
	}
	b.reportLocked(size)
	return false
}

func (b *probeWireBudget) addLocked(size int) {
	b.used += size
	if b.used == maxProbeTrafficBytes {
		b.reportLocked(0)
	}
}

func (b *probeWireBudget) reportLocked(rejected int) {
	if b.reported || b.logger == nil {
		return
	}
	b.reported = true
	b.logger.Warn("client.transport.probe_budget_exhausted", "limit_bytes", maxProbeTrafficBytes, "used_bytes", b.used, "rejected_bytes", rejected)
}

func (b *probeWireBudget) consumed() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

type probeAttempt struct {
	mu             sync.Mutex
	failure        error
	cycle          *probeCycle
	ctx            context.Context
	cancel         context.CancelFunc
	timer          *connectivity.OperationBudget
	id             string
	owner          *candidateBind
	assignment     *candidateAssignment
	preludeStarted bool
	preludeError   error
	sequence       int
}

func (p *probeAttempt) abort(err error) {
	if p == nil || err == nil {
		return
	}
	p.mu.Lock()
	if p.failure == nil {
		p.failure = err
	}
	p.mu.Unlock()
	p.cancel()
}

func newProbeCycle(parent context.Context, clock connectivity.Clock, profile string, generation uint64, id string) (*probeCycle, error) {
	return newTimedProbeCycle(parent, clock, profile, generation, id, false)
}

func newTimedProbeCycle(parent context.Context, clock connectivity.Clock, profile string, generation uint64, id string, direct bool) (*probeCycle, error) {
	if parent == nil || parent.Err() != nil || clock == nil || id == "" || len(id) > 128 {
		return nil, ErrConfiguration
	}
	receipt, err := clock.Sample()
	if err != nil {
		return nil, connectivity.ErrClock
	}
	duration := 30 * time.Second
	newBudget := connectivity.NewOperationBudget
	if direct {
		duration = directSearchTimeout
		newBudget = connectivity.NewDirectSearchBudget
	}
	timer, err := newBudget(clock, profile, generation, receipt, duration)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, duration)
	return &probeCycle{directSearch: direct, ctx: ctx, cancel: cancel, clock: clock, timer: timer, profile: profile, generation: generation, id: id, wire: &probeWireBudget{}, attempts: map[string]*probeAttempt{}}, nil
}

func (c *probeCycle) check() error {
	if c == nil {
		return ErrNoAuthority
	}
	if c.parent != nil {
		if err := c.parent.check(); err != nil {
			c.cancel()
			return err
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failure != nil {
		return c.failure
	}
	if err := c.ctx.Err(); err != nil {
		c.failure = err
		return err
	}
	if err := c.timer.Check(); err != nil {
		c.failure = err
		c.cancel()
		return err
	}
	return nil
}

func (c *probeCycle) child(id string) (*probeCycle, error) {
	if err := c.check(); err != nil {
		return nil, err
	}
	child, err := newTimedProbeCycle(c.ctx, c.clock, c.profile, c.generation, id, c.directSearch)
	if err != nil {
		return nil, err
	}
	child.parent, child.budget = c, c.budget
	child.wire.logger = c.wire.logger
	return child, nil
}

func (c *probeCycle) remaining() (time.Duration, error) {
	if err := c.check(); err != nil {
		return 0, err
	}
	remaining, err := c.timer.Remaining()
	if err != nil {
		return 0, err
	}
	if c.parent != nil {
		parent, err := c.parent.remaining()
		if err != nil {
			return 0, err
		}
		remaining = min(remaining, parent)
	}
	return remaining, nil
}

func (c *probeCycle) charge(size int) error {
	if size < 0 {
		return ErrProbeBudget
	}
	if err := c.check(); err != nil {
		return err
	}
	c.wire.mu.Lock()
	defer c.wire.mu.Unlock()
	if !c.wire.fitsLocked(size) {
		return ErrProbeBudget
	}
	c.wire.addLocked(size)
	return nil
}

// Charge the encrypted datagram and its outer IPv4/UDP headers before
// forwarding. Record exhaustion on the attempt so the selector can distinguish
// a local budget limit from an unreachable peer.
func (p *probeAttempt) chargeDatagram(payload int) error {
	err := p.cycle.charge(payload + 28)
	if errors.Is(err, ErrProbeBudget) {
		p.abort(err)
	}
	return err
}

func (c *probeCycle) attempt(id string) (*probeAttempt, error) {
	limit := 3 * time.Second
	if c.directSearch {
		limit = directAttemptTimeout
	}
	return c.attemptFor(id, limit)
}

func (c *probeCycle) attemptFor(id string, limit time.Duration) (*probeAttempt, error) {
	if id == "" || len(id) > 128 {
		return nil, ErrConfiguration
	}
	if err := c.check(); err != nil {
		return nil, err
	}
	remaining, err := c.remaining()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if previous := c.attempts[id]; previous != nil {
		return previous, nil
	}
	// Bound unique nonce/attempt bookkeeping separately from traffic. A repeated
	// nonce retains its original deadline, even when it has already expired.
	if len(c.attempts) >= maxProbeEntries {
		return nil, ErrProbeBudget
	}
	duration := min(limit, remaining)
	receipt, err := c.clock.Sample()
	if err != nil {
		return nil, connectivity.ErrClock
	}
	timer, err := connectivity.NewOperationBudget(c.clock, c.profile, c.generation, receipt, duration)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(c.ctx, duration)
	attempt := &probeAttempt{cycle: c, ctx: ctx, cancel: cancel, timer: timer, id: id, sequence: len(c.attempts) + 1}
	c.attempts[id] = attempt
	return attempt, nil
}

func (p *probeAttempt) check() error {
	if p == nil {
		return ErrNoAuthority
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failure != nil {
		return p.failure
	}
	if err := p.cycle.check(); err != nil {
		p.failure = err
		return err
	}
	if err := p.ctx.Err(); err != nil {
		p.failure = err
		return err
	}
	if err := p.timer.Check(); err != nil {
		p.failure = err
		p.cancel()
		return err
	}
	return nil
}
