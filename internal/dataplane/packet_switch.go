package dataplane

import (
	"context"
	"encoding/binary"
	"errors"
	"maps"
	"net/netip"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/managedsettings"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/tunnel-go/wireguard/tun"
)

// packetBinding is the immutable plaintext delivery scope of a cipher. A
// signature renewal may retain it; changed identities, addresses or intents may
// not. It is not an application grant: Windows WFP remains the stateful ACL.
type packetBinding struct {
	local6, peer6                                        netip.Addr
	dnsPort                                              uint16
	account, network, localID, localKey, peerID, peerKey string
	local, peer                                          netip.Addr
	localGeneration, peerGeneration                      uint64
}

// packetSwitch is the sole native TUN reader. All engines, including primary
// WireGuard, read virtual ports. Closing an engine cannot close the shared TUN.
// The native session must remove dynamic permits before calling Close.
type packetSwitch struct {
	preference   routerPreferences
	dns          peerDNSState
	flows        atomic.Pointer[connectivity.FlowMonitor]
	mu           sync.Mutex
	writeMu      sync.Mutex
	closeOnce    sync.Once
	ctx          context.Context
	cancel       context.CancelFunc
	native       tun.Device
	primary      *packetPort
	lease        *connectivity.Lease
	maxPeers     int
	activity     map[string]time.Time
	notifyDemand func()
	primaryReady func(packetBinding) bool
	wakePackets  map[string]wakePacket
	mapValue     connectivity.Map
	packetPolicy
	fragments          tcpFragments
	remotePermits      map[*remoteTCPPermit]struct{}
	routes             map[string]*peerRoute
	nextEpoch          uint64
	routeEpoch         map[string]uint64
	switchingResources bool
	closed             bool
	err                error
	closeErr           error
	done               chan struct{}
}

func newPacketSwitch(parent context.Context, native tun.Device, lease *connectivity.Lease, value connectivity.Map, mtu, maxPeers int) (*packetSwitch, error) {
	if parent == nil || parent.Err() != nil || native == nil || lease == nil || maxPeers <= 0 {
		return nil, ErrConfiguration
	}
	ctx, cancel := context.WithCancel(parent)
	s := &packetSwitch{ctx: ctx, cancel: cancel, native: native, lease: lease, maxPeers: maxPeers, routes: make(map[string]*peerRoute), done: make(chan struct{})}
	if err := s.Update(value); err != nil {
		cancel()
		return nil, err // native ownership stays with the caller on failure
	}
	port, err := newPacketPort(ctx, mtu, lease.Permissions, s.primaryIngress)
	if err != nil {
		cancel()
		return nil, err
	}
	s.primary = port
	go s.run()
	return s, nil
}

// grantWindows indexes a verified direction by protocol and port. A present
// zero deadline is permanent. Every grant in the direction has the same
// destination (the verifier enforces the exact local or peer /32).
type grantWindows map[coordinator.ACLPort]time.Time

func directionWindows(grants []coordinator.ACLGrant) grantWindows {
	windows := make(grantWindows)
	for _, grant := range grants {
		var end time.Time
		if grant.ValidUntil != nil {
			end = *grant.ValidUntil
		}
		for _, port := range grant.AllowedPorts {
			previous, ok := windows[port]
			if !ok || !previous.IsZero() && (end.IsZero() || end.After(previous)) {
				windows[port] = end
			}
		}
	}
	return windows
}

func (w grantWindows) match(port coordinator.ACLPort) (time.Time, bool) {
	exact, ok := w[port]
	all, anyPort := w[coordinator.ACLPort{Protocol: coordinator.ProtocolAll}]
	if !anyPort || ok && (exact.IsZero() || !all.IsZero() && exact.After(all)) {
		return exact, ok
	}
	return all, true
}

type packetGrants struct {
	ownerOut, ownerIn             *time.Time
	egress, ingress               grantWindows
	egressCarrier, ingressCarrier carrierWindow
	firstEnd                      time.Time
}

func windowsForPeer(peer coordinator.Peer) packetGrants {
	g := packetGrants{ownerOut: peer.RemoteAccessEgressUntil, ownerIn: peer.RemoteAccessIngressUntil, egress: directionWindows(peer.ACLGrants), ingress: directionWindows(peer.IngressACLGrants)}
	// Only the two native OS filters with service-socket ownership checks
	// grant this additional endpoint. Ubuntu implements the target role only.
	if runtime.GOOS == "windows" || runtime.GOOS == "android" {
		g.egressCarrier = carrierFor(g.egress, g.ownerOut)
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		g.ingressCarrier = carrierFor(g.ingress, g.ownerIn)
	}
	for _, end := range []*time.Time{g.ownerOut, g.ownerIn} {
		if end != nil {
			g.firstEnd = earlierDeadline(g.firstEnd, *end)
		}
	}
	for _, direction := range []grantWindows{g.egress, g.ingress} {
		for port := range direction {
			end, _ := direction.match(port)
			g.firstEnd = earlierDeadline(g.firstEnd, end)
		}
	}
	return g
}

func earlierDeadline(a, b time.Time) time.Time {
	if !b.IsZero() && (a.IsZero() || b.Before(a)) {
		return b
	}
	return a
}

// Native filtering verifies flow state. A TCP tuple also needs a matching
// signed grant at the packet boundary, including after a policy refresh.
func (g packetGrants) peerPacketWindow(raw []byte, outbound bool) (time.Time, bool) {
	if len(raw) < 20 {
		return g.firstEnd, true
	}
	if raw[9] != 6 && g.firstEnd.IsZero() {
		return time.Time{}, true
	}
	header := int(raw[0]&15) * 4
	if raw[0]>>4 != 4 || header < 20 || header > len(raw) || int(binary.BigEndian.Uint16(raw[2:4])) != len(raw) {
		return time.Time{}, false
	}
	protocol, destination, ok := outboundFlowPort(raw)
	if !ok {
		fragment := binary.BigEndian.Uint16(raw[6:8])
		switch raw[9] {
		case 1:
			if fragment & ^uint16(0x4000) == 0 && len(raw)-header >= 8 && raw[header+1] == 0 {
				kind := raw[header]
				if kind == 8 || kind == 0 {
					direction := g.egress
					if outbound != (kind == 8) {
						direction = g.ingress
					}
					if end, ok := direction[coordinator.ACLPort{Protocol: coordinator.ProtocolAll}]; ok {
						return end, true
					}
				}
			}
		case 6:
			if fragment != 0x2000 || (len(raw)-header)%8 != 0 || !completeTCPHeader(raw[header:]) {
				return time.Time{}, false
			}
			protocol, destination = "tcp", binary.BigEndian.Uint16(raw[header+2:header+4])
		}
		if protocol == "" {
			return g.firstEnd, true
		}
	}
	h := raw[header:]
	var flags byte
	if protocol == "tcp" {
		flags = h[13]
	}
	return g.tupleWindow(protocol, binary.BigEndian.Uint16(h), destination, flags, outbound)
}

func (g packetGrants) tupleWindow(protocol string, source, destination uint16, flags byte, outbound bool) (time.Time, bool) {
	forward, reverse := g.egress, g.ingress
	outCarrier, inCarrier := g.egressCarrier, g.ingressCarrier
	if !outbound {
		outCarrier, inCarrier = inCarrier, outCarrier
		forward, reverse = reverse, forward
	}
	origin, canOpen := transportWindow(forward, outCarrier, protocol, destination)
	response, canReply := transportWindow(reverse, inCarrier, protocol, source)
	if protocol == "tcp" && flags&0x02 != 0 {
		if flags&0x10 != 0 {
			return response, canReply
		}
		return origin, canOpen
	}
	return earlierDeadline(origin, response), protocol != "tcp" || canOpen || canReply
}

type resourcePacketRule struct {
	fragments   *fragmentDecisions
	exitOverlay netip.Prefix
	end         time.Time
	peer        string
	ports       map[coordinator.ACLPort]bool
}

type resourcePacketRules map[netip.Prefix]resourcePacketRule

func (rules resourcePacketRules) lookup(ip netip.Addr) resourcePacketRule {
	if len(rules) != 0 && ip.IsValid() {
		for bits := ip.BitLen(); bits > 0; bits-- {
			if r, ok := rules[netip.PrefixFrom(ip, bits).Masked()]; ok {
				return r
			}
		}
		if ip.Is6() {
			return resourcePacketRule{}
		}
		return rules[netip.PrefixFrom(netip.IPv4Unspecified(), 0)].internetRule(ip)
	}
	return resourcePacketRule{}
}

// The native filter checks conntrack direction. Here a reply must also come
// from the selected subnet and carry the signed service port as its source.
func (r resourcePacketRule) permits(raw []byte, outbound bool) bool {
	if r.peer == "" {
		return false
	}
	if f, ok := resourceFragment(raw); ok {
		if r.fragments != nil {
			return r.fragments.allow(f, raw, r, outbound, time.Now())
		}
		if f.proto != 6 || f.src.Is6() {
			return false
		}
	}
	if r.ports[coordinator.ACLPort{Protocol: coordinator.ProtocolAll}] {
		return true
	}
	protocol, port, ok := outboundFlowPort(raw)
	if !ok {
		return false
	}
	if !outbound {
		offset := transportOffset(raw)
		port = binary.BigEndian.Uint16(raw[offset:])
	}
	return r.ports[coordinator.ACLPort{Protocol: protocol, Port: int(port)}]
}

func recipientPacketRules(m coordinator.NetworkMapSnapshot) (resourcePacketRules, map[string]bool, error) {
	return recipientRulesWithHealth(m, nil)
}

func recipientRulesWithHealth(m coordinator.NetworkMapSnapshot, reachable func(coordinator.ServiceHost) bool) (resourcePacketRules, map[string]bool, error) {
	paths, err := eligibleResourcePaths(m, reachable)
	if err != nil {
		return nil, nil, err
	}
	return recipientRulesForPaths(m, paths)
}

func recipientRulesForPaths(m coordinator.NetworkMapSnapshot, paths []connectivity.ResourcePath) (resourcePacketRules, map[string]bool, error) {
	rules := make(resourcePacketRules)
	routers := make(map[string]bool)
	overlay, _ := netip.ParsePrefix(m.Network.CIDR)
	local := coordinator.ServiceHost{NodeID: m.Node.ID, PublicKey: m.Node.PublicKey}
	apps := make(map[string]coordinator.Application, len(m.Network.Applications))
	inactive := m
	inactive.Network.Applications = nil
	for _, app := range m.Network.Applications {
		// A missing path for a more specific destination must shadow any
		// active path for a covering prefix.
		if len(app.Routes) > 0 {
			prefixes, err := connectivity.AssignedPrefixes(app, overlay)
			if err != nil {
				return nil, nil, ErrConfiguration
			}
			for _, p := range prefixes {
				rules[p] = resourcePacketRule{}
			}
			if !slices.Contains(app.Connectors, local) {
				for _, route := range app.Routes {
					if route.ExpiresAt.After(m.MapSignature.IssuedAt) {
						routers[route.Connector.NodeID] = true
					}
				}
			}
		}
		apps[app.ID] = app
		if len(app.Routes) == 0 {
			inactive.Network.Applications = append(inactive.Network.Applications, app)
		}
	}
	decisions := new(fragmentDecisions)
	for _, path := range paths {
		id := path.Route.Connector.NodeID
		r := rules[path.Prefix]
		if r.ports == nil {
			r = resourcePacketRule{end: path.Route.ExpiresAt, peer: id, ports: make(map[coordinator.ACLPort]bool)}
			if path.Prefix.Bits() == 0 {
				r.exitOverlay = overlay
			}
		}
		if path.Route.ExpiresAt.Before(r.end) {
			r.end = path.Route.ExpiresAt
		}
		if len(apps[path.ApplicationID].DomainRouters) > 0 {
			r.fragments = decisions
		}
		for _, port := range apps[path.ApplicationID].AllowedPorts {
			r.ports[coordinator.ACLPort{Protocol: port.Protocol, Port: int(port.Port)}] = true
		}
		rules[path.Prefix] = r
	}
	if len(inactive.Network.Applications) > 0 {
		prefixes, err := connectivity.UnavailableExitPrefixes(inactive, len(inactive.Network.Applications))
		if err != nil {
			return nil, nil, ErrConfiguration
		}
		for _, prefix := range prefixes {
			rules[prefix] = resourcePacketRule{}
		}
	}
	return rules, routers, nil
}

type packetPolicy struct {
	accountLazy bool
	transit     routerPacketRules
	resources   resourcePacketRules
	wakeRoutes  resourcePacketRules
	standby     map[string][]resourceWakeGroup
	pairs       map[string]packetBinding
	byIP        map[netip.Addr]string
	grants      map[string]packetGrants
}

func packetBindings(value connectivity.Map, maxPeers int) (packetPolicy, error) {
	m, err := value.Snapshot()
	if err != nil || value.Denied() || len(m.Peers) > maxPeers {
		return packetPolicy{}, ErrNoAuthority
	}
	local, err := netip.ParseAddr(m.Node.AssignedIP)
	if err != nil || !local.Is4() {
		return packetPolicy{}, ErrConfiguration
	}
	pairs := make(map[string]packetBinding, len(m.Peers))
	byIP := make(map[netip.Addr]string, len(m.Peers))
	seenIP := map[netip.Addr]bool{local: true}
	grants := make(map[string]packetGrants, len(m.Peers))
	resources, routers, err := recipientPacketRules(m)
	if err != nil {
		return packetPolicy{}, err
	}
	transit, subjects, err := routerPacketPolicy(m)
	if err != nil {
		return packetPolicy{}, err
	}
	for _, peer := range m.Peers {
		if !subjects[peer.ID] && !routers[peer.ID] && !pairGranted(peer) && !domainPair(m, peer.ID) {
			continue
		}
		if peer.ID == "" || pairs[peer.ID].peerID != "" || len(peer.AllowedIPs) != 1 {
			return packetPolicy{}, ErrConfiguration
		}
		prefix, err := netip.ParsePrefix(peer.AllowedIPs[0])
		if err != nil || !prefix.Addr().Is4() || prefix.Bits() != 32 || seenIP[prefix.Addr()] {
			return packetPolicy{}, ErrConfiguration
		}
		seenIP[prefix.Addr()] = true
		b := packetBinding{local6: value.DomainIP(m.Node.ID), peer6: value.DomainIP(peer.ID), dnsPort: value.DNSPort(), account: m.Network.AccountID, network: m.Network.ID, localID: m.Node.ID, localKey: m.Node.PublicKey, peerID: peer.ID, peerKey: peer.PublicKey, local: local, peer: prefix.Addr(), localGeneration: value.IntentGeneration()}
		if peer.Transport != nil {
			b.peerGeneration = peer.Transport.PeerAdvertisement.IntentGeneration
		}
		pairs[peer.ID] = b
		if pairGranted(peer) || domainPair(m, peer.ID) {
			byIP[b.peer] = peer.ID
		}
		grants[peer.ID] = windowsForPeer(peer)
	}
	policy := packetPolicy{transit: transit, resources: resources, pairs: pairs, byIP: byIP, grants: grants}
	policy.accountLazy = managedsettings.LazyConnectionsDefault(m.Network.ClientSettings)
	// A local opt-in can arrive between maps. Prepare wake targets from the
	// same verified map as the packet rules, including standby connectors.
	policy.wakeRoutes = resources
	policy.standby, err = resourceWakeGroups(m)
	return policy, err
}

func (s *packetSwitch) lazyEnabledLocked() bool {
	return s.lease.LazyConnectionsEnabled(s.accountLazy)
}

// Compatible old handlers may keep sending during native apply. Their peer,
// address and original deadline checks must therefore remain live throughout.
func (s *packetSwitch) Update(value connectivity.Map) error {
	return s.updatePolicy(value, nil, false)
}

func (s *packetSwitch) updatePaths(value connectivity.Map, paths []connectivity.ResourcePath) error {
	return s.updatePolicy(value, paths, true)
}

func (s *packetSwitch) updatePolicy(value connectivity.Map, paths []connectivity.ResourcePath, observed bool) error {
	if !s.lease.MatchesMap(value) || value.Denied() {
		return ErrNoAuthority
	}
	policy, err := packetBindings(value, s.maxPeers)
	if err != nil {
		return err
	}
	if observed || value.Restrictions().DeclineRoutes {
		if value.Restrictions().DeclineRoutes {
			paths = nil
			policy.wakeRoutes = nil
			policy.standby = nil
		}
		m, err := value.Snapshot()
		if err != nil {
			return err
		}
		policy.resources, _, err = recipientRulesForPaths(m, paths)
		if err != nil {
			return err
		}
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	for key, cached := range s.dns.cache {
		if !s.lease.DomainContinuous(cached.scope, key.app) {
			delete(s.dns.cache, key)
		}
	}
	for b, l := range s.dns.links {
		if policy.pairs[b.peerID] != b || !value.HasDomainPeer(b.peerID) {
			l.cancel()
			delete(s.dns.links, b)
		}
	}
	var removed []*peerRoute
	for id, route := range s.routes {
		if previous, ok := s.pairs[id]; !ok || previous != policy.pairs[id] {
			delete(s.routes, id)
			removed = append(removed, route)
		}
	}
	revised := !s.lease.AllowsPathMap(s.mapValue) && (value.Cursor().Revision != s.mapValue.Cursor().Revision ||
		!maps.EqualFunc(s.resources, policy.resources, sameResourceRule) || !maps.EqualFunc(s.transit, policy.transit, func(a, b map[netip.Addr]resourcePacketRule) bool { return maps.EqualFunc(a, b, sameResourceRule) }))
	epochs := make(map[string]uint64, len(policy.pairs))
	for id, binding := range policy.pairs {
		// Time-dependent grants can change on renewal without a revision bump.
		if revised || !s.lease.PeerScopeCurrent(s.mapValue, id) || binding != s.pairs[id] || !reflect.DeepEqual(s.grants[id], policy.grants[id]) {
			s.nextEpoch++
			epochs[id] = s.nextEpoch
		} else {
			epochs[id] = s.routeEpoch[id]
		}
	}
	for key, fragment := range s.fragments {
		if fragment.firstLength == 0 || fragment.epoch == epochs[key.peer] {
			continue
		}
		end, ok := policy.grants[key.peer].tupleWindow("tcp", fragment.source, fragment.destination, fragment.flags, key.outbound)
		if !ok || !end.Equal(fragment.end) || s.pairs[key.peer] != policy.pairs[key.peer] {
			fragment.firstLength = 0
		}
		fragment.epoch = epochs[key.peer]
		s.fragments[key] = fragment
	}
	for id := range s.activity {
		if next, ok := policy.pairs[id]; !ok || next != s.pairs[id] {
			delete(s.activity, id)
		}
	}
	for id, pending := range s.wakePackets {
		if policy.pairs[id] != pending.binding || !s.lease.PeerAccessCurrent(s.mapValue.Cursor(), id) ||
			!reflect.DeepEqual(s.grants[id], policy.grants[id]) ||
			pending.resourceTraffic && !pending.withinDeadline() {
			s.removeWakePacketLocked(id)
		}
	}
	// A remove/regrant between application frames must not revive old
	// sessions. Only changes affecting the bound peer, direction and port count.
	for permit := range s.remotePermits {
		if permit.grantRemaining(s.packetPolicy, s.mapValue) <= 0 || permit.grantRemaining(policy, value) <= 0 ||
			!s.lease.PeerBindingCurrent(s.mapValue.Cursor(), permit.binding.peerID) {
			delete(s.remotePermits, permit)
		}
	}
	s.mapValue, s.packetPolicy, s.routeEpoch = value, policy, epochs
	s.mu.Unlock()
	for _, route := range removed {
		route.Invalidate()
	}
	return nil
}

func (s *packetSwitch) admittedLocked() bool {
	return s.permissionLocked().ExistingFlows
}

func (s *packetSwitch) permissionLocked() connectivity.Permission {
	if s.closed || s.switchingResources || s.ctx.Err() != nil || !s.lease.AllowsPathMap(s.mapValue) {
		return connectivity.Permission{}
	}
	return s.lease.Permissions()
}

// Only application traffic resets the peer idle timer. Control probes do
// not prolong application demand.
const peerIdleInterval = 15 * time.Minute

func (s *packetSwitch) noteActivityLocked(id string, now time.Time) {
	if s.activity == nil {
		s.activity = make(map[string]time.Time)
	}
	previous := s.activity[id]
	s.activity[id] = now
	if (previous.IsZero() || now.Sub(previous) >= peerIdleInterval) && s.notifyDemand != nil {
		s.notifyDemand()
	}
}

func (s *packetSwitch) remoteDemand(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, known := s.pairs[id]; known && s.admittedLocked() && s.lease.AllowsPeerPath(s.mapValue, id) {
		s.noteActivityLocked(id, time.Now())
	}
}

func (s *packetSwitch) peerActive(id string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recentDemandLocked(id, now, peerIdleInterval)
}

func (s *packetSwitch) recentDemandLocked(id string, now time.Time, interval time.Duration) bool {
	if last := s.activity[id]; !last.IsZero() && now.Sub(last) < interval {
		return true
	}
	for _, group := range s.standby[id] {
		if !s.lease.GrantDeadlineCurrent(s.mapValue, group[id]) {
			continue
		}
		for peer, until := range group {
			if last := s.activity[peer]; peer != id && !last.IsZero() && now.Sub(last) < interval && s.lease.GrantDeadlineCurrent(s.mapValue, until) {
				return true
			}
		}
	}
	return false
}

func (s *packetSwitch) hasRecentWakeDemand(id string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lazyEnabledLocked() && s.admittedLocked() && s.recentDemandLocked(id, now, wakePacketLifetime)
}

// SetRoute transfers only output choice, never resource ownership. The peer
// supervisor retains/tears down ciphers outside the packet switch's mutex.
func (s *packetSwitch) SetRoute(peer string, route *peerRoute) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, exists := s.pairs[peer]
	if !exists || !s.admittedLocked() {
		return ErrNoAuthority
	}
	if route != nil {
		route.mu.Lock()
		r, d, kind, closed := route.relay, route.direct, route.kind, route.closed
		route.mu.Unlock()
		if closed {
			return ErrNoAuthority
		}
		var local coordinator.Node
		var remote coordinator.Peer
		var account, network string
		var value connectivity.Map
		switch {
		case kind == peerRouteDirect && d != nil && d.lease == s.lease:
			d.bind.mu.Lock()
			a := d.bind.assignment
			local, remote, value, account, network = a.local, a.peer, a.mapValue, a.plan.AccountID, a.plan.NetworkID
			d.bind.mu.Unlock()
		case r != nil && r.bind.lease == s.lease:
			r.bind.mu.Lock()
			local, remote, value, account, network = r.bind.local, r.bind.peer, r.bind.mapValue, r.bind.account, r.bind.mux.transport.network
			r.bind.mu.Unlock()
		default:
			return ErrNoAuthority
		}
		var peerGeneration uint64
		if remote.Transport != nil {
			peerGeneration = remote.Transport.PeerAdvertisement.IntentGeneration
		}
		if !s.lease.MatchesMap(value) || local.ID != b.localID || local.PublicKey != b.localKey || local.AssignedIP != b.local.String() || remote.ID != b.peerID || remote.PublicKey != b.peerKey || len(remote.AllowedIPs) != 1 || remote.AllowedIPs[0] != b.peer.String()+"/32" || account != b.account || network != b.network || value.IntentGeneration() != b.localGeneration || peerGeneration != b.peerGeneration {
			return ErrNoAuthority
		}
		if s.routes[peer] == route {
			return nil
		}
		s.routes[peer] = route
	} else {
		if s.routes[peer] == nil {
			return nil
		}
		delete(s.routes, peer)
	}
	// Only this pair changed output path. Preserve queue guards for peers
	// sharing the same switch, including their primary-engine packets.
	s.nextEpoch++
	s.routeEpoch[peer] = s.nextEpoch
	return nil
}

func packetAddress(raw []byte, offset int) (netip.Addr, error) {
	if validV6Packet(raw) {
		if offset == 12 {
			offset = 8
		} else {
			offset = 24
		}
		ip := netip.AddrFrom16([16]byte(raw[offset : offset+16]))
		if offset, _ := domainV6Header(raw); !ip.IsGlobalUnicast() || ip.Is4In6() || offset < 0 {
			return netip.Addr{}, ErrPacketIO
		}
		return ip, nil
	}
	if len(raw) < 20 || raw[0]>>4 != 4 || int(raw[0]&15)*4 < 20 || int(raw[0]&15)*4 > len(raw) || int(binary.BigEndian.Uint16(raw[2:4])) != len(raw) {
		return netip.Addr{}, ErrPacketIO
	}
	return netip.AddrFrom4([4]byte(raw[offset : offset+4])), nil
}

func (s *packetSwitch) routeCurrent(b packetBinding, route *peerRoute, epoch uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lease.AllowsPeerPath(s.mapValue, b.peerID) && s.admittedLocked() && s.routeEpoch[b.peerID] == epoch && s.pairs[b.peerID] == b && s.routes[b.peerID] == route
}

func (s *packetSwitch) send(raw []byte) error {
	destination, err := packetAddress(raw, 16)
	if err != nil {
		return err
	}
	source, err := packetAddress(raw, 12)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.mapValue.NativeAddress(destination) != destination {
		s.mu.Unlock()
		return ErrNoAuthority
	}
	real := s.mapValue.DomainDestination(destination)
	if real != destination {
		raw, err = translateDomain(raw, false, real)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		destination = real
	}
	b, exists := s.pairs[s.byIP[destination]]
	if exists && peerDNSPacket(raw, b.dnsPort) && s.mapValue.HasDomainPeer(b.peerID) {
		s.mu.Unlock()
		return ErrNoAuthority
	}
	rule := s.resources.lookup(destination)
	lazy := s.lazyEnabledLocked()
	waitingForResource := lazy && !exists && rule.peer == ""
	if waitingForResource {
		rule = s.wakeRoutes.lookup(destination)
	}
	resource := !exists && rule.permits(raw, true)
	var routedDestination netip.Addr
	if resource {
		b, exists = s.pairs[rule.peer]
		routedDestination = destination
	}
	sourceExpected := tunnelFor(b.local, b.local6, destination)
	if transit := s.transit.lookup(source, destination); transit.permits(raw, false) {
		rule, resource = transit, true
		routedDestination = netip.Addr{}
		waitingForResource = false
		b, exists = s.pairs[transit.peer]
		exists = exists && tunnelFor(b.peer, b.peer6, destination) == destination
		sourceExpected = source
	}
	route, epoch, observedMap := s.routes[b.peerID], s.routeEpoch[b.peerID], s.mapValue
	allowed := exists && s.lease.AllowsPeerPath(s.mapValue, b.peerID) && s.admittedLocked()
	if !allowed || !validApplication(raw, sourceExpected, destination, resource) {
		s.mu.Unlock()
		return ErrNoAuthority
	}
	end := rule.end
	if !resource {
		end, allowed = s.fragmentWindow(b.peerID, raw, true)
	}
	resourceIP := routedDestination
	if resource && !resourceIP.IsValid() {
		resourceIP = source
	}
	withinDeadline := func() bool {
		return (!resource || s.lease.ResourceAddressCurrent(observedMap, resourceIP)) && (end.IsZero() || s.lease.GrantDeadlineCurrent(observedMap, end))
	}
	if !allowed || !withinDeadline() {
		s.mu.Unlock()
		return ErrNoAuthority
	}
	now := time.Now()
	s.noteActivityLocked(b.peerID, now)
	waiting := waitingForResource || lazy && b.peerGeneration != 0 && !s.pathReadyLocked(b, route)
	if waiting {
		err = s.holdWakePacketLocked(b, raw, routedDestination, resource, now, withinDeadline)
	}
	s.mu.Unlock()
	current := func() bool {
		if resource {
			s.mu.Lock()
			active := s.resources.lookup(resourceIP)
			if !routedDestination.IsValid() {
				active = s.transit.lookup(resourceIP, destination)
			}
			s.mu.Unlock()
			if active.peer != b.peerID || active.end.Before(end) || !maps.Equal(active.ports, rule.ports) {
				return false
			}
		}
		return s.routeCurrent(b, route, epoch) && withinDeadline()
	}
	// The native interface delivered this outbound application packet after OS
	// filtering. This observation says nothing about remote delivery.
	if monitor := s.flows.Load(); !resource && monitor != nil && monitor.Collecting() {
		protocol, port, _ := outboundFlowPort(raw)
		monitor.ObserveEgress(observedMap, b.local, b.peer, protocol, port, uint64(len(raw)))
	}
	if waiting {
		return err
	}
	if route != nil {
		// No fallback/retry of this same packet, including when the route has
		// temporarily lost all confirmed choices.
		return route.sendChecked(raw, current)
	}
	return s.primary.enqueueChecked(raw, false, current)
}

func (s *packetSwitch) run() {
	defer close(s.done)
	slab := make([]byte, 65535+2*tun.ReadPacketSpacing)
	defer clear(slab)
	packets := make([]tun.ReadPacket, 1)
	for s.ctx.Err() == nil {
		n, err := s.native.Read(slab, packets)
		if n < 0 || n > len(packets) {
			err = ErrPacketIO
			n = 0
		}
		for i := 0; i < n; i++ {
			p := packets[i]
			if p.Offset < 0 || p.Size <= 0 || p.Offset > len(slab) || p.Size > len(slab)-p.Offset {
				err = ErrPacketIO
				break
			}
			_ = s.send(slab[p.Offset : p.Offset+p.Size])
			clear(slab[p.Offset : p.Offset+p.Size])
		}
		if err != nil || n == 0 {
			s.mu.Lock()
			if !s.closed && s.ctx.Err() == nil {
				s.err = ErrPacketIO
			}
			s.mu.Unlock()
			_ = s.primary.Close()
			return
		}
	}
}

func (s *packetSwitch) ingress(b packetBinding, raw []byte) error {
	source, err := packetAddress(raw, 12)
	if err != nil {
		return ErrNoAuthority
	}
	destination, err := packetAddress(raw, 16)
	if err != nil || !validApplication(raw, source, destination, source != b.peer || destination != b.local) {
		return ErrNoAuthority
	}
	if source == b.peer && destination == b.local && peerDNSPacket(raw, b.dnsPort) {
		s.mu.Lock()
		managed := s.mapValue.HasDomainPeer(b.peerID)
		s.mu.Unlock()
		if managed {
			return s.receivePeerDNS(b, raw)
		}
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.mu.Lock()
	allowed := s.lease.AllowsPeerPath(s.mapValue, b.peerID) && s.admittedLocked() && s.pairs[b.peerID] == b
	var end time.Time
	if destination != tunnelFor(b.local, b.local6, destination) {
		r := s.transit.lookup(destination, source)
		allowed = allowed && s.lease.ResourceAddressCurrent(s.mapValue, destination) && source == tunnelFor(b.peer, b.peer6, destination) && r.peer == b.peerID && r.permits(raw, true)
		end = r.end
	} else if source == b.peer {
		allowed = allowed && s.byIP[source] == b.peerID
		var matched bool
		if allowed {
			end, matched = s.fragmentWindow(b.peerID, raw, false)
		}
		allowed = allowed && matched
	} else {
		r := s.resources.lookup(source)
		allowed = allowed && s.lease.ResourceAddressCurrent(s.mapValue, source) && r.peer == b.peerID && r.permits(raw, false)
		end = r.end
		if allowed {
			raw, err = translateDomain(raw, true, s.mapValue.NativeAddress(source))
			allowed = err == nil
		}
	}
	if allowed && !end.IsZero() {
		allowed = s.lease.GrantDeadlineCurrent(s.mapValue, end)
	}
	s.mu.Unlock()
	if !allowed {
		return ErrNoAuthority
	}
	// Every cipher has already applied AEAD/replay/source checks. This common
	// boundary checks current tuple/lease; native WFP classifies app flows.
	count, err := s.native.Write([][]byte{raw}, 0)
	if err != nil || count != 1 {
		return ErrPacketIO
	}
	s.mu.Lock()
	allowed = s.lease.AllowsPeerPath(s.mapValue, b.peerID) && s.admittedLocked() && s.pairs[b.peerID] == b
	if allowed {
		s.noteActivityLocked(b.peerID, time.Now())
	}
	s.mu.Unlock()
	if !allowed {
		return ErrNoAuthority
	}
	return nil
}

func (s *packetSwitch) primaryIngress(raw []byte) error {
	source, err := packetAddress(raw, 12)
	if err != nil {
		return nil // consume malformed plaintext; never send it to native TUN
	}
	s.mu.Lock()
	destination, _ := packetAddress(raw, 16)
	b, exists := s.pairs[s.byIP[source]]
	if !exists {
		b, exists = s.pairs[s.transit.lookup(destination, source).peer]
	}
	if !exists {
		b, exists = s.pairs[s.resources.lookup(source).peer]
	}
	s.mu.Unlock()
	if exists {
		_ = s.ingress(b, raw)
	}
	return nil
}

// Sink freezes the identity/IP/intent scope for an isolated peer cipher. It may
// accept qualified receive-only traffic independently of current output choice.
func (s *packetSwitch) Sink(value connectivity.Map, peer string) (func([]byte) error, error) {
	s.mu.Lock()
	b, exists := s.pairs[peer]
	allowed := exists && s.lease.MatchesMap(value) && value.Cursor() == s.mapValue.Cursor() && !s.closed
	s.mu.Unlock()
	if !allowed {
		return nil, ErrNoAuthority
	}
	cursor := value.Cursor()
	return func(raw []byte) error {
		if !s.lease.PeerBindingCurrent(cursor, peer) {
			return ErrNoAuthority
		}
		return s.ingress(b, raw)
	}, nil
}

func (s *packetSwitch) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *packetSwitch) outputChoices() map[string]peerRouteKind {
	s.mu.Lock()
	routes := make(map[string]*peerRoute, len(s.routes))
	for id, route := range s.routes {
		routes[id] = route
	}
	admitted := s.admittedLocked()
	s.mu.Unlock()
	result := make(map[string]peerRouteKind, len(routes))
	for id, route := range routes {
		if admitted {
			result[id] = route.Current()
		} else {
			result[id] = peerRouteNone
		}
	}
	return result
}

func (s *packetSwitch) Close() error {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		s.clearWakePacketsLocked()
		s.mu.Unlock()
		s.cancel()
		_ = s.primary.Close()
		s.writeMu.Lock()
		s.closeErr = s.native.Close() // unblocks the one reader
		s.writeMu.Unlock()
		<-s.done
	})
	return s.closeErr
}

// outboundFlowPort handles complete IPv4 TCP/UDP headers only. Fragment
// payload and native control messages cannot supply application ports.
func outboundFlowPort(raw []byte) (string, uint16, bool) {
	if _, fragmented := resourceFragment(raw); fragmented {
		return "", 0, false
	}
	if !validV6Packet(raw) && (len(raw) < 20 || raw[0]>>4 != 4 || binary.BigEndian.Uint16(raw[6:8])&0x3fff != 0) {
		return "", 0, false
	}
	offset := transportOffset(raw)
	if offset < 20 || offset > len(raw) {
		return "", 0, false
	}
	h := raw[offset:]
	protocol := raw[9]
	if validV6Packet(raw) {
		_, protocol = domainV6Header(raw)
	}
	switch protocol {
	case 6:
		if !completeTCPHeader(h) {
			return "", 0, false
		}
		return "tcp", binary.BigEndian.Uint16(h[2:4]), true
	case 17:
		if len(h) < 8 || int(binary.BigEndian.Uint16(h[4:6])) != len(h) {
			return "", 0, false
		}
		return "udp", binary.BigEndian.Uint16(h[2:4]), true
	default:
		return "", 0, false
	}
}

func completeTCPHeader(h []byte) bool {
	return len(h) >= 20 && h[12]>>4 >= 5 && int(h[12]>>4)*4 <= len(h)
}

// Fence delivery while WireGuard drains the old peer queues and changes the
// cryptographic prefix owner. Probe traffic on isolated channels stays live.
func (s *packetSwitch) replaceResourceRules(value connectivity.Map, rules resourcePacketRules, apply func() error) error {
	changed, err := s.beginResourceSwitch(value, rules)
	if err != nil || !changed {
		return err
	}
	if err := apply(); err != nil {
		s.lease.Revoke()
		// This is a terminal native failure, including a timed-out UAPI write.
		// ProbePaths callers treat a plain observation timeout as retryable.
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrNoAuthority) {
			return ErrEngine
		}
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resources = rules
	s.switchingResources = false
	return nil
}

// Drain the current TUN write and invalidate its route epoch before reconfiguring WireGuard.
func (s *packetSwitch) beginResourceSwitch(value connectivity.Map, rules resourcePacketRules) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.admittedLocked() || s.mapValue.Cursor() != value.Cursor() {
		return false, ErrNoAuthority
	}
	if maps.EqualFunc(s.resources, rules, sameResourceRule) {
		return false, nil
	}
	s.switchingResources = true
	for id := range s.routeEpoch {
		s.nextEpoch++
		s.routeEpoch[id] = s.nextEpoch
	}
	return true, nil
}
