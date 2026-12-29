package app

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/bootstrapkey"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"github.com/google/uuid"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	darwinStateDirectory  = state.DarwinStateDirectory
	darwinControlOrigin   = "https://api.endlessnet.ru"
	darwinApprovalBase    = "https://admin.endlessnet.ru"
	darwinCallTimeout     = 30 * time.Second
	darwinPollInterval    = 100 * time.Millisecond
	darwinWriteBudget     = time.Second
	darwinStartTimeout    = 3 * time.Second
	darwinStopTimeout     = 10 * time.Second
	darwinMessageBytes    = 65536
	darwinCredentialBytes = 16384
	darwinMaxConnections  = 8
	darwinMaxPeers        = connectivity.DefaultMaxPeers
	darwinMaxGrants       = connectivity.DefaultMaxRules
)

func openDarwinState(ctx context.Context, initialize bool) (*state.Store, error) {
	limits, err := readStateLimits(os.LookupEnv)
	if err != nil {
		return nil, err
	}
	return state.OpenDarwin(ctx, initialize, limits.plain, limits.cipher)
}

func InitializeDarwinState(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, darwinCallTimeout)
	defer cancel()
	store, err := openDarwinState(ctx, true)
	if err != nil {
		return err
	}
	if err = store.Initialize(ctx); !errors.Is(err, state.ErrStale) {
		return err
	}
	// Installer retries and future upgrades preserve the current identity.
	return store.CheckFormat(ctx)
}

func ValidateDarwinState(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, darwinCallTimeout)
	defer cancel()
	store, err := openDarwinState(ctx, false)
	if err != nil {
		return err
	}
	view, err := store.Load(ctx)
	clearConnectionKeys(view)
	return err
}

func RunDarwin(build *clientv0.BuildIdentity, digest [32]byte, output io.Writer) error {
	if build == nil || build.Platform != clientv0.Platform_PLATFORM_MACOS || build.Architecture != runtime.GOARCH ||
		build.Version == "" || build.Commit == "" || output == nil || digest == [32]byte{} || os.Geteuid() != 0 {
		return ErrLifecycle
	}
	if err := os.Mkdir(localipc.DarwinDirectory, 0755); err != nil && !os.IsExist(err) {
		return err
	}
	if err := os.Chmod(localipc.DarwinDirectory, 0755); err != nil {
		return err
	}
	lock, err := state.LockLinuxRuntime(darwinStateDirectory)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	application, err := newDarwinApp(build, digest, output, darwinStateDirectory)
	if err != nil {
		return err
	}
	start, cancel := context.WithTimeout(context.Background(), darwinStartTimeout)
	err = application.Start(start)
	cancel()
	if err != nil {
		return err
	}
	signal := <-application.Wait()
	stop, cancel := context.WithTimeout(context.Background(), darwinStopTimeout)
	defer cancel()
	err = application.Stop(stop)
	if signal.ExitCode != 0 {
		return errors.Join(err, ErrWorkers)
	}
	return err
}

func newDarwinApp(build *clientv0.BuildIdentity, digest [32]byte, output io.Writer, stateDir string) (*fx.App, error) {
	instance, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	clock, err := connectivity.NewDarwinClock(instance.String())
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), darwinStartTimeout)
	defer cancel()
	store, err := openDarwinState(ctx, false)
	if err != nil {
		return nil, err
	}
	if err := store.CheckFormat(ctx); err != nil {
		return nil, err
	}
	owner, err := os.ReadFile(stateDir + "/owner")
	if err != nil {
		return nil, err
	}
	uid, err := strconv.ParseUint(string(owner), 10, 32)
	if err != nil || uid == 0 || strconv.FormatUint(uid, 10) != string(owner) {
		return nil, ErrLifecycle
	}
	view, err := store.Load(ctx)
	clearConnectionKeys(view)
	if err != nil || view.OwnerSID != "" && view.OwnerSID != "uid:"+string(owner) {
		return nil, state.ErrCorrupt
	}
	var telemetry *Telemetry
	app := fx.New(fx.NopLogger, fx.StartTimeout(darwinStartTimeout), fx.StopTimeout(darwinStopTimeout),
		fx.Provide(func(lc fx.Lifecycle) (*Telemetry, error) {
			config, err := parseTelemetryConfig(env.ToMap(os.Environ()))
			if err != nil {
				return nil, err
			}
			t, err := NewTelemetry(lc, config, output, build)
			if err == nil {
				t.bindJournal(lc, stateDir)
				err = t.bindClientMetrics(lc, config, store)
			}
			telemetry = t
			return t, err
		}),
		fx.WithLogger(func(t *Telemetry) fxevent.Logger { return t.FXLogger() }),
		fx.Invoke(func(lc fx.Lifecycle, shutdown fx.Shutdowner, t *Telemetry) error {
			return composeDarwin(lc, shutdown, t, store, uint32(uid), clock, instance, build, digest)
		}))
	if err := app.Err(); err != nil {
		if telemetry != nil {
			ctx, cancel := context.WithTimeout(context.Background(), darwinStopTimeout)
			defer cancel()
			_ = telemetry.stop(ctx)
		}
		return nil, err
	}
	return app, nil
}

func composeDarwin(lc fx.Lifecycle, shutdown fx.Shutdowner, t *Telemetry, store *state.Store, uid uint32,
	clock connectivity.Clock, instance uuid.UUID, build *clientv0.BuildIdentity, digest [32]byte) error {
	signals := t.Signals()
	client, err := signals.newControlHTTPClient(darwinCallTimeout, darwinMaxConnections)
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { client.CloseIdleConnections(); return nil }})
	roots := control.EmbeddedBootstrapRoots()
	if len(roots) == 0 {
		return bootstrapkey.ErrKey
	}
	bootstrap, err := control.NewVerifiedBootstrap(client, darwinMessageBytes, time.Now, roots, store)
	if err != nil {
		return err
	}
	registration := control.RegistrationConfig{MaxRequestBytes: darwinMessageBytes, MaxResponseBytes: darwinMessageBytes, Now: time.Now}
	executor := control.RegistrationExecutorConfig{MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: darwinWriteBudget, Now: time.Now}
	credentials, err := control.NewCredentials(store, client, bootstrap, registration, executor)
	if err != nil {
		return err
	}
	enrollment, sessionLogin, err := t.enrollmentWorkers(store, client, bootstrap,
		control.LoginConfig{MaxPending: 4, MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: darwinWriteBudget, Now: time.Now}, registration, darwinApprovalBase)
	if err != nil {
		return err
	}
	transport, err := connectivity.NewTransport(client, connectivity.HTTPConfig{
		CallTimeout: darwinCallTimeout, ReadIdleTimeout: 15 * time.Second,
		MaxRequestBytes: darwinMessageBytes, MaxResponseBytes: darwinMessageBytes, MaxRecords: 128, MaxCalls: 2, MaxStreams: 1,
	})
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { transport.CloseIdleConnections(); return nil }})
	connections, err := darwinConnections(store, clock, instance.String(), build.GetVersion(), bootstrap, credentials, transport, signals)
	if err != nil {
		return err
	}
	sessionLogin.SetAccountSwitch(connections.stopForAccountSwitch, enrollment.Wake)
	tcpConfig := control.TargetConfig{MaxCalls: 16, MaxAccounts: 100, MaxTargets: 500, MaxResponseBytes: darwinMessageBytes, UpstreamPageSize: 100, Now: time.Now}
	targets, err := control.NewTargets(client, bootstrap, tcpConfig)
	if err != nil {
		return err
	}
	dashboard, err := control.NewDashboard(client, bootstrap, tcpConfig)
	if err != nil {
		return err
	}
	revocations, err := control.NewRevocations(client, bootstrap, control.RevocationConfig{MaxBytes: darwinMessageBytes, MaxTargets: 500, Now: time.Now})
	if err != nil {
		return err
	}
	var pageKey [32]byte
	if _, err := rand.Read(pageKey[:]); err != nil {
		return err
	}
	service, err := localapi.New(store, enrollment, localapi.Config{
		RecentLogs: t.RecentLogs, LogPageKey: pageKey, LogResponseBytes: darwinMessageBytes,
		Revocations: revocations, Connections: connections, SessionLogins: sessionLogin, MaxSessionLogins: 4,
		ConnectionClock: clock, ConnectionObservations: connections, WatchInterval: darwinPollInterval,
		Targets: targets, Dashboard: dashboard, TargetPageKey: pageKey, Announcements: bootstrap,
		RuntimeID:            instance.String(),
		DefaultControlOrigin: darwinControlOrigin, DefaultProfileDisplayName: "EndlessNet",
		ContractDigest: digest, Build: build, MaxRegistrationBytes: darwinMessageBytes, MaxDisplayNameBytes: 128, MaxHostnameBytes: 128, Now: time.Now,
	})
	if err != nil {
		return err
	}
	srv := localipc.DarwinServer(uid, store.Owner, service, localipc.Observation{Unary: signals.Unary, Stream: signals.Stream}, darwinMessageBytes)
	ipc, err := newIPC(lc, signals, srv, localipc.ListenDarwin, func(ctx context.Context) error {
		c, err := localipc.ConnectDarwin(ctx, instance.String(), digest)
		if err != nil {
			return err
		}
		return c.Close()
	}, darwinMaxConnections, time.Second)
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{OnStart: func(context.Context) error { return localipc.PublishDarwin(instance.String()) },
		OnStop: func(context.Context) error { return os.Remove(localipc.DarwinInstance) }})
	_, err = NewWorkers(lc, shutdown, signals, ipc.Run, enrollment.Run, connections.Run, sessionLogin.Run)
	return err
}
func ipcSupportsCredentials(c net.Conn) bool { _, ok := c.(syscall.Conn); return ok }
func (c *ipcConnection) SyscallConn() (syscall.RawConn, error) {
	return c.Conn.(syscall.Conn).SyscallConn()
}

func darwinConnections(store *state.Store, clock connectivity.Clock, instance, clientVersion string, bootstrap *control.Bootstrap,
	credentials *control.Credentials, transport *connectivity.Transport, signals *Signals) (*ConnectionWorker, error) {
	port, random, err := ParseListenPort(os.Getenv("ENDLESSNET_CLIENT_CONNECTION_LISTEN_PORT"))
	if err != nil {
		return nil, err
	}
	resources, err := dataplane.NewTransportResources(darwinMaxPeers, signals.logger)
	if err != nil {
		return nil, err
	}
	native := dataplane.DarwinSessionConfig{
		RelayedSwitchDelay: os.Getenv("ENDLESSNET_CLIENT_CONNECTION_RELAYED_SWITCH_DELAY"),
		ReportSTUNBinding:  signals.stunBinding,
		ListenPort:         port, RandomListenPort: random,
		MTU: 1420, MaxPeers: darwinMaxPeers,
		ProbeInterval: time.Second, RetryInterval: time.Second,
		Relay: dataplane.RelayConfig{DialTimeout: 3 * time.Second, IOTimeout: 5 * time.Second, HeartbeatInterval: time.Second, Now: func() time.Time {
			sample, err := clock.Sample()
			if err != nil {
				return time.Time{}
			}
			return sample.Wall
		}},
	}
	reporter := diagnostics.New(signals.logger, operationFailureCode)
	factory := connectionFactory{network: networkSource{subscribe: subscribeNetwork, snapshot: networkSnapshot}, diagnostics: reporter,
		store: store, transport: transport, stream: transport.StreamSnapshot,
		cleanup:  func(ctx context.Context, _ string) error { return ctx.Err() },
		endpoint: darwinUnderlayEndpoint,
		config: connectionConfig{ClientVersion: clientVersion,
			Verifier:    connectivity.VerifierConfig{OnMetricsConsent: signals.observeMetricsConsent, IndependentGrantExpiry: true, ResolverDNS: true, Announcements: bootstrap, Clock: clock, Now: time.Now, CallTimeout: darwinCallTimeout, MaxBytes: connectivity.DefaultMaxMapBytes, MaxPeers: darwinMaxPeers, MaxRules: darwinMaxGrants, MaxCredentialBytes: darwinCredentialBytes},
			EndpointTTL: 120 * time.Second, RenewalInterval: 30 * time.Second, RetryInterval: time.Second,
			ProbeInterval: time.Second, WriteBudget: darwinWriteBudget, MaxQueuedMaps: 8,
			ApplyTimeout: 20 * time.Second,
			ListenPort:   port,

			ReportFailure: func(generation uint64, stage string, err error) {
				if err != nil && !errors.Is(err, context.Canceled) {
					code := connectionFailureCode(err)
					if code == "unavailable" {
						code = "control_unavailable"
					}
					fields := []any{"component", "connection", "generation", generation, "operation", stage, "error_code", code}
					signals.logger.Warn("client.connection.native_failure", mapFailureFields(fields, err)...)
				}
			},
		},
		makeNative: func(ctx context.Context, profile string, generation uint64) (nativeConnectionSession, error) {
			return dataplane.NewDarwinSession(ctx, store, clock, profile, generation, native, resources)
		},
	}
	return NewConnectionWorker(store, factory.newOwner, ConnectionWorkerConfig{
		DeliverDirectStops: directStopDelivery{store, factory.transport, factory.config.Verifier, signals.logger}.deliver,
		Clock:              clock, RuntimeID: instance, ReadTimeout: darwinWriteBudget, PollInterval: darwinPollInterval,
		CleanupTimeout: 5 * time.Second, RefreshSession: credentials.RefreshSession, SessionRetryInterval: time.Second, Logger: signals.logger,
	})
}

func darwinUnderlayEndpoint() (netip.AddrPort, error) {
	addr, err := dataplane.DarwinUnderlay(context.Background())
	if err != nil {
		return netip.AddrPort{}, err
	}
	return netip.AddrPortFrom(addr, DefaultListenPort), nil
}
