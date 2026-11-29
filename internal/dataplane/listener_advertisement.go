package dataplane

import (
	"cmp"
	"encoding/json"
	"net/netip"
	"slices"

	"github.com/endless-net/client/internal/state"

	"github.com/endless-net/client/api/transport"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type preparedListener struct {
	id, digest string
	port       uint16
	mapped     []netip.AddrPort
}

func (g *transportSupervisor) preparedListeners() []preparedListener {
	socket := g.config.sessionUDP
	if socket == nil {
		return nil
	}
	socket.mu.Lock()
	port := socket.port
	socket.mu.Unlock()
	now, err := g.clock.Sample()
	if err != nil || port == 0 || g.snapshot.MapSignature == nil || !g.lease.OriginalExpiryCurrent(g.current, g.snapshot.MapSignature.ExpiresAt, now.Wall) {
		return nil
	}
	mapping := socket.mappings()
	var result []preparedListener
	type profileKey struct{ id, digest string }
	seen := make(map[profileKey]bool)
	for _, peer := range g.snapshot.Peers {
		if peer.Transport == nil || !pairGranted(peer) || !g.lease.OriginalExpiryCurrent(g.current, peer.Transport.ExpiresAt, now.Wall) {
			continue
		}
		for _, offer := range peer.Transport.Profiles {
			listener := preparedListener{id: offer.Profile.ID, digest: offer.Digest, port: port, mapped: mapping}
			key := profileKey{listener.id, listener.digest}
			if seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, listener)
		}
	}
	slices.SortFunc(result, func(a, b preparedListener) int {
		return cmp.Or(cmp.Compare(a.id, b.id), cmp.Compare(a.digest, b.digest))
	})
	return result
}

func listenerSources(listeners []preparedListener, addresses []netip.Addr) state.EndpointSources {
	var sources state.EndpointSources
	for _, listener := range listeners {
		for _, addr := range addresses {
			endpoint := netip.AddrPortFrom(addr, listener.port).String()
			if !slices.Contains(sources.Interface, endpoint) {
				sources.Interface = append(sources.Interface, endpoint)
			}
		}
		for _, mapped := range listener.mapped {
			endpoint := mapped.String()
			if !slices.Contains(sources.STUN, endpoint) {
				sources.STUN = append(sources.STUN, endpoint)
			}
		}
	}
	return sources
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
		for _, mapped := range ep.mapped {
			add(ep, mapped)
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
	listeners := g.preparedListeners()
	g.mu.Lock()
	changed := len(listeners) != len(g.listeners)
	if !changed {
		for i, ep := range listeners {
			old := g.listeners[i]
			if ep.id != old.id || ep.digest != old.digest || ep.port != old.port || !slices.Equal(ep.mapped, old.mapped) {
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
	return listenerAdvertisement(g.generation, g.advertisedListeners(), addresses...)
}

func (g *transportSupervisor) advertisedListeners() []preparedListener {
	g.mu.Lock()
	listeners := append([]preparedListener(nil), g.listeners...)
	g.mu.Unlock()
	if socket := g.config.sessionUDP; socket != nil {
		mapped := socket.mappings()
		for i := range listeners {
			listeners[i].mapped = mapped
		}
	}
	return listeners
}
