package main

import (
	"context"
	"runtime"
	"time"

	v "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/state"
	"github.com/google/uuid"
)

type androidIntent struct {
	profile    string
	generation uint64
}

type androidIntentQueue chan androidIntent

func (androidIntentQueue) Retryable(string, uint64) bool { return false }

func (q androidIntentQueue) Reconcile(ctx context.Context, profile string, generation uint64, wait bool) error {
	if wait {
		return connectivity.ErrConfig
	}
	select {
	case q <- androidIntent{profile, generation}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func requestAndroidIntent(ctx context.Context, store *state.Store, bootstrap *control.Bootstrap, worker *control.LoginWorker,
	digest [32]byte, revision uint64, profile state.Profile) (*connectivity.LinuxClock, error) {
	runtimeID := uuid.NewString()
	clock, err := connectivity.NewLinuxClock(runtimeID)
	if err != nil {
		return nil, err
	}
	queue := make(androidIntentQueue, 1)
	controller, err := localapi.New(store, worker, localapi.Config{
		Connections: queue, ConnectionClock: clock, WatchInterval: 100 * time.Millisecond,
		Announcements: bootstrap, RuntimeID: runtimeID, DefaultControlOrigin: "https://api.endlessnet.ru",
		DefaultProfileDisplayName: "EndlessNet", ContractDigest: digest,
		Build:                &v.BuildIdentity{Version: version, Commit: commit, Platform: v.Platform_PLATFORM_ANDROID, Architecture: runtime.GOARCH},
		MaxRegistrationBytes: 65536, MaxDisplayNameBytes: 128, MaxHostnameBytes: 128, Now: time.Now,
	})
	if err != nil {
		return nil, err
	}
	_, err = controller.Connect(ctx, &v.ConnectRequest{
		Mutation: &v.MutationContext{ExpectedInstanceId: runtimeID, ExpectedRevision: revision},
		Profile:  &v.ProfileRef{ProfileId: profile.ID}, Async: true,
	})
	if err != nil {
		return nil, err
	}
	select {
	case accepted := <-queue:
		if accepted.profile != profile.ID || accepted.generation == 0 {
			return nil, state.ErrStale
		}
		return clock, nil
	default:
		return nil, state.ErrStale
	}
}
