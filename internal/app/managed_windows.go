package app

import (
	"context"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/localapi"
	ms "github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sys/windows"
)

type windowsManagedSettings struct {
	mu      sync.Mutex
	session *dataplane.WindowsSession
}

func windowsManagedTarget() bool {
	const workstation = 1 // VER_NT_WORKSTATION
	version := windows.RtlGetVersion()
	return runtime.GOARCH == "amd64" && version.MajorVersion == 10 && version.BuildNumber == 26200 && version.ProductType == workstation
}

func (w *windowsManagedSettings) bind(s *dataplane.WindowsSession) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.session = s
}
func (w *windowsManagedSettings) backend() *localapi.ManagedBackend {
	return &localapi.ManagedBackend{Scope: api.DevicePolicyScope_DEVICE_POLICY_SCOPE_WINDOWS_MACHINE, Read: ms.ReadMachine,
		WithSession: func(ctx context.Context, profile string, visit func(map[ms.Key]ms.AccountValue, func(ms.Values, *ms.Assignment) error) error) error {
			w.mu.Lock()
			defer w.mu.Unlock()
			if w.session == nil {
				return visit(nil, func(ms.Values, *ms.Assignment) error { return nil })
			}
			return w.session.WithManagedSettings(ctx, profile, visit)
		}}
}

func runWithMachinePolicy(ctx context.Context, controller *localapi.Controller, run func(context.Context) error, logger *slog.Logger, retry time.Duration) error {
	if err := state.RetryScan(ctx, logger, "machine_policy.initial", retry, controller.RefreshMachine); err != nil {
		return err
	}
	refresh := func(ctx context.Context) {
		steps := diagnostics.Start(ctx, "machine_policy", "refresh")
		steps.End(controller.RefreshMachine(ctx))
	}
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return run(ctx) })
	group.Go(func() error {
		for ctx.Err() == nil {
			err := ms.WatchMachine(ctx, refresh)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				// A missing notification subscription must not remove the last policy.
				diagnostics.Report(ctx, "machine_policy.watch", err)
				refresh(ctx)
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(time.Second):
				}
			}
		}
		return ctx.Err()
	})
	return group.Wait()
}
