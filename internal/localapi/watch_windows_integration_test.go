//go:build windows && integration

package localapi

import (
	"context"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/localipc"
	ms "github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
)

type watchProtector struct {
	*state.DPAPI
	opens int
}

func (p *watchProtector) Open(data []byte) ([]byte, error) {
	p.opens++
	return p.DPAPI.Open(data)
}

func TestWindowsWatchReusesOnlyDurableFields(t *testing.T) {
	if testing.Short() {
		t.Skip("isolated Windows DPAPI fixture")
	}
	ctx := t.Context()
	c, _, runner, now, caller := connectionFixture(t)
	saved, err := c.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, backend, _ := nativeStore(t)
	d, err := state.NewDPAPI(installationID)
	if err != nil {
		t.Fatal(err)
	}
	counter := &watchProtector{DPAPI: d}
	c.store, err = state.New(backend.Backend, counter, installationID, 1<<20, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	runner.store = c.store
	if err = c.store.Update(ctx, 1, func(s *state.State) error {
		p := saved.Profiles[saved.ActiveProfileID]
		p.Secrets.Access = "fixture-access"
		p.Secrets.SessionExpiresAt = now.Add(time.Minute)
		saved.Profiles[saved.ActiveProfileID] = p
		saved.Revision = s.Revision
		*s = saved
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.connect(ctx, caller, &clientv0.ConnectRequest{Mutation: connectionMutation(2), Async: true}); err != nil {
		t.Fatal(err)
	}
	view := connectivity.Observation{Profile: saved.ActiveProfileID, Generation: 1, Intent: state.IntentConnected, Phase: connectivity.PhaseConnecting}
	c.config.ConnectionObservations = observationFunction(func() connectivity.Observation { return view })
	var cache watchCache
	sample := func(p localipc.Principal) *clientv0.Status {
		t.Helper()
		v, _, err := c.watchSnapshot(ctx, p, nil, &cache)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	counter.opens = 0
	first := sample(caller)
	view.Phase = connectivity.PhaseConnected
	*now = now.Add(time.Second)
	next := sample(caller)
	if counter.opens != 1 || first.ConnectionPhase != clientv0.ConnectionPhase_CONNECTION_PHASE_CONNECTING || next.ConnectionPhase != clientv0.ConnectionPhase_CONNECTION_PHASE_CONNECTED || !first.Metadata.GeneratedAt.AsTime().Before(next.Metadata.GeneratedAt.AsTime()) {
		t.Fatal("volatile observation frozen or extra decrypt", counter.opens)
	}
	*now = now.Add(time.Minute)
	if sample(caller).GetSession().GetState() != clientv0.SessionState_SESSION_STATE_EXPIRED {
		t.Fatal("expiry hidden")
	}
	*now = now.Add(-time.Minute)
	if sample(caller).GetSession().GetState() != clientv0.SessionState_SESSION_STATE_ACTIVE {
		t.Fatal("clock rollback hidden")
	}
	if sample(localipc.Principal{SID: "S-1-5-21-99"}).ActiveProfileId != "" {
		t.Fatal("caller filter bypassed")
	}
	if sample(caller).ActiveProfileId == "" {
		t.Fatal("owner state lost")
	}
	if err = c.store.Update(ctx, 3, func(*state.State) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if sample(caller).Metadata.Revision != 4 {
		t.Fatal("stale revision")
	}

	t.Run("owner lists", func(t *testing.T) {
		c.config.Managed = &ManagedBackend{Scope: clientv0.DevicePolicyScope_DEVICE_POLICY_SCOPE_WINDOWS_MACHINE, WithSession: func(_ context.Context, _ string, visit func(map[ms.Key]ms.AccountValue, func(ms.Values, *ms.Assignment) error) error) error {
			return visit(nil, nil)
		}}
		before := counter.opens
		for range 30 {
			peersCtx := state.WithListRead(ctx)
			if owner, err := c.store.Owner(peersCtx); err != nil || owner != caller.SID {
				t.Fatal("owner check", err)
			}
			peers, err := c.listPeers(peersCtx, caller, &clientv0.ListPeersRequest{})
			if err != nil || peers.Page.Metadata.Revision != 4 || counter.opens != before+1 {
				t.Fatal("duplicate peer read", counter.opens-before, err)
			}
			if _, err = c.listPeers(peersCtx, localipc.Principal{SID: "S-1-5-21-99"}, &clientv0.ListPeersRequest{}); err == nil {
				t.Fatal("caller filter bypassed")
			}
			settingsCtx := state.WithListRead(ctx)
			if _, err = c.store.Owner(settingsCtx); err != nil {
				t.Fatal(err)
			}
			settings, err := c.listSettings(settingsCtx, caller, &clientv0.ListManagedSettingsRequest{})
			if err != nil || settings.Metadata.Revision != 4 || counter.opens != before+1 {
				t.Fatal("duplicate settings read", counter.opens-before, err)
			}
		}
		if _, err := c.store.Owner(ctx); err != nil || counter.opens != before+2 {
			t.Fatal("unmarked request reused list owner", err)
		}
		call := state.WithListRead(ctx)
		if _, err := c.store.Owner(call); err != nil {
			t.Fatal(err)
		}
		if err := c.store.Update(ctx, 4, func(*state.State) error { return nil }); err != nil {
			t.Fatal(err)
		}
		settings, err := c.listSettings(call, caller, &clientv0.ListManagedSettingsRequest{})
		if err != nil || settings.Metadata.Revision != 5 {
			t.Fatal("replacement after authorization ignored", err)
		}
	})
}
