//go:build windows || linux

package app

import (
	"context"
	"crypto/mldsa"
	"crypto/sha256"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/remotechannel"
	"github.com/endless-net/client/internal/state"
)

type remoteTargetKey struct {
	profile, origin, account, network, node string
	generation                              uint64
	local                                   netip.Addr
	identity                                [32]byte
}

func targetKey(p state.Profile, v connectivity.Observation, now time.Time) (remoteTargetKey, bool) {
	c, a := p.Connection, p.Attempt
	local, err := netip.ParseAddr(v.Local.Address)
	if err != nil || !local.Is4() || !local.IsGlobalUnicast() || c == nil || a == nil || a.Phase != enrollment.Registered ||
		a.NodeID == "" || len(p.Keys.IdentityPrivate) != mldsa.PrivateKeySize || c.Intent != state.IntentConnected || v.Profile != p.ID || v.Generation != c.Generation ||
		v.Intent != c.Intent || v.Phase != connectivity.PhaseConnected || !v.Local.Known || !v.Local.Applied || v.Local.ControlUnavailable ||
		!v.Local.Permission.NewFlows || v.Local.Permission.Revoked || v.Local.Permission.ClockUnsafe || (!v.Local.Permission.ExpiresAt.IsZero() && !now.Before(v.Local.Permission.ExpiresAt)) ||
		v.Local.MapRevision == 0 {
		return remoteTargetKey{}, false
	}
	return remoteTargetKey{profile: p.ID, origin: p.ControlOrigin, account: a.AccountID, network: a.NetworkID, node: a.NodeID, generation: c.Generation, local: local, identity: sha256.Sum256(p.Keys.IdentityPrivate)}, true
}

type remoteTargetServer struct {
	assist    remotechannel.Assistance
	store     *state.Store
	routes    *ConnectionWorker
	authority remotechannel.DeviceAuthority
	clock     connectivity.Clock
	interval  time.Duration
	capacity  int
}

type activeRemoteListener struct {
	key      remoteTargetKey
	cancel   context.CancelFunc
	listener net.Listener
	done     chan struct{}
}

func (a *activeRemoteListener) close() {
	if a != nil {
		a.cancel()
		_ = a.listener.Close()
		<-a.done
	}
}

func (s remoteTargetServer) run(ctx context.Context) error {
	var active *activeRemoteListener
	defer func() { active.close() }()
	ticker := time.NewTicker(max(s.interval, time.Second))
	defer ticker.Stop()
	for ctx.Err() == nil {
		view := s.routes.ConnectionSnapshot()
		var key remoteTargetKey
		var eligible bool
		if view.Phase == connectivity.PhaseConnected {
			snapshot, err := s.store.Load(ctx)
			if err == nil {
				key, eligible = targetKey(snapshot.Profiles[snapshot.ActiveProfileID], view, time.Now())
			}
			clearConnectionKeys(snapshot)
		}
		if active != nil {
			select {
			case <-active.done:
				active.close()
				active = nil
			default:
			}
		}
		if active != nil && (!eligible || active.key != key) {
			active.close()
			active = nil
		}
		if eligible && active == nil {
			l, err := remotechannel.ListenCarrier(ctx, key.local)
			if err == nil {
				lifetime, cancel := context.WithCancel(ctx)
				active = &activeRemoteListener{key: key, listener: l, cancel: cancel, done: make(chan struct{})}
				go s.accept(lifetime, active)
			}
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
	return ctx.Err()
}
func (s remoteTargetServer) accept(ctx context.Context, a *activeRemoteListener) {
	defer close(a.done)
	var jobs sync.WaitGroup
	defer jobs.Wait()
	defer a.cancel()
	slots := make(chan struct{}, s.capacity)
	for ctx.Err() == nil {
		conn, err := a.listener.Accept()
		if err != nil {
			return
		}
		select {
		case slots <- struct{}{}:
			jobs.Go(func() { defer func() { <-slots }(); s.serve(ctx, a.key, conn) })
		default:
			_ = conn.Close()
		}
	}
}

func (s remoteTargetServer) serve(ctx context.Context, key remoteTargetKey, conn net.Conn) {
	defer func() { _ = conn.Close() }()
	snapshot, err := s.store.Load(ctx)
	defer clearConnectionKeys(snapshot)
	if err != nil || snapshot.ActiveProfileID != key.profile {
		return
	}
	p := snapshot.Profiles[key.profile]
	current := func() bool {
		v := s.routes.Observe()
		return ctx.Err() == nil && v.Phase == connectivity.PhaseConnected && v.Intent == state.IntentConnected && v.Profile == key.profile && v.Generation == key.generation
	}
	got, eligible := targetKey(p, s.routes.ConnectionSnapshot(), time.Now())
	if eligible && got == key && current() {
		_ = remotechannel.ServeTarget(ctx, conn, p, s.routes, s.clock, current, s.authority, s.assist)
	}
}
