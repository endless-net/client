package dataplane

import (
	"bytes"
	"net"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/stun/v3"

	"github.com/endless-net/tunnel-go/wireguard/conn"
)

type peerDatagram struct {
	raw  []byte
	from netip.AddrPort
}

// A channel borrows the network socket. Its owner may cancel a profile while
// other peers keep sending and the session keeps its NAT mapping.
type sessionChannel struct {
	session  *sessionUDP
	port     uint16
	bind     atomic.Pointer[candidateBind]
	queue    chan peerDatagram
	done     chan struct{}
	once     sync.Once
	mu       sync.Mutex
	deadline time.Time
}

func (s *sessionUDP) openChannel(port uint16) (candidateSocket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.port == 0 || port != 0 && port != s.port {
		return nil, ErrClosed
	}
	c := &sessionChannel{session: s, port: s.port, queue: make(chan peerDatagram, 8), done: make(chan struct{})}
	s.channels = append(slices.Clip(s.channels), c)
	return c, nil
}
func (c *sessionChannel) LocalAddr() net.Addr {
	return &net.UDPAddr{IP: net.IPv4zero, Port: int(c.port)}
}
func (c *sessionChannel) Close() error {
	c.session.mu.Lock()
	if i := slices.Index(c.session.channels, c); i >= 0 {
		channels := slices.Clone(c.session.channels)
		c.session.channels = slices.Delete(channels, i, i+1)
	}
	c.once.Do(func() { close(c.done) })
	c.session.mu.Unlock()
	return nil
}
func (c *sessionChannel) SetWriteDeadline(d time.Time) error {
	c.mu.Lock()
	c.deadline = d
	c.mu.Unlock()
	return nil
}

func (c *sessionChannel) ReadFromUDPAddrPort(buf []byte) (int, netip.AddrPort, error) {
	select {
	case <-c.done:
		return 0, netip.AddrPort{}, net.ErrClosed
	case p := <-c.queue:
		if len(p.raw) > len(buf) {
			return 0, p.from, ErrPacketIO
		}
		return copy(buf, p.raw), p.from, nil
	}
}

func (c *sessionChannel) source(local netip.AddrPort) netip.Addr {
	c.session.mu.Lock()
	defer c.session.mu.Unlock()
	if c.session.port != c.port || !local.IsValid() {
		return netip.Addr{}
	}
	now := time.Now()
	var source netip.Addr
	mapped := false
	for _, o := range c.session.discoveries {
		if local != o.public || !o.fresh(now) {
			continue
		}
		mapped = true
		if o.mappedSource.Is4() && (!source.IsValid() || o.mappedSource.Less(source)) {
			source = o.mappedSource
		}
	}
	if mapped {
		return source
	}
	if local.Port() == c.port {
		return local.Addr()
	}
	return netip.Addr{}
}

type sourceWriter interface {
	writeFrom([]byte, netip.AddrPort, netip.Addr, uint32, time.Time) (uint32, error)
}

func (c *sessionChannel) WriteToUDPAddrPort(buf []byte, peer netip.AddrPort) (int, error) {
	return c.writeCandidate(buf, peer, nil)
}

func (c *sessionChannel) writeCandidate(buf []byte, peer netip.AddrPort, cycle *probeCycle) (int, error) {
	b := c.bind.Load()
	if b == nil {
		return 0, net.ErrClosed
	}
	b.mu.Lock()
	local, err := netip.ParseAddrPort(b.assignment.localEndpoint)
	current := b.socket == c && b.assignment.peerEndpoint == peer.String() && !b.closed
	if b.reflexive.wire.IsValid() {
		peer = b.reflexive.wire
	}
	b.mu.Unlock()
	if err != nil || !current {
		return 0, ErrNoAuthority
	}
	c.mu.Lock()
	deadline := c.deadline
	c.mu.Unlock()
	if err := c.writeFrom(local, peer, buf, deadline, cycle); err != nil {
		return 0, err
	}
	return len(buf), nil
}

func (c *sessionChannel) writeFrom(local, peer netip.AddrPort, buf []byte, deadline time.Time, cycle *probeCycle) (err error) {
	var index uint32
	src := c.source(local)
	if cycle != nil {
		defer func() { cycle.udp.sent(src, peer, index, err) }()
	}
	if !src.Is4() {
		return ErrNoAuthority
	}
	w, ok := c.session.Bind.(sourceWriter)
	if !ok {
		return ErrConfiguration
	}
	select {
	case <-c.done:
		return net.ErrClosed
	default:
	}
	index, err = w.writeFrom(buf, peer, src, 0, deadline)
	return err
}

// Route by the negotiated local and remote endpoints. A match only selects
// an engine; candidateBind and the engine still verify admission and crypto.
func (s *sessionUDP) deliverPeer(ep conn.Endpoint, raw []byte) bool {
	s.mu.Lock()
	channels := s.channels // Registration and removal publish a new slice.
	s.mu.Unlock()
	if msg := parsePeerBinding(raw); msg != nil {
		user, _ := msg.Get(stun.AttrUsername)
		s.mu.Lock()
		sweep := s.sweeps[string(user)]
		s.mu.Unlock()
		if sweep != nil {
			if from, err := netip.ParseAddrPort(ep.DstToString()); err == nil {
				sweep.receive(msg, from, ep.SrcIP())
			}
			return true
		}
		for _, c := range channels {
			from, err := netip.ParseAddrPort(ep.DstToString())
			if err == nil && c.handleBinding(msg, from, ep.SrcIP()) {
				return true
			}
		}
		return true
	}
	if len(channels) == 0 {
		return false
	}
	remote := ep.DstToString()
	from, err := netip.ParseAddrPort(remote)
	if err != nil {
		return false
	}

	var target *sessionChannel
	var logical netip.AddrPort
	var selected *candidateBind
	confirmed, matches := false, 0
	for _, c := range channels {
		b := c.bind.Load()
		if b == nil {
			continue
		}
		b.mu.Lock()
		isConfirmed := b.receiveConfirmed
		signed, _ := netip.ParseAddrPort(b.assignment.peerEndpoint)
		wire := b.reflexive.wire
		if !wire.IsValid() {
			wire = signed
		}
		match := b.socket == c && !b.closed && wire == from && (b.probe != nil || b.receiveConfirmed)
		local, _ := netip.ParseAddrPort(b.assignment.localEndpoint)
		b.mu.Unlock()
		if !match || c.source(local) != ep.SrcIP() {
			continue
		}
		if confirmed && !isConfirmed {
			continue
		}
		if isConfirmed && !confirmed {
			matches = 0
			confirmed = true
		}
		target = c
		selected = b
		logical = signed
		matches++
	}
	if target == nil {
		return false
	}
	if matches != 1 {
		return true
	} // Drop ambiguous packets without disturbing an established channel.
	// Freeze the wire tuple before handing the first ciphertext to an engine.
	// Delayed decrypted evidence from two physical paths must never combine.
	// Empty STUN indications open the NAT filter and carry no cipher data.
	if len(raw) == 20 && raw[0] == 0 && raw[1] == 0x11 && raw[4] == 0x21 && raw[5] == 0x12 && raw[6] == 0xa4 && raw[7] == 0x42 {
		return true
	}
	selected.mu.Lock()
	defer selected.mu.Unlock()
	if selected.socket != target || selected.closed || selected.assignment.peerEndpoint != logical.String() {
		return true
	}
	wire := selected.reflexive.wire
	if !wire.IsValid() {
		wire = logical
	}
	if wire != from {
		return true
	}
	select {
	case target.queue <- peerDatagram{bytes.Clone(raw), logical}:
		selected.reflexive.frozen = true
	default:
	}
	return true
}
