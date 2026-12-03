package dataplane

import (
	"bytes"
	"net"
	"net/netip"

	"github.com/pion/stun/v3"
)

// Credentials are per PREPARE and arrive over the authenticated, encrypted
// Relay channel. Each direction has its own username to reject reflections.
// candidateBind.mu guards the state, including the selected wire address.
type reflexivePath struct {
	candidate string
	wire      netip.AddrPort
	frozen    bool
	check     *peerBinding
}

type peerBinding struct {
	attempt       *probeAttempt
	key           stun.MessageIntegrity
	local, remote string
	pending       netip.AddrPort
	tx            [stun.TransactionIDSize]byte
	replies       int
	// Observation only, scoped to this Binding exchange. Retries replace the
	// outstanding ordinary request without changing the route-selection checks.
	sentTo, receivedFrom, confirmedFrom netip.AddrPort
	sentTx                              [stun.TransactionIDSize]byte
}

func (b *candidateBind) startPeerBinding(p *probeAttempt, candidate string, nonce []byte, initiator bool) error {
	b.mu.Lock()
	c, ok := b.socket.(*sessionChannel)
	if !ok {
		b.mu.Unlock()
		return nil
	}
	if b.probe != p || b.closed {
		b.mu.Unlock()
		return ErrNoAuthority
	}
	if b.reflexive.candidate != candidate {
		if !b.receiveConfirmed && !b.transmitConfirmed {
			b.reflexive = reflexivePath{}
		}
		b.reflexive.candidate = candidate
	}
	local, remote := candidate+"/i", candidate+"/r"
	if !initiator {
		local, remote = remote, local
	}
	check := &peerBinding{attempt: p, key: bytes.Clone(nonce), local: local, remote: remote}
	b.reflexive.check = check
	b.mu.Unlock()
	return c.sendBindingRequest(check)
}

func (b *candidateBind) retryPeerBinding(p *probeAttempt) error {
	b.mu.Lock()
	c, ok := b.socket.(*sessionChannel)
	check := b.reflexive.check
	retry := ok && check != nil && check.attempt == p && !b.reflexive.frozen
	b.mu.Unlock()
	if !retry {
		return nil
	}
	return c.sendBindingRequest(check)
}

func (c *sessionChannel) sendBindingRequest(check *peerBinding) error {
	b := c.bind.Load()
	b.mu.Lock()
	a := b.assignment
	b.mu.Unlock()
	observed := c.session.observedSweepPort(a)
	b.mu.Lock()
	dest, err := netip.ParseAddrPort(a.peerEndpoint)
	tx := stun.NewTransactionID()
	if b.reflexive.wire.IsValid() {
		dest = b.reflexive.wire
	} else if observed.IsValid() && (!check.pending.IsValid() || check.pending == observed) {
		if !check.pending.IsValid() {
			check.pending, check.tx = observed, tx
		}
		dest, tx = observed, check.tx
	}
	check.sentTo, check.sentTx = dest, tx
	b.mu.Unlock()
	if err != nil {
		return ErrNoAuthority
	}
	msg, err := stun.Build(stun.BindingRequest, stun.NewTransactionIDSetter(tx), stun.NewUsername(check.local), check.key)
	if err != nil {
		return err
	}
	return c.writeBinding(check, dest, msg.Raw)
}

func (c *sessionChannel) writeBinding(check *peerBinding, dest netip.AddrPort, raw []byte) error {
	b := c.bind.Load()
	select {
	case <-check.attempt.ctx.Done():
		return ErrNoAuthority
	case <-b.ctx.Done():
		return ErrClosed
	case <-b.sendGate:
	}
	defer func() { b.sendGate <- struct{}{} }()
	b.mu.Lock()
	peer, err := netip.ParseAddrPort(b.assignment.peerEndpoint)
	local, localErr := netip.ParseAddrPort(b.assignment.localEndpoint)
	current := b.socket == c && b.reflexive.check == check
	b.mu.Unlock()
	if err != nil || localErr != nil || !current {
		return ErrNoAuthority
	}
	_, deadline, err := b.admit(check.attempt, peer)
	if err != nil {
		return err
	}
	if err := check.attempt.chargeDatagram(len(raw)); err != nil {
		return err
	}
	return c.writeFrom(local, dest, raw, deadline, check.attempt.cycle)
}

// A request authenticates the peer but its UDP source can be spoofed. Probe
// that tuple with a fresh transaction before using it for encrypted traffic.
func (c *sessionChannel) handleBinding(msg *stun.Message, from netip.AddrPort, dst netip.Addr) bool {
	b := c.bind.Load()
	if b == nil {
		return false
	}
	b.mu.Lock()
	check := b.reflexive.check
	if check == nil || b.probe != check.attempt || b.closed || b.socket != c {
		b.mu.Unlock()
		return false
	}
	user, _ := msg.Get(stun.AttrUsername)
	if string(user) != check.remote {
		b.mu.Unlock()
		return false
	}
	local, _ := netip.ParseAddrPort(b.assignment.localEndpoint)
	peer, _ := netip.ParseAddrPort(b.assignment.peerEndpoint)
	b.mu.Unlock()
	if !from.Addr().Is4() || !from.Addr().IsGlobalUnicast() || from.Port() == 0 || c.source(local) != dst {
		return true
	}
	if check.key.Check(msg) != nil {
		return true
	}
	check.attempt.cycle.udp.received(from, dst)
	if _, _, err := b.admit(check.attempt, peer); err != nil {
		return true
	}
	if check.attempt.chargeDatagram(len(msg.Raw)) != nil {
		return true
	}
	b.mu.Lock()
	if b.reflexive.check != check || b.probe != check.attempt || check.attempt.check() != nil {
		b.mu.Unlock()
		return true
	}
	if msg.Type == stun.BindingSuccess {
		if (from == check.sentTo && msg.TransactionID == check.sentTx) ||
			(from == check.pending && msg.TransactionID == check.tx) {
			check.confirmedFrom = from
			if check.receivedFrom != from {
				check.receivedFrom = netip.AddrPort{}
			}
		}
		if !b.reflexive.frozen && !b.receiveConfirmed && !b.transmitConfirmed && check.pending == from && check.tx == msg.TransactionID {
			b.reflexive.wire = from
			b.reflexive.frozen = true
			check.pending = netip.AddrPort{}
		}
		b.mu.Unlock()
		return true
	}
	if !check.confirmedFrom.IsValid() || from == check.confirmedFrom {
		check.receivedFrom = from
	}
	if check.replies >= 4 {
		b.mu.Unlock()
		return true
	}
	check.replies++
	challenge := !b.reflexive.frozen && !b.receiveConfirmed && !b.transmitConfirmed && from != peer && (!check.pending.IsValid() || check.pending == from)
	if challenge && !check.pending.IsValid() {
		check.pending = from
		check.tx = stun.NewTransactionID()
	}
	tx := check.tx
	b.mu.Unlock()
	mapped := stun.XORMappedAddress{IP: net.IP(from.Addr().AsSlice()), Port: int(from.Port())}
	reply, err := stun.Build(stun.BindingSuccess, stun.NewTransactionIDSetter(msg.TransactionID), stun.NewUsername(check.local), mapped, check.key)
	if err == nil {
		_ = c.writeBinding(check, from, reply.Raw)
	}
	if challenge {
		req, err := stun.Build(stun.BindingRequest, stun.NewTransactionIDSetter(tx), stun.NewUsername(check.local), check.key)
		if err == nil {
			_ = c.writeBinding(check, from, req.Raw)
		}
	}
	return true
}

func parsePeerBinding(raw []byte) *stun.Message {
	if len(raw) < 20 || len(raw) > 256 || !stun.IsMessage(raw) {
		return nil
	}
	msg := &stun.Message{Raw: raw}
	if msg.Decode() != nil || int(msg.Length)+20 != len(raw) {
		return nil
	}
	a := msg.Attributes
	switch msg.Type {
	case stun.BindingRequest:
		if len(a) != 2 {
			return nil
		}
	case stun.BindingSuccess:
		if len(a) != 3 || a[1].Type != stun.AttrXORMappedAddress {
			return nil
		}
	default:
		return nil
	}
	if a[0].Type != stun.AttrUsername || a[len(a)-1].Type != stun.AttrMessageIntegrity {
		return nil
	}
	return msg
}
