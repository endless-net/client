package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	v "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/androidvpn"
	"github.com/endless-net/client/internal/app"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/remotechannel"
	"github.com/endless-net/client/internal/state"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

var version = "development"
var commit = "development"
var contractDigest string

func main() {
	if err := run(); err != nil && !errors.Is(err, context.Canceled) {
		logStep("exit", err)
		fmt.Fprintln(os.Stdout, "ERROR")
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 4 || (os.Args[3] != "enroll" && os.Args[3] != "connect" && os.Args[3] != "settings") {
		err := errors.New("expected state directory, installation ID and Android operation")
		logStep("arguments", err)
		return err
	}
	mode := os.Args[3]
	dir, id := os.Args[1], os.Args[2]
	k := make([]byte, 32)
	if _, e := io.ReadFull(os.Stdin, k); e != nil {
		logStep("read_key", e)
		return e
	}
	block, e := aes.NewCipher(k)
	clear(k)
	if e != nil {
		logStep("cipher", e)
		return e
	}
	g, e := cipher.NewGCMWithRandomNonce(block)
	if e != nil {
		logStep("gcm", e)
		return e
	}
	disk := &vault{dir: dir, id: id, aead: g}
	store, e := state.New(disk, disk, id, state.MaxPlainBytes, state.MaxCipherBytes)
	if e != nil {
		logStep("state_store", e)
		return e
	}
	lifetime, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx := localipc.AndroidAppContext(lifetime)
	if e = store.Initialize(ctx); e != nil && !errors.Is(e, state.ErrStale) {
		logStep("initialize_state", e)
		return e
	}
	if e = store.CheckFormat(ctx); e != nil {
		logStep("check_format", e)
		return e
	}
	h := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	boot, e := control.NewVerifiedBootstrap(h, 65536, time.Now, control.EmbeddedBootstrapRoots(), store)
	if e != nil {
		logStep("bootstrap", e)
		return e
	}
	rc := control.RegistrationConfig{MaxRequestBytes: 65536, MaxResponseBytes: 65536, Now: time.Now}
	ex := control.RegistrationExecutorConfig{MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: time.Second, Now: time.Now}
	nat, e := control.NewNative(h, boot, 65536, time.Now)
	if e != nil {
		logStep("native_login", e)
		return e
	}
	loginConfig := control.LoginConfig{MaxPending: 4, MaxCommitRetries: 3, RetryInterval: time.Second, WriteBudget: time.Second, Now: time.Now}
	login, e := control.NewLoginExecutor(store, nat, loginConfig)
	if e != nil {
		logStep("login_executor", e)
		return e
	}
	reg, e := control.NewRegistration(h, boot, rc)
	if e != nil {
		logStep("registration", e)
		return e
	}
	rr, e := control.NewRegistrationExecutor(store, reg, ex)
	if e != nil {
		logStep("registration_executor", e)
		return e
	}
	ap, e := control.NewApproval(h, boot, control.ApprovalConfig{RegistrationConfig: rc, ApprovalBase: "https://admin.endlessnet.ru"})
	if e != nil {
		logStep("approval", e)
		return e
	}
	ar, e := control.NewApprovalExecutor(store, ap, control.ApprovalExecutorConfig(ex))
	if e != nil {
		logStep("approval_executor", e)
		return e
	}
	tg, e := control.NewDefaultTarget(h, boot, rc)
	if e != nil {
		logStep("default_target", e)
		return e
	}
	tr, e := control.NewDefaultTargetExecutor(store, tg, ex)
	if e != nil {
		logStep("target_executor", e)
		return e
	}
	worker, e := control.NewDefaultEnrollmentWorker(login, rr, ar, tr, otel.Tracer("mobile"), otel.Meter("mobile"), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if e != nil {
		logStep("enrollment_worker", e)
		return e
	}
	var digest [32]byte
	raw, err := hex.DecodeString(contractDigest)
	if err != nil || len(raw) != len(digest) {
		err := errors.New("invalid Android runtime contract identity")
		logStep("contract", err)
		return err
	}
	copy(digest[:], raw)
	gate := &androidvpn.InboundPolicy{}
	managed := androidPolicyBackend(dir, gate)
	observations := new(dataplane.AndroidObservations)
	var pageKey [32]byte
	if _, err := rand.Read(pageKey[:]); err != nil {
		logStep("page_key", err)
		return err
	}
	config := localapi.Config{LogPageKey: pageKey, ConnectionObservations: observations, Managed: managed, WatchInterval: 100 * time.Millisecond, Announcements: boot, RuntimeID: uuid.NewString(), DefaultControlOrigin: "https://api.endlessnet.ru", DefaultProfileDisplayName: "EndlessNet", ContractDigest: digest, Build: &v.BuildIdentity{Version: version, Commit: commit, Platform: v.Platform_PLATFORM_ANDROID, Architecture: runtime.GOARCH}, MaxRegistrationBytes: 65536, MaxDisplayNameBytes: 128, MaxHostnameBytes: 128, Now: time.Now}
	if mode == "connect" {
		sessions, err := control.NewSessionLoginWorker(store, nat, loginConfig, otel.Tracer("mobile"), otel.Meter("mobile"), slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil {
			return err
		}
		sessions.RestrictToRegisteredUser()
		config.SessionLogins = sessions
		config.MaxSessionLogins = loginConfig.MaxPending
		go func() {
			if err := sessions.Run(ctx); err != nil && ctx.Err() == nil {
				logStep("session_login", err)
				stop()
			}
		}()
		// ListPeers shares the bounded local response budget even without a log reader.
		config.LogResponseBytes = 32 << 10
		config.RemoteAccess, e = control.NewRemoteAccess(h, boot, 65536, time.Now)
		if e != nil {
			logStep("remote_access", e)
			return e
		}
		config.RemotePaths = observations
		config.RemotePeerDial = remotechannel.DialCarrier
		config.ConnectionClock, e = connectivity.NewLinuxClock(config.RuntimeID)
		if e != nil {
			logStep("clock", e)
			return e
		}
		files, err := app.AndroidFiles(&config, store, h, boot, observations, filepath.Join(filepath.Dir(dir), "exchange"))
		if err != nil {
			logStep("files", err)
			return err
		}
		go func() {
			if err := files(ctx); err != nil && ctx.Err() == nil {
				logStep("files_worker", err)
				stop()
			}
		}()
	}
	c, e := localapi.New(store, worker, config)
	if e != nil {
		logStep("local_api", e)
		return e
	}
	if managed != nil {
		saved, err := store.Load(ctx)
		if err != nil {
			logStep("load_policy", err)
			return err
		}
		p := saved.Profiles[saved.ActiveProfileID]
		for _, profile := range saved.Profiles {
			clear(profile.Keys.IdentityPrivate)
			clear(profile.Keys.WireGuardPrivate)
		}
		if err := gate.Restore(ctx, p.Preferences, saved.DevicePolicy); err != nil {
			logStep("restore_policy", err)
			return err
		}
		if err := c.RefreshMachine(ctx); err != nil {
			logStep("refresh_machine", err)
			return err
		}
	}
	if mode == "settings" {
		serveSettings(ctx, c, managed != nil)
		return nil
	}
	go serveSettings(ctx, c, managed != nil)
	if mode == "connect" {
		shutdown, err := serveRemote(dir, store, c)
		if err != nil {
			logStep("remote_listener", err)
			return err
		}
		defer shutdown()
		credentials, err := control.NewCredentials(store, h, boot, rc, ex)
		if err != nil {
			logStep("credentials", err)
			return err
		}
		return connectAndroid(ctx, store, h, boot, dir, worker, digest, gate, managed != nil, observations, credentials)
	}
	go func() {
		if err := worker.Run(ctx); err != nil {
			logStep("enrollment_run", err)
		}
	}()
	s, e := c.GetStatus(ctx, &v.GetStatusRequest{})
	if e != nil {
		logStep("status", e)
		return e
	}
	current := s.GetStatus()
	query := &v.GetEnrollmentAttemptRequest{Selector: &v.GetEnrollmentAttemptRequest_Current{Current: true}}
	saved, err := store.Load(ctx)
	if err != nil {
		return err
	}
	if current.ActiveProfileId == "" || saved.Profiles[current.ActiveProfileId].CanRetryLogin() {
		_, e = c.Enroll(ctx, &v.EnrollRequest{Mutation: &v.MutationContext{ExpectedInstanceId: current.Metadata.InstanceId, ExpectedRevision: current.Metadata.Revision}, RequestId: uuid.NewString(), Hostname: os.Getenv("ENDLESSNET_ANDROID_HOSTNAME"), Mode: v.EnrollmentMode_ENROLLMENT_MODE_WORKSTATION})
		if e != nil {
			logStep("enroll", e)
			return e
		}
	}
	last := ""
	for {
		a, e := c.GetEnrollmentAttempt(ctx, query)
		if e != nil {
			logStep("enrollment_attempt", e)
			return e
		}
		attempt := a.GetAttempt()
		msg := attempt.Phase.String()
		if action := attempt.BrowserAction; action != nil {
			msg += " " + action.VerificationUrl
		}
		if r := attempt.Restriction; r != nil {
			msg += " " + r.ReasonKey
		}
		if attempt.GetNodeId() != "" {
			msg += " " + attempt.GetNodeId()
		}
		if msg != last {
			fmt.Println(msg)
			last = msg
		}
		switch attempt.Phase {
		case v.EnrollmentPhase_ENROLLMENT_PHASE_REGISTERED,
			v.EnrollmentPhase_ENROLLMENT_PHASE_DENIED,
			v.EnrollmentPhase_ENROLLMENT_PHASE_CANCELLED,
			v.EnrollmentPhase_ENROLLMENT_PHASE_EXPIRED:
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
func connectAndroid(ctx context.Context, store *state.Store, h *http.Client, boot *control.Bootstrap, dir string, worker *control.LoginWorker, digest [32]byte, gate *androidvpn.InboundPolicy, managed bool, observations *dataplane.AndroidObservations, credentials *control.Credentials) error {
	snapshot, err := store.Load(ctx)
	if err != nil {
		logStep("vpn_state", err)
		return err
	}
	profile := snapshot.Profiles[snapshot.ActiveProfileID]
	registered := profile.Attempt != nil && profile.Attempt.Phase == enrollment.Registered && !profile.Attempt.Uncertain
	for _, p := range snapshot.Profiles {
		clear(p.Keys.IdentityPrivate)
		clear(p.Keys.WireGuardPrivate)
	}
	if !registered {
		logStep("registration_required", nil)
		fmt.Println("VPN_REGISTRATION_REQUIRED")
		return nil
	}
	clock, err := requestAndroidIntent(ctx, store, boot, worker, digest, snapshot.Revision, profile)
	if err != nil {
		logStep("vpn_intent", err)
		return err
	}
	logStep("intent_ok", nil)
	fmt.Println("VPN_CONNECTING")
	tr, err := connectivity.NewTransport(h, connectivity.HTTPConfig{
		CallTimeout: 15 * time.Second, ReadIdleTimeout: 15 * time.Second,
		MaxRequestBytes: 65536, MaxResponseBytes: 65536, MaxRecords: 128, MaxCalls: 2, MaxStreams: 1,
	})
	if err != nil {
		logStep("vpn_transport", err)
		return err
	}
	const maxPeers = connectivity.DefaultMaxPeers
	resources, err := dataplane.NewTransportResources(maxPeers, nil)
	if err != nil {
		logStep("vpn_resources", err)
		return err
	}
	vc := connectivity.VerifierConfig{ManagedSettings: managed, MobileManagedSettings: true, PeerDirectoryOnly: true, IndependentGrantExpiry: true, Announcements: boot, Clock: clock, Now: time.Now, CallTimeout: 15 * time.Second,
		MaxBytes: connectivity.DefaultMaxMapBytes, MaxPeers: maxPeers, MaxRules: connectivity.DefaultMaxRules, MaxCredentialBytes: 16384}
	rc := dataplane.AndroidRelayConfig{Observations: observations, Managed: gate, MTU: 1280, Clock: clock, ProbeInterval: time.Second, RetryInterval: time.Second,
		Relay: dataplane.RelayConfig{DialTimeout: 3 * time.Second, IOTimeout: 5 * time.Second, HeartbeatInterval: time.Second, Now: time.Now}}
	logStep("stream", nil)
	return app.RunAndroidVPN(ctx, store, tr, vc, rc, resources, credentials, func(call context.Context, routes app.AndroidVPNRoutes) (*androidvpn.Tunnel, *androidvpn.Bridge, error) {
		path := filepath.Join(dir, "v-"+uuid.NewString()[:8]+".sock")
		socket, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
		if err != nil {
			logStep("vpn_socket", err)
			return nil, nil, err
		}
		defer socket.Close()
		defer context.AfterFunc(call, func() { _ = socket.Close() })()
		encoded, err := json.Marshal(struct {
			Path   string
			Routes app.AndroidVPNRoutes
		}{path, routes})
		if err != nil {
			logStep("vpn_routes", err)
			return nil, nil, err
		}
		logStep("open", nil)
		fmt.Println("VPN_OPEN " + string(encoded))
		bridge, file, err := androidvpn.Accept(socket)
		if err != nil {
			logStep("vpn_bridge", err)
			return nil, nil, err
		}
		device, err := androidvpn.NewTunnel(file, routes.MTU)
		if err != nil {
			_ = file.Close()
			_ = bridge.Close()
			logStep("vpn_tunnel", err)
			return nil, nil, err
		}
		logStep("ready", nil)
		fmt.Println("VPN_INTERFACE_READY")
		return device, bridge, nil
	})
}
