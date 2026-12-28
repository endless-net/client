// Package connectivity verifies current device connectivity before any native
// effects. A verified map is separate from desired intent, OS application and
// path health; no value in this package claims an application resource works.
package connectivity

import (
	"context"
	"crypto/ecdh"
	"crypto/mldsa"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/managedsettings"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	signing "github.com/endless-net/signing/api/contract"
)

var (
	ErrConfig              = errors.New("invalid connectivity configuration")
	ErrMap                 = errors.New("invalid current network map")
	ErrMapEvent            = fmt.Errorf("%w: stream event", ErrMap)
	ErrMapEnvelope         = fmt.Errorf("%w: signed envelope", ErrMap)
	ErrMapTimeProof        = fmt.Errorf("%w: map time proof", ErrMapEnvelope)
	ErrMapNotYetValid      = fmt.Errorf("%w: future issue time", ErrMapEnvelope)
	ErrMapRelay            = fmt.Errorf("%w: relay configuration", ErrMap)
	ErrMapProfile          = fmt.Errorf("%w: network or peer configuration", ErrMap)
	ErrTrust               = errors.New("current connectivity trust unavailable")
	ErrMapSigningKey       = fmt.Errorf("%w: current map signing key", ErrTrust)
	ErrMapRevisionRollback = fmt.Errorf("%w: map_revision_rollback", ErrStale)
	ErrMapIssueRollback    = fmt.Errorf("%w: map_issue_time_rollback", ErrStale)
	ErrMapContentConflict  = fmt.Errorf("%w: map_content_conflict", ErrStale)
	ErrControlConflict     = fmt.Errorf("%w: control_conflict", ErrStale)
	ErrReplay              = errors.New("network map replay")
	ErrStale               = errors.New("network map rollback")
	ErrNoMap               = errors.New("event is not a new authoritative map")
	ErrResync              = errors.New("network map resynchronization required")

	ErrCredentialInvalid = errors.New("node credential verification failed")
)

const (
	DefaultMaxPeers    = 501
	DefaultMaxRules    = 65536
	DefaultMaxMapBytes = 1 << 20
)

type VerifierConfig struct {
	ManagedSettings, MobileManagedSettings bool
	// OnStreamResponse observes liveness only after receipt of a verified control record.
	OnMetricsConsent                                 func(context.Context, string, uint64, state.MapCursor, time.Time)
	OnStreamResponse                                 func(received time.Time, idleTimeout time.Duration)
	IndependentGrantExpiry                           bool
	UnavailableResourceGuards                        bool
	IPv4ResourceRoutes                               bool
	IPv4ResourceForwarding                           bool
	IPv4ExitRouting                                  bool
	ResolverDNS                                      bool
	PeerDirectoryOnly                                bool
	Announcements                                    control.Announcements
	Now                                              func() time.Time
	MaxBytes, MaxPeers, MaxRules, MaxCredentialBytes int
	CallTimeout                                      time.Duration
	Clock                                            Clock
}

type Verifier struct {
	identityPrivate                                   *mldsa.PrivateKey
	config                                            VerifierConfig
	profileID, origin, account, network, node, public string
	anchorID                                          string
	generation                                        uint64
	floor                                             *state.MapCursor
}

func (*Verifier) String() string   { return "[private connectivity verifier]" }
func (*Verifier) GoString() string { return "[private connectivity verifier]" }

func NewVerifier(p state.Profile, c VerifierConfig) (*Verifier, error) {
	if c.Clock == nil {
		return nil, ErrConfig
	}
	return newBinding(p, c, true)
}

func newBinding(p state.Profile, c VerifierConfig, connected bool) (*Verifier, error) {
	if _, err := coordinator.MapDeliveryMaxBytes(c.MaxBytes); err != nil {
		return nil, ErrConfig
	}
	if p.Connection == nil || p.Connection.Generation == 0 || p.Connection.Intent != state.IntentConnected && p.Connection.Intent != state.IntentDisconnected || connected && p.Connection.Intent != state.IntentConnected || p.Attempt != nil && !pathID(p.Attempt.NodeID) {
		return nil, ErrConfig
	}
	if c.Announcements == nil || c.Now == nil || c.MaxBytes < 1 || c.MaxPeers < 1 || c.MaxRules < 1 || c.MaxCredentialBytes < 1 || c.CallTimeout < time.Millisecond || c.CallTimeout > 30*time.Second || p.Attempt == nil || p.Attempt.Validate() != nil || p.Attempt.Phase != enrollment.Registered || p.Attempt.Uncertain || p.Attempt.ProfileID != p.ID || p.Attempt.ControlOrigin != p.ControlOrigin || p.Trust.AnnouncementID == "" {
		return nil, ErrConfig
	}
	fingerprint, err := p.Keys.Fingerprint()
	if err != nil || fingerprint != p.Attempt.DeviceKeyHash {
		return nil, ErrConfig
	}
	private, err := ecdh.X25519().NewPrivateKey(p.Keys.WireGuardPrivate)
	if err != nil {
		return nil, ErrConfig
	}
	// Stored trust is only an identity cursor. Fresh root verification in
	// trusted() precedes all key use, allowing an expired old pin to refresh.
	floor, err := copyCursor(p.Connection.MapCursor)
	if err != nil {
		return nil, err
	}
	identity, err := p.Keys.IdentitySigningKey()
	if err != nil {
		return nil, ErrConfig
	}
	return &Verifier{identityPrivate: identity, config: c, profileID: p.ID, origin: p.ControlOrigin, account: p.Attempt.AccountID, network: p.Attempt.NetworkID, node: p.Attempt.NodeID, public: base64.StdEncoding.EncodeToString(private.PublicKey().Bytes()), anchorID: p.Trust.AnnouncementID, generation: p.Connection.Generation, floor: floor}, nil
}

func (v *Verifier) previous(cursor *state.MapCursor) (*state.MapCursor, error) {
	if cursor == nil {
		return copyCursor(v.floor)
	}
	copyValue, err := copyCursor(cursor)
	if err != nil {
		return nil, err
	}
	if v.floor != nil && copyValue.Revision.Network < v.floor.Revision.Network {
		return nil, ErrMapRevisionRollback
	}
	if v.floor != nil && copyValue.IssuedAt.Before(v.floor.IssuedAt) {
		return nil, ErrMapIssueRollback
	}
	if v.floor != nil && copyValue.Revision == v.floor.Revision && copyValue.IssuedAt.Equal(v.floor.IssuedAt) && copyValue.PayloadHash != v.floor.PayloadHash {
		return nil, ErrMapContentConflict
	}
	return copyValue, nil
}

type mapTrust struct {
	signing.ServerKeyResponse
	announcement control.Announcement
	rootVerified bool
}

func (v *Verifier) currentTrust(parent context.Context) (mapTrust, error) {
	var empty mapTrust
	if parent.Err() != nil {
		return empty, parent.Err()
	}
	ctx, cancel := context.WithTimeout(parent, v.config.CallTimeout)
	defer cancel()
	announcement, err := v.config.Announcements.Fetch(ctx, v.origin)
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	switch {
	case errors.Is(err, control.ErrBootstrapUnavailable):
		return empty, ErrUnavailable
	case errors.Is(err, control.ErrBootstrapState):
		return empty, err
	case errors.Is(err, control.ErrBootstrapProtocol):
		return empty, ErrProtocol
	}
	now := v.config.Now()
	rootVerified := announcement.Checkpoint().Revision != 0
	// An HTTPS response or a new self-consistent bundle is not an authorized
	// rotation. Only the strict root-verified source can approve a newer bundle.
	if err != nil || announcement.Origin != v.origin || (rootVerified || announcement.ID != v.anchorID) && !announcement.VerifiedAt(now) || announcement.Validate(now) != nil {
		return empty, ErrTrust
	}
	var trust signing.ServerKeyResponse
	if json.Unmarshal(announcement.Bundle, &trust) != nil {
		return empty, ErrTrust
	}
	return mapTrust{ServerKeyResponse: trust, announcement: announcement, rootVerified: rootVerified}, nil
}

// DirectoryPeer identifies a permitted device without an active endpoint.
type DirectoryPeer struct {
	ID, Hostname, Address string
	ValidUntil            time.Time
}

// Map is immutable verified input. Its cursor may be durably recorded before
// application, but it is never restored as authority after a daemon restart.
type Map struct {
	translations
	peerRoutes      map[string][]coordinator.ApplicationRoute
	peerNames       map[domainNameKey][]netip.Addr
	offlinePeers    []DirectoryPeer
	accountPolicy   state.AccountPolicySnapshot
	restrictions    managedsettings.Restrictions
	signals         *DirectSignals
	access          *deviceSession
	candidateNonce  string
	candidates      map[string]candidatePlan
	candidateSerial uint64
	servicePeers    map[coordinator.ServiceHost]servicePeerAuthority
	snapshot        coordinator.NetworkMapSnapshot
	profileID       string
	anchorID        string
	generation      uint64
	denied          bool
	verified        ClockSample
	timeProof       mapTimeAuthority
}

func (Map) String() string   { return "[verified connectivity map]" }
func (Map) GoString() string { return "[verified connectivity map]" }

// WithRestrictions attaches local enforcement inputs without altering signed data.
func (m Map) WithRestrictions(r managedsettings.Restrictions) Map { m.restrictions = r; return m }
func (m Map) Restrictions() managedsettings.Restrictions          { return m.restrictions }
func (m Map) AccountSettings(mobile bool) (map[managedsettings.Key]managedsettings.AccountValue, error) {
	if m.snapshot.MapSignature == nil {
		return nil, ErrMap
	}
	return managedsettings.AccountSettings(m.snapshot.Network.ClientPolicy, mobile)
}

func (m Map) Denied() bool { return m.denied }

// IntentGeneration is this verifier's protected local intent binding, not an
// assertion taken from a peer advertisement or the map's optional profiles.
func (m Map) IntentGeneration() uint64 { return m.generation }

// CheckBinding fences a verified result against the latest protected local
// profile. It neither verifies new input nor restores authority from a cursor.
func (m Map) CheckBinding(p state.Profile, generation uint64) error {
	if m.snapshot.MapSignature == nil || p.ID != m.profileID || p.Connection == nil || generation != m.generation || p.Connection.Generation != generation || p.Connection.Intent != state.IntentConnected || p.Trust.AnnouncementID != m.anchorID {
		return state.ErrStale
	}
	return nil
}

// FreshSince accepts only a verifier receipt from after a new session's own
// clock fence. A saved cursor/signature cannot stand in for a post-restart fetch.
func (m Map) FreshSince(sample ClockSample) bool {
	return m.snapshot.MapSignature != nil && sample.valid() && m.verified.valid() && m.verified.Epoch == sample.Epoch && m.verified.Uptime > sample.UpperUptime && !m.verified.Wall.Before(sample.Wall)
}

// OfflinePeers returns the directory rows whose policy window is still current.
func (m Map) OfflinePeers(lease *Lease, now time.Time) []DirectoryPeer {
	var peers []DirectoryPeer
	for _, peer := range m.offlinePeers {
		if peer.ValidUntil.IsZero() || lease.ExpiryCurrent(m, peer.ValidUntil, now) {
			peers = append(peers, peer)
		}
	}
	return peers
}

// WithOfflineRouteGuards adds drop-only destinations for native route and
// firewall installation. No endpoint, packet grants or transport key is supplied.
func (m Map) WithOfflineRouteGuards(s coordinator.NetworkMapSnapshot) coordinator.NetworkMapSnapshot {
	if len(m.offlinePeers) == 0 {
		return s
	}
	s.Peers = slices.Clone(s.Peers)
	for _, p := range m.offlinePeers {
		s.Peers = append(s.Peers, coordinator.Peer{ID: p.ID, Status: "offline", AllowedIPs: []string{p.Address + "/32"}, ACLRestricted: true})
	}
	return s
}

func (m Map) Cursor() state.MapCursor {
	if m.snapshot.MapSignature == nil {
		return state.MapCursor{}
	}
	cursor := state.MapCursor{Revision: m.snapshot.Revision, PayloadHash: m.snapshot.MapSignature.PayloadHash, IssuedAt: m.snapshot.MapSignature.IssuedAt}
	cursor.AccountPolicy = m.accountPolicy
	if settings := m.snapshot.Network.ClientSettings; settings != nil {
		cursor.ClientSettings = *settings
	}
	if p := m.snapshot.Network.WindowsUpdatePolicy; p != nil {
		cursor.WindowsUpdatePolicy = *p
	}
	return cursor
}

// Snapshot returns a deep copy so an adapter cannot change the verified map or
// another consumer's ACL slices by mutating its local projection.
func (m Map) Snapshot() (coordinator.NetworkMapSnapshot, error) {
	var result coordinator.NetworkMapSnapshot
	if m.snapshot.MapSignature == nil {
		return result, ErrMap
	}
	snapshot := m.snapshot
	if len(m.peerRoutes) > 0 {
		snapshot.Network.Applications = slices.Clone(snapshot.Network.Applications)
		for i, a := range snapshot.Network.Applications {
			if len(a.DomainRouters) > 0 {
				snapshot.Network.Applications[i].Routes = m.peerRoutes[a.ID]
			}
		}
	}
	raw, err := json.Marshal(snapshot)
	if err != nil || json.Unmarshal(raw, &result) != nil {
		return coordinator.NetworkMapSnapshot{}, ErrMap
	}
	return result, nil
}

func (v *Verifier) Verify(parent context.Context, raw []byte, previous *state.MapCursor) (Map, error) {
	return v.verify(parent, raw, previous, false, nil)
}

// VerifySnapshot permits a requested full snapshot with From=0, while retaining
// the durable anti-rollback floor. It never treats a saved signature as a grant.
func (v *Verifier) VerifySnapshot(parent context.Context, raw []byte, previous *state.MapCursor) (Map, error) {
	return v.verify(parent, raw, previous, true, nil)
}

func (v *Verifier) verify(parent context.Context, raw []byte, previous *state.MapCursor, full bool, challenge *mapTimeChallenge) (Map, error) {
	var empty Map
	if parent.Err() != nil {
		return empty, parent.Err()
	}
	maxBytes, err := coordinator.MapDeliveryMaxBytes(v.config.MaxBytes)
	if err != nil {
		return empty, ErrConfig
	}
	event, err := coordinator.DecodeMapStreamEvent(raw, maxBytes)
	if err != nil {
		return empty, ErrMapEvent
	}
	return v.verifyEvent(parent, event, previous, full, challenge)
}

func (v *Verifier) verifyEvent(parent context.Context, event coordinator.MapStreamEvent, previous *state.MapCursor, full bool, challenge *mapTimeChallenge) (Map, error) {
	return v.verifyStreamEvent(parent, event, previous, full, challenge, false, mapTimeAuthority{})
}

func (v *Verifier) verifyStreamEvent(parent context.Context, event coordinator.MapStreamEvent, previous *state.MapCursor, full bool, challenge *mapTimeChallenge, retainReplay bool, opening mapTimeAuthority) (Map, error) {
	var empty Map
	var replay bool
	if parent.Err() != nil {
		return empty, parent.Err()
	}
	previous, err := v.previous(previous)
	if err != nil {
		return empty, err
	}
	if (challenge == nil) != (event.TimeProof == nil) {
		return empty, ErrMapTimeProof
	}
	if event.Type == "heartbeat" || event.Type == "checkpoint" {
		if previous == nil || event.From != previous.Revision || event.To != previous.Revision {
			return empty, ErrMapEvent
		}
		return empty, ErrNoMap
	}
	if event.Type == "delta" {
		return empty, ErrResync
	}
	value := event.Snapshot
	if value == nil || value.MapSignature == nil || event.ResultSignature == nil || !sameSignature(value.MapSignature, event.ResultSignature) || event.To != value.Revision || value.Revision.Network == 0 || value.Revision.Global != 0 || value.Network.Revision != value.Revision.Network || value.RegistrationBinding != "" {
		return empty, ErrMapEnvelope
	}
	snapshot, err := json.Marshal(value)
	if err != nil || len(snapshot) > v.config.MaxBytes {
		return empty, ErrMapEnvelope
	}
	trust, err := v.currentTrust(parent)
	if err != nil {
		return empty, err
	}
	if v.config.Clock == nil {
		return empty, ErrConfig
	}
	sample, clockErr := v.config.Clock.Sample()
	if clockErr != nil || !sample.valid() {
		return empty, ErrClock
	}
	now := sample.Wall
	sig := value.MapSignature
	key, err := signing.ResolveBootstrapKey(trust.TrustBundle, sig.KeyID, now)
	if err != nil || key.NotBefore != nil && sig.IssuedAt.Before(*key.NotBefore) || key.NotAfter != nil && !sig.IssuedAt.Before(*key.NotAfter) {
		return empty, ErrMapSigningKey
	}
	public, err := base64.RawURLEncoding.Strict().DecodeString(key.PublicKey)
	if err != nil {
		return empty, ErrMapSigningKey
	}
	publicKey, err := mldsa.NewPublicKey(mldsa.MLDSA65(), public)
	if err != nil {
		return empty, ErrMapSigningKey
	}
	start, end := now, now
	timeProof := opening
	if !opening.serverTime.IsZero() {
		if challenge != nil {
			return empty, ErrMapTimeProof
		}
		start, err = opening.lower(sample)
		if err != nil {
			return empty, err
		}
		end, err = opening.upper(sample)
		if err != nil {
			return empty, err
		}
	}
	if challenge != nil {
		if coordinator.VerifyMapTimeProof(*event.TimeProof, *sig, challenge.nonce, publicKey) != nil {
			return empty, ErrMapTimeProof
		}
		timeProof = mapTimeAuthority{serverTime: event.TimeProof.ServerTime, sent: challenge.sent}
		start = timeProof.serverTime
		end, err = timeProof.upper(sample)
		if err != nil {
			return empty, err
		}
	}
	if sig.IssuedAt.After(start) {
		return empty, ErrMapNotYetValid
	}
	if coordinator.VerifyNetworkMap(*value, publicKey, v.account, v.network, v.node, v.public, start) != nil {
		return empty, ErrMapEnvelope
	}
	if previous != nil {
		hash, hashErr := hex.DecodeString(previous.PayloadHash)
		if previous.Revision.Global != 0 || previous.Revision.Network == 0 || previous.IssuedAt.IsZero() || hashErr != nil || len(hash) != 32 || hex.EncodeToString(hash) != previous.PayloadHash {
			return empty, ErrConfig
		}
		if value.Revision.Network < previous.Revision.Network {
			return empty, ErrMapRevisionRollback
		}
		if sig.IssuedAt.Before(previous.IssuedAt) {
			return empty, ErrMapIssueRollback
		}
		if sig.PayloadHash == previous.PayloadHash {
			if !retainReplay || challenge == nil {
				return empty, ErrReplay
			}
			replay = true
		} else if value.Revision == previous.Revision && !sig.IssuedAt.After(previous.IssuedAt) {
			return empty, ErrMapContentConflict
		}
		fullSnapshot := full && event.Type == "snapshot" && event.From == (coordinator.MapRevision{})
		if event.From != previous.Revision && !fullSnapshot {
			return empty, ErrResync
		}
	} else if event.From != (coordinator.MapRevision{}) {
		return empty, ErrResync
	}
	denied := value.Node.Status == "revoked"
	if relayMap(*value) != nil {
		return empty, ErrMapRelay
	}
	if v.profile(*value, end, denied) != nil {
		return empty, ErrMapProfile
	}
	if !timeProof.serverTime.IsZero() {
		if trust.announcement.Validate(end) != nil {
			return empty, ErrTrust
		}
		verified, clockErr := v.config.Clock.Sample()
		if clockErr != nil || verified.Uptime < sample.UpperUptime || verified.Wall.Before(sample.Wall) {
			return empty, ErrClock
		}
		sample = verified
		if challenge != nil {
			timeProof.received = verified
		}
		end, err = timeProof.upper(sample)
		if err != nil {
			return empty, err
		}
		if trust.rootVerified && !trust.announcement.VerifiedAt(end) {
			return empty, ErrTrust
		}
		if !keyCurrentAt(key, end) {
			return empty, ErrMapSigningKey
		}
	}
	if parent.Err() != nil {
		return empty, parent.Err()
	}
	if d := MapDNSConfig(*value); d != nil {
		if d.PublicFilter != nil && len(d.PublicFilter.Rules) > v.config.MaxRules {
			return empty, ErrDNSAssignment
		}
		if _, err := CompileMapDNS(*value, nil); err != nil {
			return empty, err
		}
		peerZone := d.MagicDNSEnabled && d.Suffix != "" && slices.ContainsFunc(d.Zones, func(zone coordinator.DNSZone) bool {
			return strings.EqualFold(strings.TrimSuffix(zone.Name, "."), strings.TrimSuffix(d.Suffix, "."))
		})
		supported := v.config.ResolverDNS || v.config.PeerDirectoryOnly && peerZone && peerDirectoryOnly(*value, d)
		if !supported || d.HTTPSCertsEnabled || (d.MagicDNSEnabled || d.Suffix != "") && !peerZone {
			return empty, &UnsupportedDNS{
				Resolver: v.config.ResolverDNS, Magic: d.MagicDNSEnabled, PeerZone: peerZone,
				Override: d.OverrideLocalDNS, Certificates: d.HTTPSCertsEnabled, Filter: d.PublicFilter != nil,
				Zones: len(d.Zones), SearchDomains: len(d.SearchDomains), Nameservers: len(d.Nameservers),
				Services: len(value.Network.Services),
			}
		}
	}
	var servicePeers map[coordinator.ServiceHost]servicePeerAuthority
	if !denied && len(value.Network.Services) > 0 {
		servicePeers = servicePeerAuthorities(*value)
	}
	m := Map{servicePeers: servicePeers, snapshot: *value, profileID: v.profileID, anchorID: v.anchorID, generation: v.generation, denied: denied, verified: sample, timeProof: timeProof}
	m.extractOfflinePeers()
	if value.Network.ClientPolicy != nil {
		fields, err := m.AccountSettings(v.config.MobileManagedSettings)
		if err != nil {
			return empty, ErrMapProfile
		}
		if len(fields) > 0 {
			m.accountPolicy = state.AccountPolicySnapshot{AccountID: v.account, NetworkID: v.network, NodeID: v.node,
				AllowInbound: fields[managedsettings.AllowInbound], AcceptDNS: fields[managedsettings.AcceptDNS], AcceptRoutes: fields[managedsettings.AcceptRoutes]}
		}
	}
	if replay {
		return m, ErrReplay
	}
	return m, nil
}

func (m *Map) extractOfflinePeers() {
	// Keep directory-only rows out of all packet, relay and DNS adapters.
	for _, p := range m.snapshot.Peers {
		if p.Status != "offline" {
			continue
		}
		row := DirectoryPeer{ID: p.ID, Hostname: p.Hostname, Address: strings.TrimSuffix(p.AllowedIPs[0], "/32")}
		unbounded := p.RemoteAccessTarget
		for _, grants := range [][]coordinator.ACLGrant{p.ACLGrants, p.IngressACLGrants} {
			for _, grant := range grants {
				if grant.ValidUntil == nil {
					unbounded = true
				} else if grant.ValidUntil.After(row.ValidUntil) {
					row.ValidUntil = *grant.ValidUntil
				}
			}
		}
		if unbounded {
			row.ValidUntil = time.Time{}
		}
		m.offlinePeers = append(m.offlinePeers, row)
	}
	if len(m.offlinePeers) > 0 {
		m.snapshot.Peers = slices.DeleteFunc(slices.Clone(m.snapshot.Peers), func(p coordinator.Peer) bool { return p.Status == "offline" })
	}
}

func sameSignature(a, b *coordinator.MapSignature) bool {
	return a.Version == b.Version && a.KeyID == b.KeyID && a.Algorithm == b.Algorithm && a.PayloadHash == b.PayloadHash && a.Signature == b.Signature && a.IssuedAt.Equal(b.IssuedAt)
}

func identifier(value string) bool {
	return value != "" && len(value) <= 128 && strings.TrimSpace(value) == value && !strings.ContainsFunc(value, func(c rune) bool { return unicode.IsSpace(c) || unicode.IsControl(c) })
}
func address(value string) (netip.Addr, bool) {
	a, err := netip.ParseAddr(value)
	return a, err == nil && a.Is4() && !a.IsUnspecified() && !a.IsLoopback() && !a.IsMulticast() && a.String() == value
}
func wireGuardKey(value string) bool {
	raw, err := base64.StdEncoding.Strict().DecodeString(value)
	if err != nil || len(raw) != 32 || base64.StdEncoding.EncodeToString(raw) != value {
		return false
	}
	var sum byte
	for _, b := range raw {
		sum |= b
	}
	return sum != 0
}

func (v *Verifier) profile(value coordinator.NetworkMapSnapshot, now time.Time, denied bool) error {
	n := value.Network
	if !validSTUNEndpoints(value.STUNEndpoints) || n.IPv6CIDR != "" || len(n.DNS) != 0 || n.ClientPolicy != nil && !v.config.ManagedSettings || len(n.SharePeerGrants) != 0 || value.Node.AssignedIPv6 != "" || len(value.Node.AdvertisedIPs) != 0 || len(value.Peers) > v.config.MaxPeers {
		return ErrMap
	}
	if len(n.Applications) > 0 {
		if denied || !v.config.UnavailableResourceGuards {
			return ErrMap
		}
		if v.config.IPv4ResourceRoutes {
			if err := validateIPv4ResourceRoutes(value, v.config.MaxRules, v.config.IPv4ResourceForwarding, v.config.IPv4ExitRouting); err != nil {
				return err
			}
		} else if _, err := UnavailableResourcePrefixes(value, v.config.MaxRules); err != nil {
			return err
		}
	}
	prefix, err := netip.ParsePrefix(n.CIDR)
	local, ok := address(value.Node.AssignedIP)
	if err != nil || !prefix.Addr().Is4() || prefix.Bits() == 0 || prefix != prefix.Masked() || !ok || !prefix.Contains(local) {
		return ErrMap
	}
	if denied {
		if len(value.Peers) != 0 || len(n.Services) != 0 {
			return ErrMap
		}
		return nil
	}
	if value.Node.ApprovalState != "approved" || value.Node.KeyExpiryEnabled && (value.Node.KeyExpiresAt == nil || !now.Before(*value.Node.KeyExpiresAt)) {
		return ErrMap
	}
	ids, keys, ips := map[string]bool{v.node: true}, map[string]bool{v.public: true}, map[string]bool{local.String(): true}
	rules := 0
	for _, peer := range value.Peers {
		if !identifier(peer.ID) || ids[peer.ID] || keys[peer.PublicKey] || !wireGuardKey(peer.PublicKey) || peer.NetworkID != v.network || !peer.ACLRestricted || len(peer.AllowedPorts) != 0 || len(peer.EndpointCandidates) != 0 || peer.Status == "revoked" || len(peer.AllowedIPs) != 1 {
			return ErrMap
		}
		peerPrefix, err := netip.ParsePrefix(peer.AllowedIPs[0])
		if err != nil || peerPrefix.Bits() != 32 || !prefix.Contains(peerPrefix.Addr()) {
			return ErrMap
		}
		peerAddress, ok := address(peerPrefix.Addr().String())
		if !ok || ips[peerAddress.String()] || peer.AllowedIPs[0] != peerAddress.String()+"/32" {
			return ErrMap
		}
		for _, end := range []*time.Time{peer.RemoteAccessEgressUntil, peer.RemoteAccessIngressUntil} {
			if end != nil && (peer.Status == "offline" || value.MapSignature == nil || !end.After(value.MapSignature.IssuedAt) || !v.config.IndependentGrantExpiry) {
				return ErrMap
			}
		}
		if peer.Status == "offline" {
			if peer.Endpoint != "" || peer.EndpointGeneration != 0 || peer.EndpointExpiresAt != nil || peer.Transport != nil || !peer.RemoteAccessTarget && len(peer.ACLGrants)+len(peer.IngressACLGrants) == 0 {
				return ErrMap
			}
		} else if endpoint, err := netip.ParseAddrPort(peer.Endpoint); err != nil || !endpoint.Addr().Is4() || endpoint.Addr().IsUnspecified() || endpoint.Addr().IsLoopback() || endpoint.Addr().IsMulticast() || endpoint.Port() == 0 || endpoint.String() != peer.Endpoint || peer.EndpointGeneration == 0 || peer.EndpointExpiresAt == nil || peer.EndpointExpiresAt.IsZero() {
			return ErrMap
		}
		for _, direction := range []struct {
			grants      []coordinator.ACLGrant
			destination string
		}{{peer.ACLGrants, peerAddress.String() + "/32"}, {peer.IngressACLGrants, local.String() + "/32"}} {
			for _, grant := range direction.grants {
				if end := grant.ValidUntil; end != nil {
					if !v.config.IndependentGrantExpiry || value.MapSignature == nil || !end.After(value.MapSignature.IssuedAt) {
						return ErrMap
					}
				}
				if len(grant.DestinationCIDRs) != 1 || grant.DestinationCIDRs[0] != direction.destination || len(grant.AllowedPorts) == 0 {
					return ErrMap
				}
				for _, port := range grant.AllowedPorts {
					rules++
					if rules > v.config.MaxRules || !port.Valid() {
						return ErrMap
					}
				}
			}
		}
		ids[peer.ID], keys[peer.PublicKey], ips[peerAddress.String()] = true, true, true
	}
	return nil
}

// PersistCursor fences a late verified response against the latest durable
// intent before native apply. A failed/uncertain commit must not enable traffic.
func PersistCursor(ctx context.Context, store *state.Store, generation uint64, m Map) error {
	return persistMapCursor(ctx, store, generation, m, false)
}

// RecordAppliedMap records a local OS result for diagnostics only. The signed
// map must still be the current target of this registration and user intent.
func RecordAppliedMap(ctx context.Context, store *state.Store, generation uint64, m Map) error {
	return persistMapCursor(ctx, store, generation, m, true)
}

func persistMapCursor(ctx context.Context, store *state.Store, generation uint64, m Map, applied bool) error {
	if store == nil || m.snapshot.MapSignature == nil || m.profileID == "" || generation == 0 || generation != m.generation {
		return ErrConfig
	}
	return store.UpdateCurrent(ctx, func(value *state.State) error {
		p, exists := value.Profiles[m.profileID]
		if !exists || value.ActiveProfileID != m.profileID || p.Connection == nil || p.Connection.Intent != state.IntentConnected || p.Connection.Generation != generation || p.Trust.AnnouncementID != m.anchorID {
			return state.ErrStale
		}
		cursor := m.Cursor()
		if applied {
			target := p.Connection.MapCursor
			if value.ActiveProfileID != p.ID || p.Attempt == nil || p.Attempt.NodeID != m.snapshot.Node.ID || p.Attempt.NetworkID != m.snapshot.Network.ID || p.Attempt.AccountID != m.snapshot.Network.AccountID || m.Denied() ||
				target == nil || target.Revision != cursor.Revision || target.PayloadHash != cursor.PayloadHash || !target.IssuedAt.Equal(cursor.IssuedAt) {
				return state.ErrStale
			}
			p.Connection.LastAppliedMap = &cursor
		} else {
			p.Connection.MapCursor = &cursor
		}
		value.Profiles[m.profileID] = p
		return nil
	})
}

func validSTUNEndpoints(endpoints []coordinator.STUNEndpoint) bool {
	ids, addresses := map[string]bool{}, map[string]bool{}
	for _, e := range endpoints {
		if !validSTUNAddress(e.Addr) || e.ID == "" || strings.TrimSpace(e.ID) != e.ID || ids[e.ID] || addresses[e.Addr] {
			return false
		}
		ids[e.ID], addresses[e.Addr] = true, true
	}
	return true
}

func validSTUNAddress(raw string) bool {
	if addr, err := netip.ParseAddrPort(raw); err == nil {
		return addr.Addr().Is4() && addr.Addr().IsGlobalUnicast() && addr.Port() != 0 && addr.String() == raw
	}
	host, port, err := net.SplitHostPort(raw)
	n, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || portErr != nil || n == 0 || strconv.FormatUint(n, 10) != port || net.JoinHostPort(host, port) != raw {
		return false
	}
	// Require a qualified DNS name, excluding malformed numeric IPv4 literals.
	_, valid := dnsDomain(host)
	last := strings.LastIndexByte(host, '.')
	return valid && last > 0 && strings.Trim(host[last+1:], "0123456789") != ""
}
