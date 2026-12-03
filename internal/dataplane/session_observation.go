package dataplane

import (
	"net/netip"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// Only a completed native apply publishes these handles. Their observation
// methods synchronize internally. Traffic permission is sampled on each read.
type appliedView struct {
	value      connectivity.Map
	engine     *Engine
	packets    *packetSwitch
	supervisor *transportSupervisor
}

func transportObservation(value connectivity.Map, lease *connectivity.Lease, engine *Engine, packets *packetSwitch, supervisor *transportSupervisor, ready bool) connectivity.LocalObservation {
	if engine == nil || packets == nil || packets.Err() != nil {
		return connectivity.LocalObservation{Permission: lease.Permissions()}
	}
	m, err := value.TransportSnapshot()
	if err != nil {
		return connectivity.LocalObservation{}
	}
	paths, _, closed := engine.direct.snapshot()
	if closed {
		return connectivity.LocalObservation{}
	}
	v := connectivity.LocalObservation{Known: true, Applied: true, MapRevision: m.Revision.Network, MapPayloadHash: value.Cursor().PayloadHash, Address: m.Node.AssignedIP, PeerCount: uint32(len(m.Peers)), GeneratedAt: m.MapSignature.IssuedAt}
	choices := packets.outputChoices()
	for _, path := range paths {
		if _, overridden := choices[path.PeerID]; path.Authenticated && !overridden {
			v.DirectPaths++
		}
	}
	for _, choice := range choices {
		switch choice {
		case peerRouteRelay:
			v.RelayPaths++
		case peerRouteDirect:
			v.DirectPaths++
		}
	}
	v.Permission = lease.Permissions()
	if v.Permission.NewFlows && lease.MatchesMap(value) {
		v.Resources = packets.observedResources(value, m)
		v.Peers = make([]*clientv0.Peer, 0, len(m.Peers))
		for _, peer := range m.Peers {
			address, err := netip.ParsePrefix(peer.AllowedIPs[0])
			if err == nil {
				v.Peers = append(v.Peers, &clientv0.Peer{
					Id: peer.ID, Hostname: peer.Hostname,
					OverlayAddresses: []string{address.Addr().String()},
					Candidates:       observedPeerCandidates(value, lease, peer, time.Now()),
				})
			}
		}
		for _, peer := range value.OfflinePeers(lease, time.Now()) {
			v.Peers = append(v.Peers, &clientv0.Peer{Id: peer.ID, Hostname: peer.Hostname, OverlayAddresses: []string{peer.Address}, SelectionReasonKey: "client.transport.no_endpoint"})
			v.PeerCount++
		}
	}
	v.SoleNodeReady = v.PeerCount == 0 && ready
	if supervisor != nil {
		v.RelayLink = supervisor.relayObservation()
		v.PeerTransports = supervisor.observePeerPaths(value, v.Peers)
	}
	if len(v.PeerTransports) == 0 && len(m.Peers) > 0 {
		// A newly applied map may precede the supervisor's first observation.
		v.PeerTransports = make([]*clientv0.PeerTransportStatus, 0, len(m.Peers))
		for _, peer := range m.Peers {
			v.PeerTransports = append(v.PeerTransports, pendingPeerTransport(peer.ID))
		}
	}
	return v
}

func observedPeerCandidates(value connectivity.Map, lease *connectivity.Lease, peer coordinator.Peer, now time.Time) []*clientv0.PathCandidate {
	plan := peer.Transport
	if plan == nil || !lease.AllowsPeerPath(value, peer.ID) || !lease.WindowCurrent(value, plan.IssuedAt, plan.ExpiresAt, now) {
		return nil
	}
	seen := make(map[string]bool)
	var candidates []*clientv0.PathCandidate
	for _, offer := range plan.Profiles {
		for _, endpoint := range offer.PeerEndpoints {
			if !seen[endpoint] {
				seen[endpoint] = true
				candidates = append(candidates, &clientv0.PathCandidate{Kind: clientv0.PathKind_PATH_KIND_DIRECT, Endpoint: endpoint})
			}
		}
	}
	return candidates
}
