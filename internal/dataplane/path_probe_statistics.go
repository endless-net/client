package dataplane

import (
	"context"
	"errors"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Actor-owned, constant-space window. Selection epoch also fences a switch away
// and back between two publications; cipher/endpoint changes fence in-place
// replacements. No candidate identity or private material leaves this window.
type probeWindowKey struct {
	kind      peerRouteKind
	epoch     uint64
	direct    *assignedCipher
	relay     *relayCipher
	endpoint  string
	profile   string
	revision  uint64
	relayLoss uint64
}

type pathProbeWindow struct {
	key                 probeWindowKey
	started, measured   connectivity.ClockSample
	completed, timedOut uint64
}

func (w *pathProbeWindow) selectPath(key probeWindowKey, at connectivity.ClockSample) {
	if key.kind == peerRouteNone {
		*w = pathProbeWindow{}
	} else if w.key != key || w.started.Epoch != at.Epoch {
		*w = pathProbeWindow{key: key, started: at}
	}
}

func (w *pathProbeWindow) record(at connectivity.ClockSample, err error, queued bool) {
	if w.key.kind == peerRouteNone || (err != nil && (!queued || !errors.Is(err, context.DeadlineExceeded))) {
		return
	}
	if w.completed == ^uint64(0) {
		w.completed, w.timedOut, w.started = 0, 0, at
	}
	w.completed++
	if err != nil {
		w.timedOut++
	}
	w.measured = at
}

func (w *pathProbeWindow) snapshot() *clientv0.PathProbeStatistics {
	if w.completed == 0 {
		return nil
	}
	return &clientv0.PathProbeStatistics{Completed: w.completed, TimedOut: w.timedOut,
		StartedAt: timestamppb.New(w.started.Wall), MeasuredAt: timestamppb.New(w.measured.Wall)}
}

func (p *supervisedRelay) selectProbeWindow(kind peerRouteKind, at connectivity.ClockSample) bool {
	if p.route == nil || kind == peerRouteNone || p.route.Current() != kind {
		p.probeWindow.selectPath(probeWindowKey{}, at)
		return false
	}
	p.route.mu.Lock()
	key := probeWindowKey{kind: p.route.kind, epoch: p.route.selectionEpoch, direct: p.route.direct, relay: p.route.relay}
	p.route.mu.Unlock()
	if key.kind != kind {
		return false
	}
	if kind == peerRouteDirect {
		key.relay = nil
		if key.direct == nil {
			return false
		}
		key.direct.bind.mu.Lock()
		a := key.direct.bind.assignment
		key.endpoint, key.profile, key.revision = a.peerEndpoint, a.offer.Profile.ID, a.offer.Profile.Revision
		key.direct.bind.mu.Unlock()
	} else {
		key.direct = nil
		if key.relay == nil {
			return false
		}
		key.relayLoss = key.relay.lossGeneration.Load()
	}
	p.probeWindow.selectPath(key, at)
	return true
}

func (p *supervisedRelay) recordProbe(kind peerRouteKind, at connectivity.ClockSample, err error, queued bool) {
	// An unselected spare channel must not clear the selected channel's window.
	if p.route == nil || p.route.Current() != kind {
		return
	}
	if p.selectProbeWindow(kind, at) {
		p.probeWindow.record(at, err, queued)
	}
}
