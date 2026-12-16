package dataplane

import (
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

const resourceEvidenceLifetime = 30 * time.Second

type resourcePathState struct {
	lastResourceSwitch connectivity.ClockSample
	switchedProofs     map[coordinator.ServiceHost]resourceObservation
	resourceEvidence   map[coordinator.ServiceHost]resourceObservation
}

type resourceObservation struct {
	intent     uint64
	endpoint   string
	generation uint64
	checked    time.Time
	received   connectivity.ClockSample
}

func resourceObservations(m coordinator.NetworkMapSnapshot, statuses []*clientv0.PeerTransportStatus, sample connectivity.ClockSample, previous map[coordinator.ServiceHost]resourceObservation) map[coordinator.ServiceHost]resourceObservation {
	checked := make(map[string]time.Time, len(statuses))
	for _, v := range statuses {
		if (v.GetSelectedPath() == clientv0.PathKind_PATH_KIND_DIRECT || v.GetSelectedPath() == clientv0.PathKind_PATH_KIND_RELAY) && v.GetCheckedAt() != nil && v.GetCheckedAt().IsValid() {
			checked[v.PeerId] = v.CheckedAt.AsTime()
		}
	}
	live := make(map[coordinator.ServiceHost]resourceObservation, len(checked))
	for _, peer := range m.Peers {
		if at, ok := checked[peer.ID]; ok {
			proof := resourceObservation{endpoint: peer.Endpoint, generation: peer.EndpointGeneration, checked: at, received: sample}
			if peer.Transport != nil {
				proof.intent = peer.Transport.PeerAdvertisement.IntentGeneration
			}
			host := coordinator.ServiceHost{NodeID: peer.ID, PublicKey: peer.PublicKey}
			// Polling the same confirmation must not restart its lifetime.
			if old, ok := previous[host]; ok && old.intent == proof.intent && old.endpoint == proof.endpoint && old.generation == proof.generation && old.checked.Equal(at) {
				proof.received = old.received
			}
			live[host] = proof
		}
	}
	return live
}

func (o resourceObservation) current(now connectivity.ClockSample) bool {
	const lifetime = resourceEvidenceLifetime
	received := o.received
	if received.Epoch == "" || now.Epoch != received.Epoch || now.Uptime < received.Uptime || now.UpperUptime < now.Uptime || now.Wall.Before(received.Wall) {
		return false
	}
	age := received.Wall.Sub(o.checked)
	return age >= 0 && age < lifetime && now.Wall.Sub(o.checked) < lifetime && now.UpperUptime-received.Uptime < lifetime-age
}

func observedResourcePaths(m coordinator.NetworkMapSnapshot, evidence map[coordinator.ServiceHost]resourceObservation, now connectivity.ClockSample, switches ...*packetSwitch) ([]connectivity.ResourcePath, error) {
	live := make(map[coordinator.ServiceHost]bool, len(evidence))
	for _, peer := range m.Peers {
		host := coordinator.ServiceHost{NodeID: peer.ID, PublicKey: peer.PublicKey}
		proof, ok := evidence[host]
		var intent uint64
		if peer.Transport != nil {
			intent = peer.Transport.PeerAdvertisement.IntentGeneration
		}
		if ok && proof.intent == intent && proof.endpoint == peer.Endpoint && proof.generation == peer.EndpointGeneration && proof.current(now) {
			live[host] = true
		}
	}
	var prefer func(string) coordinator.ServiceHost
	if len(switches) > 0 && switches[0] != nil {
		prefer = switches[0].preference.choice
	}
	return preferredResourcePaths(m, func(h coordinator.ServiceHost) bool { return live[h] }, prefer)
}

func (s *resourcePathState) reconcile(m coordinator.NetworkMapSnapshot, sample connectivity.ClockSample, interval time.Duration, statuses []*clientv0.PeerTransportStatus, packets *packetSwitch, current connectivity.Map, apply func([]connectivity.ResourcePath) error) error {
	if statuses != nil {
		s.resourceEvidence = resourceObservations(m, statuses, sample, s.resourceEvidence)
	}
	// Domain paths already apply per-assignment hysteresis. An unrelated
	// switch must never delay an eligible DNS route or a better metric.
	if m.Network.DomainTransport == nil && s.holdSelection(sample, interval) {
		return nil
	}
	paths, err := observedResourcePaths(m, s.resourceEvidence, sample, packets)
	if err != nil {
		return err
	}
	if current.Restrictions().DeclineRoutes {
		paths = nil
	}
	rules, _, err := recipientRulesForPaths(m, paths)
	if err != nil {
		return err
	}
	return packets.replaceResourceRules(current, rules, func() error {
		if err := apply(paths); err != nil {
			return err
		}
		// Debounce path selection while the observed reachability proof remains valid.
		s.lastResourceSwitch = sample
		s.switchedProofs = make(map[coordinator.ServiceHost]resourceObservation)
		for _, path := range paths {
			s.switchedProofs[path.Route.Connector] = s.resourceEvidence[path.Route.Connector]
		}
		return nil
	})
}

// A matching DNS reply arrived over the authenticated peer path. Bind that
// observation to this endpoint generation, just like transport status.
func (s *resourcePathState) noteDNSPath(m connectivity.Map, h coordinator.ServiceHost, sample connectivity.ClockSample) error {
	snap, err := m.Snapshot()
	if err != nil {
		return err
	}
	if _, err := mapResourcePaths(snap); err != nil {
		return err
	}
	if h.NodeID == snap.Node.ID {
		return nil
	}
	for _, peer := range snap.Peers {
		if peer.ID != h.NodeID || peer.PublicKey != h.PublicKey {
			continue
		}
		proof := resourceObservation{endpoint: peer.Endpoint, generation: peer.EndpointGeneration, checked: sample.Wall, received: sample}
		if peer.Transport != nil {
			proof.intent = peer.Transport.PeerAdvertisement.IntentGeneration
		}
		if s.resourceEvidence == nil {
			s.resourceEvidence = make(map[coordinator.ServiceHost]resourceObservation)
		}
		s.resourceEvidence[h] = proof
		return nil
	}
	return ErrNoAuthority
}

// Never debounce loss of the selected path or a change of endpoint identity.
func (s *resourcePathState) holdSelection(sample connectivity.ClockSample, interval time.Duration) bool {
	last := s.lastResourceSwitch
	if last.Epoch != sample.Epoch || sample.Uptime < last.Uptime || sample.Uptime-last.Uptime >= 3*interval || len(s.switchedProofs) == 0 {
		return false
	}
	for h, old := range s.switchedProofs {
		current, ok := s.resourceEvidence[h]
		if !ok || !old.current(sample) || !current.current(sample) || old.endpoint != current.endpoint || old.generation != current.generation || old.intent != current.intent {
			return false
		}
	}
	return true
}
