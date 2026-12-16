package dataplane

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/connectivity"
)

// Keep the admission category for callers and report which check failed.
var errDirectSource = fmt.Errorf("selected UDP source unavailable: %w", ErrNoAuthority)
var errDirectConfirmation = fmt.Errorf("transmit confirmation withdrawn: %w", ErrNoAuthority)

// confirmedAdmission admits ciphertext/rekey responses for a qualified channel.
// Application output additionally requires transmitConfirmed and its captured
// epoch. Current map/profile/endpoint/lease always bound both directions.
func (b *candidateBind) confirmedAdmission(endpoint netip.AddrPort, epoch uint64) (candidateSocket, time.Time, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.confirmedAdmissionLocked(endpoint, epoch)
}

func (b *candidateBind) confirmedAdmissionLocked(endpoint netip.AddrPort, epoch uint64) (candidateSocket, time.Time, error) {
	if err := b.checkAdapterLocked(); err != nil {
		return nil, time.Time{}, err
	}
	if b.closed || b.ctx.Err() != nil || b.socket == nil {
		return nil, time.Time{}, net.ErrClosed
	}
	if !b.receiveConfirmed && !b.transmitConfirmed || b.confirmationEpoch != epoch || endpoint.String() != b.assignment.peerEndpoint {
		return nil, time.Time{}, ErrNoAuthority
	}
	if !b.endpointsReady() {
		return nil, time.Time{}, errDirectSource
	}
	sample, err := b.clock.Sample()
	if err != nil {
		return nil, time.Time{}, connectivity.ErrClock
	}
	if err := b.assignment.permission(sample.Wall, false); err != nil {
		return nil, time.Time{}, err
	}
	deadline := sample.Wall.Add(3 * time.Second)
	if expires := b.assignment.lease.Permissions().ExpiresAt; !expires.IsZero() && expires.Before(deadline) {
		deadline = expires
	}
	return b.socket, deadline, nil
}

func (b *candidateBind) sendConfirmed(raw []byte, endpoint netip.AddrPort, epoch uint64, changed <-chan struct{}, guard func(int) error) error {
	ctx, cancel := context.WithTimeout(b.ctx, 3*time.Second)
	defer cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-changed:
		return connectivity.ErrSourceChanged
	case <-b.sendGate:
	}
	defer func() { b.sendGate <- struct{}{} }()
	socket, deadline, err := b.confirmedAdmission(endpoint, epoch)
	if err != nil {
		return err
	}
	if end, ok := ctx.Deadline(); ok && end.Before(deadline) {
		deadline = end
	}
	if socket.SetWriteDeadline(deadline) != nil {
		return ErrPacketIO
	}
	if _, _, err := b.confirmedAdmission(endpoint, epoch); err != nil {
		return err
	}
	if guard != nil {
		if err := guard(len(raw)); err != nil {
			return err
		}
	}
	if _, _, err := b.confirmedAdmission(endpoint, epoch); err != nil {
		return err
	}
	// A pause and resume can complete while this ciphertext waits. Current
	// permission alone would admit the old write under the renewed source.
	select {
	case <-changed:
		return connectivity.ErrSourceChanged
	default:
	}
	count, err := socket.WriteToUDPAddrPort(raw, endpoint)
	if err != nil || count != len(raw) {
		return ErrPacketIO
	}
	_, _, err = b.confirmedAdmission(endpoint, epoch)
	return err
}

func (b *candidateBind) transmitEpoch() (uint64, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	epoch := b.confirmationEpoch
	if !b.transmitConfirmed {
		return 0, errDirectConfirmation
	}
	address, err := netip.ParseAddrPort(b.assignment.peerEndpoint)
	if err != nil {
		return 0, ErrNoAuthority
	}
	if _, _, err := b.confirmedAdmissionLocked(address, epoch); err != nil {
		return 0, err
	}
	return epoch, nil
}
func (b *candidateBind) transmitCurrent(epoch uint64) bool {
	current, err := b.transmitEpoch()
	return err == nil && current == epoch
}

func (c *assignedCipher) Activate(value *directActivation) error {
	c.updateMu.Lock()
	defer c.updateMu.Unlock()
	if value == nil || value.direct != c {
		return ErrNoAuthority
	}
	if err := value.check(); err != nil {
		return err
	}
	return c.activateChecked(value, nil)
}

// The caller holds updateMu and has validated the bilateral commit. This last
// step can fail before consuming the token, but cannot fail once it grants TX.
func (c *assignedCipher) activateChecked(value *directActivation, enable func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	c.bind.mu.Lock()
	defer c.bind.mu.Unlock()
	changed := c.bind.assignment.lease.PeerSignal(c.bind.assignment.peer.ID)
	if err := c.activationCurrentLocked(value, changed); err != nil {
		return err
	}
	if value.used.Load() || c.bind.adapterSocket != nil && enable == nil {
		return ErrNoAuthority
	}
	if enable != nil {
		if err := enable(); err != nil {
			return err
		}
		// Native policy operations can outlive the challenge or span a pause
		// and resume. The platform caller rolls its OS transaction back if
		// this commit fails; fence the candidate socket before releasing it.
		if err := c.activationCurrentLocked(value, changed); err != nil {
			c.bind.adapterProbeOnly = true
			c.cancel()
			return err
		}
	}
	// updateMu serializes every consumer of this channel's activation.
	value.used.Store(true)
	c.bind.receiveConfirmed = true
	c.bind.transmitConfirmed = true
	clear(c.bind.lastHandshake)
	c.bind.lastHandshake, c.bind.handshakeAttempt = nil, nil
	c.bind.confirmationEpoch++
	return nil
}

func (c *assignedCipher) activationCurrentLocked(value *directActivation, changed <-chan struct{}) error {
	sample, err := c.clock.Sample()
	if err != nil {
		return connectivity.ErrClock
	}
	if err := c.bind.assignment.permission(sample.Wall, true); err != nil {
		return err
	}
	if c.bind.closed || c.bind.ctx.Err() != nil || c.bind.probe != value.qualified.latest.attempt || !c.bind.endpointsReady() {
		return ErrNoAuthority
	}
	if err := value.qualified.latest.attempt.check(); err != nil {
		return err
	}
	if !c.bind.assignment.sameProbe(value.qualified.stability.assignment) {
		return ErrNoAuthority
	}
	select {
	case <-changed:
		return connectivity.ErrSourceChanged
	default:
		return nil
	}
}

// AllowReceive retains a locally qualified channel while the initiator waits
// for a commit ACK. It grants no application output. The peer owner accounts
// this receiver in its existing Direct/transient engine slots; it is not an
// unbounded collection of accepted old candidates.
func (c *assignedCipher) AllowReceive(value *directReceiveGrant) error {
	c.updateMu.Lock()
	defer c.updateMu.Unlock()
	if value == nil || value.direct != c {
		return ErrNoAuthority
	}
	if err := value.check(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	c.bind.mu.Lock()
	defer c.bind.mu.Unlock()
	sample, err := c.clock.Sample()
	if err != nil {
		return connectivity.ErrClock
	}
	if err := c.bind.assignment.permission(sample.Wall, true); err != nil {
		return err
	}
	if c.bind.closed || c.bind.ctx.Err() != nil || c.bind.probe != value.qualified.latest.attempt || !c.bind.endpointsReady() {
		return ErrNoAuthority
	}
	if err := value.qualified.latest.attempt.check(); err != nil {
		return err
	}
	if !c.bind.assignment.sameProbe(value.qualified.stability.assignment) {
		return ErrNoAuthority
	}
	if !value.used.CompareAndSwap(false, true) {
		return ErrNoAuthority
	}
	if !c.bind.receiveConfirmed {
		c.bind.receiveConfirmed = true
		if !c.bind.adapterProbeOnly {
			clear(c.bind.lastHandshake)
			c.bind.lastHandshake, c.bind.handshakeAttempt = nil, nil
		}
		c.bind.confirmationEpoch++
	}
	return nil
}

func (c *assignedCipher) QueueApplication(raw []byte) error { return c.queueApplication(raw, nil) }

func (c *assignedCipher) queueApplication(raw []byte, routeGuard func() bool) error {
	epoch, err := c.bind.transmitEpoch()
	if err != nil {
		return err
	}
	c.bind.mu.Lock()
	a := c.bind.assignment
	c.bind.mu.Unlock()
	end, err := peerPacketDeadline(a, a.resources, a.transit, raw, true)
	if err != nil {
		return err
	}
	ip := a.resourceIP(raw, true)
	guard := func() bool {
		return c.bind.transmitCurrent(epoch) && a.resourceCurrent(end, ip) && (routeGuard == nil || routeGuard())
	}
	if err := c.cipher.queueChecked(raw, false, guard); err != nil {
		return err
	}
	if !guard() {
		return ErrNoAuthority
	}
	return nil
}

func (b *candidateBind) controlAllowed(value transport.Control, incoming bool) error {
	b.mu.Lock()
	known := b.receiveConfirmed || b.transmitConfirmed
	b.mu.Unlock()
	if !known {
		return ErrNoAuthority
	}
	return b.controlBindingAllowed(value, incoming)
}

func (b *candidateBind) controlBindingAllowed(value transport.Control, incoming bool) error {
	if transport.ValidateControl(value) != nil {
		return ErrNoAuthority
	}
	b.mu.Lock()
	a := b.assignment
	b.mu.Unlock()
	sample, err := b.clock.Sample()
	if err != nil {
		return connectivity.ErrClock
	}
	if err := a.permission(sample.Wall, true); err != nil {
		return err
	}
	localID, peerID := a.plan.LocalNodeID, a.plan.PeerNodeID
	localKey, peerKey := a.plan.LocalPublicKey, a.plan.PeerPublicKey
	localGen, peerGen := a.plan.LocalIntentGeneration, a.plan.PeerAdvertisement.IntentGeneration
	if incoming {
		localID, peerID = peerID, localID
		localKey, peerKey = peerKey, localKey
		localGen, peerGen = peerGen, localGen
	}
	if value.AccountID != a.plan.AccountID || value.NetworkID != a.plan.NetworkID || value.SourceNodeID != localID || value.DestinationNodeID != peerID || value.SourcePublicKey != localKey || value.DestinationPublicKey != peerKey || value.SourceGeneration != localGen || value.DestinationGeneration != peerGen || !b.revisionAllowed(value.NetworkRevision) || value.ProfileDigest != a.offer.Digest {
		return ErrNoAuthority
	}
	return nil
}

// Only a transmit-confirmed path may advertise ongoing Direct liveness.
// An isolated candidate still handles challenges through its active probe.
func (c *assignedCipher) echoConfirmed(value transport.Control) error {
	if value.Kind != transport.Challenge {
		return ErrNoAuthority
	}
	if err := c.bind.controlAllowed(value, true); err != nil {
		return err
	}
	epoch, err := c.bind.transmitEpoch()
	if err != nil {
		return err
	}
	reply := replyControl(value, transport.Echo)
	c.bind.mu.Lock()
	a := c.bind.assignment
	c.bind.mu.Unlock()
	source, destination, err := a.controlAddresses()
	if err != nil {
		return err
	}
	raw, err := controlPacket(source, destination, reply)
	if err != nil {
		return err
	}
	if err := c.cipher.queueChecked(raw, true, func() bool { return c.bind.transmitCurrent(epoch) }); err != nil {
		return err
	}
	return c.bind.controlAllowed(reply, false)
}

func (c *assignedCipher) withdrawDirect() {
	c.stopRoutedAdapter()
	c.bind.mu.Lock()
	c.bind.transmitConfirmed = false
	c.bind.confirmationEpoch++
	c.bind.mu.Unlock()
}
