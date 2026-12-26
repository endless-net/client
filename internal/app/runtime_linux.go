package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/bootstrapkey"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/publicationproxy"
	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/client/internal/underlay"
	"github.com/google/uuid"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	linuxStateDirectory  = "/var/lib/endlessnet-client"
	linuxControlOrigin   = "https://api.endlessnet.ru"
	linuxApprovalBase    = "https://admin.endlessnet.ru"
	linuxCallTimeout     = 30 * time.Second
	linuxPollInterval    = 100 * time.Millisecond
	linuxWriteBudget     = time.Second
	linuxStartTimeout    = 3 * time.Second
	linuxStopTimeout     = 10 * time.Second
	linuxMessageBytes    = 65536
	linuxCredentialBytes = 16384
	linuxMaxConnections  = 8
	linuxMaxPeers        = connectivity.DefaultMaxPeers
	linuxMaxGrants       = connectivity.DefaultMaxRules
)

func openLinuxState(ctx context.Context, directory string, initialize bool) (*state.Store, error) {
	limits, err := readStateLimits(os.LookupEnv)
	if err != nil {
		return nil, err
	}
	return state.OpenLinux(ctx, directory, initialize, limits.plain, limits.cipher)
}

func InitializeLinuxState(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, linuxCallTimeout)
	defer cancel()
	store, err := openLinuxState(ctx, linuxStateDirectory, true)
	if err != nil {
		return err
	}
	if err = store.Initialize(ctx); !errors.Is(err, state.ErrStale) {
		return err
	}
	// Installer retries and future upgrades preserve the current identity.
	return store.CheckFormat(ctx)
}

func ValidateLinuxState(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, linuxCallTimeout)
	defer cancel()
	store, err := openLinuxState(ctx, linuxStateDirectory, false)
	if err != nil {
		return err
	}
	view, err := store.Load(ctx)
	clearConnectionKeys(view)
	return err
}

func RunLinux(build *clientv0.BuildIdentity, digest [32]byte, output io.Writer) error {
	return RunLinuxWithPublications(build, digest, output, nil)
}

func RunLinuxWithPublications(build *clientv0.BuildIdentity, digest [32]byte, output io.Writer, publications *publicationproxy.LinuxRuntime) error {
	if build == nil || build.Platform != clientv0.Platform_PLATFORM_LINUX || build.Architecture != runtime.GOARCH ||
		build.Version == "" || build.Commit == "" || output == nil || digest == [32]byte{} || os.Geteuid() != 0 {
		return ErrLifecycle
	}
	lock, err := state.LockLinuxRuntime(linuxStateDirectory)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	application, err := newLinuxApp(build, digest, output, linuxStateDirectory, localipc.LinuxRuntimeDirectory, publications)
	if err != nil {
		return err
	}
	start, cancel := context.WithTimeout(context.Background(), linuxStartTimeout)
	err = application.Start(start)
	cancel()
	if err != nil {
		return err
	}
	if publications != nil {
		reportCtx, stopReporting := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { defer close(done); publications.ReportIdleWithdrawals(reportCtx) }()
		defer func() { stopReporting(); <-done }()
	}
	signal := <-application.Wait()
	stop, cancel := context.WithTimeout(context.Background(), linuxStopTimeout)
	defer cancel()
	err = application.Stop(stop)
	if signal.ExitCode != 0 {
		return errors.Join(err, ErrWorkers)
	}
	return err
}

func newLinuxApp(build *clientv0.BuildIdentity, digest [32]byte, output io.Writer, stateDir, runDir string, publications *publicationproxy.LinuxRuntime) (*fx.App, error) {
	instance, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	clock, err := connectivity.NewLinuxClock(instance.String())
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), linuxStartTimeout)
	defer cancel()
	store, err := openLinuxState(ctx, stateDir, false)
	if err != nil {
		return nil, err
	}
	if err := store.CheckFormat(ctx); err != nil {
		return nil, err
	}
	view, err := store.Load(ctx)
	clearConnectionKeys(view)
	if err != nil || (view.OwnerSID != "" && view.OwnerSID != "uid:0") {
		return nil, state.ErrCorrupt
	}
	if _, err := uuid.Parse(view.InstallationID); err != nil {
		return nil, state.ErrCorrupt
	}
	ledger := state.NewLinuxNetworkLedger(stateDir)
	if err := dataplane.CleanLinuxNetwork(ctx, ledger); err != nil {
		return nil, err
	}
	var telemetry *Telemetry
	app := fx.New(fx.NopLogger, fx.StartTimeout(linuxStartTimeout), fx.StopTimeout(linuxStopTimeout),
		fx.Provide(func(lc fx.Lifecycle) (*Telemetry, error) {
			config, err := parseTelemetryConfig(env.ToMap(os.Environ()))
			if err != nil {
				return nil, err
			}
			t, err := NewTelemetry(lc, config, output)
			if err == nil {
				t.bindJournal(lc, stateDir)
				err = t.bindClientMetrics(lc, config, store)
			}
			telemetry = t
			return t, err
		}),
		fx.WithLogger(func(t *Telemetry) fxevent.Logger { return t.FXLogger() }),
		fx.Invoke(func(lc fx.Lifecycle, shutdown fx.Shutdowner, t *Telemetry) error {
			return composeLinux(lc, shutdown, t, store, ledger, clock, instance, runDir, build, digest, publications)
		}))
	if err := app.Err(); err != nil {
		if telemetry != nil {
			ctx, cancel := context.WithTimeout(context.Background(), linuxStopTimeout)
			defer cancel()
			_ = telemetry.stop(ctx)
		}
		return nil, err
	}
	return app, nil
}

func composeLinux(lc fx.Lifecycle, shutdown fx.Shutdowner, t *Telemetry, store *state.Store, ledger state.LinuxNetworkLedger,
	clock connectivity.Clock, instance uuid.UUID, runDir string, build *clientv0.BuildIdentity, digest [32]byte, publications *publicationproxy.LinuxRuntime) error {
	signals := t.Signals()
	client, err := signals.newControlHTTPClient(linuxCallTimeout, linuxMaxConnections)
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { client.CloseIdleConnections(); return nil }})
	roots := control.EmbeddedBootstrapRoots()
	if len(roots) == 0 {
		return bootstrapkey.ErrKey
	}
	bootstrap, err := control.NewVerifiedBootstrap(client, linuxMessageBytes, time.Now, roots, store)
	if err != nil {
		return err
	}
	registration := control.RegistrationConfig{MaxRequestBytes: linuxMessageBytes, MaxResponseBytes: linuxMessageBytes, Now: time.Now}
	executor := control.RegistrationExecutorConfig{MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: linuxWriteBudget, Now: time.Now}
	credentials, err := control.NewCredentials(store, client, bootstrap, registration, executor)
	if err != nil {
		return err
	}
	enrollment, sessionLogin, err := t.enrollmentWorkers(store, client, bootstrap,
		control.LoginConfig{MaxPending: 4, MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: linuxWriteBudget, Now: time.Now}, registration, linuxApprovalBase)
	if err != nil {
		return err
	}
	transport, err := connectivity.NewTransport(client, connectivity.HTTPConfig{
		CallTimeout: linuxCallTimeout, ReadIdleTimeout: 15 * time.Second,
		MaxRequestBytes: linuxMessageBytes, MaxResponseBytes: linuxMessageBytes, MaxRecords: 128, MaxCalls: 2, MaxStreams: 1,
	})
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { transport.CloseIdleConnections(); return nil }})
	connections, err := linuxConnections(store, ledger, clock, instance.String(), build.GetVersion(), bootstrap, credentials, transport, signals, publications)
	if err != nil {
		return err
	}
	sessionLogin.SetAccountSwitch(connections.stopForAccountSwitch, enrollment.Wake)
	tcpConfig := control.TargetConfig{MaxCalls: 16, MaxAccounts: 100, MaxTargets: 500, MaxResponseBytes: linuxMessageBytes, UpstreamPageSize: 100, Now: time.Now}
	targets, err := control.NewTargets(client, bootstrap, tcpConfig)
	if err != nil {
		return err
	}
	dashboard, err := control.NewDashboard(client, bootstrap, tcpConfig)
	if err != nil {
		return err
	}
	revocations, err := control.NewRevocations(client, bootstrap, control.RevocationConfig{MaxBytes: linuxMessageBytes, MaxTargets: 500, Now: time.Now})
	if err != nil {
		return err
	}
	remoteAccess, err := control.NewRemoteAccess(client, bootstrap, linuxMessageBytes, time.Now)
	if err != nil {
		return err
	}
	fileGrants, err := control.NewFileGrants(client, bootstrap, linuxMessageBytes, time.Now)
	if err != nil {
		return err
	}
	receipts := newFileReceipts(store, fileGrants, executor.RetryInterval)
	sources := fileexchange.NewSources(linuxMaxConnections, fileexchange.OpenLinuxSource)
	transfers := newFileTransfers(store, fileGrants, connections, sources, fileexchange.OpenLinuxDestination, fileexchange.RecoverLinuxDestination, executor.RetryInterval, tcpConfig.MaxCalls, linuxMaxConnections, receipts.notify)
	transfers.openLoggedInDirectory = fileexchange.RestoreLoggedInDirectory
	var pageKey [32]byte
	if _, err := rand.Read(pageKey[:]); err != nil {
		return err
	}
	service, err := localapi.New(store, enrollment, localapi.Config{
		FileGrants: fileGrants, BrowseFolder: transfers.browseFolder, StartSharedFile: transfers.startShared, NotifyFileReceipt: receipts.notify, FileSource: sources.Bind, FileDestination: transfers.destinations.Bind, OpenSharedRoot: fileexchange.OpenLinuxSharedRoot, PublishSharedRoot: transfers.publishDirectory, RestoreSharedRoot: transfers.restoreDirectory, FilePeerAvailable: transfers.peerAvailable, NotifyFileSend: transfers.notify,
		RecentLogs: t.RecentLogs, LogPageKey: pageKey, LogResponseBytes: linuxMessageBytes,
		Revocations: revocations, Connections: connections, SessionLogins: sessionLogin, MaxSessionLogins: 4,
		ConnectionClock: clock, ConnectionObservations: connections, WatchInterval: linuxPollInterval,
		Targets: targets, Dashboard: dashboard, TargetPageKey: pageKey, Announcements: bootstrap,
		RuntimeID:            instance.String(),
		DefaultControlOrigin: linuxControlOrigin, DefaultProfileDisplayName: "EndlessNet",
		ContractDigest: digest, Build: build, MaxRegistrationBytes: linuxMessageBytes, MaxDisplayNameBytes: 128, MaxHostnameBytes: 128, Now: time.Now,
	})
	if err != nil {
		return err
	}
	ipc, err := newLinuxIPC(lc, signals, localipc.LinuxSocketConfig{
		Directory: runDir, InstanceID: instance.String(), ContractDigest: digest, HandshakeTimeout: time.Second,
	}, store.Owner, service, linuxMessageBytes, linuxMaxConnections, 16, time.Second)
	if err != nil {
		return err
	}
	workers, err := NewWorkers(lc, shutdown, signals, ipc.Run, enrollment.Run, connections.Run, sessionLogin.Run)
	if err == nil {
		workers.remoteTarget = (remoteTargetServer{store: store, routes: connections, authority: remoteAccess, clock: clock, interval: linuxPollInterval, capacity: linuxMaxConnections}).run
		workers.fileReceipts = receipts.run
		workers.fileTransfers = transfers.Run
	}
	return err
}

func linuxConnections(store *state.Store, ledger state.LinuxNetworkLedger, clock connectivity.Clock, instance, clientVersion string, bootstrap *control.Bootstrap,
	credentials *control.Credentials, transport *connectivity.Transport, signals *Signals, publications *publicationproxy.LinuxRuntime) (*ConnectionWorker, error) {
	port, random, err := ParseListenPort(os.Getenv("ENDLESSNET_CLIENT_CONNECTION_LISTEN_PORT"))
	if err != nil {
		return nil, err
	}
	resources, err := dataplane.NewTransportResources(linuxMaxPeers, signals.logger)
	if err != nil {
		return nil, err
	}
	native := dataplane.LinuxSessionConfig{
		RelayedSwitchDelay: os.Getenv("ENDLESSNET_CLIENT_CONNECTION_RELAYED_SWITCH_DELAY"),
		ReportSTUNBinding:  signals.stunBinding,
		Publication:        publications,
		FlowCapacity:       128, FlowDumpBytes: linuxMessageBytes,
		ListenPort: port, RandomListenPort: random,
		MTU: 1420, MaxPeers: linuxMaxPeers, MaxGrants: linuxMaxGrants, MaxProtected: dataplane.DefaultMaxProtected,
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
	if publications != nil {
		publications.Diagnostics = reporter
	}
	factory := connectionFactory{diagnostics: reporter,
		store: store, transport: transport, stream: transport.StreamSnapshot,
		cleanup:  func(ctx context.Context, _ string) error { return dataplane.CleanLinuxNetwork(ctx, ledger) },
		endpoint: linuxUnderlayEndpoint,
		config: connectionConfig{ClientVersion: clientVersion,
			Verifier:    connectivity.VerifierConfig{OnMetricsConsent: signals.observeMetricsConsent, IndependentGrantExpiry: true, UnavailableResourceGuards: true, IPv4ResourceRoutes: true, IPv4ResourceForwarding: true, IPv4ExitRouting: true, ResolverDNS: true, Announcements: bootstrap, Clock: clock, Now: time.Now, CallTimeout: linuxCallTimeout, MaxBytes: connectivity.DefaultMaxMapBytes, MaxPeers: linuxMaxPeers, MaxRules: linuxMaxGrants, MaxCredentialBytes: linuxCredentialBytes},
			EndpointTTL: 120 * time.Second, RenewalInterval: 30 * time.Second, RetryInterval: time.Second,
			ProbeInterval: time.Second, WriteBudget: linuxWriteBudget, MaxQueuedMaps: 8,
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
			return dataplane.NewLinuxSession(ctx, store, ledger, clock, profile, generation, native, resources)
		},
	}
	return NewConnectionWorker(store, factory.newOwner, ConnectionWorkerConfig{
		DeliverDirectStops: directStopDelivery{store, factory.transport, factory.config.Verifier, signals.logger}.deliver,
		Clock:              clock, RuntimeID: instance, ReadTimeout: linuxWriteBudget, PollInterval: linuxPollInterval,
		CleanupTimeout: 5 * time.Second, RefreshSession: credentials.RefreshSession, SessionRetryInterval: time.Second, Logger: signals.logger,
	})
}

func linuxUnderlayEndpoint() (netip.AddrPort, error) {
	// Ask the marked routing table for its preferred source without allocating
	// another UDP port during each endpoint renewal.
	ctx, cancel := context.WithTimeout(context.Background(), linuxWriteBudget)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "/usr/sbin/ip", "-j", "-4", "route", "get", "192.0.2.1", "mark", strconv.Itoa(underlay.Mark)).Output()
	var routes []struct {
		Source netip.Addr `json:"prefsrc"`
	}
	if err != nil || json.Unmarshal(raw, &routes) != nil || len(routes) != 1 {
		return netip.AddrPort{}, connectivity.FailurePath
	}
	address := routes[0].Source
	if !address.Is4() || !address.IsGlobalUnicast() {
		return netip.AddrPort{}, connectivity.FailurePath
	}
	return netip.AddrPortFrom(address, DefaultListenPort), nil
}
