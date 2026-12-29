// Package dataplane owns the Client's tunnel adapters. WireGuard cryptokey
// routing is not the directed TCP/UDP authorization boundary: the supplied TUN
// must enforce the current policy and lease on both reads and writes.
package dataplane

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/managedsettings"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"github.com/endless-net/tunnel-go/wireguard/conn"
	"github.com/endless-net/tunnel-go/wireguard/device"
	"github.com/endless-net/tunnel-go/wireguard/tun"
)

var ErrConfiguration = errors.New("invalid WireGuard configuration")
var ErrEngine = errors.New("WireGuard engine failed")
var ErrNetworkInventory = errors.New("underlay inventory unavailable")
var ErrClosed = errors.New("WireGuard engine closed")

type wireGuardDevice interface {
	IpcSetOperation(io.Reader) error
	Up() error
	Close()
}

// Engine owns the device, its UDP bind and its supplied TUN after construction.
// Closing it stops these handles; it does not prove native route/filter removal.
// There is deliberately no raw UAPI, private-key getter or IpcGet diagnostic API.
type Engine struct {
	mu          sync.Mutex
	device      wireGuardDevice
	maxPeers    int
	listenPort  uint16
	bind        *leaseBind
	public      string
	peers       map[string]bool
	bindings    map[string]primaryPeerBinding
	closed      bool
	accountLazy bool
	direct      *directTracker
	lease       *connectivity.Lease
	reservation *engineReservation
}

type primaryPeerBinding struct {
	node, prefix, resources, endpoint, staticRoutes string
	generation                                      uint64
}

func primaryPeerBindings(peers []coordinator.Peer, prefixes map[string][]string) map[string]primaryPeerBinding {
	result := make(map[string]primaryPeerBinding, len(peers))
	for _, p := range peers {
		binding := bindingForPrimaryPeer(p)
		binding.resources = strings.Join(prefixes[p.PublicKey], ",")
		result[p.PublicKey] = binding
	}
	return result
}

// Only signed domain answers can rotate in-place. Preserve the existing
// queue reset for changes of static route ownership.
func primaryPathBindings(snapshot coordinator.NetworkMapSnapshot, paths []connectivity.ResourcePath, prefixes map[string][]string) map[string]primaryPeerBinding {
	bindings := primaryPeerBindings(snapshot.Peers, prefixes)
	domains := make(map[string]bool)
	for _, app := range snapshot.Network.Applications {
		domains[app.ID] = app.TargetType == "domain"
	}
	var fixed []connectivity.ResourcePath
	for _, path := range paths {
		if !domains[path.ApplicationID] {
			fixed = append(fixed, path)
		}
	}
	for key, list := range prefixesForResourcePaths(fixed) {
		b := bindings[key]
		b.staticRoutes = strings.Join(list, ",")
		bindings[key] = b
	}
	return bindings
}

func (b primaryPeerBinding) sameIdentity(other primaryPeerBinding) bool {
	b.resources, other.resources = "", ""
	b.endpoint, other.endpoint = "", ""
	return b == other
}

func bindingForPrimaryPeer(p coordinator.Peer) primaryPeerBinding {
	b := primaryPeerBinding{node: p.ID, endpoint: p.Endpoint}
	if len(p.AllowedIPs) == 1 {
		b.prefix = p.AllowedIPs[0]
	}
	if p.Transport != nil {
		b.generation = p.Transport.PeerAdvertisement.IntentGeneration
	}
	return b
}

func (*Engine) String() string   { return "[WireGuard engine]" }
func (*Engine) GoString() string { return "[WireGuard engine]" }

// NewEngine does not allocate an adapter or change addresses/routes/firewall.
// The native owner must supply its policy-guarded TUN, with durable journal
// preparation and deny rules already in place. Engine adds mandatory checks of
// the same current-intent Lease at TUN read/write and post-encryption UDP send.
// Invalid arguments retain caller ownership; success transfers both tunnel and
// bind to the Engine. The lease check alone is not a stateful ACL implementation.
// A zero listenPort asks the OS for a free port. BoundPort reports the actual
// port after the engine opens its bind.
func NewEngine(tunnel tun.Device, bind conn.Bind, maxPeers int, listenPort uint16, lease *connectivity.Lease) (*Engine, error) {
	if tunnel == nil || bind == nil || maxPeers <= 0 || lease == nil {
		return nil, ErrConfiguration
	}
	// Upstream UAPI errors/logging may contain their input. Keep the engine
	// logger silent and return only typed owner errors from this boundary.
	direct := newDirectTracker()
	guard := &leaseBind{Bind: &directBind{Bind: bind, tracker: direct}, permissions: lease.Permissions, listenPort: listenPort}
	d := device.NewDevice(&leaseTUN{Device: tunnel, permissions: lease.Permissions}, guard, device.NewLogger(device.LogLevelSilent, ""))
	d.SetSessionStateFunc(direct.session)
	d.SetPriorityMessageOnEstablishmentFunc(direct.currentKey)
	return &Engine{device: d, maxPeers: maxPeers, listenPort: listenPort, bind: guard, direct: direct, lease: lease}, nil
}

// BoundPort reports only an acknowledged open socket, not peer reachability or
// authority. It does not use IpcGet or return any device/key diagnostics.
func (e *Engine) BoundPort() (uint16, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return 0, ErrClosed
	}
	if e.bind == nil {
		return 0, ErrEngine
	}
	port := uint16(e.bind.port.Load())
	if port == 0 {
		return 0, ErrEngine
	}
	return port, nil
}

// Apply accepts only the immutable verifier result. The caller must fence its
// durable intent/cursor and install the map's packet policy before this call.
// Apply does not imply a handshake, reachable peer, or product Connected state.
// Any failed update closes the engine: UAPI mutation is not transactional.
func (e *Engine) Apply(ctx context.Context, m connectivity.Map, private []byte) error {
	snapshot, err := m.Snapshot()
	if m.Denied() {
		e.Close()
		return connectivity.ErrRevoked
	}
	if err != nil {
		e.Close()
		return ErrConfiguration
	}
	return e.apply(ctx, snapshot, private)
}

func (e *Engine) apply(ctx context.Context, snapshot coordinator.NetworkMapSnapshot, private []byte) error {
	paths, err := mapResourcePaths(snapshot)
	if err != nil {
		e.Close()
		return err
	}
	return e.applyPaths(ctx, snapshot, private, paths)
}

func (e *Engine) applyPaths(ctx context.Context, snapshot coordinator.NetworkMapSnapshot, private []byte, paths []connectivity.ResourcePath) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrClosed
	}
	if ctx == nil || ctx.Err() != nil {
		e.close()
		if ctx != nil {
			return ctx.Err()
		}
		return ErrConfiguration
	}
	prefixes, err := primaryPrefixes(snapshot, paths)
	if err != nil {
		return err
	}
	nextBindings := primaryPathBindings(snapshot, paths, prefixes)
	reset := make(map[string]bool)
	for key, previous := range e.bindings {
		if next, exists := nextBindings[key]; exists && !previous.sameIdentity(next) {
			reset[key] = true
		}
	}
	config, public, peers, err := configurationWithResets(snapshot, private, e.public, e.peers, e.maxPeers, e.listenPort, reset, prefixes, e.bindings)
	if err != nil {
		e.close()
		return err
	}
	defer clear(config)
	if err := e.direct.configure(snapshot.Peers, nextBindings); err != nil {
		e.close()
		return err
	}
	if e.device.IpcSetOperation(bytes.NewReader(config)) != nil || ctx.Err() != nil {
		e.close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrEngine
	}
	if e.device.Up() != nil || ctx.Err() != nil {
		e.close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrEngine
	}
	if e.bind == nil || e.bind.port.Load() == 0 {
		e.close()
		return ErrEngine
	}
	e.public, e.peers, e.bindings = public, peers, nextBindings
	e.accountLazy = managedsettings.LazyConnectionsDefault(snapshot.Network.ClientSettings)
	return nil
}

func (e *Engine) close() {
	if !e.closed {
		e.closed = true
		e.direct.close()
		e.device.Close()
		if e.reservation != nil {
			e.reservation.release()
		}
		e.peers = nil
		e.bindings = nil
	}
}

func (e *Engine) Close() { e.mu.Lock(); defer e.mu.Unlock(); e.close() }

// configuration projects only validated numeric endpoints and exact host
// prefixes to UAPI. ACLs stay at the packet boundary; AllowedIPs is never used
// as a substitute for direction/protocol/port authorization.
func configuration(m coordinator.NetworkMapSnapshot, private []byte, previousPublic string, previous map[string]bool, maxPeers int, listenPort uint16) ([]byte, string, map[string]bool, error) {
	prefixes, err := resourcePeerPrefixes(m)
	if err != nil {
		return nil, "", nil, err
	}
	return configurationWithResets(m, private, previousPublic, previous, maxPeers, listenPort, nil, prefixes, nil)
}

// A changed identity/address/intent requires peer.Stop and drained crypto
// workers before rebuilding the same public-key slot. Endpoint-only refreshes
// retain the existing session. This uses the pinned engine's own remove/add UAPI.
func configurationWithResets(m coordinator.NetworkMapSnapshot, private []byte, previousPublic string, previous map[string]bool, maxPeers int, listenPort uint16, reset map[string]bool, resourceIPs map[string][]string, prior map[string]primaryPeerBinding) ([]byte, string, map[string]bool, error) {
	key, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil || len(private) != 32 || bytes.Equal(private, make([]byte, 32)) || maxPeers <= 0 || len(m.Peers) > maxPeers || m.Node.Status == "revoked" {
		return nil, "", nil, ErrConfiguration
	}
	public := base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
	if m.Node.PublicKey != public || previousPublic != "" && previousPublic != public {
		return nil, "", nil, ErrConfiguration
	}
	local, err := netip.ParseAddr(m.Node.AssignedIP)
	if err != nil || !local.Is4() || local.IsUnspecified() || local.IsMulticast() || local.IsLoopback() {
		return nil, "", nil, ErrConfiguration
	}
	peers, addresses := make(map[string]bool, len(m.Peers)), map[netip.Addr]bool{local: true}
	for _, p := range m.Peers {
		pub, err := base64.StdEncoding.Strict().DecodeString(p.PublicKey)
		if err != nil || len(pub) != 32 || bytes.Equal(pub, make([]byte, 32)) || base64.StdEncoding.EncodeToString(pub) != p.PublicKey || p.PublicKey == public || peers[p.PublicKey] || !p.ACLRestricted || len(p.AllowedPorts) != 0 || len(p.AllowedIPs) != 1 {
			return nil, "", nil, ErrConfiguration
		}
		prefix, err := netip.ParsePrefix(p.AllowedIPs[0])
		if err != nil || !prefix.Addr().Is4() || prefix.Bits() != 32 || prefix.String() != p.AllowedIPs[0] || addresses[prefix.Addr()] || prefix.Addr().IsUnspecified() || prefix.Addr().IsLoopback() || prefix.Addr().IsMulticast() {
			return nil, "", nil, ErrConfiguration
		}
		endpoint, err := netip.ParseAddrPort(p.Endpoint)
		if err != nil || !endpoint.Addr().Is4() || endpoint.Addr().IsUnspecified() || endpoint.Addr().IsLoopback() || endpoint.Addr().IsMulticast() || endpoint.Port() == 0 || endpoint.String() != p.Endpoint {
			return nil, "", nil, ErrConfiguration
		}
		peers[p.PublicKey], addresses[prefix.Addr()] = true, true
	}
	var output bytes.Buffer
	// The buffer is private and cleared after synchronous application. Do not
	// put it in a formatted error, log, event, state journal or returned status.
	if previousPublic == "" {
		output.WriteString("listen_port=" + strconv.Itoa(int(listenPort)) + "\n")
		output.WriteString("private_key=")
		output.WriteString(hex.EncodeToString(private))
		output.WriteString("\nreplace_peers=true\n")
	}
	removed := make([]string, 0, len(previous))
	for p := range previous {
		if !peers[p] || reset[p] {
			removed = append(removed, p)
		}
	}
	sort.Strings(removed)
	for _, p := range removed {
		pub, err := base64.StdEncoding.Strict().DecodeString(p)
		if err != nil || len(pub) != 32 {
			clear(output.Bytes())
			return nil, "", nil, ErrConfiguration
		}
		output.WriteString("public_key=" + hex.EncodeToString(pub) + "\nremove=true\n")
	}
	for _, p := range m.Peers {
		pub, _ := base64.StdEncoding.Strict().DecodeString(p.PublicKey)
		old, exists := prior[p.PublicKey]
		fresh := !exists || reset[p.PublicKey]
		prefixes := resourceIPs[p.PublicKey]
		routes := fresh || old.resources != strings.Join(prefixes, ",")
		endpoint := fresh || old.endpoint != p.Endpoint
		if !routes && !endpoint {
			continue
		}
		output.WriteString("public_key=" + hex.EncodeToString(pub) + "\n")
		if fresh {
			output.WriteString("hybrid=true\n")
		}
		if routes {
			output.WriteString("replace_allowed_ips=true\nallowed_ip=" + p.AllowedIPs[0] + "\n")
			for _, prefix := range prefixes {
				output.WriteString("allowed_ip=" + prefix + "\n")
			}
		}
		if endpoint {
			output.WriteString("endpoint=" + p.Endpoint + "\n")
		}
	}
	output.WriteByte('\n')
	return output.Bytes(), public, peers, nil
}

// The native assignment lives for the map lease. Every installed path must
// cover that interval even if application of the map is delayed.
func mapResourcePaths(m coordinator.NetworkMapSnapshot) ([]connectivity.ResourcePath, error) {
	return eligibleResourcePaths(m, nil)
}

func eligibleResourcePaths(m coordinator.NetworkMapSnapshot, reachable func(coordinator.ServiceHost) bool) ([]connectivity.ResourcePath, error) {
	return preferredResourcePaths(m, reachable, nil)
}
func preferredResourcePaths(m coordinator.NetworkMapSnapshot, reachable func(coordinator.ServiceHost) bool, preferred func(string) coordinator.ServiceHost) ([]connectivity.ResourcePath, error) {
	var issued time.Time
	if m.MapSignature != nil {
		issued = m.MapSignature.IssuedAt
	}
	paths, err := connectivity.SelectPreferredResourcePaths(m, issued, reachable, preferred)
	if err != nil {
		return nil, ErrConfiguration
	}
	for _, p := range paths {
		if m.MapSignature == nil || !p.Route.ExpiresAt.After(issued) {
			return nil, ErrConfiguration
		}
	}
	return paths, nil
}

// Use the same canonical assignments for UAPI and for deciding when a peer
// must drain its crypto queues before another peer receives its subnet.
func resourcePeerPrefixes(m coordinator.NetworkMapSnapshot) (map[string][]string, error) {
	paths, err := mapResourcePaths(m)
	if err != nil {
		return nil, err
	}
	return primaryPrefixes(m, paths)
}

func primaryPrefixes(m coordinator.NetworkMapSnapshot, paths []connectivity.ResourcePath) (map[string][]string, error) {
	result := prefixesForResourcePaths(paths)
	transit, _, err := routerPacketPolicy(m)
	if err != nil {
		return nil, err
	}
	for _, peer := range m.Peers {
		if p, ok := transit.source6(peer.ID); ok {
			result[peer.PublicKey] = append(result[peer.PublicKey], p.String())
		}
	}
	return result, nil
}

func prefixesForResourcePaths(paths []connectivity.ResourcePath) map[string][]string {
	resourceIPs := make(map[string][]string)
	for _, p := range paths {
		key := p.Route.Connector.PublicKey
		resourceIPs[key] = append(resourceIPs[key], p.Prefix.String())
	}
	for key, prefixes := range resourceIPs {
		slices.Sort(prefixes)
		resourceIPs[key] = slices.Compact(prefixes)
	}
	return resourceIPs
}
