package dataplane

import (
	"math"
	"strings"
	"sync"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	c "github.com/endless-net/coordinator/api/enrollment"
)

type routeMeasurement struct {
	checked         time.Time
	direct          bool
	endpoint        string
	generation      uint64
	mean, deviation float64
}

func (m *routeMeasurement) add(at time.Time, rtt time.Duration) {
	if !at.After(m.checked) {
		return
	}
	m.checked = at
	if rtt <= 0 {
		m.mean, m.deviation = 0, 0
		return
	}
	sample := float64(min(rtt, 10*time.Second))
	if m.mean == 0 {
		m.mean, m.deviation = sample, max(m.deviation, sample/2)
		return
	}
	const weight = 0.15
	m.deviation += (math.Abs(sample-m.mean) - m.deviation) * weight
	m.mean += (sample - m.mean) * weight
}
func fasterPath(current, next routeMeasurement) bool {
	if current.mean == 0 || next.mean == 0 {
		return false
	}
	margin := max(float64(20*time.Millisecond), current.mean*0.2, 4*math.Sqrt(0.15/1.85)*math.Hypot(current.deviation, next.deviation))
	return current.mean-next.mean >= margin
}

type routePreference struct {
	host                           c.ServiceHost
	switched, unmeasured, degraded time.Time
	wasDirect                      bool
}

func relayHold(raw string, wasDirect bool, elapsed time.Duration) bool {
	raw = strings.TrimSpace(raw)
	if strings.EqualFold(raw, "never") && wasDirect {
		return true
	}
	delay, err := time.ParseDuration(raw)
	if err != nil || delay < 0 {
		delay = 30 * time.Second
	}
	return elapsed < delay
}

type routerPreferences struct {
	relayDelay string
	mu         sync.Mutex
	samples    map[c.ServiceHost]routeMeasurement
	preferred  map[string]routePreference
}

func (p *routerPreferences) choice(id string) c.ServiceHost {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.preferred[id].host
}
func (p *routerPreferences) observe(snapshot c.NetworkMapSnapshot, statuses []*clientv0.PeerTransportStatus, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	peers := make(map[string]c.Peer, len(snapshot.Peers))
	for _, peer := range snapshot.Peers {
		peers[peer.ID] = peer
	}
	live := make(map[c.ServiceHost]routeMeasurement)
	for _, v := range statuses {
		peer, ok := peers[v.GetPeerId()]
		if !ok || v.CheckedAt == nil || !v.CheckedAt.IsValid() {
			continue
		}
		at := v.CheckedAt.AsTime()
		if at.After(now) || now.Sub(at) >= resourceEvidenceLifetime {
			continue
		}
		direct := v.SelectedPath == clientv0.PathKind_PATH_KIND_DIRECT
		if !direct && v.SelectedPath != clientv0.PathKind_PATH_KIND_RELAY {
			continue
		}
		h := c.ServiceHost{NodeID: peer.ID, PublicKey: peer.PublicKey}
		candidate := v.GetSelectedCandidate()
		endpoint := candidate.GetEndpoint()
		m := p.samples[h]
		if m.direct != direct || m.endpoint != endpoint || m.generation != peer.EndpointGeneration {
			m = routeMeasurement{deviation: m.deviation, direct: direct, endpoint: endpoint, generation: peer.EndpointGeneration}
		}
		var rtt time.Duration
		if candidate.GetKind() == v.SelectedPath && candidate.GetRtt().IsValid() && candidate.GetCheckedAt().AsTime().Equal(at) {
			rtt = candidate.GetRtt().AsDuration()
		}
		m.add(at, rtt)
		live[h] = m
	}
	p.samples = live
	chosen := make(map[string]routePreference)
	for _, a := range snapshot.Network.Applications {
		candidates := make([]c.DomainRouter, 0, len(a.Routes)+len(a.DomainRouters))
		candidates = append(candidates, a.DomainRouters...)
		if len(candidates) == 0 {
			for _, r := range a.Routes {
				candidates = append(candidates, c.DomainRouter{Connector: r.Connector, Metric: r.Metric, ExpiresAt: r.ExpiresAt})
			}
		}
		prior := p.preferred[a.ID]
		var best c.DomainRouter
		var current c.DomainRouter
		for _, r := range candidates {
			m, ok := live[r.Connector]
			if !ok || !now.Before(r.ExpiresAt) {
				continue
			}
			if prior.host == r.Connector {
				current = r
			}
			b := live[best.Connector]
			if best.Connector.NodeID == "" || r.Metric < best.Metric || r.Metric == best.Metric && (m.direct && !b.direct || m.direct == b.direct && m.mean > 0 && (b.mean == 0 || m.mean < b.mean)) {
				best = r
			}
		}
		if best.Connector.NodeID == "" {
			continue
		}
		next := live[best.Connector]
		choice := routePreference{host: best.Connector, wasDirect: next.direct}
		if current.Connector.NodeID != "" && current.Metric == best.Metric {
			cur := live[current.Connector]
			if cur.direct {
				prior.wasDirect = true
				prior.degraded = time.Time{}
			} else if prior.wasDirect || next.direct {
				if prior.degraded.IsZero() {
					prior.degraded = now
				}
			} else {
				prior.degraded = time.Time{}
			}
			if cur.mean > 0 {
				prior.unmeasured = time.Time{}
			} else if prior.unmeasured.IsZero() {
				prior.unmeasured = now
			}
			if cur.direct != next.direct {
				if relayHold(p.relayDelay, prior.wasDirect, now.Sub(prior.degraded)) {
					choice = prior
				}
			} else {
				choice = prior
				if cur.mean == 0 && !prior.unmeasured.IsZero() && now.Sub(prior.unmeasured) >= 30*time.Second {
					cur.mean = float64(10 * time.Second)
				}
				if fasterPath(cur, next) && (prior.switched.IsZero() || now.Sub(prior.switched) >= 30*time.Second) {
					choice = routePreference{host: best.Connector, switched: now, wasDirect: next.direct}
				}
			}
		}
		if live[choice.host].mean == 0 && choice.unmeasured.IsZero() {
			choice.unmeasured = now
		}
		chosen[a.ID] = choice
	}
	p.preferred = chosen
}
