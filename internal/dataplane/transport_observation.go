package dataplane

import (
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"sort"
	"strconv"
	"time"

	"github.com/endless-net/client/api/transport"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func pendingPeerTransport(peerID string) *clientv0.PeerTransportStatus {
	return &clientv0.PeerTransportStatus{PeerId: peerID, SearchState: clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_IDLE, ReasonKey: "client.transport.awaiting_path", RequestedCryptoSuite: transport.HybridSuite}
}

// The supervisor owns the negotiation. The UDP and cipher receivers update
// their respective observations under the binding and challenge locks.
func (p *pathChallenge) observation(peerID string) *clientv0.DirectAttemptObservation {
	if p == nil || p.assignment.peer.ID != peerID {
		return nil
	}
	endpoint, err := netip.ParseAddrPort(p.assignment.peerEndpoint)
	if err != nil {
		return nil
	}
	b := p.channel.bind
	_, deadline, err := b.admit(p.attempt, endpoint)
	if err != nil {
		return nil
	}
	result := &clientv0.DirectAttemptObservation{
		AttemptId: p.attempt.cycle.id + "/" + strconv.Itoa(p.attempt.sequence),
		ExpiresAt: timestamppb.New(deadline),
	}
	b.mu.Lock()
	if b.probe != p.attempt || !p.assignment.sameProbe(b.assignment) {
		b.mu.Unlock()
		return nil
	}
	if check := b.reflexive.check; check != nil && check.attempt == p.attempt {
		result.ReceivedProbePort = uint32(check.receivedFrom.Port())
		result.ConfirmedReplyPort = uint32(check.confirmedFrom.Port())
	}
	b.mu.Unlock()
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case p.evidence != nil:
		result.EncryptedExchange = clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_CONFIRMED
	case p.sent || p.waitForPeer:
		result.EncryptedExchange = clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_AWAITING_REPLY
	}
	return result
}

func (s *directSearch) observation(peerID string, now time.Time) *clientv0.DirectAttemptObservation {
	var trial *clientv0.DirectAttemptObservation
	if n := s.negotiation; n != nil {
		trial = n.probe.observation(peerID)
		if trial.GetReceivedProbePort() != 0 || trial.GetConfirmedReplyPort() != 0 || trial.GetEncryptedExchange() == clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_CONFIRMED {
			return trial
		}
	}
	// A concurrent sweep has its own transactions. Return one coherent
	// observation, never combine a sweep port with a different trial's echo.
	for _, sweep := range s.sweeps {
		sweep.mu.Lock()
		pair, port, request := sweep.observedPair, sweep.observedPort, sweep.observedRequest
		sweep.mu.Unlock()
		if port == 0 || sweep.a.peer.ID != peerID || !sweep.active() {
			continue
		}
		remaining, err := sweep.attempt.timer.Remaining()
		if err != nil {
			continue
		}
		round := sha256.Sum256(sweep.seed[:])
		view := &clientv0.DirectAttemptObservation{
			AttemptId:          "sweep/" + hex.EncodeToString(round[:16]) + "/" + strconv.FormatUint(uint64(pair), 10),
			ExpiresAt:          timestamppb.New(minTime(now.Add(remaining), sweep.a.plan.ExpiresAt)),
			ConfirmedReplyPort: uint32(port),
		}
		if request {
			view.ReceivedProbePort = uint32(port)
		}
		return view
	}
	return trial
}

// publishTransportStatus runs on the actor. Readers receive detached public
// producer messages, never live candidate objects or parameter documents.
func (g *transportSupervisor) publishTransportStatus(now connectivity.ClockSample) {
	choices := g.outputChoices()
	primary := make(map[string]DirectPath)
	paths, _, _ := g.primary.direct.snapshot()
	for _, path := range paths {
		primary[path.PeerID] = path
	}
	measured := make(map[string]*clientv0.PathCandidate)
	result := make([]*clientv0.PeerTransportStatus, 0, len(g.snapshot.Peers))
	for _, peer := range g.snapshot.Peers {
		v := pendingPeerTransport(peer.ID)
		p := g.peers[peer.ID]
		choice, overridden := choices[peer.ID]
		if p != nil {
			switch choice {
			case peerRouteRelay:
				v.SelectedPath = clientv0.PathKind_PATH_KIND_RELAY
				v.EstablishedCryptoSuite = p.channel.establishedCryptoSuite()
				v.Engine, v.ProtocolVersion = "wireguard", "1"
				v.ReasonKey = "client.transport.relay"
				if !p.checkedRelay.Wall.IsZero() {
					v.CheckedAt = timestamppb.New(p.checkedRelay.Wall)
					measured[peer.ID] = &clientv0.PathCandidate{Kind: v.SelectedPath, Rtt: durationpb.New(p.relayRTT), CheckedAt: v.CheckedAt}
				}
			case peerRouteDirect:
				if p.direct != nil {
					v.EstablishedCryptoSuite = p.direct.establishedCryptoSuite()
					p.direct.bind.mu.Lock()
					profile := p.direct.bind.assignment.offer.Profile
					endpoint := p.direct.bind.assignment.peerEndpoint
					p.direct.bind.mu.Unlock()
					v.SelectedPath = clientv0.PathKind_PATH_KIND_DIRECT
					v.Engine, v.ProtocolVersion = profile.Engine, profile.ProtocolVersion
					v.TransportProfileId, v.TransportProfileRevision = profile.ID, profile.Revision
					v.ReasonKey = "client.transport.direct"
					sample := &clientv0.PathCandidate{Kind: v.SelectedPath, Endpoint: endpoint}
					if !p.checkedDirect.Wall.IsZero() {
						v.CheckedAt = timestamppb.New(p.checkedDirect.Wall)
						sample.Rtt, sample.CheckedAt = durationpb.New(p.directRTT), v.CheckedAt
					}
					measured[peer.ID] = sample
				}
			}
			switch {
			case p.search != nil && !p.search.finished:
				v.SearchState = clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_SEARCHING
				v.DirectAttempt = p.search.observation(peer.ID, now.Wall)
			case p.retryBlocked:
				v.SearchState = clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_EXHAUSTED
				v.ReasonKey = "client.transport.clock_unsafe"
			case p.cooldown != nil:
				if delay, err := p.cooldown.Remaining(); err == nil {
					v.SearchState = clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_BACKOFF
					v.NextSearchAt = timestamppb.New(now.Wall.Add(delay))
				}
			}
		}
		if path := primary[peer.ID]; !overridden && path.Authenticated && g.lease.Permissions().ExistingFlows {
			v.RequestedCryptoSuite, v.EstablishedCryptoSuite = path.RequestedCryptoSuite, path.EstablishedCryptoSuite
			v.SelectedPath = clientv0.PathKind_PATH_KIND_DIRECT
			v.Engine, v.ProtocolVersion = "wireguard", "1"
			v.ReasonKey = "client.transport.direct"
			v.CheckedAt = timestamppb.New(path.ConfirmedAt)
			measured[peer.ID] = &clientv0.PathCandidate{Kind: v.SelectedPath, Endpoint: path.Endpoint, CheckedAt: v.CheckedAt}
			if g.hints != nil && g.config.sessionUDP != nil && g.rememberedUDPPort == 0 && g.lease.Permissions().NewFlows {
				if port, err := g.primary.BoundPort(); err == nil {
					g.rememberDirectPort(port, path.ConfirmedAt)
				}
			}
		}
		if peer.Transport == nil || len(peer.Transport.Profiles) == 0 {
			v.DirectAttempt = nil
			v.SearchState = clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_EXHAUSTED
			v.ReasonKey = "client.transport.no_profiles"
			v.NextSearchAt = nil
			if peer.Transport != nil && peer.Transport.Availability == coordinator.TransportUnsupported {
				v.SearchState = clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_UNSUPPORTED
				v.ReasonKey = "client.transport.capabilities_incompatible"
			}
		}
		if p != nil {
			kind := peerRouteNone
			switch v.SelectedPath {
			case clientv0.PathKind_PATH_KIND_DIRECT:
				kind = peerRouteDirect
			case clientv0.PathKind_PATH_KIND_RELAY:
				kind = peerRouteRelay
			}
			if p.selectProbeWindow(kind, now) && measured[peer.ID] != nil {
				measured[peer.ID].ProbeStatistics = p.probeWindow.snapshot()
			}
		}
		v.SelectedCandidate = measured[peer.ID]
		result = append(result, v)
	}
	if g.packets != nil {
		g.packets.preference.observe(g.snapshot, result, now.Wall)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PeerId < result[j].PeerId })
	g.mu.Lock()
	var current *RelayTransport
	if g.mux != nil {
		current = g.mux.transport
	}
	if prior := g.observedRelay; prior != nil && prior != current {
		prior.mu.Lock()
		if !prior.lastHeartbeat.IsZero() {
			g.lastRelayHeartbeat = prior.lastHeartbeat
		}
		prior.mu.Unlock()
	}
	g.observedRelay, g.relayDialing = current, g.dial != nil
	g.status, g.statusCursor, g.measuredPaths = result, g.current, measured
	g.mu.Unlock()
}

// relayObservation reads the current socket independently of per-peer proofs.
func (g *transportSupervisor) relayObservation() *clientv0.LinkObservation {
	g.mu.Lock()
	defer g.mu.Unlock()
	last := g.lastRelayHeartbeat
	state := clientv0.LinkState_LINK_STATE_DISCONNECTED
	reason := "client.relay.disconnected"
	if t := g.observedRelay; t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		if !t.lastHeartbeat.IsZero() {
			last = t.lastHeartbeat
		}
		if t.ready && !t.closed {
			state, reason = clientv0.LinkState_LINK_STATE_CHECKING, "client.relay.awaiting_heartbeat"
			if !t.lastHeartbeat.IsZero() {
				// Wall time includes suspend even when the platform monotonic clock stops.
				age := t.config.Now().UTC().Sub(t.lastHeartbeat.UTC())
				if age >= 0 && age < t.config.IOTimeout {
					state, reason = clientv0.LinkState_LINK_STATE_CONNECTED, ""
				}
			}
		}
	} else if g.relayDialing {
		state, reason = clientv0.LinkState_LINK_STATE_CONNECTING, ""
		if !last.IsZero() {
			state = clientv0.LinkState_LINK_STATE_RECONNECTING
		}
	}
	result := &clientv0.LinkObservation{State: state, ReasonKey: reason}
	if !last.IsZero() {
		result.LastConfirmedAt = timestamppb.New(last)
	}
	return result
}

func (g *transportSupervisor) transportStatuses(value connectivity.Map) []*clientv0.PeerTransportStatus {
	return g.observePeerPaths(value, nil)
}

func (g *transportSupervisor) observePeerPaths(value connectivity.Map, peers []*clientv0.Peer) []*clientv0.PeerTransportStatus {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.lease.AllowsPathMap(value) || !g.lease.AllowsPathMap(g.statusCursor) {
		return nil
	}
	result := make([]*clientv0.PeerTransportStatus, len(g.status))
	for i, v := range g.status {
		result[i] = proto.Clone(v).(*clientv0.PeerTransportStatus)
		if !g.lease.Permissions().NewFlows || !g.lease.MatchesMap(g.statusCursor) {
			result[i].DirectAttempt = nil
		}
		if !g.lease.Permissions().ExistingFlows || !g.lease.AllowsPeerPath(g.statusCursor, v.PeerId) {
			result[i].DirectAttempt = nil
			result[i].SelectedPath = clientv0.PathKind_PATH_KIND_UNSPECIFIED
			result[i].SelectedCandidate = nil
			result[i].EstablishedCryptoSuite = ""
			result[i].Engine, result[i].ProtocolVersion, result[i].TransportProfileId = "", "", ""
			result[i].TransportProfileRevision = 0
			result[i].CheckedAt, result[i].NextSearchAt = nil, nil
			result[i].SearchState = clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_IDLE
			result[i].ReasonKey = "client.transport.paused"
		}
	}
	for _, peer := range peers {
		sample := g.measuredPaths[peer.Id]
		if sample == nil || !g.lease.Permissions().ExistingFlows || !g.lease.AllowsPeerPath(g.statusCursor, peer.Id) {
			continue
		}
		if sample.Kind == clientv0.PathKind_PATH_KIND_RELAY {
			peer.Candidates = append(peer.Candidates, proto.CloneOf(sample))
			continue
		}
		peer.SelectedEndpoint = sample.Endpoint
		for i, candidate := range peer.Candidates {
			if candidate.Kind == sample.Kind && candidate.Endpoint == sample.Endpoint {
				peer.Candidates[i] = proto.CloneOf(sample)
				break
			}
		}
	}
	return result
}
