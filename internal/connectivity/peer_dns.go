package connectivity

import (
	"context"
	"maps"
	"net/netip"
	"reflect"
	"slices"
	"strings"

	c "github.com/endless-net/coordinator/api/enrollment"
)

type peerResolver interface {
	ResolvePeerDomain(context.Context, c.Application, string, []byte) ([]byte, error)
}

func (r DNSRoutes) peerReply(ctx context.Context, d dnsDialer, a c.Application, name string, packet []byte) ([]byte, error) {
	resolver, ok := d.(peerResolver)
	if !ok || len(a.DomainRouters) == 0 {
		return nil, ErrDNSUpstream
	}
	return resolver.ResolvePeerDomain(ctx, a, name, packet)
}

func (m Map) HasDomainPeer(id string) bool { return DomainPair(m.snapshot, id) }
func validDomainRouters(m c.NetworkMapSnapshot, a c.Application, peers map[string]c.Peer, local c.ServiceHost, forwarding bool, limit int) bool {
	d := m.Network.DomainTransport
	if d == nil || d.DNSPort == 0 || d.DNSPort > 65535 {
		return false
	}
	addresses := map[netip.Addr]bool{}
	for id, raw := range d.IPv6 {
		ip := DomainIPv6(m, id)
		if !ip.Is6() || ip.Is4In6() || ip.Zone() != "" || !ip.IsGlobalUnicast() || ip.String() != raw || addresses[ip] || id != local.NodeID && peers[id].ID == "" {
			return false
		}
		addresses[ip] = true
	}
	if d.IPv6[local.NodeID] == "" {
		return false
	}
	for _, list := range [][]c.ServiceHost{a.Connectors, a.Sources} {
		for _, h := range list {
			if d.IPv6[h.NodeID] == "" {
				return false
			}
		}
	}
	name, ok := c.ResourceDomain(a.Target)
	if !ok || name != a.Target || a.TargetType != "domain" || !a.DNSEnabled || !identifier(a.ID) || !validDiscoveryHash(a.PolicyHash) || a.WildcardID != "" || len(a.Routes) != 0 || len(a.AllowedPorts) == 0 || len(a.AllowedPorts) > limit/max(1, len(a.Sources)) || len(a.Connectors) != len(a.DomainRouters) {
		return false
	}
	for _, p := range a.AllowedPorts {
		if !(c.ACLPort{Protocol: p.Protocol, Port: int(p.Port)}).Valid() {
			return false
		}
	}
	seen := map[string]bool{}
	for i, r := range a.DomainRouters {
		h := r.Connector
		if a.Connectors[i] != h || seen[h.NodeID] || r.Metric < 1 || r.Metric > 9999 || !r.ExpiresAt.After(m.MapSignature.IssuedAt) {
			return false
		}
		seen[h.NodeID] = true
		end := m.Node.EndpointExpiresAt
		if h != local {
			p, exists := peers[h.NodeID]
			if !exists || p.PublicKey != h.PublicKey {
				return false
			}
			end = p.EndpointExpiresAt
		} else if !forwarding {
			return false
		}
		if end == nil || end.Before(r.ExpiresAt) {
			return false
		}
		for _, raw := range r.ApprovedCIDRs {
			p, err := netip.ParsePrefix(raw)
			if err != nil || p.Addr().Is4In6() || p.Bits() == 0 || p.Masked().String() != raw {
				return false
			}
		}
	}
	for _, src := range a.Sources {
		p, ok := peers[src.NodeID]
		if !seen[local.NodeID] || !ok || p.PublicKey != src.PublicKey || p.EndpointExpiresAt == nil {
			return false
		}
	}
	return true
}

// DomainAssignment selects the most specific authorized name, even if its
// router is temporarily offline. Never fall back to a broader wildcard.
func (m Map) DomainAssignment(name string, source c.ServiceHost) (c.Application, bool) {
	var best c.Application
	for _, a := range m.snapshot.Network.Applications {
		if !a.DNSEnabled || a.TargetType != "domain" || !matchesPeerQuestion(a.Target, name) {
			continue
		}
		if source.NodeID != "" && !slices.Contains(a.Sources, source) {
			continue
		}
		if !strings.HasPrefix(a.Target, "*.") {
			return a, true
		}
		if len(a.Target) > len(best.Target) {
			best = a
		}
	}
	return best, best.ID != ""
}

func (m Map) DomainAnswer(r c.DomainRouter, ips []netip.Addr) []netip.Addr {
	overlay, err := netip.ParsePrefix(m.snapshot.Network.CIDR)
	if err != nil {
		return nil
	}
	var result []netip.Addr
	seen := make(map[netip.Addr]bool, len(ips))
	for _, ip := range ips {
		if ip.Is4In6() || ip.Zone() != "" || m.tunnelAddress(ip) || !ip.IsGlobalUnicast() || overlay.Contains(ip) || seen[ip] {
			continue
		}
		public6 := ip.Is6() && ip.As16()[0]&0xe0 == 0x20 && !netip.MustParsePrefix("2001:db8::/32").Contains(ip)
		if !publicDomainIPv4(ip) && !public6 && !slices.ContainsFunc(r.ApprovedCIDRs, func(raw string) bool {
			p, e := netip.ParsePrefix(raw)
			return e == nil && p.Bits() > 0 && p.Contains(ip)
		}) {
			continue
		}
		seen[ip] = true
		result = append(result, ip)
	}
	return result
}

type domainRouteKey struct {
	id   string
	host c.ServiceHost
}
type domainNameKey struct {
	domainRouteKey
	name string
}

// WithDomainAnswer derives host routes without editing the verified snapshot,
// its signature, cursor or lease. A reply can add addresses only to its own grant.
func (m Map) WithDomainAnswer(id, hash string, host c.ServiceHost, ips []netip.Addr) (Map, bool, error) {
	return m.WithNamedDomainAnswer(id, hash, host, "", ips)
}

func (m Map) WithNamedDomainAnswer(id, hash string, host c.ServiceHost, name string, ips []netip.Addr) (Map, bool, error) {
	next, changed, err := m.learnDomainAnswer(id, hash, host, name, ips)
	if err != nil || host.NodeID == m.snapshot.Node.ID {
		return next, changed, err
	}
	// A recipient retains the answer on every eligible path. A gateway
	// only learns addresses returned by its own resolver.
	for _, a := range m.snapshot.Network.Applications {
		if a.ID != id {
			continue
		}
		for _, r := range a.DomainRouters {
			if r.Connector == host {
				continue
			}
			allowed := m.DomainAnswer(r, ips)
			if len(allowed) == 0 {
				continue
			}
			var added bool
			next, added, err = next.learnDomainAnswer(id, hash, r.Connector, name, allowed)
			if err != nil {
				return m, false, err
			}
			changed = changed || added
		}
	}
	return next, changed, nil
}
func (m Map) learnDomainAnswer(id, hash string, host c.ServiceHost, name string, ips []netip.Addr) (Map, bool, error) {
	for _, a := range m.snapshot.Network.Applications {
		if a.ID != id || a.PolicyHash != hash || name != "" && !matchesPeerQuestion(a.Target, name) {
			continue
		}
		for _, r := range a.DomainRouters {
			if r.Connector != host {
				continue
			}
			accepted := m.DomainAnswer(r, ips)
			if len(accepted) == 0 || len(accepted) != len(ips) {
				return m, false, ErrDenied
			}
			key := domainNameKey{domainRouteKey{id, host}, name}
			known := m.peerNames[key]
			var learned []netip.Addr
			for _, ip := range accepted {
				if _, found := slices.BinarySearchFunc(known, ip, netip.Addr.Compare); !found {
					learned = append(learned, ip)
				}
			}
			if len(learned) > 0 {
				m.peerNames = maps.Clone(m.peerNames)
				if m.peerNames == nil {
					m.peerNames = make(map[domainNameKey][]netip.Addr)
				}
				all := append(slices.Clone(known), learned...)
				slices.SortFunc(all, netip.Addr.Compare)
				m.peerNames[key] = all
			}
			routes := slices.Clone(m.peerRoutes[id])
			i := slices.IndexFunc(routes, func(path c.ApplicationRoute) bool { return path.Connector == host })
			if i < 0 {
				i = len(routes)
				routes = append(routes, c.ApplicationRoute{Connector: host, Masquerade: r.Masquerade, Metric: r.Metric, ExpiresAt: r.ExpiresAt})
			}
			old := routes[i].CIDRs
			var additions []string
			for _, ip := range accepted {
				cidr := hostCIDR(ip)
				if _, found := slices.BinarySearch(old, cidr); !found {
					additions = append(additions, cidr)
				}
			}
			if len(additions) == 0 {
				return m, false, nil
			}
			next := append(slices.Clone(old), additions...)
			slices.Sort(next)
			routes[i].CIDRs = next
			m.peerRoutes = maps.Clone(m.peerRoutes)
			if m.peerRoutes == nil {
				m.peerRoutes = make(map[string][]c.ApplicationRoute)
			}
			m.peerRoutes[id] = routes
			return m, true, nil
		}
	}
	return m, false, ErrDenied
}

func (m Map) RetainDomainRoutes(old Map, lease *Lease) Map {
	if m.snapshot.MapSignature == nil {
		return m
	}
	if m.profileID != old.profileID || m.generation != old.generation || m.snapshot.Node.PublicKey != old.snapshot.Node.PublicKey || m.snapshot.Network.ID != old.snapshot.Network.ID {
		return m
	}
	m.translations = translations{last4: old.last4, last6: old.last6}
	if m.denied || len(old.peerRoutes) == 0 {
		return m
	}
	previous := make(map[domainRouteKey]string)
	for _, a := range old.snapshot.Network.Applications {
		for _, r := range a.DomainRouters {
			if m.snapshot.MapSignature.IssuedAt.Before(r.ExpiresAt) {
				previous[domainRouteKey{a.ID, r.Connector}] = a.PolicyHash
			}
		}
	}
	// The lease replaces this index on every observed grant change. Take
	// one consistent view even if another signed update arrives mid-rebuild.
	lease.mu.Lock()
	since := lease.retainedSince
	lease.mu.Unlock()
	cursor := old.Cursor()
	eligible := make(map[domainRouteKey]c.DomainRouter)
	for _, a := range m.snapshot.Network.Applications {
		for _, r := range a.DomainRouters {
			key := domainRouteKey{a.ID, r.Connector}
			start, ok := since[key]
			if ok && previous[key] == a.PolicyHash && cursor.Revision.Network >= start.Revision.Network && !cursor.IssuedAt.Before(start.IssuedAt) {
				eligible[key] = r
			}
		}
	}
	// Rebuild each union once. Replaying a full immutable map for each name
	// would copy and sort all prior names on every signature refresh.
	names := make(map[domainNameKey][]netip.Addr)
	collected := make(map[domainRouteKey][]netip.Addr)
	for k, ips := range old.peerNames {
		r, ok := eligible[k.domainRouteKey]
		if !ok {
			continue
		}
		if k.name != "" && k.host.NodeID != m.snapshot.Node.ID {
			selected, found := m.DomainAssignment(k.name, c.ServiceHost{})
			if !found || selected.ID != k.id {
				continue
			}
		}
		accepted := m.DomainAnswer(r, ips)
		if len(accepted) > 0 {
			names[k] = accepted
			collected[k.domainRouteKey] = append(collected[k.domainRouteKey], accepted...)
		}
	}
	if len(collected) == 0 {
		return m
	}
	m.peerRoutes = make(map[string][]c.ApplicationRoute)
	m.peerNames = names
	for _, a := range m.snapshot.Network.Applications {
		for _, r := range a.DomainRouters {
			ips := collected[domainRouteKey{a.ID, r.Connector}]
			if len(ips) == 0 {
				continue
			}
			cidrs := make([]string, len(ips))
			for i, ip := range ips {
				cidrs[i] = hostCIDR(ip)
				if alias := old.virtual[ip]; alias.IsValid() {
					m.bindVirtual(ip, alias)
				}
			}
			slices.Sort(cidrs)
			m.peerRoutes[a.ID] = append(m.peerRoutes[a.ID], c.ApplicationRoute{Connector: r.Connector, Metric: r.Metric, Masquerade: r.Masquerade, ExpiresAt: r.ExpiresAt, CIDRs: slices.Compact(cidrs)})
		}
	}
	return m
}

// MergePathUpdates combines independently changing local routes and signed
// endpoint candidates, only inside the same verified map.
func (m Map) MergePathUpdates(previous Map) Map {
	if m.Cursor() != previous.Cursor() || m.generation != previous.generation || m.profileID != previous.profileID {
		return m
	}
	if m.candidateSerial != 0 {
		m.translations = previous.translations
		m.peerRoutes = previous.peerRoutes
		m.peerNames = previous.peerNames
	}
	if previous.candidateSerial > m.candidateSerial {
		m.candidates, m.candidateSerial, m.candidateNonce = previous.candidates, previous.candidateSerial, previous.candidateNonce
	}
	return m
}

func (m Map) SameDomainRoutes(other Map) bool {
	return maps.Equal(m.virtual, other.virtual) && reflect.DeepEqual(m.peerRoutes, other.peerRoutes)
}
func DomainPair(m c.NetworkMapSnapshot, id string) bool {
	for _, a := range m.Network.Applications {
		for _, r := range a.DomainRouters {
			if r.Connector.NodeID == id || r.Connector.NodeID == m.Node.ID && slices.ContainsFunc(a.Sources, func(h c.ServiceHost) bool { return h.NodeID == id }) {
				return true
			}
		}
	}
	return false
}

// Service and TXT questions may start with underscore labels. These are
// valid query owners under a wildcard, never new signed target patterns.
func peerQuestionName(raw string) (string, bool) {
	name := strings.ToLower(strings.TrimSuffix(raw, "."))
	if len(name) > 253 {
		return "", false
	}
	for label := range strings.SplitSeq(name, ".") {
		if len(label) > 63 || !dnsHostLabel.MatchString(strings.TrimPrefix(label, "_")) {
			return "", false
		}
	}
	return name, true
}
func matchesPeerQuestion(pattern, name string) bool {
	if c.MatchesResourceDomain(pattern, name) {
		return true
	}
	owner, ok := peerQuestionName(name)
	return ok && strings.HasPrefix(pattern, "*.") && strings.HasSuffix(owner, pattern[1:])
}

func (m Map) MatchingDomainAssignments(name string, source c.ServiceHost) []c.Application {
	var matches []c.Application
	for _, a := range m.snapshot.Network.Applications {
		if len(a.DomainRouters) > 0 && matchesPeerQuestion(a.Target, name) && slices.Contains(a.Sources, source) {
			matches = append(matches, a)
		}
	}
	return matches
}
