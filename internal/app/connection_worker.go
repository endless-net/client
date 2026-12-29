package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/endless-net/client/internal/performance"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/state"
	"github.com/google/uuid"
)

var ErrConnectionWorker = errors.New("connection worker unavailable")
var ErrConnectionOperation = errors.New("connection operation failed")

// ConnectionSession owns one generation, including any uncertain native effects.
// The factory allocates only an owner bound to lifetime; it performs no I/O or
// native mutations. Connect must reconcile previous receipts, obtain fresh
// authority, apply and confirm the selected Direct path within operation's bound.
// Serve owns subsequent authority/endpoint updates and returns on revocation,
// expiry or lifetime cancellation. Disconnect revokes first and confirms own
// cleanup; it also works before Connect and after failed/partial application.
// Repeated Disconnect is proof-checked, idempotent own cleanup. A failed Close
// does not transfer ownership: the same owner is retained for an explicit retry.
// Every method must honor its context. Neither successful local apply nor an
// endpoint ACK alone satisfies Connect's path confirmation requirement.
type ConnectionSession interface {
	Connect(operation context.Context, restore bool) error
	Serve(lifetime context.Context) error
	Disconnect(cleanup context.Context) error
}

type ConnectionFactory func(lifetime context.Context, profile string, generation uint64) (ConnectionSession, error)

type ConnectionWorkerConfig struct {
	Clock                                     connectivity.Clock
	RuntimeID                                 string
	ReadTimeout, PollInterval, CleanupTimeout time.Duration
	RefreshSession                            func(context.Context, string, uint64) error
	DeliverDirectStops                        func(context.Context)
	SessionRetryInterval                      time.Duration
	Logger                                    *slog.Logger
}

type ConnectionPhase = connectivity.Phase

const (
	ConnectionUnknown       = connectivity.PhaseUnknown
	ConnectionConnecting    = connectivity.PhaseConnecting
	ConnectionConnected     = connectivity.PhaseConnected
	ConnectionDisconnecting = connectivity.PhaseDisconnecting
	ConnectionDisconnected  = connectivity.PhaseDisconnected
	ConnectionFailed        = connectivity.PhaseFailed
)

// ConnectionObservation is volatile and contains no keys, remote grants or raw
// backend diagnostics. It is meaningful only for its exact profile/generation.
type ConnectionObservation = connectivity.Observation

type connectionTarget struct {
	underlayChanged   bool
	attempt           uint64
	profile           string
	loginRequest      string
	generation        uint64
	intent            state.DesiredIntent
	deadline          time.Time
	restore           bool
	directStopPending bool
	receipt           connectivity.ClockSample
	budget            *connectivity.OperationBudget
}

type connectionJob struct {
	target   connectionTarget
	daemon   context.Context
	lifetime context.Context
	cancel   context.CancelFunc
	previous ConnectionSession
}

type connectionResult struct {
	job             *connectionJob
	ready, finished bool
	err             error
	primaryErr      error
	budgetErr       error
	retained        ConnectionSession
	observer        connectivity.LocalObservationSource
}

// ConnectionWorker keeps one running owner and one latest durable target. Wakes
// are coalesced because intent is in Store; they are not queued commands. Polling
// detects a committed intent whose ACK/wake was lost, without retrying a terminal
// generation. The state lock is never acquired while the observation lock is held.
type ConnectionWorker struct {
	store         *state.Store
	factory       ConnectionFactory
	config        ConnectionWorkerConfig
	wake          chan struct{}
	recovery      chan connectionTarget
	mu            sync.Mutex
	used, running bool
	view          ConnectionObservation
	changed       chan struct{}
	watchers      map[chan ConnectionObservation]struct{}
	retired       ConnectionSession
	observer      connectivity.LocalObservationSource
	attempt       uint64
}

func (*ConnectionWorker) String() string   { return "[private connection worker]" }
func (*ConnectionWorker) GoString() string { return "[private connection worker]" }

func NewConnectionWorker(store *state.Store, factory ConnectionFactory, c ConnectionWorkerConfig) (*ConnectionWorker, error) {
	id, err := uuid.Parse(c.RuntimeID)
	if store == nil || factory == nil || c.Clock == nil || err != nil || id == uuid.Nil || id.String() != c.RuntimeID || c.ReadTimeout < time.Millisecond || c.ReadTimeout > 30*time.Second || c.PollInterval < time.Millisecond || c.PollInterval > 10*time.Second || c.CleanupTimeout < time.Millisecond || c.CleanupTimeout > 30*time.Second {
		return nil, ErrConnectionWorker
	}
	if c.RefreshSession != nil && (c.SessionRetryInterval < time.Millisecond || c.SessionRetryInterval > 30*time.Second) {
		return nil, ErrConnectionWorker
	}
	return &ConnectionWorker{store: store, factory: factory, config: c, wake: make(chan struct{}, 1), recovery: make(chan connectionTarget, 1), changed: make(chan struct{})}, nil
}

// Recover is a volatile, generation-bound hint, never a new desired intent.
// The run loop rechecks durable state before admitting any native owner.
func (w *ConnectionWorker) Recover(profile string, generation uint64) {
	w.recoveryHint(profile, generation, false)
}
func (w *ConnectionWorker) recoveryHint(profile string, generation uint64, underlayChanged bool) {
	w.mu.Lock()
	attempt, phase := w.attempt, w.view.Phase
	w.mu.Unlock()
	outcome := "busy"
	if phase != ConnectionConnecting && phase != ConnectionDisconnecting {
		select {
		case w.recovery <- connectionTarget{underlayChanged: underlayChanged, profile: profile, generation: generation, attempt: attempt}:
			outcome = "queued"
		default:
			outcome = "queue_full"
		}
	}
	if w.config.Logger != nil {
		w.config.Logger.Info("client.connection.recovery_hint", "generation", generation, "attempt", attempt, "underlay_changed", underlayChanged, "outcome", outcome)
	}
}

func (w *ConnectionWorker) Observe() ConnectionObservation {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.view
}

func (w *ConnectionWorker) ConnectionSnapshot() connectivity.Observation {
	w.mu.Lock()
	v, observer := w.view, w.observer
	w.mu.Unlock()
	if observer != nil {
		v.Local = observer.ConnectionLocal()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.view.Profile != v.Profile || w.view.Generation != v.Generation || w.view.Phase != v.Phase {
		return w.view
	}
	return v
}

func (w *ConnectionWorker) RemotePeer(p state.Profile, ref connectivity.RemotePeerSelector) (connectivity.RemotePeerPath, bool) {
	w.mu.Lock()
	paths, ok := w.observer.(connectivity.RemotePaths)
	available := ok && w.running && w.view.Phase == ConnectionConnected && p.Connection != nil &&
		w.view.Profile == p.ID && w.view.Generation == p.Connection.Generation
	w.mu.Unlock()
	if !available {
		return connectivity.RemotePeerPath{}, false
	}
	return paths.RemotePeer(p, ref)
}

func (w *ConnectionWorker) Retryable(profile string, generation uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running && w.view.Profile == profile && w.view.Generation == generation && w.view.Phase == ConnectionFailed
}

// SubscribeConnection serializes transition observations with periodic samples.
func (w *ConnectionWorker) SubscribeConnection(capacity int) (<-chan ConnectionObservation, func(), func()) {
	changes := make(chan ConnectionObservation, capacity)
	w.mu.Lock()
	if w.watchers == nil {
		w.watchers = make(map[chan ConnectionObservation]struct{})
	}
	w.watchers[changes] = struct{}{}
	changes <- w.view
	w.mu.Unlock()
	sample := func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if _, ok := w.watchers[changes]; ok {
			w.enqueueObservationLocked(changes)
		}
	}
	cancel := func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		delete(w.watchers, changes)
	}
	return changes, sample, cancel
}

func (w *ConnectionWorker) enqueueObservationLocked(changes chan ConnectionObservation) {
	select {
	case changes <- w.view:
	default:
		delete(w.watchers, changes)
		close(changes)
		if w.config.Logger != nil {
			w.config.Logger.Warn("client.connection.subscription_closed", "generation", w.view.Generation, "code", "queue_full")
		}
	}
}

func (w *ConnectionWorker) announceLocked() {
	for changes := range w.watchers {
		w.enqueueObservationLocked(changes)
	}
	close(w.changed)
	w.changed = make(chan struct{})
}

func (w *ConnectionWorker) target(ctx context.Context) (*connectionTarget, error) {
	read, cancel := context.WithTimeout(ctx, w.config.ReadTimeout)
	defer cancel()
	c, err := w.store.PollConnection(read)
	if err != nil {
		return nil, err
	}
	if err := read.Err(); err != nil {
		return nil, err
	}
	if c.Generation == 0 {
		return nil, nil
	}
	restore := c.Request.InstanceID == "" || c.Request.InstanceID != w.config.RuntimeID
	var receipt connectivity.ClockSample
	if !restore {
		receipt = connectivity.ClockSample{Wall: c.AcceptedAt, Epoch: c.Request.ClockEpoch, Uptime: c.Request.Uptime, UpperUptime: c.Request.UpperUptime}
	}
	t := &connectionTarget{profile: c.Profile, generation: c.Generation, intent: c.Intent, restore: restore, receipt: receipt, directStopPending: c.DirectStopPending, loginRequest: c.LoginRequest}
	return t, nil
}

func clearConnectionStateKeys(value state.State) {
	for _, p := range value.Profiles {
		p.ClearPrivate()
	}
}

func (w *ConnectionWorker) prepareBudget(t *connectionTarget) error {
	if t.restore {
		sample, err := w.config.Clock.Sample()
		if err != nil {
			return connectivity.ErrClock
		}
		t.receipt = sample
	}
	if t.receipt.Epoch != w.config.RuntimeID {
		return connectivity.ErrClock
	}
	duration := 30 * time.Second
	if t.intent == state.IntentDisconnected {
		duration = 10 * time.Second
	}
	b, err := connectivity.NewOperationBudget(w.config.Clock, t.profile, t.generation, t.receipt, duration)
	if err != nil {
		return err
	}
	t.budget = b
	remaining, err := b.Remaining()
	if err != nil {
		return err
	}
	t.deadline = time.Now().Add(remaining)
	return nil
}

func sameConnectionTarget(a, b connectionTarget) bool {
	return a.profile == b.profile && a.generation == b.generation
}

func (w *ConnectionWorker) Reconcile(ctx context.Context, profile string, generation uint64, wait bool) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	t, err := w.target(ctx)
	if err != nil {
		return err
	}
	if t == nil || t.profile != profile || t.generation != generation {
		return state.ErrStale
	}
	w.mu.Lock()
	if !w.running {
		w.mu.Unlock()
		return ErrConnectionWorker
	}
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
	if !wait {
		return nil
	}
	for {
		w.mu.Lock()
		v, changed, running := w.view, w.changed, w.running
		w.mu.Unlock()
		if !running {
			return ErrConnectionWorker
		}
		if v.Profile == profile && v.Generation == generation {
			switch v.Phase {
			case ConnectionConnected, ConnectionDisconnected:
				current, err := w.target(ctx)
				if err != nil {
					return err
				}
				if current == nil || current.profile != profile || current.generation != generation {
					return state.ErrStale
				}
				return nil
			case ConnectionFailed:
				// Cleanup and the worker's deadline notification can finish in
				// either order. Check the caller's original durable receipt
				// before returning a transient result from this generation.
				if !t.restore && v.CleanupFailure == nil && recoveryFailure(v.Failure) {
					if t.budget == nil {
						if err := w.prepareBudget(t); err != nil {
							return err
						}
					} else if err := t.budget.Check(); err != nil {
						return err
					}
				}
				// Retryable failure is provisional until the same owner has
				// finished cleanup. The run loop keeps the original budget.
				if !recoveryFailure(v.Failure) || !v.CleanupPending || v.CleanupFailure != nil {
					return v.Failure
				}
			}
		} else if v.Profile != "" && (v.Profile != profile || v.Generation > generation) {
			return state.ErrStale
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

// Keep the operation that failed when the backend has no public error class.
func atConnectionStage(err error, stage connectivity.FailureKind) error {
	if err != nil && connectionOperationError(err) == ErrConnectionOperation {
		return stage
	}
	return err
}

func connectionOperationError(err error) error {
	var kind connectivity.FailureKind
	if errors.As(err, &kind) && kind != connectivity.FailureUnknown {
		return kind
	}
	switch {
	case errors.Is(err, control.ErrBootstrapState), errors.Is(err, connectivity.ErrProtocol),
		errors.Is(err, connectivity.ErrMap), errors.Is(err, connectivity.ErrStale),
		errors.Is(err, connectivity.ErrConfig), errors.Is(err, connectivity.ErrCredentialInvalid):
		return nativeConnectionFailure(err, connectivity.FailureUnknown)
	case errors.Is(err, connectivity.ErrUnavailable), errors.Is(err, connectivity.ErrEndpointUncertain):
		return connectivity.FailureControl
	case errors.Is(err, connectivity.ErrRevoked):
		return connectivity.FailureRevoked
	case errors.Is(err, connectivity.ErrExpired):
		return nativeConnectionFailure(err, connectivity.FailureUnknown)
	case errors.Is(err, connectivity.ErrDenied):
		return connectivity.FailureAccess
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, state.ErrCapacity):
		return connectivity.FailureStateCapacity
	case errors.Is(err, state.ErrMissing), errors.Is(err, state.ErrCorrupt):
		return connectivity.FailureStateUnavailable
	case errors.Is(err, state.ErrUncertain):
		return connectivity.FailureStateWrite
	case errors.Is(err, state.ErrStale):
		return state.ErrStale
	case errors.Is(err, connectivity.ErrClock):
		return connectivity.ErrClock
	case errors.Is(err, connectivity.ErrTrust):
		return connectivity.FailureTrust
	default:
		return ErrConnectionOperation
	}
}

func (w *ConnectionWorker) setTarget(t *connectionTarget) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.observer = nil
	if t == nil {
		w.view = ConnectionObservation{}
	} else {
		w.attempt = t.attempt
		phase := ConnectionConnecting
		if t.intent == state.IntentDisconnected {
			phase = ConnectionDisconnecting
		}
		w.view = ConnectionObservation{Profile: t.profile, Generation: t.generation, Intent: t.intent, Phase: phase, CleanupPending: true}
	}
	w.announceLocked()
}

func (w *ConnectionWorker) result(r connectionResult) {
	w.logDeadline(&r.job.target, r.budgetErr)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.view.Profile != r.job.target.profile || w.view.Generation != r.job.target.generation {
		return
	}
	if r.observer != nil {
		w.observer = r.observer
	}
	if r.primaryErr != nil {
		w.view.Phase = ConnectionFailed
		w.view.Failure = connectionOperationError(r.primaryErr)
	} else if r.err != nil && (w.view.Phase != ConnectionFailed || errors.Is(r.err, connectivity.FailureLogin)) {
		w.view.Phase = ConnectionFailed
		w.view.Failure = connectionOperationError(r.err)
	} else if w.view.Phase != ConnectionFailed {
		if r.ready {
			w.view.Phase = ConnectionConnected
		} else if r.finished {
			w.view.Phase = ConnectionDisconnected
		}
	}
	if r.finished {
		w.view.CleanupPending = r.err != nil
		w.view.CleanupFailure = nil
		if r.err != nil {
			w.view.CleanupFailure = connectionOperationError(r.err)
		}
	}
	if r.budgetErr != nil {
		w.setBudgetFailureLocked(&r.job.target, r.budgetErr)
	}
	w.announceLocked()
}

func (w *ConnectionWorker) budgetFailure(t *connectionTarget, err error) {
	w.logDeadline(t, err)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.setBudgetFailureLocked(t, err) {
		w.announceLocked()
	}
}

func (w *ConnectionWorker) logDeadline(t *connectionTarget, err error) {
	if w.config.Logger != nil && t.intent == state.IntentConnected && errors.Is(err, context.DeadlineExceeded) {
		w.config.Logger.Warn("client.connection.deadline", "component", "connection", "generation", t.generation, "attempt", t.attempt)
	}
}

func (w *ConnectionWorker) setBudgetFailureLocked(t *connectionTarget, err error) bool {
	if w.view.Profile != t.profile || w.view.Generation != t.generation ||
		(w.view.Phase == ConnectionFailed && !reconnectAfterFailure(w.view.Failure)) {
		return false
	}
	w.view.Phase, w.view.Failure = ConnectionFailed, connectionOperationError(err)
	return true
}

func (w *ConnectionWorker) markRetryScheduled() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.view.RetryScheduled = true
	w.announceLocked()
}

var errRetryCleanup = fmt.Errorf("cleanup transaction timed out before deletion: %w", connectivity.FailureCleanup)

func (w *ConnectionWorker) runJob(job *connectionJob, results chan<- connectionResult) {
	t := job.target
	opBase, cancelOperation := context.WithDeadline(job.lifetime, t.deadline)
	op := connectivity.WithOperationBudget(opBase, t.budget)
	defer cancelOperation()
	if job.previous != nil {
		err := connectivity.CheckOperation(op)
		if err == nil {
			err = atConnectionStage(job.previous.Disconnect(op), connectivity.FailureCleanup)
		}
		if err == nil {
			err = connectivity.CheckOperation(op)
		}
		if err != nil {
			job.cancel()
			results <- connectionResult{job: job, finished: true, err: err, retained: job.previous}
			return
		}
	}
	session, err := w.factory(job.lifetime, t.profile, t.generation)
	if err == nil && session == nil {
		err = connectivity.FailureSessionCreate
	}
	err = atConnectionStage(err, connectivity.FailureSessionCreate)
	if observer, ok := session.(connectivity.LocalObservationSource); ok {
		results <- connectionResult{job: job, observer: observer}
	}
	if err == nil && t.intent == state.IntentConnected {
		err = connectivity.CheckOperation(op)
		if err == nil {
			finish := performance.Begin(op, t.profile, performance.Connect)
			err = atConnectionStage(session.Connect(op, t.restore), connectivity.FailureSessionConnect)
			finish()
		}
		if err == nil {
			err = connectivity.CheckOperation(op)
		}
		if err == nil {
			results <- connectionResult{job: job, ready: true}
			cancelOperation()
			err = atConnectionStage(session.Serve(job.lifetime), connectivity.FailureSessionServe)
			if err == nil {
				err = connectivity.FailureSessionServe
			}
		}
	}
	if t.intent == state.IntentDisconnected && err == nil {
		err = connectivity.CheckOperation(op)
		if err == nil {
			err = atConnectionStage(session.Disconnect(op), connectivity.FailureCleanup)
		}
		if err == nil {
			err = connectivity.CheckOperation(op)
		}
		job.cancel()
		var retained ConnectionSession
		if err != nil {
			retained = session
		}
		results <- connectionResult{job: job, finished: true, err: err, retained: retained}
		return
	}
	// Cancellation revokes packet authority before potentially slow cleanup.
	job.cancel()
	if w.config.Logger != nil && err != nil && !errors.Is(err, context.Canceled) {
		failure := localapi.ObservedConnectionFailure(connectionOperationError(err))
		w.config.Logger.Warn("client.connection.attempt_failed", "component", "connection", "generation", t.generation, "attempt", t.attempt, "reason_key", failure.ReasonKey)
	}
	results <- connectionResult{job: job, err: err}
	var primaryErr error
	if session != nil {
		cleanupErr := atConnectionStage(w.disconnectFailedSession(job.daemon, session), connectivity.FailureCleanup)
		if cleanupErr != nil {
			// A recovery can reset the observation while this owner cleans up.
			// Carry its failure with the cleanup result unless it was just canceled.
			if !errors.Is(err, context.Canceled) {
				primaryErr = err
			}
			err = cleanupErr
		} else {
			err = nil
		}
	}
	var retained ConnectionSession
	if err != nil {
		retained = session
	}
	results <- connectionResult{job: job, finished: true, err: err, primaryErr: primaryErr, retained: retained}
}

func (w *ConnectionWorker) disconnectFailedSession(daemon context.Context, session ConnectionSession) error {
	cleanup, cancel := w.cleanupContext(daemon)
	err := session.Disconnect(cleanup)
	if err == nil {
		err = cleanup.Err()
	}
	cancel()
	if !errors.Is(err, errRetryCleanup) || daemon.Err() != nil {
		return err
	}

	retry, stop := context.WithTimeout(daemon, w.config.CleanupTimeout)
	defer stop()
	if err := session.Disconnect(retry); err != nil {
		return err
	}
	return retry.Err()
}

func (w *ConnectionWorker) cleanupContext(daemon context.Context) (context.Context, context.CancelFunc) {
	var shutdown *workerShutdown
	if errors.As(context.Cause(daemon), &shutdown) {
		return context.WithDeadline(context.Background(), shutdown.deadline)
	}
	ctx, cancel := context.WithTimeout(context.Background(), w.config.CleanupTimeout)
	// Shutdown can start while cleanup is waiting for a WFP transaction.
	stop := context.AfterFunc(daemon, func() {
		var stopping *workerShutdown
		if errors.As(context.Cause(daemon), &stopping) {
			timer := time.NewTimer(time.Until(stopping.deadline))
			defer timer.Stop()
			select {
			case <-timer.C:
				cancel()
			case <-ctx.Done():
			}
		}
	})
	return ctx, func() { stop(); cancel() }
}

func (w *ConnectionWorker) Run(ctx context.Context) (runErr error) {
	w.mu.Lock()
	if w.used {
		w.mu.Unlock()
		return ErrConnectionWorker
	}
	if err := ctx.Err(); err != nil {
		w.mu.Unlock()
		return err
	}
	w.used, w.running = true, true
	w.announceLocked()
	w.mu.Unlock()
	poll := time.NewTicker(w.config.PollInterval)
	defer poll.Stop()
	var directStops chan struct{}
	if w.config.DeliverDirectStops != nil {
		directStops = make(chan struct{}, 1)
		delivery, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); w.deliverDirectStops(delivery, directStops) }()
		defer func() { cancel(); <-done }()
	}
	results := make(chan connectionResult, 3)
	var current *connectionJob
	var desired, pending *connectionTarget
	var maintenance *sessionMaintenance
	var deadlineTimer *time.Timer
	operationOpen := false
	var retryAt time.Time
	var backoffBase time.Duration
	beginRecovery := func() {
		retryAt = time.Time{}
		next := *desired
		next.attempt++
		next.restore = true
		desired, pending = &next, &next
		w.setTarget(desired)
		if deadlineTimer != nil {
			deadlineTimer.Stop()
		}
		operationOpen = true
		if err := w.prepareBudget(desired); err != nil {
			pending, operationOpen = nil, false
			w.result(connectionResult{job: &connectionJob{target: *desired}, err: err})
		} else {
			deadlineTimer = time.NewTimer(time.Until(desired.deadline))
		}
		if current != nil {
			current.cancel()
		}
	}
	defer func() {
		if deadlineTimer != nil {
			deadlineTimer.Stop()
		}
	}()
	// On shutdown no new owner is admitted. A misbehaving native operation cannot
	// make daemon shutdown unbounded or cause a second concurrent owner.
	defer func() {
		cleanup, cancel := w.cleanupContext(ctx)
		defer cancel()
		if maintenance != nil {
			maintenance.cancel()
			defer func() {
				if maintenance.stop(cleanup) != nil {
					runErr = errors.Join(runErr, ErrLifecycle)
				}
			}()
		}
		w.mu.Lock()
		w.running = false
		if w.view.Profile != "" && w.view.Phase != ConnectionFailed {
			w.view.Phase = ConnectionFailed
			w.view.Failure = connectionOperationError(runErr)
		}
		w.announceLocked()
		w.mu.Unlock()
		if current == nil {
			if w.retired != nil {
				done := make(chan error, 1)
				go func() { done <- w.retired.Disconnect(cleanup) }()
				select {
				case err := <-done:
					if err == nil {
						err = cleanup.Err()
					}
					if err != nil {
						runErr = errors.Join(runErr, ErrLifecycle)
					} else {
						w.retired = nil
						w.mu.Lock()
						w.view.CleanupPending = false
						w.announceLocked()
						w.mu.Unlock()
					}
				case <-cleanup.Done():
					runErr = errors.Join(runErr, ErrLifecycle)
				}
			}
			return
		}
		current.cancel()
		for {
			select {
			case r := <-results:
				w.result(r)
				if r.job == current && r.finished {
					w.retired = r.retained
					if r.err != nil {
						runErr = errors.Join(runErr, ErrLifecycle)
					}
					return
				}
			case <-cleanup.Done():
				runErr = errors.Join(runErr, ErrLifecycle)
				return
			}
		}
	}()
	load := true
	var readFailures int
	for {
		if operationOpen && desired != nil {
			if err := desired.budget.Check(); err != nil {
				if current != nil {
					current.cancel()
				}
				pending = nil
				operationOpen = false
				if deadlineTimer != nil {
					deadlineTimer.Stop()
				}
				w.budgetFailure(desired, err)
				if current == nil && w.retired == nil {
					w.result(connectionResult{job: &connectionJob{target: *desired}, finished: true})
				}
			}
		}
		retryDue := !retryAt.IsZero() && !time.Now().Before(retryAt)
		if load || retryDue {
			readCtx, cancel := context.WithCancel(ctx)
			if operationOpen && desired != nil {
				cancel()
				readCtx, cancel = context.WithDeadline(ctx, desired.deadline)
			}
			t, err := w.target(readCtx)
			cancel()
			if t != nil && t.directStopPending {
				select {
				case directStops <- struct{}{}:
				default:
				}
			}
			if err != nil {
				if ctx.Err() == nil && state.TemporaryAccess(err) && (!operationOpen || desired != nil && time.Now().Before(desired.deadline)) {
					// A bounded background read can time out under local contention.
					// Keep the existing owner; its signed lease still bounds authority.
					// The next poll rechecks durable intent, including Disconnect.
					readFailures++
					if w.config.Logger != nil {
						w.config.Logger.WarnContext(ctx, "client.state.scan", "component", "connection", "operation", "poll_intent", "outcome", "retry", "reason", state.AccessReason(err), "attempt", readFailures, "operation_open", operationOpen, "retry_ms", w.config.PollInterval.Milliseconds())
					}
					load = false
					if retryDue {
						retryAt = time.Now().Add(w.config.PollInterval)
					}
					continue
				}
				if operationOpen && desired != nil && ctx.Err() == nil && state.TemporaryAccess(err) && !time.Now().Before(desired.deadline) {
					if current != nil {
						current.cancel()
					}
					pending = nil
					operationOpen = false
					load = false
					w.budgetFailure(desired, context.DeadlineExceeded)
					if current == nil && w.retired == nil {
						w.result(connectionResult{job: &connectionJob{target: *desired}, finished: true})
					}
					continue
				}
				if current != nil {
					current.cancel()
				}
				return connectionOperationError(err)
			}
			if readFailures > 0 && w.config.Logger != nil {
				w.config.Logger.InfoContext(ctx, "client.state.scan", "component", "connection", "operation", "poll_intent", "outcome", "success", "reason", "recovered", "attempt", readFailures+1)
			}
			readFailures = 0
			if t == nil && desired != nil || t != nil && (desired == nil || !sameConnectionTarget(*t, *desired)) {
				if maintenance != nil {
					maintenance.cancel()
				}
				desired, pending = t, t
				if desired != nil && desired.intent == state.IntentConnected {
					maintenance = w.startSessionMaintenance(ctx, *desired, maintenance)
				}
				retryAt, backoffBase = time.Time{}, 0
				w.setTarget(t)
				if deadlineTimer != nil {
					deadlineTimer.Stop()
					deadlineTimer = nil
				}
				operationOpen = t != nil
				if t != nil {
					if err := w.prepareBudget(t); err != nil {
						pending = nil
						operationOpen = false
						w.result(connectionResult{job: &connectionJob{target: *t}, err: err})
					} else {
						deadlineTimer = time.NewTimer(time.Until(t.deadline))
					}
				}
				if current != nil {
					current.cancel()
				}
			} else if t != nil && current == nil && !operationOpen && w.retired == nil && t.intent == state.IntentConnected {
				view := w.Observe()
				loginResumed := errors.Is(view.Failure, connectivity.FailureLogin) && t.loginRequest != "" && t.loginRequest != desired.loginRequest
				if retryDue && reconnectAfterFailure(view.Failure) || loginResumed {
					if loginResumed {
						backoffBase = 0
					}
					desired.loginRequest = t.loginRequest
					beginRecovery()
				}
			}
			load = false
		}
		if desired != nil && desired.intent == state.IntentConnected && current == nil && pending == nil &&
			!operationOpen && w.retired == nil && retryAt.IsZero() {
			view := w.Observe()
			if view.Phase == ConnectionFailed && reconnectAfterFailure(view.Failure) && !view.CleanupPending {
				var delay time.Duration
				backoffBase, delay = reconnectBackoff(backoffBase)
				retryAt = time.Now().Add(delay)
				w.markRetryScheduled()
				if w.config.Logger != nil {
					w.config.Logger.InfoContext(ctx, "client.connection.retry_scheduled", "generation", desired.generation, "retry_ms", delay.Milliseconds(), "code", operationFailureCode(view.Failure))
				}
			}
		}
		if current == nil && pending != nil && readFailures == 0 {
			t := *pending
			pending = nil
			lifetime, cancel := context.WithCancel(ctx)
			current = &connectionJob{target: t, daemon: ctx, lifetime: lifetime, cancel: cancel, previous: w.retired}
			w.retired = nil
			if w.config.Logger != nil && t.intent == state.IntentConnected {
				w.config.Logger.Info("client.connection.attempt_started", "component", "connection", "generation", t.generation, "attempt", t.attempt, "restore", t.restore)
			}
			go w.runJob(current, results)
		}
		var timeout <-chan time.Time
		if deadlineTimer != nil {
			timeout = deadlineTimer.C
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.wake:
			load = true
		case hint := <-w.recovery:
			// Read current intent first; a committed Disconnect always wins.
			latest, err := w.target(ctx)
			view := w.Observe()
			if err == nil && latest != nil && desired != nil && retryAt.IsZero() &&
				(view.Phase == ConnectionConnected || view.Phase == ConnectionFailed && reconnectAfterFailure(view.Failure)) &&
				latest.intent == state.IntentConnected && sameConnectionTarget(*latest, hint) &&
				sameConnectionTarget(*latest, *desired) && hint.attempt == desired.attempt && !operationOpen {
				if hint.underlayChanged && current != nil && view.Phase == ConnectionConnected {
					w.mu.Lock()
					driver, ok := w.observer.(interface{ requestRedial() bool })
					w.mu.Unlock()
					if ok && driver.requestRedial() {
						if w.config.Logger != nil {
							w.config.Logger.InfoContext(ctx, "client.connection.recovery", "generation", hint.generation, "outcome", "redial")
						}
						continue
					}
				}
				if w.config.Logger != nil {
					w.config.Logger.InfoContext(ctx, "client.connection.recovery", "generation", hint.generation, "outcome", "restart")
				}
				beginRecovery()
			} else if err != nil {
				diagnostics.Report(ctx, "connection.recovery.read_intent", err)
			} else if w.config.Logger != nil {
				w.config.Logger.InfoContext(ctx, "client.connection.recovery", "generation", hint.generation, "attempt", hint.attempt, "outcome", "ignored", "operation_open", operationOpen, "retry_scheduled", !retryAt.IsZero())
			}
			load = true
		case <-poll.C:
			load = true
		case <-timeout:
			if current != nil {
				current.cancel()
			}
			pending = nil
			operationOpen = false
			deadlineTimer = nil
			w.budgetFailure(desired, context.DeadlineExceeded)
			if current == nil && w.retired == nil {
				w.result(connectionResult{job: &connectionJob{target: *desired}, finished: true})
			}
		case r := <-results:
			if current != r.job {
				continue
			}
			latestTarget := desired != nil && sameConnectionTarget(*desired, current.target)
			latestAttempt := latestTarget && desired.attempt == current.target.attempt
			if r.ready && latestAttempt {
				if err := current.target.budget.Check(); err != nil {
					r.ready = false
					r.err = err
					current.cancel()
				} else if current.lifetime.Err() != nil {
					r.ready = false
					r.err = current.lifetime.Err()
				} else {
					check, cancel := context.WithDeadline(ctx, current.target.deadline)
					latest, err := w.target(check)
					cancel()
					if err != nil || latest == nil || !sameConnectionTarget(*latest, current.target) {
						r.ready = false
						if err != nil {
							r.err = err
						} else {
							r.err = state.ErrStale
						}
						current.cancel()
						load = true
					} else if err := current.target.budget.Complete(); err != nil {
						r.ready = false
						r.err = err
						current.cancel()
					} else {
						operationOpen, backoffBase = false, 0
						if deadlineTimer != nil {
							deadlineTimer.Stop()
							deadlineTimer = nil
						}
					}
				}
			}
			if latestAttempt {
				// Publish the original deadline and completed cleanup together.
				// A waiter may return as soon as CleanupPending becomes false.
				if r.finished && r.retained == nil && operationOpen {
					r.budgetErr = desired.budget.Check()
				}
				w.result(r)
				if w.config.Logger != nil && r.ready {
					w.config.Logger.InfoContext(ctx, "client.connection.ready", "generation", current.target.generation, "attempt", current.target.attempt, "restore", current.target.restore)
				}
			}
			if r.finished {
				w.retired = r.retained
				current.cancel()
				// A failed cleanup retains its sole owner; never hide it behind a
				// fresh attempt or start another native owner concurrently.
				if r.retained != nil && latestTarget {
					pending, operationOpen = nil, false
					if deadlineTimer != nil {
						deadlineTimer.Stop()
						deadlineTimer = nil
					}
					if !latestAttempt {
						w.result(connectionResult{job: &connectionJob{target: *desired}, finished: true, err: r.err, primaryErr: r.primaryErr})
					}
				}
				if latestAttempt && operationOpen {
					if deadlineTimer != nil {
						deadlineTimer.Stop()
						deadlineTimer = nil
					}
					operationOpen = false
				}
				current = nil
				load = true
			}
		}
	}
}

// stopForAccountSwitch drains the old tunnel before its resource journal can be removed.
func (w *ConnectionWorker) stopForAccountSwitch(ctx context.Context, id string, revision uint64) error {
	var generation uint64
	err := w.store.Update(ctx, revision, func(s *state.State) error {
		p := s.Profiles[id]
		c := p.Connection
		if c == nil || id != s.ActiveProfileID {
			return state.ErrStale
		}
		if c.Intent != state.IntentDisconnected || w.Retryable(id, c.Generation) {
			sample, err := w.config.Clock.Sample()
			if err != nil || sample.Epoch != w.config.RuntimeID {
				return connectivity.ErrClock
			}
			_, err = c.BeginRequestedAttempt(state.IntentDisconnected, sample.Wall, state.ConnectionRequest{InstanceID: w.config.RuntimeID, Revision: revision, ClockEpoch: sample.Epoch, Uptime: sample.Uptime, UpperUptime: sample.UpperUptime})
			if err != nil {
				return err
			}
		}
		generation = c.Generation
		return nil
	})
	if err != nil {
		return err
	}
	return w.Reconcile(ctx, id, generation, true)
}
