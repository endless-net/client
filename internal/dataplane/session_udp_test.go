//go:build integration && (linux || windows)

package dataplane

import (
	"encoding/binary"
	"errors"

	"net"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/tunnel-go/wireguard/conn"
)

func TestActualSessionBindFallsBackFromBusyCachedPort(t *testing.T) {
	holder, err := openNetworkUDP(0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = holder.Close() })
	busy := holder.LocalAddr().(*net.UDPAddr).AddrPort().Port()
	socket := &sessionUDP{Bind: &networkBind{}, preferredPort: busy}
	t.Cleanup(func() { _ = socket.Close() })
	if _, port, err := socket.Open(busy); !errors.Is(err, errUDPPortUnavailable) || port != 0 {
		t.Fatalf("explicit busy port %d: opened %d, err=%v", busy, port, err)
	}
	if _, port, err := socket.Open(0); err != nil || port == 0 || port == busy {
		t.Fatalf("cached busy port %d: opened %d, err=%v", busy, port, err)
	}
}

func TestSessionSocketSTUNAndTwoPeerChannels(t *testing.T) {
	openPeer := func() *net.UDPConn {
		t.Helper()
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		return c
	}
	server := openPeer()
	s := &sessionUDP{Bind: &networkBind{}}
	fns, port, err := s.Open(0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		slab := make([]byte, 65535)
		p := make([]conn.ReceivedPacket, 1)
		for {
			if _, err := fns[0](slab, p); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { _ = s.Close(); <-finished })
	s.discover(server.LocalAddr().(*net.UDPAddr).AddrPort())
	packet := make([]byte, 1500)
	n, from, err := server.ReadFromUDPAddrPort(packet)
	if err != nil || n != 20 || from.Port() != port {
		t.Fatalf("binding from %v on %d: %v", from, port, err)
	}
	reply := make([]byte, 32)
	copy(reply, packet[:20])
	binary.BigEndian.PutUint16(reply[:2], 0x101)
	binary.BigEndian.PutUint16(reply[2:4], 12)
	binary.BigEndian.PutUint16(reply[20:22], 0x20)
	binary.BigEndian.PutUint16(reply[22:24], 8)
	reply[25] = 1
	binary.BigEndian.PutUint16(reply[26:28], 40001^0x2112)
	binary.BigEndian.PutUint32(reply[28:], 0xc0000201^0x2112a442)
	if _, err := server.WriteToUDPAddrPort(reply, from); err != nil {
		t.Fatal(err)
	}
	mapped := netip.MustParseAddrPort("192.0.2.1:40001")
	until := time.Now().Add(time.Second * 3)
	for !slices.Equal(s.mappings(), []netip.AddrPort{mapped}) && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
	}
	if !slices.Equal(s.mappings(), []netip.AddrPort{mapped}) {
		t.Fatal("STUN response did not reach shared socket")
	}

	openChannel := func(remote *net.UDPConn) *sessionChannel {
		t.Helper()
		socket, err := s.openChannel(0)
		if err != nil {
			t.Fatal(err)
		}
		ch := socket.(*sessionChannel)
		ch.bind.Store(&candidateBind{assignment: candidateAssignment{localEndpoint: mapped.String(), peerEndpoint: remote.LocalAddr().String()}, socket: ch, receiveConfirmed: true})
		return ch
	}
	exchange := func(c *sessionChannel, remote *net.UDPConn, tag string) {
		t.Helper()
		ap := remote.LocalAddr().(*net.UDPAddr).AddrPort()
		if _, err := c.WriteToUDPAddrPort([]byte(tag), ap); err != nil {
			t.Fatal(err)
		}
		n, src, err := remote.ReadFromUDPAddrPort(packet)
		if err != nil || src != from || string(packet[:n]) != tag {
			t.Fatalf("peer received %q from %v, STUN saw %v: %v", packet[:n], src, from, err)
		}
		if _, err := remote.WriteToUDPAddrPort([]byte(tag), src); err != nil {
			t.Fatal(err)
		}
		select {
		case p := <-c.queue:
			if string(p.raw) != tag || p.from != ap {
				t.Fatal("wrong channel")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("peer response not routed")
		}
	}
	a, b := openPeer(), openPeer()
	first, second := openChannel(a), openChannel(b)
	// A simultaneous probe for the same tuple must leave the current
	// confirmed receive path usable while the replacement is evaluated.
	spare := openChannel(a)
	candidate := spare.bind.Load()
	candidate.mu.Lock()
	candidate.receiveConfirmed = false
	candidate.probe = new(probeAttempt)
	candidate.mu.Unlock()
	exchange(first, a, "first")
	_ = spare.Close()
	exchange(second, b, "second")
	_ = first.Close()
	exchange(second, b, "still open")
	_ = second.Close()
	if !slices.Equal(s.mappings(), []netip.AddrPort{mapped}) {
		t.Fatal("profile cleanup lost STUN mapping")
	}
	other := openPeer()
	primaryAddr := server.LocalAddr().(*net.UDPAddr).AddrPort()
	otherAddr := other.LocalAddr().(*net.UDPAddr).AddrPort()
	s.discover(otherAddr, primaryAddr)
	n, secondFrom, err := other.ReadFromUDPAddrPort(packet)
	if err != nil || n != 20 || secondFrom != from {
		t.Fatalf("second STUN saw %v, first saw %v: %v", secondFrom, from, err)
	}
	otherEP, err := s.ParseEndpoint(otherAddr.String())
	if err != nil {
		t.Fatal(err)
	}
	if !s.acceptSTUN(otherEP, reply) || len(s.mappings()) != 1 {
		t.Fatal("second server accepted first server's transaction")
	}
	secondReply := slices.Clone(reply)
	copy(secondReply[8:20], packet[8:20])
	binary.BigEndian.PutUint16(secondReply[26:28], 40002^0x2112)
	if _, err := other.WriteToUDPAddrPort(secondReply, secondFrom); err != nil {
		t.Fatal(err)
	}
	want := []netip.AddrPort{mapped, netip.MustParseAddrPort("192.0.2.1:40002")}
	until = time.Now().Add(3 * time.Second)
	for !slices.Equal(s.mappings(), want) && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
	}
	if !slices.Equal(s.mappings(), want) {
		t.Fatalf("two STUN servers yielded %v, want %v", s.mappings(), want)
	}
	g := transportSupervisor{generation: 1}
	for _, profile := range transportAdvertisement(g.generation).ProposedProfiles {
		digest, err := transport.ProfileDigest(profile)
		if err != nil {
			t.Fatal(err)
		}
		g.listeners = append(g.listeners, preparedListener{id: profile.ID, digest: digest, port: port})
	}
	g.config.sessionUDP = s
	ad := g.advertisement()
	if len(ad.Endpoints) != 4 || !announcementFits(ad) {
		t.Fatalf("missing endpoints in %v", ad.Endpoints)
	}
	for i, ep := range ad.Endpoints {
		if ep.Endpoint != want[i%2].String() || ep.ProfileID != g.listeners[i/2].id {
			t.Fatal(ad.Endpoints)
		}
	}
	// Renew only the second observation; both servers now see the same mapping.
	s.mu.Lock()
	s.discoveries[otherAddr].requested = time.Time{}
	s.mu.Unlock()
	s.discover(primaryAddr, otherAddr)
	n, _, err = other.ReadFromUDPAddrPort(packet)
	if err != nil || n != 20 {
		t.Fatal("missing renewal", err)
	}
	copy(secondReply[8:20], packet[8:20])
	copy(secondReply[26:28], reply[26:28])
	if !s.acceptSTUN(otherEP, secondReply) || !slices.Equal(s.mappings(), want[:1]) || len(g.advertisement().Endpoints) != 2 {
		t.Fatal("duplicate mapping was not coalesced", s.mappings())
	}
	s.mu.Lock()
	s.discoveries[primaryAddr].observed = time.Now().Add(-2 * stunMappingTTL)
	s.mu.Unlock()
	if !slices.Equal(s.mappings(), want[:1]) {
		t.Fatal("expiry of first observation removed live second observation")
	}
	s.discover(primaryAddr)
	if len(s.mappings()) != 0 {
		t.Fatal("removed STUN server still contributes an observation")
	}
	// Reuse the same server and socket after an interface change. A response
	// to the old transaction cannot restore the withdrawn address.
	s.networkChanged(nil, nil)
	s.discover(server.LocalAddr().(*net.UDPAddr).AddrPort())
	n, renewed, err := server.ReadFromUDPAddrPort(packet)
	if err != nil || n != 20 || renewed != from {
		t.Fatalf("renewal from %v: %v", renewed, err)
	}
	endpoint, err := s.ParseEndpoint(server.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	if !s.acceptSTUN(endpoint, reply) || len(s.mappings()) != 0 {
		t.Fatal("old transaction restored mapping")
	}
	copy(reply[8:20], packet[8:20])
	binary.BigEndian.PutUint16(reply[26:28], 40002^0x2112)
	if !s.acceptSTUN(endpoint, reply) || !slices.Equal(s.mappings(), []netip.AddrPort{netip.MustParseAddrPort("192.0.2.1:40002")}) {
		t.Fatal("new mapping was not accepted")
	}
	s.mu.Lock()
	s.discoveries[server.LocalAddr().(*net.UDPAddr).AddrPort()].observed = time.Now().Add(-31 * time.Second)
	s.mu.Unlock()
	if len(s.mappings()) != 0 {
		t.Fatal("expired mapping remained visible")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	<-finished
	reopened, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: int(port)})
	if err != nil {
		t.Fatalf("session retained port %d: %v", port, err)
	}
	defer reopened.Close()
	if s.acceptSTUN(endpoint, reply) || len(s.mappings()) != 0 {
		t.Fatal("stopped session accepted stale reply")
	}
}

func TestTwoEncryptedPeersOneNetworkPort(t *testing.T) {
	var sessions map[string]*sessionUDP
	primaries := make(map[string]*openedNetworkBind)
	links := threePeerLinks{openSessions: func(t *testing.T, fixtures []*candidateFixture) map[string]*sessionUDP {
		sessions = make(map[string]*sessionUDP)
		local := physicalTestIPv4(t)
		server, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(local, 0)))
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		if err := server.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		endpoints := make(map[string]string)
		for _, f := range fixtures {
			s := &sessionUDP{Bind: &networkBind{}}
			fns, port, err := s.Open(0)
			if err != nil {
				t.Fatal(err)
			}
			sessions[f.snapshot.Node.ID] = s
			s.discover(server.LocalAddr().(*net.UDPAddr).AddrPort())
			var binding [20]byte
			n, observed, err := server.ReadFromUDPAddrPort(binding[:])
			if err != nil || n != len(binding) || binary.BigEndian.Uint16(binding[:2]) != 1 || observed != netip.AddrPortFrom(local, port) {
				t.Fatalf("%s: STUN observed %v, bound %v:%d: %v", f.snapshot.Node.ID, observed, local, port, err)
			}
			endpoints[f.snapshot.Node.ID] = observed.String()
			primaries[f.snapshot.Node.ID] = &openedNetworkBind{Bind: s, receivers: fns, port: port}
			t.Cleanup(func() { _ = s.Close() })
		}
		for _, f := range fixtures {
			ep := endpoints[f.snapshot.Node.ID]
			for i := range f.snapshot.Node.Transport.Endpoints {
				f.snapshot.Node.Transport.Endpoints[i].Endpoint = ep
			}
			for i := range f.snapshot.Peers {
				p := &f.snapshot.Peers[i]
				peer := endpoints[p.ID]
				p.Endpoint = peer
				for j := range p.Transport.PeerAdvertisement.Endpoints {
					p.Transport.PeerAdvertisement.Endpoints[j].Endpoint = peer
				}
				for j := range p.Transport.Profiles {
					o := &p.Transport.Profiles[j]
					o.LocalEndpoints = []string{ep}
					o.PeerEndpoints = []string{peer}
				}
			}
		}
		return sessions
	}, primary: func(id string) (conn.Bind, uint16) { p := primaries[id]; return p, p.port }, disconnectFirst: func() { _ = sessions["peer"].Close() }}
	backend := searchTestBackend{newTransportBudget, (*peerCipher)(nil)}
	testThreeSearchPeers(t, backend, (*peerCipher)(nil), backend, links)
}

// For this signed-map fixture the port must be known before creating peer
// snapshots. Transfer the already-open bind to the ordinary primary engine.
type openedNetworkBind struct {
	conn.Bind
	receivers []conn.ReceiveFunc
	port      uint16
	owned     bool
}

func (b *openedNetworkBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	if b.receivers != nil && port == b.port {
		r := b.receivers
		b.receivers = nil
		b.owned = true
		return r, port, nil
	}
	return b.Bind.Open(port)
}
func (b *openedNetworkBind) Close() error {
	if !b.owned {
		return nil
	}
	return b.Bind.Close()
}
