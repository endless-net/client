package connectivity

import (
	"net/netip"
	"reflect"
	"slices"

	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func nonDomainApps(apps []coordinator.Application) []coordinator.Application {
	var other []coordinator.Application
	for _, app := range apps {
		if app.TargetType != "domain" {
			other = append(other, app)
		}
	}
	return other
}

type domainGrant struct {
	app   coordinator.Application
	route coordinator.ApplicationRoute
}
type domainAddress struct {
	grants []domainGrant
	since  state.MapCursor
}

func continuesDomainGrant(old, next domainGrant) bool {
	if next.route.ExpiresAt.Before(old.route.ExpiresAt) {
		return false
	}
	old.route.ExpiresAt = next.route.ExpiresAt
	return reflect.DeepEqual(old, next)
}

// Compare the complete authority for each host route independently of sibling
// addresses. A shorter deadline or removal breaks continuity even when a
// subsequent frame restores the grant before the native worker runs.
func (l *Lease) observeDomains(apps []coordinator.Application, cursor state.MapCursor) {
	next := make(map[netip.Addr]domainAddress)
	for _, app := range apps {
		if app.TargetType != "domain" {
			continue
		}
		routes := app.Routes
		app.Routes = nil
		for _, route := range routes {
			cidrs := route.CIDRs
			route.CIDRs = nil
			for _, cidr := range cidrs {
				p, err := netip.ParsePrefix(cidr)
				if err != nil || !p.IsSingleIP() {
					continue
				}
				d := next[p.Addr()]
				d.grants = append(d.grants, domainGrant{app, route})

				next[p.Addr()] = d
			}
		}
	}
	for ip, d := range next {
		d.since = cursor
		if old, ok := l.domainAddresses[ip]; ok && slices.EqualFunc(old.grants, d.grants, continuesDomainGrant) {
			d.since = old.since
		}
		next[ip] = d
	}
	l.domainAddresses = next
}

// ResourceAddressCurrent supplements the peer and deadline checks on queued
// traffic. A map that predates a withdrawal cannot regain access on regrant.
func (l *Lease) ResourceAddressCurrent(m Map, ip netip.Addr) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	c := m.Cursor()
	if m.profileID != l.profileID || m.generation != l.generation || c.PayloadHash == "" {
		return false
	}
	if c.Revision.Network >= l.resourceSince.Revision.Network && !c.IssuedAt.Before(l.resourceSince.IssuedAt) {
		return true
	}
	for id, routes := range m.peerRoutes {
		for _, r := range routes {
			if slices.Contains(r.CIDRs, hostCIDR(ip)) && !l.domainCurrent(id, c) {
				return false
			}
		}
	}
	if d, ok := l.domainAddresses[ip]; ok {
		return c.Revision.Network >= d.since.Revision.Network && !c.IssuedAt.Before(d.since.IssuedAt)
	}
	// Only stale bindings need to distinguish a removed host route from a static route.
	for _, app := range m.snapshot.Network.Applications {
		if app.TargetType != "domain" {
			continue
		}
		for _, r := range app.Routes {
			for _, cidr := range r.CIDRs {
				if cidr == hostCIDR(ip) {
					return false
				}
			}
		}
	}
	return c.Revision.Network >= l.staticSince.Revision.Network && !c.IssuedAt.Before(l.staticSince.IssuedAt)
}

func (l *Lease) domainCurrent(id string, c state.MapCursor) bool {
	since, ok := l.peerDomainSince[id]
	return ok && c.Revision.Network >= since.Revision.Network && !c.IssuedAt.Before(since.IssuedAt)
}

// Keep the first continuously authorized cursor. A withdrawal followed by
// regrant may be coalesced before native application, so observe every map.
func (l *Lease) observePeerDomains(apps []coordinator.Application, cursor state.MapCursor) {
	prior := make(map[string]coordinator.Application)
	for _, a := range l.resourceApplications {
		if len(a.DomainRouters) > 0 {
			prior[a.ID] = a
		}
	}
	retained := make(map[domainRouteKey]state.MapCursor)
	next := make(map[string]state.MapCursor)
	for _, a := range apps {
		if len(a.DomainRouters) == 0 {
			continue
		}
		next[a.ID] = cursor
		old, ok := prior[a.ID]
		// Retain learned destinations of a continuously assigned router. Packet
		// admission still fences old sources and permissions independently.
		for _, r := range a.DomainRouters {
			k := domainRouteKey{a.ID, r.Connector}
			retained[k] = cursor
			if !ok || old.PolicyHash != a.PolicyHash || old.Target != a.Target {
				continue
			}
			for _, before := range old.DomainRouters {
				if before.Connector == r.Connector && cursor.IssuedAt.Before(before.ExpiresAt) {
					if since, exists := l.retainedSince[k]; exists {
						retained[k] = since
					}
					break
				}
			}
		}
		if !ok || len(old.DomainRouters) != len(a.DomainRouters) {
			continue
		}
		old.DomainRouters = slices.Clone(old.DomainRouters)
		for i, r := range a.DomainRouters {
			if !cursor.IssuedAt.Before(old.DomainRouters[i].ExpiresAt) {
				ok = false
				break
			}
			old.DomainRouters[i].ExpiresAt = r.ExpiresAt
		}
		if ok && reflect.DeepEqual(old, a) {
			next[a.ID] = l.peerDomainSince[a.ID]
		}
	}
	l.retainedSince = retained
	l.peerDomainSince = next
}

func (l *Lease) DomainCurrent(m Map, id string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.domainCurrent(id, m.Cursor()) && l.matchesMap(m)
}

// DomainContinuous fences cached answers across revocation and regrant.
// Delivery additionally requires the current authenticated peer and lease.
func (l *Lease) DomainContinuous(cursor state.MapCursor, id string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.domainCurrent(id, cursor)
}
