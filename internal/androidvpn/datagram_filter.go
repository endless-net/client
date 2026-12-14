package androidvpn

import (
	"net/netip"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

const maxDatagramFlows = 256
const datagramFlowLifetime = 15 * time.Second

type peerGrants struct {
	ownerOut        *time.Time
	id              string
	ingress, egress []coordinator.ACLGrant
}

// DatagramFilter is owned by a serialized packet loop for one verified map.
// A new map creates a new filter, so earlier reply state cannot create grants.
type packetLease interface {
	Permissions() connectivity.Permission
	AllowsPathMap(connectivity.Map) bool
	AllowsPeerPath(connectivity.Map, string) bool
	GrantDeadlineCurrent(connectivity.Map, time.Time) bool
}

type DatagramFilter struct {
	managed              *InboundPolicy
	accountBlocksInbound bool
	value                connectivity.Map
	lease                packetLease
	local                netip.Addr
	peers                map[netip.Addr]peerGrants
	replies              map[datagram]time.Time
}

func NewDatagramFilter(value connectivity.Map, lease *connectivity.Lease) (*DatagramFilter, error) {
	if lease == nil || !lease.MatchesMap(value) {
		return nil, connectivity.ErrDenied
	}
	snapshot, err := value.Snapshot()
	if err != nil {
		return nil, err
	}
	local, err := netip.ParseAddr(snapshot.Node.AssignedIP)
	if err != nil || !local.Is4() {
		return nil, connectivity.ErrDenied
	}
	filter := &DatagramFilter{value: value, lease: lease, local: local,
		peers: make(map[netip.Addr]peerGrants), replies: make(map[datagram]time.Time)}
	for _, peer := range snapshot.Peers {
		if len(peer.AllowedIPs) != 1 {
			return nil, connectivity.ErrDenied
		}
		prefix, err := netip.ParsePrefix(peer.AllowedIPs[0])
		if err != nil || prefix.Bits() != 32 || !prefix.Addr().Is4() || prefix.Addr() == local {
			return nil, connectivity.ErrDenied
		}
		if _, exists := filter.peers[prefix.Addr()]; exists {
			return nil, connectivity.ErrDenied
		}
		filter.peers[prefix.Addr()] = peerGrants{ownerOut: peer.RemoteAccessEgressUntil, id: peer.ID, ingress: peer.IngressACLGrants, egress: peer.ACLGrants}
	}
	return filter, nil
}

func (f *DatagramFilter) Allow(packet []byte, outbound bool, now time.Time) bool {
	permission := f.lease.Permissions()
	if now.IsZero() || !permission.ExistingFlows || !f.lease.AllowsPathMap(f.value) {
		return false
	}
	d, ok := parseDatagram(packet)
	if !ok {
		return false
	}
	local, remote := d.destination, d.source
	if outbound {
		local, remote = d.source, d.destination
	}
	peer, known := f.peers[remote]
	if local != f.local || !known || !f.lease.AllowsPeerPath(f.value, peer.id) {
		return false
	}
	if d.protocol == 6 {
		return f.allowTCP(d, packet[33], peer, outbound, permission.NewFlows, now)
	}
	if ends, exists := f.replies[d]; exists && now.Before(ends) && f.lease.GrantDeadlineCurrent(f.value, ends) {
		if d.protocol == 1 {
			delete(f.replies, d)
		}
		return true
	}
	if !outbound && (f.accountBlocksInbound || f.managed != nil && f.managed.blocked.Load()) {
		return false
	}
	if !permission.NewFlows || d.protocol == 1 && d.icmpType != 8 {
		return false
	}

	grants := peer.ingress
	if outbound {
		grants = peer.egress
	}
	for _, grant := range grants {
		ends := now.Add(datagramFlowLifetime)
		if grant.ValidUntil != nil && grant.ValidUntil.Before(ends) {
			ends = *grant.ValidUntil
		}
		if !now.Before(ends) || !f.lease.GrantDeadlineCurrent(f.value, ends) {
			continue
		}
		if !allowsDatagram(grant, d) {
			continue
		}
		for key, until := range f.replies {
			if !now.Before(until) {
				delete(f.replies, key)
			}
		}
		reply := d.reply()
		if _, exists := f.replies[reply]; !exists && len(f.replies) >= maxDatagramFlows {
			return false
		}
		f.replies[reply] = ends
		return true
	}
	return false
}

// Track the reverse tuple only after a granted SYN. Revalidate the initiating
// direction on every segment so an expired ACL cannot be extended by traffic.
func (f *DatagramFilter) allowTCP(d datagram, flags byte, peer peerGrants, outbound, newFlows bool, now time.Time) bool {
	const syn, ack, rst = 2, 16, 4
	opening := flags&syn != 0 && flags&ack == 0
	if !opening && flags&(ack|rst) == 0 {
		return false
	}
	if !opening && now.Before(f.replies[d]) {
		d = d.reply()
		outbound = !outbound
	}
	reply := d.reply()
	if opening {
		if !newFlows || !outbound && (f.accountBlocksInbound || f.managed != nil && f.managed.blocked.Load()) {
			return false
		}
		for k, until := range f.replies {
			if !now.Before(until) {
				delete(f.replies, k)
			}
		}
		if _, ok := f.replies[reply]; !ok && len(f.replies) >= maxDatagramFlows {
			return false
		}
	} else if !now.Before(f.replies[reply]) {
		return false
	}
	grants := peer.ingress
	if outbound {
		grants = peer.egress
	}
	if end := peer.ownerOut; outbound && d.destPort == connectivity.RemoteCarrierPort && end != nil && now.Before(*end) && f.lease.GrantDeadlineCurrent(f.value, *end) {
		if flags&rst != 0 {
			delete(f.replies, reply)
		} else {
			until := now.Add(datagramFlowLifetime)
			if end.Before(until) {
				until = *end
			}
			f.replies[reply] = until
		}
		return true
	}
	for _, grant := range grants {
		carrier := outbound && d.destPort == connectivity.RemoteCarrierPort && carrierAllowed(grant, d.destination)
		if !allowsDatagram(grant, d) && !carrier {
			continue
		}
		ends := now.Add(datagramFlowLifetime)
		if grant.ValidUntil != nil && grant.ValidUntil.Before(ends) {
			ends = *grant.ValidUntil
		}
		if !now.Before(ends) || !f.lease.GrantDeadlineCurrent(f.value, ends) {
			continue
		}
		if flags&rst != 0 {
			delete(f.replies, reply)
		} else {
			f.replies[reply] = ends
		}
		return true
	}
	return false
}

func allowsDatagram(grant coordinator.ACLGrant, packet datagram) bool {
	destination := netip.PrefixFrom(packet.destination, 32).String()
	for _, cidr := range grant.DestinationCIDRs {
		if cidr != destination {
			continue
		}
		for _, port := range grant.AllowedPorts {
			if port == (coordinator.ACLPort{Protocol: coordinator.ProtocolAll}) ||
				packet.protocol == 6 && port == (coordinator.ACLPort{Protocol: "tcp", Port: int(packet.destPort)}) ||
				packet.protocol == 17 && port == (coordinator.ACLPort{Protocol: "udp", Port: int(packet.destPort)}) {
				return true
			}
		}
	}
	return false
}

// The authenticated carrier multiplexes TCP services. The stream authority
// and packet switch verify the exact target service through BindTCP.
func carrierAllowed(g coordinator.ACLGrant, peer netip.Addr) bool {
	for _, port := range g.AllowedPorts {
		if port.Protocol == "tcp" && port.Port > 0 && port.Port <= 65535 && allowsDatagram(g, datagram{destination: peer, protocol: 6, destPort: uint16(port.Port)}) {
			return true
		}
	}
	return false
}
