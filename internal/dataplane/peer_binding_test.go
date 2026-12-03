package dataplane

import (
	"bytes"
	"net"
	"net/netip"
	"syscall"
	"testing"
	"time"

	"github.com/pion/stun/v3"
)

func TestPeerBindingRequiresFreshAuthenticatedReturnPath(t *testing.T) {
	fixture := newCandidateFixture(t)
	b, err := newCandidateBind(t.Context(), fixture.assignment(t), fixture.clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.shutdown)
	var sent []*stun.Message
	session := &sessionUDP{port: 51821, Bind: &translatedBind{send: func(raw []byte, _ netip.AddrPort, _ netip.Addr) {
		msg := parsePeerBinding(bytes.Clone(raw))
		if msg == nil {
			t.Fatal("invalid outgoing STUN")
		}
		sent = append(sent, msg)
	}}}
	b.listen = session.openChannel
	_, _, err = b.Open(51821)
	if err != nil {
		t.Fatal(err)
	}
	ch := b.socket.(*sessionChannel)
	cycle, err := newProbeCycle(t.Context(), fixture.clock, fixture.profile.ID, 1, "candidate")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cycle.cancel)
	attempt, err := cycle.attempt("wire")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.beginProbe(attempt); err != nil {
		t.Fatal(err)
	}
	secret := bytes.Repeat([]byte{7}, 32)
	if err := b.startPeerBinding(attempt, "candidate", secret, true); err != nil {
		t.Fatal(err)
	}
	wire := netip.MustParseAddrPort("198.51.100.27:64012")
	probe := &pathChallenge{channel: &assignedCipher{bind: b}, assignment: b.assignment, attempt: attempt}
	checkPorts := func(received, confirmed uint32) {
		t.Helper()
		view := probe.observation("peer")
		if view == nil || view.ReceivedProbePort != received || view.ConfirmedReplyPort != confirmed {
			t.Fatalf("unexpected Direct observation: %v", view)
		}
	}
	local := netip.MustParseAddrPort(b.assignment.localEndpoint).Addr()
	request := func(key []byte, user string) *stun.Message {
		return stun.MustBuild(stun.BindingRequest, stun.TransactionID, stun.NewUsername(user), stun.MessageIntegrity(key))
	}
	ch.handleBinding(request(bytes.Repeat([]byte{9}, 32), "candidate/r"), wire, local)
	ch.handleBinding(request(secret, "candidate/i"), wire, local)
	ch.handleBinding(request(secret, "previous/r"), wire, local)
	checkPorts(0, 0)
	if cycle.udp.writes != 1 || cycle.udp.source != local || cycle.udp.authenticatedReads != 0 {
		t.Fatal("incorrect observations before authenticated reply")
	}
	if len(sent) != 1 || b.reflexive.wire.IsValid() {
		t.Fatal("invalid peer check caused a response or changed the path")
	}
	ch.handleBinding(request(secret, "candidate/r"), wire, local)
	checkPorts(64012, 0)
	if cycle.udp.authenticatedReads != 1 || cycle.udp.from != wire || cycle.udp.receivedOn != local {
		t.Fatal("authenticated binding source not recorded")
	}
	if len(sent) != 3 || b.reflexive.wire.IsValid() || sent[2].Type != stun.BindingRequest {
		t.Fatal("unverified source must receive a challenge before selection")
	}
	response := func(tx [12]byte) *stun.Message {
		return stun.MustBuild(stun.BindingSuccess, stun.NewTransactionIDSetter(tx), stun.NewUsername("candidate/r"), stun.XORMappedAddress{IP: net.IPv4(192, 0, 2, 10), Port: 12345}, stun.MessageIntegrity(secret))
	}
	ch.handleBinding(response(stun.NewTransactionID()), wire, local)
	ch.handleBinding(response(sent[2].TransactionID), netip.MustParseAddrPort("198.51.100.27:37732"), local)
	checkPorts(64012, 0)
	if b.reflexive.wire.IsValid() {
		t.Fatal("wrong transaction or source accepted")
	}
	ch.handleBinding(response(sent[2].TransactionID), wire, local)
	checkPorts(64012, 64012)
	if b.reflexive.wire != wire || b.receiveConfirmed || b.transmitConfirmed {
		t.Fatal("failed to isolate learned tuple from Direct qualification")
	}
	attempt.cancel()
	if probe.observation("peer") != nil {
		t.Fatal("canceled trial retained its ports")
	}
	count := len(sent)
	ch.handleBinding(request(secret, "candidate/r"), wire, local)
	if len(sent) != count {
		t.Fatal("expired attempt answered a peer check")
	}
}

// Model the two mappings captured on fi2. A peer-first packet reserves the
// advertised tuple; Windows then leaves through another port and neither
// endpoint admits the packets. Once that idle mapping expires, Windows can
// preserve the STUN port by opening the peer-specific mapping first.
type fi2TestNAT struct {
	last                time.Time
	mapped              uint16
	remapped, recovered bool
	reflexive           bool
	responderBehindNAT  bool
}

type translatedBind struct {
	inertBind
	send func([]byte, netip.AddrPort, netip.Addr)
}

func (b *translatedBind) writeFrom(raw []byte, to netip.AddrPort, source netip.Addr, index uint32, _ time.Time) (uint32, error) {
	b.send(raw, to, source)
	return index, nil
}

func (nat *fi2TestNAT) route(from, to netip.AddrPort, windows, server netip.AddrPort) (netip.AddrPort, bool) {
	if nat.reflexive {
		external := netip.MustParseAddrPort("198.51.100.71:4534")
		if from == windows {
			return external, to == server
		}
		return from, to == external
	}
	if nat.responderBehindNAT {
		windows, server = server, windows
	}
	const changed = 4534
	if nat.mapped == changed && time.Since(nat.last) > 2*time.Second {
		nat.mapped = 0
	}
	nat.last = time.Now()
	if nat.mapped == 0 {
		nat.mapped = windows.Port()
		if from == server {
			nat.mapped = changed
			nat.remapped = true
		} else if nat.remapped {
			nat.recovered = true
		}
	}
	// In the failed capture neither peer's packets reached the other's LAN.
	return from, nat.mapped == windows.Port() && ((from == windows && to == server) || (from == server && to == windows))
}

func TestPeerReflexiveIPAndPortRecoverDirect(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	testDirectSelectionNetwork(t, false, false, 0, backend, backend, false, nil, false, &fi2TestNAT{reflexive: true})
}

func TestFI2ReverseOpeningRecoversDirect(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	nat := new(fi2TestNAT)
	testDirectSelectionNetwork(t, false, false, 0, backend, backend, false, nil, false, nat)
}

func TestFI2ResponderBehindNATUsesFirstOpeningOrder(t *testing.T) {
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	testDirectSelectionNetwork(t, false, false, 0, backend, backend, false, nil, false, &fi2TestNAT{responderBehindNAT: true})
}

func TestProbeWriteDiagnosticRetainsNativeError(t *testing.T) {
	var obs attemptUDP
	source := netip.MustParseAddr("192.0.2.1")
	peer := netip.MustParseAddrPort("192.0.2.3:1234")
	obs.sent(source, peer, 3, &net.OpError{Op: "write", Net: "udp", Err: syscall.EACCES})
	obs.sent(source, peer, 3, nil)
	if obs.failures != 1 || obs.writes != 1 || obs.errno != syscall.EACCES ||
		obs.index != 3 || obs.source != source || obs.destination != peer {
		t.Fatal("missing failed write metadata after retry")
	}
}
