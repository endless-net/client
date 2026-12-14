package dataplane

import (
	"context"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/pion/stun/v3"
)

// A sweep borrows the session socket. Each STUN transaction is bound to the
// exact signed tuple and to a random secret for this round. A response only
// schedules normal candidate negotiation; it cannot grant traffic authority.
type pairSweep struct {
	lanOnly               bool
	retryLAN              bool
	channel               sessionChannel
	a                     candidateAssignment
	cycle                 *probeCycle
	attempt               *probeAttempt
	fence                 <-chan struct{}
	key                   stun.MessageIntegrity
	localName, remoteName string
	seed                  [32]byte
	notify                func()
	mu                    sync.Mutex
	ready                 []uint32
	seen                  map[uint32]bool
	ports                 map[uint32]sweepPort
	observedPair          uint32
	observedPort          uint16
	observedRequest       bool
}

func (s *directSearch) stopSweeps() {
	for _, r := range s.sweeps {
		r.cycle.cancel()
	}
	s.sweeps = nil
	s.swept = false
}

func newPairSweep(socket *sessionUDP, a candidateAssignment, private []byte, cycle *probeCycle, notify func()) (*pairSweep, error) {
	raw, err := peerPublicKey(a.local, a.peer, private)
	if err != nil {
		return nil, err
	}
	priv, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil {
		return nil, err
	}
	pub, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return nil, err
	}
	shared, err := priv.ECDH(pub)
	if err != nil {
		return nil, err
	}
	first, second := a.plan.LocalNodeID, a.plan.PeerNodeID
	gen1, gen2 := a.plan.LocalIntentGeneration, a.plan.PeerAdvertisement.IntentGeneration
	initiator := first < second
	if !initiator {
		first, second = second, first
		gen1, gen2 = gen2, gen1
	}
	derive := func(label string) []byte {
		h := hmac.New(sha256.New, shared)
		_, _ = fmt.Fprintf(h, "EndlessNet/pair-sweep/v1/%s/%s/%s/%s/%s/%d/%d/%s", label, a.plan.AccountID, a.plan.NetworkID, first, second, gen1, gen2, a.offer.Digest)
		return h.Sum(nil)
	}
	name := "sw/" + hex.EncodeToString(derive("dispatch")[:16])
	attempt, err := cycle.attempt("sweep")
	if err != nil {
		return nil, err
	}
	r := &pairSweep{a: a, cycle: cycle, attempt: attempt, fence: a.lease.PeerSignal(a.peer.ID), key: derive("integrity"), localName: name + "/i", remoteName: name + "/r", notify: notify, seen: make(map[uint32]bool)}
	if !initiator {
		r.localName, r.remoteName = r.remoteName, r.localName
	}
	if _, err = rand.Read(r.seed[:]); err != nil {
		return nil, err
	}
	socket.mu.Lock()
	defer socket.mu.Unlock()
	if socket.port == 0 {
		return nil, ErrClosed
	}
	r.channel.session, r.channel.port = socket, socket.port
	if socket.sweeps == nil {
		socket.sweeps = make(map[string]*pairSweep)
	}
	socket.sweeps[r.remoteName] = r
	return r, nil
}

func (r *pairSweep) ordinal(i, j int) uint32 {
	if r.a.plan.LocalNodeID < r.a.plan.PeerNodeID {
		return uint32(i*len(r.a.offer.PeerEndpoints) + j)
	}
	return uint32(j*len(r.a.offer.LocalEndpoints) + i)
}

func (r *pairSweep) transaction(ordinal uint32) (id [stun.TransactionIDSize]byte) {
	h := hmac.New(sha256.New, r.seed[:])
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], ordinal)
	h.Write(buf[:])
	copy(id[:], h.Sum(nil))
	return
}

func (r *pairSweep) active() bool {
	select {
	case <-r.fence:
		return false
	default:
	}
	sample, err := r.cycle.clock.Sample()
	return err == nil && r.attempt.check() == nil && r.a.permission(sample.Wall, true) == nil && r.a.lease.ExpiryCurrent(r.a.mapValue, r.a.plan.ExpiresAt, sample.Wall)
}

func (r *pairSweep) write(local, peer netip.AddrPort, raw []byte) error {
	if !r.active() {
		return ErrNoAuthority
	}
	if err := r.attempt.chargeDatagram(len(raw)); err != nil {
		return err
	}
	deadline, _ := r.attempt.ctx.Deadline()
	return r.channel.writeFrom(local, peer, raw, deadline, nil)
}

// Send a whole pass without waiting for any network response.
func (r *pairSweep) pass() { r.sendPairs(r.lanOnly) }

func (r *pairSweep) sendPairs(lanOnly bool) {
	sent, failed := 0, 0
	for i, l := range r.a.offer.LocalEndpoints {
		if lanOnly && !lanEndpoint(l) {
			continue
		}
		local, err := netip.ParseAddrPort(l)
		if err != nil || !r.channel.source(local).Is4() {
			failed += len(r.a.offer.PeerEndpoints)
			continue
		}
		for j, p := range r.a.offer.PeerEndpoints {
			if !r.active() {
				return
			}
			if lanOnly && !lanEndpoint(p) {
				continue
			}
			peer, err := netip.ParseAddrPort(p)
			if err != nil {
				failed++
				continue
			}
			ordinal := r.ordinal(i, j)
			r.mu.Lock()
			pending := r.ports[ordinal]
			r.mu.Unlock()
			if pending.endpoint.IsValid() && !pending.verified {
				r.sendPortChallenge(local, pending)
			}
			msg, err := stun.Build(stun.BindingRequest, stun.NewTransactionIDSetter(r.transaction(ordinal)), stun.NewUsername(r.localName), r.key)
			if err != nil || r.write(local, peer, msg.Raw) != nil {
				failed++
			} else {
				sent++
			}
		}
	}
	if log := r.channel.session.logger; log != nil {
		log.Info("client.transport.pair_sweep", "peer_node_id", r.a.peer.ID, "profile_id", r.a.offer.Profile.ID, "stage", "sent", "sent_pairs", sent, "failed_pairs", failed, "attempt_timeout_ms", directAttemptTimeout.Milliseconds(), "cycle_timeout_ms", directSearchTimeout.Milliseconds())
	}
}

func (r *pairSweep) run() {
	started := time.Now()
	defer func() {
		s := r.channel.session
		s.mu.Lock()
		if s.sweeps[r.remoteName] == r {
			delete(s.sweeps, r.remoteName)
		}
		s.mu.Unlock()
		if log := s.logger; log != nil {
			r.mu.Lock()
			count := len(r.seen)
			r.mu.Unlock()
			reason := "authority_changed"
			if err := r.attempt.check(); err != nil {
				reason = directAttemptReason(err)
			}
			log.Info("client.transport.pair_sweep", "peer_node_id", r.a.peer.ID, "profile_id", r.a.offer.Profile.ID, "stage", "finished", "reachable_pairs", count, "elapsed_ms", time.Since(started).Milliseconds(), "reason", reason)
		}
	}()
	// The peer may register its sweep just after the first datagram.
	// Give LAN one more chance before opening public fallback.
	var retry <-chan time.Time
	if r.retryLAN {
		timer := time.NewTimer(lanPriorityWindow / 2)
		defer timer.Stop()
		retry = timer.C
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	r.pass()
	for r.active() {
		select {
		case <-r.attempt.ctx.Done():
			return
		case <-r.fence:
			return
		case <-retry:
			retry = nil
			r.sendPairs(true)
		case <-ticker.C:
			r.pass()
		}
	}
}

// One return-path challenge per signed pair and round. Its response can
// nominate the pair, but only a separate peer binding may select a wire path.
type sweepPort struct {
	endpoint netip.AddrPort
	tx       [stun.TransactionIDSize]byte
	verified bool
}

func (r *pairSweep) checkPort(local, from netip.AddrPort, ordinal uint32, msg *stun.Message) bool {
	r.mu.Lock()
	port, exists := r.ports[ordinal]
	if msg.Type == stun.BindingSuccess {
		valid := exists && port.endpoint == from && port.tx == msg.TransactionID
		if valid {
			port.verified = true
			r.ports[ordinal] = port
		}
		r.mu.Unlock()
		return valid
	}
	if exists || len(r.ports) >= maxProbeEntries {
		r.mu.Unlock()
		return false
	}
	if r.ports == nil {
		r.ports = make(map[uint32]sweepPort)
	}
	port = sweepPort{endpoint: from, tx: stun.NewTransactionID()}
	r.ports[ordinal] = port
	r.mu.Unlock()
	r.sendPortChallenge(local, port)
	return false
}

func (r *pairSweep) sendPortChallenge(local netip.AddrPort, port sweepPort) {
	req, err := stun.Build(stun.BindingRequest, stun.NewTransactionIDSetter(port.tx), stun.NewUsername(r.localName), r.key)
	if err == nil {
		_ = r.write(local, port.endpoint, req.Raw)
	}
}

func (s *sessionUDP) observedSweepPort(a candidateAssignment) netip.AddrPort {
	s.mu.Lock()
	var match *pairSweep
	for _, r := range s.sweeps {
		if r.a.lease == a.lease && r.a.offer.Profile.ID == a.offer.Profile.ID && r.a.sameChannel(a) {
			match = r
			break
		}
	}
	s.mu.Unlock()
	if match == nil || !match.active() {
		return netip.AddrPort{}
	}
	i := slices.Index(match.a.offer.LocalEndpoints, a.localEndpoint)
	j := slices.Index(match.a.offer.PeerEndpoints, a.peerEndpoint)
	if i < 0 || j < 0 {
		return netip.AddrPort{}
	}
	match.mu.Lock()
	defer match.mu.Unlock()
	port := match.ports[match.ordinal(i, j)]
	if port.verified {
		return port.endpoint
	}
	return netip.AddrPort{}
}

func (r *pairSweep) receive(msg *stun.Message, from netip.AddrPort, dst netip.Addr) {
	if !dst.Is4() || !from.Addr().Is4() {
		return
	}
	j := slices.Index(r.a.offer.PeerEndpoints, from.String())
	changedPort := j < 0
	if changedPort {
		if !from.Addr().IsGlobalUnicast() || from.Port() == 0 {
			return
		}
		j = slices.IndexFunc(r.a.offer.PeerEndpoints, func(value string) bool {
			signed, err := netip.ParseAddrPort(value)
			return err == nil && signed.Addr() == from.Addr()
		})
	}
	if j < 0 || !r.active() || r.key.Check(msg) != nil || r.attempt.chargeDatagram(len(msg.Raw)) != nil {
		return
	}
	for i, addr := range r.a.offer.LocalEndpoints {
		local, err := netip.ParseAddrPort(addr)
		if err != nil || r.channel.source(local) != dst {
			continue
		}
		ordinal := r.ordinal(i, j)
		if msg.Type == stun.BindingRequest {
			mapped := stun.XORMappedAddress{IP: net.IP(from.Addr().AsSlice()), Port: int(from.Port())}
			reply, err := stun.Build(stun.BindingSuccess, stun.NewTransactionIDSetter(msg.TransactionID), stun.NewUsername(r.localName), mapped, r.key)
			if err == nil {
				_ = r.write(local, from, reply.Raw)
			}
			if changedPort {
				r.checkPort(local, from, ordinal, msg)
			}
			return
		}
		if changedPort {
			if !r.checkPort(local, from, ordinal, msg) {
				continue
			}
		} else if r.transaction(ordinal) != msg.TransactionID {
			continue
		}
		r.mu.Lock()
		fresh := !r.seen[ordinal] && len(r.seen) < maxProbeEntries
		// A sweep username spans rounds. Only a response to this round's
		// transaction binds observations to it. A changed-port challenge was
		// issued in response to a request from that exact tuple.
		if r.observedPort == 0 || changedPort && !r.observedRequest {
			r.observedPair, r.observedPort, r.observedRequest = ordinal, from.Port(), changedPort
		}
		if fresh {
			r.seen[ordinal] = true
			r.ready = append(r.ready, ordinal)
		}
		r.mu.Unlock()
		if fresh {
			if log := r.channel.session.logger; log != nil {
				log.Info("client.transport.pair_reachable", "peer_node_id", r.a.peer.ID, "profile_id", r.a.offer.Profile.ID, "pair_ordinal", ordinal, "local_endpoint", addr, "peer_endpoint", from.String())
			}
			if r.notify != nil {
				r.notify()
			}
		}
		return
	}
}

func multipleEndpointPairs(offers []coordinator.TransportProfileOffer) bool {
	var firstLocal, firstPeer string
	for _, offer := range offers {
		if !hasEndpointPair(offer) {
			continue
		}
		if len(offer.LocalEndpoints) > 1 || len(offer.PeerEndpoints) > 1 {
			return true
		}
		local, peer := offer.LocalEndpoints[0], offer.PeerEndpoints[0]
		if firstLocal != "" && (local != firstLocal || peer != firstPeer) {
			return true
		}
		firstLocal, firstPeer = local, peer
	}
	return false
}

func (g *transportSupervisor) checkPairSweeps(p *supervisedRelay) {
	s := p.search
	if s.finished || g.config.sessionUDP == nil {
		return
	}
	for _, r := range s.sweeps {
		select {
		case <-r.fence:
			s.stopSweeps()
		default:
			// Peers can begin their cycles at different times. Renew only
			// the lightweight round, retaining the parent clock and byte ledger.
			if errors.Is(r.attempt.check(), context.DeadlineExceeded) {
				s.stopSweeps()
			}
		}
		if !s.swept {
			break
		}
	}
	if !s.swept {
		offers := g.offers(p)
		s.swept = true
		if !multipleEndpointPairs(offers) {
			return
		}
		for _, offer := range offers {
			if !hasEndpointPair(offer) {
				continue
			}
			sample, err := g.clock.Sample()
			if err != nil {
				return
			}
			a, err := newCandidateAssignment(g.current, g.lease, p.scope.peerID, offer.Profile.ID, sample.Wall)
			if err != nil {
				continue
			}
			child, err := s.parent.child("sweep/" + offer.Profile.ID)
			if err != nil {
				continue
			}
			if s.traffic == nil {
				s.traffic = make(map[string]*probeWireBudget)
			}
			if wire := s.traffic[offer.Profile.ID]; wire != nil {
				child.wire = wire
			} else {
				s.traffic[offer.Profile.ID] = child.wire
			}
			r, err := newPairSweep(g.config.sessionUDP, a, g.private, child, g.notify)
			if err != nil {
				child.cancel()
				continue
			}
			r.lanOnly = s.improving
			r.retryLAN = s.mixedLAN && !s.improving
			s.sweeps = append(s.sweeps, r)
			g.waiters.Add(1)
			go func() { defer g.waiters.Done(); r.run() }()
		}
	}
	if s.nominated || s.rx || p.scope.localID > p.scope.peerID || s.negotiation != nil && negotiationHasProof(s.negotiation) {
		return
	}
	if s.mixedLAN || s.improving {
		if g.nominateReadyPair(p, true) || s.improving || s.waitForLAN() {
			return
		}
	}
	g.nominateReadyPair(p, false)
}

func (g *transportSupervisor) nominateReadyPair(p *supervisedRelay, lanOnly bool) bool {
	s := p.search
	for _, r := range s.sweeps {
		if !r.active() || p.spare != nil && p.spare.profileID != r.a.offer.Profile.ID {
			continue
		}
		index, ok := r.takeReady(lanOnly)
		if !ok {
			continue
		}
		a := r.a
		a.selectPair(index)
		if s.negotiation != nil && s.candidate.profileID == a.offer.Profile.ID && s.negotiation.assignment.localEndpoint == a.localEndpoint && s.negotiation.assignment.peerEndpoint == a.peerEndpoint {
			s.nominated = true
			return true
		}
		id, err := randomCandidateID()
		if err != nil {
			return true
		}
		// Recompute the ordinal against the current signed ordering. A map
		// refresh may reorder endpoints without changing the address set.
		offerIndex := slices.IndexFunc(g.offers(p), func(o coordinator.TransportProfileOffer) bool {
			return o.Digest == a.offer.Digest && o.Profile.ID == a.offer.Profile.ID
		})
		if offerIndex < 0 {
			continue
		}
		offer := g.offers(p)[offerIndex]
		local := slices.Index(offer.LocalEndpoints, a.localEndpoint)
		peer := slices.Index(offer.PeerEndpoints, a.peerEndpoint)
		if local < 0 || peer < 0 {
			continue
		}
		index = uint32(local*len(offer.PeerEndpoints) + peer)
		if s.hintPair.matches(offer, index) {
			continue
		}
		if s.candidate != nil {
			g.releaseCandidate(p, false, "reachable endpoint pair")
		}
		id = candidateIDWithOrdinal(id, index)
		if g.prepareCandidate(p, offer, id) == nil {
			s.nominated = true
		}
		return true
	}
	return false
}
