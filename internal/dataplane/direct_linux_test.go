package dataplane

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestLinuxDirectBetweenNativeNamespaces(t *testing.T) {
	testLinuxNativePeers(t, linuxNativePeerTest{})
}

func TestLinuxRelayBetweenNativeNamespaces(t *testing.T) {
	testLinuxNativePeers(t, linuxNativePeerTest{withRelay: true})
}

func TestLinuxAllProtocolsBetweenNativeNamespaces(t *testing.T) {
	testLinuxNativePeers(t, linuxNativePeerTest{allProtocols: true})
}

func TestLinuxLazyRelaySingleDatagram(t *testing.T) {
	testLinuxNativePeers(t, linuxNativePeerTest{withRelay: true, lazy: true})
}

func TestLinuxTCPContinuityAcrossPeerPaths(t *testing.T) {
	testLinuxNativePeers(t, linuxNativePeerTest{withRelay: true, continuity: true})
}

type linuxNativePeerTest struct {
	withRelay, allProtocols, lazy, continuity bool
}

func testLinuxNativePeers(t *testing.T, scenario linuxNativePeerTest) {
	t.Helper()
	timeout := 39 * time.Second
	if scenario.continuity {
		timeout = 110 * time.Second
	}
	if !linuxNetworkTestWithin(t, timeout+10*time.Second) {
		return
	}
	if role := os.Getenv("EN_DIRECT_TEST_ROLE"); role != "" {
		runLinuxDirectPeer(t, role, os.Getenv("EN_DIRECT_TEST_DIR"), scenario, timeout-4*time.Second)
		return
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	type peer struct {
		cmd  *exec.Cmd
		done chan error
		log  bytes.Buffer
	}
	peers := make(map[string]*peer)
	for _, name := range []string{"a", "b"} {
		p := &peer{done: make(chan error, 1)}
		p.cmd = exec.CommandContext(ctx, "unshare", "--net", "--", executable, "-test.v", "-test.run=^"+t.Name()+"$")
		p.cmd.Env = append(os.Environ(), "EN_DIRECT_TEST_ROLE="+name, "EN_DIRECT_TEST_DIR="+dir)
		if scenario.withRelay {
			p.cmd.Env = append(p.cmd.Env, "SSL_CERT_FILE="+filepath.Join(dir, "relay-ca.pem"))
		}
		p.cmd.Stdout, p.cmd.Stderr = &p.log, &p.log
		if err := p.cmd.Start(); err != nil {
			t.Fatal(err)
		}
		go func() { p.done <- p.cmd.Wait() }()
		peers[name] = p
	}
	for _, name := range []string{"a", "b"} {
		if !waitLinuxTestFile(ctx, filepath.Join(dir, "spawn-"+name)) {
			t.Fatalf("peer namespace %s did not start", name)
		}
	}
	if scenario.withRelay {
		runLinuxTestCommand(t, ctx, linuxIP, "link", "add", "en-under", "type", "bridge")
		runLinuxTestCommand(t, ctx, linuxIP, "address", "add", "192.0.2.254/24", "dev", "en-under")
		runLinuxTestCommand(t, ctx, linuxIP, "link", "set", "en-under", "up")
		address := startLinuxTestRelay(t, dir)
		if err := os.WriteFile(filepath.Join(dir, "relay-address"), []byte(address), 0600); err != nil {
			t.Fatal(err)
		}
	} else {
		runLinuxTestCommand(t, ctx, linuxIP, "link", "add", "en-under-a", "type", "veth", "peer", "name", "en-under-b")
	}
	for index, name := range []string{"a", "b"} {
		pid := strconv.Itoa(peers[name].cmd.Process.Pid)
		iface := "en-under-" + name
		if scenario.withRelay {
			upstream := "en-bridge-" + name
			runLinuxTestCommand(t, ctx, linuxIP, "link", "add", iface, "type", "veth", "peer", "name", upstream)
			runLinuxTestCommand(t, ctx, linuxIP, "link", "set", upstream, "master", "en-under")
			runLinuxTestCommand(t, ctx, linuxIP, "link", "set", upstream, "up")
		}
		runLinuxTestCommand(t, ctx, linuxIP, "link", "set", iface, "netns", pid)
		runLinuxTestCommand(t, ctx, "nsenter", "-t", pid, "-n", linuxIP, "link", "set", "lo", "up")
		runLinuxTestCommand(t, ctx, "nsenter", "-t", pid, "-n", linuxIP, "address", "add",
			"192.0.2."+strconv.Itoa(index+1)+"/24", "dev", iface)
		runLinuxTestCommand(t, ctx, "nsenter", "-t", pid, "-n", linuxIP, "link", "set", iface, "up")
		if scenario.withRelay {
			runLinuxTestCommand(t, ctx, "nsenter", "-t", pid, "-n", "/usr/sbin/nft", "add", "table", "inet", "underlay_test")
			runLinuxTestCommand(t, ctx, "nsenter", "-t", pid, "-n", "/usr/sbin/nft", "add", "chain", "inet", "underlay_test", "output", "{ type filter hook output priority 0; policy accept; }")
			runLinuxTestCommand(t, ctx, "nsenter", "-t", pid, "-n", "/usr/sbin/nft", "add", "rule", "inet", "underlay_test", "output", "oifname", iface, "meta", "l4proto", "udp", "drop")
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "underlay-ready"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := <-peers["a"].done; err != nil {
		t.Errorf("client peer: %v\n%s", err, peers["a"].log.String())
	} else if scenario.continuity {
		t.Logf("client peer:\n%s", peers["a"].log.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "stop"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := <-peers["b"].done; err != nil {
		t.Errorf("server peer: %v\n%s", err, peers["b"].log.String())
	} else if scenario.continuity {
		t.Logf("server peer:\n%s", peers["b"].log.String())
	}
}

func runLinuxDirectPeer(t *testing.T, role, directory string, scenario linuxNativePeerTest, timeout time.Duration) {
	withRelay, allProtocols, lazy := scenario.withRelay, scenario.allProtocols, scenario.lazy
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	if err := os.WriteFile(filepath.Join(directory, "spawn-"+role), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if !waitLinuxTestFile(ctx, filepath.Join(directory, "underlay-ready")) {
		t.Fatal("underlay did not come ready")
	}
	var relayAddress string
	if withRelay {
		raw, err := os.ReadFile(filepath.Join(directory, "relay-address"))
		if err != nil {
			t.Fatal(err)
		}
		relayAddress = string(raw)
	}
	fixture := linuxDirectFixture(t, role, relayAddress)
	if scenario.continuity {
		// The map stands in for Coordinator and stays current for the whole
		// outage exercise, including a failed search and its real cooldown.
		fixture.planTTL = 3 * time.Minute
		fixture.loginRelayTTL = fixture.planTTL
	}
	fixture.snapshot.Network.ClientSettings = &coordinator.MapClientSettings{SourceRevision: 2, LazyConnectionsEnabled: lazy}
	if allProtocols {
		peer := &fixture.snapshot.Peers[0]
		for _, grant := range [][]coordinator.ACLGrant{peer.ACLGrants, peer.IngressACLGrants} {
			grant[0].AllowedPorts = []coordinator.ACLPort{{Protocol: coordinator.ProtocolAll}}
		}
	}
	store, _ := hintStoreFixture(t, fixture)
	ledgerDir := t.TempDir()
	if err := os.Chmod(ledgerDir, 0700); err != nil {
		t.Fatal(err)
	}
	ledger := state.NewLinuxNetworkLedger(ledgerDir)
	var signals negotiationSignals
	if withRelay && !lazy {
		signals = newLinuxTestSignals(t, directory, role)
	}
	var logger *slog.Logger
	if scenario.continuity {
		logger = slog.New(slog.NewTextHandler(t.Output(), &slog.HandlerOptions{Level: slog.LevelWarn}))
	}
	resources, err := NewTransportResources(8, logger)
	if err != nil {
		t.Fatal(err)
	}
	clock, err := connectivity.NewLinuxClock("linux-native-test")
	if err != nil {
		t.Fatal(err)
	}
	sample, err := clock.Sample()
	if err != nil {
		t.Fatal(err)
	}
	fixture.clock.sample = sample
	fixture.verificationClock = clock
	fixture.verify(t, nil)
	budget, err := connectivity.NewOperationBudget(clock, fixture.profile.ID, 1, sample, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	session, err := NewLinuxSession(ctx, store, ledger, clock, fixture.profile.ID, 1, LinuxSessionConfig{
		signals: signals,
		MTU:     1420, MaxPeers: 8, MaxGrants: 16, MaxProtected: 16, ListenPort: 51820,
		ProbeInterval: 50 * time.Millisecond, RetryInterval: time.Second,
		Relay: RelayConfig{DialTimeout: time.Second, IOTimeout: 3 * time.Second, HeartbeatInterval: time.Second, Now: time.Now},
	}, resources)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := session.Stop(shutdown); err != nil {
			t.Error(err)
		}
	})
	operation := connectivity.WithOperationBudget(ctx, budget)
	if err := session.Start(operation, fixture.verified); err != nil {
		t.Fatal(err)
	}
	if err := session.CheckReady(operation); err != nil {
		t.Fatal(err)
	}
	if err := budget.Complete(); err != nil {
		t.Fatal(err)
	}
	poll := func() error { return session.ProbePaths(ctx) }
	if withRelay {
		refresh := linuxTestTransportDiscovery(t, ctx, session, fixture, clock, directory, role)
		poll = func() error {
			refresh()
			return session.ProbePaths(ctx)
		}
	}
	if scenario.continuity {
		revokePeer := func() {
			previous := fixture.verified.Cursor()
			fixture.snapshot.Revision.Network++
			fixture.snapshot.Network.Revision++
			fixture.snapshot.Peers = nil
			fixture.snapshot.Node.Transport.Endpoints = []coordinator.TransportEndpoint{}
			sample, err := clock.Sample()
			if err != nil {
				t.Fatal(err)
			}
			fixture.clock.sample = sample
			fixture.verify(t, &previous)
			if err := session.Refresh(ctx, fixture.verified); err != nil {
				t.Fatal(err)
			}
		}
		checkLinuxTCPContinuity(t, ctx, session, role, directory, poll, revokePeer)
		return
	}
	if role == "b" {
		for _, port := range []string{"4100", "4101"} {
			linuxTestEcho(t, "100.70.0.2:"+port)
		}
		if err := os.WriteFile(filepath.Join(directory, "listeners-ready"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		idleObserved := false
		for {
			if _, err := os.Stat(filepath.Join(directory, "stop")); err == nil {
				break
			}
			if withRelay {
				if _, err := os.Stat(filepath.Join(directory, "enable-direct")); err == nil {
					enableLinuxTestDirect(t, ctx)
					withRelay = false
				}
			}
			if err := poll(); err != nil {
				t.Fatal(err)
			}
			if lazy && !idleObserved {
				if _, err := os.Stat(filepath.Join(directory, "force-idle")); err == nil {
					awaitLazyLinuxIdle(t, ctx, session, poll)
					if err := os.WriteFile(filepath.Join(directory, "other-idle"), nil, 0600); err != nil {
						t.Fatal(err)
					}
					idleObserved = true
				}
			}
			select {
			case <-ctx.Done():
				t.Fatal("client peer did not finish")
			case <-ticker.C:
			}
		}
		if _, err := os.Stat(filepath.Join(directory, "failed")); err == nil {
			logLinuxDirectTest(t, session)
			t.Fail()
		}
		return
	}
	if !waitLinuxTestFile(ctx, filepath.Join(directory, "listeners-ready")) {
		t.Fatal("server peer did not bind")
	}
	if lazy {
		checkLazyLinuxRelay(t, ctx, session, directory, poll)
		return
	}
	checkLinuxNativeTraffic(t, ctx, session, directory, withRelay, allProtocols, poll)
	if allProtocols {
		checkLinuxICMPEcho(t, ctx)
	}
	if withRelay {
		enableLinuxTestDirect(t, ctx)
		if err := os.WriteFile(filepath.Join(directory, "enable-direct"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		checkLinuxNativeTraffic(t, ctx, session, directory, false, allProtocols, poll)
	}
	connection, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "udp4", "100.70.0.2:4100")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.Close() }()
	if !linuxTestExchange(connection) {
		t.Fatal("could not establish UDP flow before loss of authority source")
	}
	if err := session.Offline(ctx); err != nil {
		t.Fatal(err)
	}
	if !linuxTestExchange(connection) || !linuxTestRoundTrip(ctx, "udp4", "100.70.0.2:4100") {
		t.Fatal("offline policy must allow existing and new authorized flows")
	}
	session.RevokeSource()
	if linuxTestExchange(connection) || linuxTestRoundTrip(ctx, "tcp4", "100.70.0.2:4100") {
		t.Fatal("traffic survived source revocation")
	}
}

func checkLazyLinuxRelay(t *testing.T, ctx context.Context, session *LinuxSession, directory string, poll func() error) {
	t.Helper()
	for range 5 {
		if err := poll(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if choices := session.supervisor.outputChoices(); len(choices) != 0 {
		t.Fatal("expected a dormant pair before the first datagram")
	}
	sendOne := func(payload string) {
		t.Helper()
		c, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "udp4", "100.70.0.2:4100")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if err := c.SetDeadline(time.Now().Add(8 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if n, err := io.WriteString(c, payload); err != nil || n != len(payload) {
			t.Fatalf("single datagram write: %d bytes, %v", n, err)
		}
		var reply [4]byte
		n, err := c.Read(reply[:])
		if err != nil || string(reply[:n]) != payload {
			_ = os.WriteFile(filepath.Join(directory, "failed"), nil, 0600)
			logLinuxDirectTest(t, session)
			t.Fatalf("single datagram echo: %d bytes, %v", n, err)
		}
		if s := session.ConnectionLocal(); s.RelayPaths != 1 || s.DirectPaths != 0 {
			t.Fatal("datagram did not traverse Relay")
		}
	}
	sendOne("wake")
	if err := os.WriteFile(filepath.Join(directory, "force-idle"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	awaitLazyLinuxIdle(t, ctx, session, poll)
	if !waitLinuxTestFile(ctx, filepath.Join(directory, "other-idle")) {
		t.Fatal("remote Relay did not go idle")
	}
	sendOne("idle")
}

func awaitLazyLinuxIdle(t *testing.T, ctx context.Context, session *LinuxSession, poll func() error) {
	t.Helper()
	session.packets.mu.Lock()
	for id := range session.packets.activity {
		session.packets.activity[id] = time.Now().Add(-peerIdleInterval)
	}
	session.packets.mu.Unlock()
	session.supervisor.notify()
	until := time.Now().Add(3 * time.Second)
	for len(session.supervisor.outputChoices()) != 0 {
		if time.Now().After(until) || ctx.Err() != nil {
			t.Fatal("Relay did not detach after the idle interval")
		}
		if err := poll(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func enableLinuxTestDirect(t *testing.T, ctx context.Context) {
	t.Helper()
	runLinuxTestCommand(t, ctx, "/usr/sbin/nft", "delete", "table", "inet", "underlay_test")
}

type linuxTestSignals struct {
	socket *net.UnixConn
	peer   *net.UnixAddr
	inbox  chan transport.Control
}

func newLinuxTestSignals(t *testing.T, directory, role string) *linuxTestSignals {
	t.Helper()
	other := "a"
	if role == "a" {
		other = "b"
	}
	addr := func(name string) *net.UnixAddr {
		return &net.UnixAddr{Name: filepath.Join(directory, "signal-"+name), Net: "unixgram"}
	}
	socket, err := net.ListenUnixgram("unixgram", addr(role))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.Close() })
	s := &linuxTestSignals{socket: socket, peer: addr(other), inbox: make(chan transport.Control, 32)}
	go func() {
		raw := make([]byte, 8192)
		for {
			n, from, err := socket.ReadFromUnix(raw)
			if err != nil {
				return
			}
			var value transport.Control
			if from.Name != s.peer.Name || json.Unmarshal(raw[:n], &value) != nil {
				continue
			}
			select {
			case s.inbox <- value:
			case <-t.Context().Done():
				return
			}
		}
	}()
	return s
}

func (s *linuxTestSignals) Receive() <-chan transport.Control { return s.inbox }

func (s *linuxTestSignals) Send(value transport.Control) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := s.socket.SetWriteDeadline(time.Now().Add(100 * time.Millisecond)); err != nil {
		return err
	}
	_, err = s.socket.WriteToUnix(raw, s.peer)
	return err
}

func checkLinuxTCPContinuity(t *testing.T, ctx context.Context, session *LinuxSession, role, directory string, poll func() error, revokePeer func()) {
	t.Helper()
	mark := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(directory, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	marked := func(name string) bool {
		_, err := os.Stat(filepath.Join(directory, name))
		return err == nil
	}
	path := func() clientv0.PathKind {
		observation := session.ConnectionLocal()
		if len(observation.PeerTransports) == 1 {
			return observation.PeerTransports[0].SelectedPath
		}
		return clientv0.PathKind_PATH_KIND_UNSPECIFIED
	}
	tick := func() {
		t.Helper()
		if ctx.Err() != nil {
			logLinuxDirectTest(t, session)
			t.Fatal(ctx.Err())
		}
		if err := poll(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	block := func(table, protocol string) {
		t.Helper()
		runLinuxTestCommand(t, ctx, "/usr/sbin/nft", "add", "table", "inet", table)
		runLinuxTestCommand(t, ctx, "/usr/sbin/nft", "add", "chain", "inet", table, "output", "{ type filter hook output priority 0; policy accept; }")
		runLinuxTestCommand(t, ctx, "/usr/sbin/nft", "add", "rule", "inet", table, "output",
			"oifname", "en-under-"+role, "meta", "l4proto", protocol, "drop")
	}
	restoreRelay := func() {
		t.Helper()
		runLinuxTestCommand(t, ctx, "/usr/sbin/nft", "delete", "table", "inet", "relay_test")
	}
	const (
		relay  = clientv0.PathKind_PATH_KIND_RELAY
		direct = clientv0.PathKind_PATH_KIND_DIRECT
		none   = clientv0.PathKind_PATH_KIND_UNSPECIFIED
	)
	type phase struct {
		name string
		path clientv0.PathKind
	}
	phases := []phase{{"relay", relay}, {"direct", direct}, {"fallback", relay}, {"all-lost", none}, {"relay-restored", relay}}
	if role == "b" {
		listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", "100.70.0.2:4100")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = listener.Close() }()
		serverDone := make(chan error, 1)
		go func() {
			peer, err := listener.Accept()
			if err == nil {
				defer func() { _ = peer.Close() }()
				t.Logf("accept %s → %s", peer.RemoteAddr(), peer.LocalAddr())
				err = exchangeLinuxTCP(peer, false, nil)
			}
			serverDone <- err
		}()
		mark("listeners-ready")
		for index, phase := range phases {
			for !marked(phase.name) {
				tick()
			}
			switch index {
			case 1:
				enableLinuxTestDirect(t, ctx)
			case 2:
				block("underlay_test", "udp")
			case 3:
				block("relay_test", "tcp")
			case 4:
				restoreRelay()
			}
			for path() != phase.path {
				if (index == 1 || index == 2) && path() == none {
					t.Fatalf("%s: selected path disappeared during handoff", phase.name)
				}
				tick()
			}
			t.Logf("%s: %v", phase.name, phase.path)
			mark(phase.name + "-b")
		}
		for !marked("stop") {
			if marked("tcp-finished") {
				return
			}
			select {
			case err := <-serverDone:
				if !marked("tcp-finished") {
					t.Fatalf("single accepted TCP socket ended: %v", err)
				}
			default:
			}
			tick()
		}
		return
	}
	waitPhase := func(p phase, handoff bool) {
		t.Helper()
		mark(p.name)
		for path() != p.path || !marked(p.name+"-b") {
			if ctx.Err() != nil {
				tick()
			}
			if handoff && path() == none {
				t.Fatalf("%s: selected path disappeared during handoff", p.name)
			}
			tick()
		}
	}
	waitPhase(phases[0], false)
	if !marked("listeners-ready") {
		t.Fatal("Relay ready before TCP listener")
	}
	connection, err := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp4", "100.70.0.2:4100")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.Close() }()
	t.Logf("dial %s → %s", connection.LocalAddr(), connection.RemoteAddr())
	var messages atomic.Uint64
	done := make(chan error, 1)
	go func() { done <- exchangeLinuxTCP(connection, true, &messages) }()
	progress := func(label string, expected clientv0.PathKind, count uint64) {
		t.Helper()
		initial := messages.Load()
		for messages.Load() < initial+count {
			select {
			case err := <-done:
				t.Fatalf("%s: TCP ended at sequence %d: %v", label, messages.Load(), err)
			default:
			}
			if path() != expected {
				t.Fatalf("%s: expected %v, got %v", label, expected, path())
			}
			tick()
		}
		if label != "" {
			t.Logf("%s: %v, %d consecutive requests and replies since dial", label, expected, messages.Load())
		}
	}
	progress("initial", relay, 5)
	enableLinuxTestDirect(t, ctx)
	waitPhase(phases[1], true)
	progress("Relay → Direct", direct, 5)
	block("underlay_test", "udp")
	waitPhase(phases[2], true)
	progress("Direct → Relay", relay, 5)
	for {
		view := session.ConnectionLocal()
		if len(view.PeerTransports) == 1 && view.PeerTransports[0].SearchState == clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_BACKOFF {
			break
		}
		progress("", relay, 5)
	}
	progress("candidate failed", relay, 5)
	block("relay_test", "tcp")
	waitPhase(phases[3], false)
	quiet := func(label string) {
		t.Helper()
		before := messages.Load()
		for until := time.Now().Add(1500 * time.Millisecond); time.Now().Before(until); {
			if path() != none || messages.Load() != before {
				t.Fatalf("%s: path or TCP delivery remained available", label)
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Logf("%s: no path or TCP delivery after sequence %d", label, before)
	}
	quiet("both paths blocked")
	restoreRelay()
	waitPhase(phases[4], false)
	progress("Relay restored", relay, 5)
	revokePeer()
	for path() != none {
		if ctx.Err() != nil {
			t.Fatal("revocation retained a confirmed path")
		}
		time.Sleep(25 * time.Millisecond)
	}
	quiet("authority revoked")
	mark("tcp-finished")
}

func exchangeLinuxTCP(connection net.Conn, initiate bool, messages *atomic.Uint64) error {
	var request, reply [8]byte
	for sequence := uint64(1); ; sequence++ {
		binary.BigEndian.PutUint64(request[:], sequence)
		if initiate {
			if _, err := connection.Write(request[:]); err != nil {
				return err
			}
		}
		if _, err := io.ReadFull(connection, reply[:]); err != nil {
			return err
		}
		want := sequence
		if initiate {
			want = ^sequence
		}
		if binary.BigEndian.Uint64(reply[:]) != want {
			return fmt.Errorf("TCP sequence got %d, want %d", binary.BigEndian.Uint64(reply[:]), want)
		}
		if initiate {
			messages.Store(sequence)
			time.Sleep(25 * time.Millisecond)
		} else {
			binary.BigEndian.PutUint64(reply[:], ^sequence)
			if _, err := connection.Write(reply[:]); err != nil {
				return err
			}
		}
	}
}

func checkLinuxICMPEcho(t *testing.T, ctx context.Context) {
	t.Helper()
	peer := &net.IPAddr{IP: net.ParseIP("100.70.0.2")}
	c, err := (&net.ListenConfig{}).ListenPacket(ctx, "ip4:icmp", "100.70.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	request := []byte{8, 0, 0, 0, 0x45, 0x4e, 0, 1, 1, 2, 3, 4}
	binary.BigEndian.PutUint16(request[2:4], packetChecksum(request, 0))
	if _, err := c.WriteTo(request, peer); err != nil {
		t.Fatal(err)
	}
	var reply [1500]byte
	n, from, err := c.ReadFrom(reply[:])
	if err != nil || from.String() != peer.String() || n != len(request) || reply[0] != 0 || !bytes.Equal(reply[4:n], request[4:]) {
		t.Fatalf("ICMP echo through the tunnel: %d bytes, %v", n, err)
	}
}

func checkLinuxNativeTraffic(t *testing.T, ctx context.Context, session *LinuxSession, directory string, withRelay, allProtocols bool, poll func() error) {
	t.Helper()
	var wantDirect, wantRelay uint32 = 1, 0
	if withRelay {
		wantDirect, wantRelay = 0, 1
	}
	for attempt := 0; ; attempt++ {
		view := session.ConnectionLocal()
		if view.DirectPaths == wantDirect && view.RelayPaths == wantRelay {
			break
		}
		if attempt == 260 || ctx.Err() != nil {
			_ = os.WriteFile(filepath.Join(directory, "failed"), nil, 0600)
			logLinuxDirectTest(t, session)
			t.Fatalf("expected %d direct and %d relay paths, got %d and %d", wantDirect, wantRelay, view.DirectPaths, view.RelayPaths)
		}
		if err := poll(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	for _, network := range []string{"tcp4", "udp4"} {
		for attempt := 0; !linuxTestRoundTrip(ctx, network, "100.70.0.2:4100"); attempt++ {
			if attempt == 26 || ctx.Err() != nil {
				_ = os.WriteFile(filepath.Join(directory, "failed"), nil, 0600)
				logLinuxDirectTest(t, session)
				t.Fatalf("approved %s packet did not traverse selected path", network)
			}
			if err := poll(); err != nil {
				t.Fatal(err)
			}
		}
		if got := linuxTestRoundTrip(ctx, network, "100.70.0.2:4101"); got != allProtocols {
			t.Fatalf("%s port 4101 reachable=%v with all protocols=%v", network, got, allProtocols)
		}
	}
	if err := session.ProbePaths(ctx); err != nil {
		t.Fatal(err)
	}
	if view := session.ConnectionLocal(); view.DirectPaths != wantDirect || view.RelayPaths != wantRelay {
		t.Fatalf("unexpected confirmed path: %d direct %d relay", view.DirectPaths, view.RelayPaths)
	}
}

// Model the Coordinator republishing signed maps after both peers advertise
// the dynamic ports of their actual prepared UDP sockets.
func linuxTestTransportDiscovery(t *testing.T, ctx context.Context, session *LinuxSession, f *candidateFixture, clock connectivity.Clock, directory, role string) func() {
	t.Helper()
	localRole, remoteRole := role, "a"
	address := "192.0.2.2"
	if role == "a" {
		remoteRole, address = "b", "192.0.2.1"
	}
	localPath, remotePath := filepath.Join(directory, "ad-"+localRole), filepath.Join(directory, "ad-"+remoteRole)
	var published, previousLocal, previousRemote []byte
	return func() {
		t.Helper()
		local, err := session.TransportAdvertisement(netip.MustParseAddr(address), nil)
		if err != nil {
			t.Fatal(err)
		}
		localRaw, err := json.Marshal(local)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(published, localRaw) {
			if err := os.WriteFile(localPath+".tmp", localRaw, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(localPath+".tmp", localPath); err != nil {
				t.Fatal(err)
			}
			published = localRaw
		}
		remoteRaw, err := os.ReadFile(remotePath)
		if os.IsNotExist(err) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(previousLocal, localRaw) && bytes.Equal(previousRemote, remoteRaw) {
			return
		}
		var remote coordinator.TransportAdvertisement
		if err := json.Unmarshal(remoteRaw, &remote); err != nil {
			t.Fatal(err)
		}
		f.snapshot.Node.Transport = &local
		p := &f.snapshot.Peers[0]
		p.Transport.PeerAdvertisement = remote
		offer := &p.Transport.Profiles[0]
		offer.LocalEndpoints = coordinator.ProfileEndpoints(local, offer.Profile.ID, offer.Digest)
		offer.PeerEndpoints = coordinator.ProfileEndpoints(remote, offer.Profile.ID, offer.Digest)
		cursor := f.verified.Cursor()
		f.snapshot.Revision.Network++
		f.snapshot.Network.Revision++
		f.clock.sample, err = clock.Sample()
		if err != nil {
			t.Fatal(err)
		}
		endpointExpires := f.clock.sample.Wall.Add(max(time.Minute, f.planTTL))
		f.snapshot.Node.EndpointExpiresAt = &endpointExpires
		p.EndpointExpiresAt = &endpointExpires
		f.verify(t, &cursor)
		if err := session.Refresh(ctx, f.verified); err != nil {
			t.Fatal(err)
		}
		previousLocal, previousRemote = localRaw, remoteRaw
	}
}

func logLinuxDirectTest(t *testing.T, session *LinuxSession) {
	t.Helper()
	t.Logf("transport %+v, switch error %v", session.ConnectionLocal(), session.packets.Err())
	for _, command := range [][]string{{linuxIP, "-s", "link"}, {linuxIP, "-4", "route"}, {"/usr/sbin/nft", "list", "table", "inet", session.receipt.Table}} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		output, err := exec.CommandContext(ctx, command[0], command[1:]...).CombinedOutput()
		cancel()
		t.Logf("%v (%v):\n%s", command, err, output)
	}
}

func linuxDirectFixture(t *testing.T, role, relayAddress string) *candidateFixture {
	t.Helper()
	f := newCandidateFixture(t)
	index := 1
	if role == "b" {
		index = 2
	}
	other := 3 - index
	node, peer := "fixture-node-"+strconv.Itoa(index), "fixture-node-"+strconv.Itoa(other)
	private, err := ecdh.X25519().NewPrivateKey(bytes.Repeat([]byte{byte(101 + index)}, 32))
	if err != nil {
		t.Fatal(err)
	}
	peerKey, err := ecdh.X25519().NewPrivateKey(bytes.Repeat([]byte{byte(101 + other)}, 32))
	if err != nil {
		t.Fatal(err)
	}
	f.profile.Keys.WireGuardPrivate = private.Bytes()
	f.profile.Attempt.NodeID = node
	f.snapshot.Node.ID, f.snapshot.Node.AssignedIP = node, "100.70.0."+strconv.Itoa(index)
	f.snapshot.Node.PublicKey = base64.StdEncoding.EncodeToString(private.PublicKey().Bytes())
	p := &f.snapshot.Peers[0]
	p.ID, p.Endpoint = peer, "192.0.2."+strconv.Itoa(other)+":51820"
	p.PublicKey = base64.StdEncoding.EncodeToString(peerKey.PublicKey().Bytes())
	p.AllowedIPs = []string{"100.70.0." + strconv.Itoa(other) + "/32"}
	ports := []coordinator.ACLPort{{Protocol: "tcp", Port: 4100}, {Protocol: "udp", Port: 4100}}
	p.ACLGrants = []coordinator.ACLGrant{{DestinationCIDRs: p.AllowedIPs, AllowedPorts: ports}}
	p.IngressACLGrants = []coordinator.ACLGrant{{DestinationCIDRs: []string{f.snapshot.Node.AssignedIP + "/32"}, AllowedPorts: ports}}
	if relayAddress == "" {
		f.snapshot.Node.Transport, p.Transport = nil, nil
	} else {
		profile := cipherProfile(transport.WireGuard)
		digest, err := transport.ProfileDigest(profile)
		if err != nil {
			t.Fatal(err)
		}
		local := coordinator.TransportAdvertisement{IntentGeneration: 1,
			Capabilities: transport.Capabilities{Version: transport.Version, Engines: []transport.Capability{{Engine: profile.Engine, ProtocolVersion: profile.ProtocolVersion, ProfileVersion: profile.Version}}},
			Endpoints:    []coordinator.TransportEndpoint{}}
		f.snapshot.Node.Transport = &local
		p.Transport.LocalNodeID, p.Transport.LocalPublicKey = node, f.snapshot.Node.PublicKey
		p.Transport.PeerNodeID, p.Transport.PeerPublicKey = peer, p.PublicKey
		p.Transport.PeerAdvertisement = local
		p.Transport.Profiles = []coordinator.TransportProfileOffer{{Profile: profile, Digest: digest, LocalEndpoints: []string{}, PeerEndpoints: []string{}}}
	}
	f.verify(t, nil)
	if relayAddress != "" {
		f.deviceLogin = true
		f.withRelayAt(t, relayAddress)
	}
	return f
}

func waitLinuxTestFile(ctx context.Context, path string) bool {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
}

func runLinuxTestCommand(t *testing.T, ctx context.Context, name string, args ...string) {
	t.Helper()
	if out, err := exec.CommandContext(ctx, name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

func linuxTestEcho(t *testing.T, address string) {
	t.Helper()
	listener := &net.ListenConfig{}
	tcp, err := listener.Listen(t.Context(), "tcp4", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tcp.Close() })
	udp, err := listener.ListenPacket(t.Context(), "udp4", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = udp.Close() })
	go func() {
		for {
			c, err := tcp.Accept()
			if err != nil {
				return
			}
			_ = c.SetDeadline(time.Now().Add(time.Second))
			_, _ = io.CopyN(c, c, 4)
			_ = c.Close()
		}
	}()
	go func() {
		var data [4]byte
		for {
			n, peer, err := udp.ReadFrom(data[:])
			if err != nil {
				return
			}
			_, _ = udp.WriteTo(data[:n], peer)
		}
	}()
}

func linuxTestRoundTrip(ctx context.Context, network, address string) bool {
	conn, err := (&net.Dialer{Timeout: 350 * time.Millisecond}).DialContext(ctx, network, address)
	if err != nil {
		return false
	}
	defer func() { _ = conn.Close() }()
	return linuxTestExchange(conn)
}

func linuxTestExchange(conn net.Conn) bool {
	_ = conn.SetDeadline(time.Now().Add(350 * time.Millisecond))
	var reply [4]byte
	if _, err := io.WriteString(conn, "ping"); err != nil {
		return false
	}
	_, err := io.ReadFull(conn, reply[:])
	return err == nil && string(reply[:]) == "ping"
}
