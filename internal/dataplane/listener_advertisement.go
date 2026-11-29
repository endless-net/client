package dataplane

import (
	"cmp"
	"encoding/json"
	"net/netip"
	"slices"

	"github.com/endless-net/client/api/transport"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type preparedListener struct {
	id, digest string
	port       uint16
	local      netip.Addr
	mapped     netip.AddrPort
}

func (g *transportSupervisor) preparedListeners() []preparedListener {
	seen := make(map[*assignedCipher]bool)
	unique := make(map[preparedListener]bool)
	for _, p := range g.peers {
		for _, l := range p.listeners {
			if l.socket != nil {
				listener := l.preparedListener
				if l.nat != nil {
					listener.local = l.nat.local.Addr()
					listener.mapped = l.nat.mapping()
				}
				unique[listener] = true
			}
		}
		channels := []*assignedCipher{p.direct, p.spare}
		if p.search != nil {
			channels = append(channels, p.search.candidate)
		}
		for _, c := range channels {
			if c == nil || seen[c] {
				continue
			}
			seen[c] = true
			port, err := c.cipher.BoundPort()
			if err != nil {
				continue
			}
			c.bind.mu.Lock()
			a := c.bind.assignment
			listener := preparedListener{id: a.offer.Profile.ID, digest: a.offer.Digest, port: port}
			if ns, ok := c.bind.socket.(*natSocket); ok {
				listener.local = ns.local.Addr()
				listener.mapped = ns.mapping()
			}
			c.bind.mu.Unlock()
			unique[listener] = true
		}
	}
	result := make([]preparedListener, 0, len(unique))
	for ep := range unique {
		result = append(result, ep)
	}
	slices.SortFunc(result, func(a, b preparedListener) int {
		return cmp.Or(cmp.Compare(a.id, b.id), cmp.Compare(a.digest, b.digest),
			cmp.Compare(a.port, b.port), a.local.Compare(b.local), a.mapped.Compare(b.mapped))
	})
	return result
}

func listenerAdvertisement(generation uint64, listeners []preparedListener, addresses ...netip.Addr) coordinator.TransportAdvertisement {
	ad := transportAdvertisement(generation)
	seen := make(map[coordinator.TransportEndpoint]bool)
	add := func(ep preparedListener, addr netip.AddrPort) {
		value := coordinator.TransportEndpoint{ProfileID: ep.id, ProfileDigest: ep.digest, Endpoint: addr.String()}
		if !seen[value] {
			seen[value] = true
			ad.Endpoints = append(ad.Endpoints, value)
		}
	}
	for _, ep := range listeners {
		if ep.local.IsValid() {
			if ep.mapped.IsValid() && ep.mapped != netip.AddrPortFrom(ep.local, ep.port) {
				add(ep, ep.mapped)
			}
			if !multiInterfaceNAT {
				add(ep, netip.AddrPortFrom(ep.local, ep.port))
				continue
			}
		}
		for _, address := range addresses {
			add(ep, netip.AddrPortFrom(address, ep.port))
		}
	}
	return ad
}

func (g *transportSupervisor) listenersFit() bool {
	// Include the whole existing Gateway/Coordinator request envelope, with
	// maximum numeric generations and IPv4 endpoint width, not only the ad.
	ad := listenerAdvertisement(g.generation, g.preparedListeners(), netip.MustParseAddr("255.255.255.254"))
	return announcementFits(ad)
}

func announcementFits(ad coordinator.TransportAdvertisement) bool {
	if coordinator.ValidateTransportAdvertisement(ad) != nil {
		return false
	}
	request := coordinator.UpdateNodeEndpointRequest{Endpoint: "255.255.255.254:65535", Generation: ^uint64(0), TTL: "5m0s", Status: "online", Transport: &ad}
	raw, err := json.Marshal(request)
	return err == nil && len(raw) <= transport.MaxProfileBytes
}

func (g *transportSupervisor) publishListeners() {
	g.reconcileReservedListeners()
	listeners := g.preparedListeners()
	g.mu.Lock()
	changed := len(listeners) != len(g.listeners)
	if !changed {
		for i, ep := range listeners {
			if ep != g.listeners[i] {
				changed = true
				break
			}
		}
	}
	g.listeners = listeners
	g.mu.Unlock()
	if changed && g.config.advertise != nil {
		g.config.advertise()
	}
}

func (g *transportSupervisor) advertisement(addresses ...netip.Addr) coordinator.TransportAdvertisement {
	g.mu.Lock()
	listeners := append([]preparedListener(nil), g.listeners...)
	g.mu.Unlock()
	return listenerAdvertisement(g.generation, listeners, addresses...)
}
