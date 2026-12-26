//go:build windows

package app

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/bootstrapkey"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/remotechannel"
	"github.com/endless-net/client/internal/windowsservice"
	signing "github.com/endless-net/signing/api/contract"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"google.golang.org/protobuf/proto"
)

// WindowsRuntime owns application composition, never installation/provisioning.
// Release metadata and the exact published contract digest come from packaging.
type WindowsRuntime struct {
	App        *fx.App
	config     Config
	pipe       localipc.PipeConfig
	telemetry  *Telemetry
	state      *ProtectedState
	bootstrap  *control.Bootstrap
	http       *http.Client
	ipc        *IPC
	workers    *Workers
	controller *localapi.Controller
	connection *ConnectionWorker
}

func NewWindows(c Config, build *clientv0.BuildIdentity, digest [32]byte, output io.Writer) (*WindowsRuntime, error) {
	return newWindows(c, build, digest, output, control.EmbeddedBootstrapRoots())
}

func newWindows(c Config, build *clientv0.BuildIdentity, digest [32]byte, output io.Writer, bootstrapRoots map[string]signing.BootstrapRoot) (*WindowsRuntime, error) {
	if c.Validate() != nil || build == nil || output == nil || digest == [32]byte{} || build.Version == "" || build.Commit == "" || build.Platform != clientv0.Platform_PLATFORM_WINDOWS || build.Architecture != runtime.GOARCH {
		return nil, ErrConfig
	}
	if len(bootstrapRoots) == 0 {
		return nil, bootstrapkey.ErrKey
	}
	c.AllowedSIDs = append([]string(nil), c.AllowedSIDs...)
	build = proto.Clone(build).(*clientv0.BuildIdentity)
	var id [16]byte
	var pageKey [32]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, ErrConfig
	}
	if _, err := rand.Read(pageKey[:]); err != nil {
		return nil, ErrConfig
	}
	id[6] = id[6]&15 | 64
	id[8] = id[8]&63 | 128
	instance := fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
	clock, err := connectivity.NewWindowsClock(instance)
	if err != nil {
		return nil, ErrConfig
	}
	r := &WindowsRuntime{config: c, pipe: localipc.PipeConfig{InstanceID: instance, ServerSID: c.ServiceSID, ContractDigest: digest, HandshakeTimeout: c.HandshakeTimeout}}
	r.App = fx.New(fx.NopLogger, fx.StartTimeout(c.StartTimeout), fx.StopTimeout(c.StopTimeout),
		fx.Provide(func(lc fx.Lifecycle) (*Telemetry, error) {
			t, err := NewTelemetry(lc, c.TelemetryConfig, output)
			if err == nil {
				r.telemetry = t
			}
			return t, err
		}),
		fx.WithLogger(func(t *Telemetry) fxevent.Logger { return t.FXLogger() }),
		fx.Invoke(func(lc fx.Lifecycle, shutdown fx.Shutdowner, t *Telemetry) error {
			var err error
			r.state, err = NewProtectedState(lc, t.Signals(), c)
			if err != nil {
				return err
			}
			t.bindJournal(lc, c.StateDirectory)
			if err := t.bindClientMetrics(lc, c.TelemetryConfig, r.state.Store()); err != nil {
				return err
			}
			r.http, err = t.Signals().NewHTTPClient(c)
			if err != nil {
				return err
			}
			lc.Append(t.Signals().hook("control_http", func(ctx context.Context) error { return ctx.Err() }, func(context.Context) error { r.http.CloseIdleConnections(); return nil }))
			bootstrap, err := control.NewVerifiedBootstrap(r.http, int64(c.MaxBootstrapBytes), time.Now, bootstrapRoots, r.state.Store())
			if err != nil {
				return err
			}
			r.bootstrap = bootstrap
			transport, err := connectivity.NewTransport(r.http, c.connectionHTTP())
			if err != nil {
				return err
			}
			lc.Append(t.Signals().hook("control_http", func(ctx context.Context) error { return ctx.Err() }, func(context.Context) error { transport.CloseIdleConnections(); return nil }))
			credentials, err := control.NewCredentials(r.state.Store(), r.http, bootstrap, control.RegistrationConfig{MaxRequestBytes: c.MaxRequestBytes, MaxResponseBytes: c.MaxResponseBytes, Now: time.Now}, control.RegistrationExecutorConfig{MaxCommitRetries: c.MaxCommitRetries, RetryInterval: c.RetryInterval, WriteBudget: c.WriteBudget, Now: time.Now})
			if err != nil {
				return err
			}
			driver := c.connectionDriver(clock, bootstrap)
			var managed *localapi.ManagedBackend
			if windowsManagedTarget() {
				driver.managed = &windowsManagedSettings{}
				driver.Native.ManagedSettings = true
				driver.Verifier.ManagedSettings = true
				managed = driver.managed.backend()
			}
			driver.ClientVersion = build.GetVersion()
			driver.Verifier.OnMetricsConsent = t.Signals().observeMetricsConsent
			driver.Logger = t.Signals().logger
			driver.Native.ReportFailure = t.Signals().windowsNetworkFailure
			driver.Native.ReportSTUNBinding = t.Signals().stunBinding
			factory, err := NewWindowsConnectionFactory(r.state.Store(), transport, driver)
			if err != nil {
				return err
			}
			r.connection, err = NewConnectionWorker(r.state.Store(), factory, ConnectionWorkerConfig{
				DeliverDirectStops: directStopDelivery{r.state.Store(), transport, driver.Verifier, t.Signals().logger}.deliver,
				Clock:              clock, RuntimeID: instance, ReadTimeout: c.WriteBudget, PollInterval: c.PollInterval, CleanupTimeout: windowsCleanupTimeout,
				RefreshSession: credentials.RefreshSession, SessionRetryInterval: driver.RetryInterval, Logger: t.Signals().logger,
			})
			if err != nil {
				return err
			}
			worker, sessionLogin, err := t.enrollmentWorkers(r.state.Store(), r.http, bootstrap,
				control.LoginConfig{MaxPending: c.MaxPending, MaxCommitRetries: c.MaxCommitRetries, RetryInterval: c.RetryInterval, WriteBudget: c.WriteBudget, Now: time.Now},
				control.RegistrationConfig{MaxRequestBytes: c.MaxRequestBytes, MaxResponseBytes: c.MaxResponseBytes, Now: time.Now}, c.ApprovalBase)
			if err != nil {
				return err
			}
			sessionLogin.SetAccountSwitch(r.connection.stopForAccountSwitch, worker.Wake)
			targets, err := control.NewTargets(r.http, bootstrap, control.TargetConfig{MaxCalls: c.MaxQueryCalls, MaxAccounts: c.MaxAccounts, MaxTargets: c.MaxTargets, MaxResponseBytes: c.MaxResponseBytes, UpstreamPageSize: c.UpstreamPageSize, Now: time.Now})
			if err != nil {
				return err
			}
			dashboard, err := control.NewDashboard(r.http, bootstrap, control.TargetConfig{MaxCalls: c.MaxQueryCalls, MaxAccounts: c.MaxAccounts, MaxResponseBytes: c.MaxResponseBytes, UpstreamPageSize: c.UpstreamPageSize, Now: time.Now})
			if err != nil {
				return err
			}
			revocations, err := control.NewRevocations(r.http, bootstrap, control.RevocationConfig{MaxBytes: min(c.MaxRequestBytes, c.MaxResponseBytes), MaxTargets: c.MaxTargets, Now: time.Now})
			if err != nil {
				return err
			}
			fileGrants, err := control.NewFileGrants(r.http, bootstrap, min(c.MaxRequestBytes, c.MaxResponseBytes), time.Now)
			if err != nil {
				return err
			}
			remoteAccess, err := control.NewRemoteAccess(r.http, bootstrap, min(c.MaxRequestBytes, c.MaxResponseBytes), time.Now)
			if err != nil {
				return err
			}
			receipts := newFileReceipts(r.state.Store(), fileGrants, c.RetryInterval)
			sources := fileexchange.NewSources(c.MaxPending, fileexchange.OpenWindowsSource)
			transfers := newFileTransfers(r.state.Store(), fileGrants, r.connection, sources, fileexchange.OpenWindowsDestination, fileexchange.RecoverWindowsDestination, c.RetryInterval, c.MaxQueryCalls, c.MaxPending, receipts.notify)
			transfers.openLoggedInDirectory = fileexchange.RestoreLoggedInDirectory
			r.controller, err = localapi.New(r.state.Store(), worker, localapi.Config{
				RemoteAccess: remoteAccess, RemotePaths: r.connection, RemotePeerDial: remotechannel.DialCarrier,
				FileGrants: fileGrants, BrowseFolder: transfers.browseFolder, StartSharedFile: transfers.startShared, NotifyFileReceipt: receipts.notify, FileSource: sources.Bind, FileDestination: transfers.destinations.Bind, OpenSharedRoot: fileexchange.OpenWindowsSharedRoot, PublishSharedRoot: transfers.publishDirectory, RestoreSharedRoot: transfers.restoreDirectory, FilePeerAvailable: transfers.peerAvailable, NotifyFileSend: transfers.notify, Managed: managed, RecentLogs: t.RecentLogs, LogPageKey: pageKey, LogResponseBytes: c.MaxMessageBytes, Revocations: revocations, Connections: r.connection, SessionLogins: sessionLogin, MaxSessionLogins: c.MaxPending, ConnectionClock: clock, ConnectionObservations: r.connection, SubscribeConnection: r.connection.SubscribeConnection, WatchInterval: c.PollInterval, Targets: targets, Dashboard: dashboard, TargetPageKey: pageKey, Announcements: bootstrap, RuntimeID: instance, DefaultControlOrigin: c.ControlOrigin, DefaultProfileDisplayName: c.ProfileDisplayName, ContractDigest: digest, Build: build, MaxRegistrationBytes: c.MaxRequestBytes, MaxDisplayNameBytes: c.MaxDisplayNameBytes, MaxHostnameBytes: c.MaxHostnameBytes, Now: time.Now,
			})
			if err != nil {
				return err
			}
			r.ipc, err = NewIPC(lc, t.Signals(), r.pipe, c.AllowedSIDs, r.state.Store().Owner, r.controller, c.MaxMessageBytes, c.MaxConnections, c.MaxConcurrentRPCs, c.DrainTimeout)
			if err != nil {
				return err
			}
			r.workers, err = NewWorkers(lc, shutdown, t.Signals(), r.ipc.Run, worker.Run, func(ctx context.Context) error {
				run := func(ctx context.Context) error {
					return r.connection.RunWindows(ctx, c.MaxInventoryRows, c.MaxInterfaces)
				}
				if managed != nil {
					return runWithMachinePolicy(ctx, r.controller, run)
				}
				return run(ctx)
			}, sessionLogin.Run)
			if err == nil {
				r.workers.remoteTarget = (remoteTargetServer{assist: r.controller.OfferAssistance, store: r.state.Store(), routes: r.connection, authority: remoteAccess, clock: clock, interval: c.PollInterval, capacity: c.MaxConnections}).run
				r.workers.fileReceipts = receipts.run
				r.workers.fileTransfers = transfers.Run
			}
			if err == nil && c.RuntimeInstanceFile != "" {
				lc.Append(t.Signals().hook("ipc", func(ctx context.Context) error {
					return publishRuntimeInstance(ctx, c.RuntimeInstanceFile, instance, c.StateLockRetry)
				}, func(context.Context) error {
					return removeRuntimeInstance(c.RuntimeInstanceFile, instance)
				}))
			}
			return err
		}))
	if r.App.Err() != nil {
		ctx, cancel := context.WithTimeout(context.Background(), c.StopTimeout)
		defer cancel()
		if r.telemetry != nil {
			_ = r.telemetry.stop(ctx)
		}
		return nil, ErrLifecycle
	}
	return r, nil
}

// RunSCM is an explicit service-host entry. It neither registers nor starts an
// installed service and has no console fallback.
func (r *WindowsRuntime) RunSCM() error {
	return windowsservice.Run(r.App, windowsservice.Config{FailedComponent: r.workers.firstFailedComponent, StartTimeout: r.config.StartTimeout, StopTimeout: r.config.StopTimeout, StatusTimeout: r.config.StatusTimeout, CheckpointInterval: r.config.CheckpointInterval})
}
