package connectivity

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/testwire"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	signing "github.com/endless-net/signing/api/contract"
)

type announcementsFunc func(context.Context, string) (control.Announcement, error)

type clockFunc func() (ClockSample, error)

func TestRegisteredDeviceCanLoginWithItsKey(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	tr := transportFixture(t, f, nil)
	session, err := tr.deviceSession(t.Context(), v)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := tr.getDeviceRelayAccess(t.Context(), v, session)
	if err != nil || !grant.ExpiresAt.After(f.now) {
		t.Fatal("device login after sleep", err)
	}
}

func (f clockFunc) Sample() (ClockSample, error) { return f() }

func (f announcementsFunc) Fetch(ctx context.Context, origin string) (control.Announcement, error) {
	return f(ctx, origin)
}

type mapFixture struct {
	profile                  state.Profile
	config                   VerifierConfig
	trust                    control.Announcement
	now                      time.Time
	mapPrivate, relayPrivate *mldsa.PrivateKey
	value                    coordinator.NetworkMapSnapshot
}

func newMapFixture(t *testing.T) *mapFixture {
	t.Helper()
	f := &mapFixture{now: time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)}
	bundle := func(seed byte) (signing.BootstrapTrustBundle, *mldsa.PrivateKey) {
		private := testwire.MLDSAKey(bytes.Repeat([]byte{seed}, 32))
		public := private.PublicKey().Bytes()
		hash := sha256.Sum256(public)
		id := "ml-dsa-65:" + base64.RawURLEncoding.EncodeToString(hash[:])
		before, after := f.now.Add(-time.Hour), f.now.Add(2*time.Hour)
		return signing.BootstrapTrustBundle{Version: 2, ActiveKeyID: id, Keys: []signing.BootstrapTrustKey{{KeyID: id, Algorithm: "ml-dsa-65", PublicKey: base64.RawURLEncoding.EncodeToString(public), NotBefore: &before, NotAfter: &after}}}, private
	}
	mapBundle, mapPrivate := bundle(61)
	relayBundle, relayPrivate := bundle(63)
	f.mapPrivate, f.relayPrivate = mapPrivate, relayPrivate
	raw, err := json.Marshal(signing.ServerKeyResponse{TrustBundle: mapBundle, RelayTrustBundle: relayBundle})
	if err != nil {
		t.Fatal(err)
	}
	f.trust, err = control.DecodeAnnouncement("https://control.example", raw, f.now)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := state.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := keys.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	const profileID = "862e4ef0-fe90-4b89-bbbd-6e5f67bf8c56"
	a, err := enrollment.New(enrollment.Binding{AttemptID: "487fb261-c50e-4fad-8e3a-47622509959b", RequestID: "b8c8f430-ce98-444d-84c5-61dcd346b4b5", ProfileID: profileID, Owner: "S-1-5-21-1", ControlOrigin: f.trust.Origin, DeviceKeyHash: fingerprint}, f.now.Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	a.Phase = enrollment.Registered
	a.AccountID = "account"
	a.NetworkID = "network"
	a.NodeID = "node"
	f.profile = state.Profile{ID: profileID, ControlOrigin: f.trust.Origin, Keys: keys, Attempt: &a, Trust: state.ServerTrust{KeyID: f.trust.KeyID, AnnouncementID: f.trust.ID, Bundle: f.trust.Bundle}, Secrets: state.RemoteSecrets{RequestProof: "fixture-request-proof-00000000000000000", RegistrationID: a.RequestID, RegistrationRequest: "original-request"}}
	f.profile.Connection = &state.ConnectionState{}
	if _, err := f.profile.Connection.AcceptIntent(state.IntentConnected, f.now); err != nil {
		t.Fatal(err)
	}
	localKey, err := ecdh.X25519().NewPrivateKey(keys.WireGuardPrivate)
	if err != nil {
		t.Fatal(err)
	}
	peerKey, err := ecdh.X25519().NewPrivateKey(bytes.Repeat([]byte{64}, 32))
	if err != nil {
		t.Fatal(err)
	}
	expires := f.now.Add(time.Minute)
	f.value = coordinator.NetworkMapSnapshot{Revision: coordinator.MapRevision{Network: 9007199254740993}, Network: coordinator.Network{ID: a.NetworkID, AccountID: a.AccountID, CIDR: "100.70.0.0/24", Revision: 9007199254740993}, Node: coordinator.Node{ID: a.NodeID, NetworkID: a.NetworkID, PublicKey: base64.StdEncoding.EncodeToString(localKey.PublicKey().Bytes()), AssignedIP: "100.70.0.1", ApprovalState: "approved", Status: "online"}, Peers: []coordinator.Peer{{ID: "peer", NetworkID: a.NetworkID, PublicKey: base64.StdEncoding.EncodeToString(peerKey.PublicKey().Bytes()), Endpoint: "192.0.2.1:51820", EndpointGeneration: 9007199254740993, EndpointExpiresAt: &expires, AllowedIPs: []string{"100.70.0.2/32"}, ACLRestricted: true, ACLGrants: []coordinator.ACLGrant{{DestinationCIDRs: []string{"100.70.0.2/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 443}}}}, IngressACLGrants: []coordinator.ACLGrant{{DestinationCIDRs: []string{"100.70.0.1/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "udp", Port: 53}}}}}}}
	f.config = VerifierConfig{Now: func() time.Time { return f.now }, CallTimeout: time.Second, MaxBytes: 65536, MaxPeers: 10, MaxRules: 100, MaxCredentialBytes: 8192, Announcements: announcementsFunc(func(ctx context.Context, origin string) (control.Announcement, error) {
		if _, ok := ctx.Deadline(); !ok || origin != f.profile.ControlOrigin {
			t.Fatal("trust fetch unbounded/foreign")
		}
		return f.trust, nil
	})}
	base := f.now
	f.config.Clock = clockFunc(func() (ClockSample, error) {
		uptime := time.Hour + f.now.Sub(base)
		return ClockSample{Wall: f.now, Uptime: uptime, UpperUptime: uptime, Epoch: "fixture-runtime"}, nil
	})
	return f
}

func (f *mapFixture) sign(t *testing.T, previous *state.MapCursor, issued time.Time) []byte {
	t.Helper()
	key := f.trust.KeyID
	payload, err := coordinator.NetworkMapSigningPayload(f.value, key, issued)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(payload)
	f.value.MapSignature = &coordinator.MapSignature{Version: 11, Algorithm: "ml-dsa-65-network-map-v11", KeyID: key, IssuedAt: issued, PayloadHash: hex.EncodeToString(hash[:]), Signature: base64.RawURLEncoding.EncodeToString(testwire.MLDSASignature(f.mapPrivate, payload))}
	event := coordinator.MapStreamEvent{Type: "snapshot", ProtocolVersion: 3, Capabilities: []string{"snapshot", "signed-delta", "checkpoint", "resync", "heartbeat"}, EventID: "map:" + f.value.MapSignature.PayloadHash, To: f.value.Revision, Snapshot: &f.value, ResultSignature: f.value.MapSignature}
	if previous != nil {
		event.Type = "resync"
		event.From = previous.Revision
	}
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func (f *mapFixture) openingRecord(t *testing.T, raw []byte, nonce string) []byte {
	t.Helper()
	var event coordinator.MapStreamEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		t.Fatal(err)
	}
	proof := coordinator.MapTimeProof{Nonce: nonce, MapHash: event.ResultSignature.PayloadHash, ServerTime: event.ResultSignature.IssuedAt}
	payload, err := coordinator.MapTimeProofSigningPayload(proof, *event.ResultSignature)
	if err != nil {
		t.Fatal(err)
	}
	proof.Signature = base64.RawURLEncoding.EncodeToString(testwire.MLDSASignature(f.mapPrivate, payload))
	event.TimeProof = &proof
	result, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	return append(result, '\n')
}

func TestVerifierAuthenticatesSubjectDirectionExpiryAndProtectsSnapshot(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	raw := f.sign(t, nil, f.now)
	m, err := v.Verify(context.Background(), raw, nil)
	if err != nil || m.Denied() || m.Cursor().Revision.Network != 9007199254740993 {
		t.Fatal("valid current map failed", err)
	}
	copyMap, err := m.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	copyMap.Peers[0].IngressACLGrants[0].AllowedPorts[0].Port = 22
	unchanged, err := m.Snapshot()
	if err != nil || unchanged.Peers[0].IngressACLGrants[0].AllowedPorts[0].Port != 53 || unchanged.Peers[0].ACLGrants[0].AllowedPorts[0].Port != 443 {
		t.Fatal("consumer mutated verified directed grants", err)
	}
	cursor := m.Cursor()
	if _, err := v.Verify(context.Background(), raw, &cursor); !errors.Is(err, ErrReplay) {
		t.Fatal("replay became confirmation", err)
	}
	f.now = f.now.Add(time.Second)
	end := f.now.Add(time.Minute)
	f.value.Peers[0].EndpointExpiresAt = &end
	next, err := v.Verify(context.Background(), f.sign(t, &cursor, f.now), &cursor)
	if err != nil || next.Cursor().Revision != cursor.Revision || !next.Cursor().IssuedAt.After(cursor.IssuedAt) {
		t.Fatal("fresh current same-revision map rejected", err)
	}
}

func TestOfflineDirectoryPeerHasNoTransportAuthority(t *testing.T) {
	f, _, clock, lease, cancel := leaseFixture(t, time.Minute)
	defer cancel()
	f.config.IndependentGrantExpiry = true
	verifier, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	p := &f.value.Peers[0]
	p.Endpoint, p.EndpointGeneration, p.EndpointExpiresAt, p.Status = "", 0, nil, "offline"
	end := f.now.Add(10 * time.Second)
	p.ACLGrants[0].ValidUntil, p.IngressACLGrants = &end, nil
	m, err := verifier.Verify(context.Background(), f.sign(t, nil, f.now), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Confirm(m); err != nil {
		t.Fatal(err)
	}
	rows := m.OfflinePeers(lease, f.now)
	active, err := m.TransportSnapshot()
	if err != nil || len(rows) != 1 || rows[0].ID != p.ID || rows[0].Address != "100.70.0.2" || len(active.Peers) != 0 || lease.AllowsPeerPath(m, p.ID) {
		t.Fatalf("unexpected directory or transport: rows=%v peers=%v err=%v", rows, active.Peers, err)
	}
	guards := m.WithOfflineRouteGuards(active).Peers
	if len(guards) != 1 || guards[0].AllowedIPs[0] != "100.70.0.2/32" || len(guards[0].ACLGrants)+len(guards[0].IngressACLGrants) != 0 || guards[0].PublicKey != "" {
		t.Fatal(guards)
	}
	clock.advance(10*time.Second, 10*time.Second)
	if len(m.OfflinePeers(lease, end)) != 0 {
		t.Fatal("expired directory grant remained visible")
	}
}

func TestResyncAcceptsOtherPeerWhileEndpointExpiresDuringTrustFetch(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	value, err := v.Verify(ctx, f.sign(t, nil, f.now), nil)
	if err != nil {
		t.Fatal(err)
	}
	cursor := value.Cursor()
	f.now = f.now.Add(time.Second)
	expiry := f.now.Add(35 * time.Millisecond)
	third := f.value.Peers[0]
	third.ID = "third"
	key, err := ecdh.X25519().NewPrivateKey(bytes.Repeat([]byte{80}, 32))
	if err != nil {
		t.Fatal(err)
	}
	third.PublicKey = base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
	third.AllowedIPs = []string{"100.70.0.3/32"}
	third.ACLGrants = nil
	third.EndpointExpiresAt = &expiry
	f.value.Peers = append(f.value.Peers, third)
	raw := f.sign(t, &cursor, f.now)
	v.config.Announcements = announcementsFunc(func(context.Context, string) (control.Announcement, error) {
		f.now = f.now.Add(44 * time.Millisecond)
		return f.trust, nil
	})
	next, err := v.Verify(ctx, raw, &cursor)
	if err != nil || !f.now.After(expiry) || next.Cursor().PayloadHash == cursor.PayloadHash {
		t.Fatalf("delayed resync failed to advance the verified map: %v", err)
	}
	if !samePeerPath(value.snapshot.Peers[0], next.snapshot.Peers[0]) {
		t.Fatal("resync changed an independent peer path")
	}
}

func TestVerifierRejectsSignedButUnsafeDeviceProfiles(t *testing.T) {
	for _, name := range []string{"foreign-account", "foreign-network", "foreign-node", "foreign-key", "ipv6", "dns", "subnet", "default", "fallback-ports", "unrestricted", "foreign-peer", "self-peer", "duplicate-peer", "duplicate-ip", "ingress-target", "egress-target", "wildcard-port", "protocol", "endpoint-loopback", "endpoint-candidates", "key-expired", "unapproved", "future-issued", "peer-limit", "rule-limit", "denial-with-peers"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			issued := f.now
			switch name {
			case "foreign-account":
				f.value.Network.AccountID = "foreign"
			case "foreign-network":
				f.value.Network.ID = "foreign"
			case "foreign-node":
				f.value.Node.ID = "foreign"
			case "foreign-key":
				f.value.Node.PublicKey = f.value.Peers[0].PublicKey
			case "ipv6":
				f.value.Node.AssignedIPv6 = "fd00::1"
			case "dns":
				f.value.Network.DNS = []string{"192.0.2.53"}
			case "subnet":
				f.value.Peers[0].AllowedIPs = []string{"100.70.0.0/24"}
			case "default":
				f.value.Peers[0].AllowedIPs = []string{"0.0.0.0/0"}
			case "fallback-ports":
				f.value.Peers[0].AllowedPorts = []coordinator.ACLPort{{Protocol: "tcp", Port: 22}}
			case "unrestricted":
				f.value.Peers[0].ACLRestricted = false
			case "foreign-peer":
				f.value.Peers[0].NetworkID = "other"
			case "self-peer":
				f.value.Peers[0].ID = f.value.Node.ID
			case "duplicate-peer":
				f.value.Peers = append(f.value.Peers, f.value.Peers[0])
			case "duplicate-ip":
				f.value.Peers[0].AllowedIPs = []string{"100.70.0.1/32"}
			case "ingress-target":
				f.value.Peers[0].IngressACLGrants[0].DestinationCIDRs = []string{"100.70.0.2/32"}
			case "egress-target":
				f.value.Peers[0].ACLGrants[0].DestinationCIDRs = []string{"100.70.0.1/32"}
			case "wildcard-port":
				f.value.Peers[0].ACLGrants[0].AllowedPorts = nil
			case "protocol":
				f.value.Peers[0].ACLGrants[0].AllowedPorts[0].Protocol = "icmp"
			case "endpoint-loopback":
				f.value.Peers[0].Endpoint = "127.0.0.1:51820"
			case "endpoint-candidates":
				f.value.Peers[0].EndpointCandidates = []string{"192.0.2.2:51820"}
			case "key-expired":
				end := f.now
				f.value.Node.KeyExpiryEnabled = true
				f.value.Node.KeyExpiresAt = &end
			case "unapproved":
				f.value.Node.ApprovalState = "pending"
			case "future-issued":
				issued = f.now.Add(time.Second)
			case "peer-limit":
				f.config.MaxPeers = 1
				f.value.Peers = append(f.value.Peers, f.value.Peers[0])
			case "rule-limit":
				f.config.MaxRules = 1
			case "denial-with-peers":
				f.value.Node.Status = "revoked"
			}
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			m, err := v.Verify(context.Background(), f.sign(t, nil, issued), nil)
			if err == nil || m.snapshot.MapSignature != nil {
				t.Fatal("signed unsafe map accepted")
			}
			switch name {
			case "future-issued":
				want := ErrMapNotYetValid
				if !errors.Is(err, want) || !errors.Is(err, ErrMapEnvelope) {
					t.Fatalf("expected envelope rejection, got %v", err)
				}
			case "endpoint-loopback":
				if !errors.Is(err, ErrMapProfile) {
					t.Fatalf("expected peer configuration rejection, got %v", err)
				}
			}
		})
	}
}

func TestVerifierDenialAndDenyAllAreDifferentFromUnavailableAuthority(t *testing.T) {
	for _, name := range []string{"denial", "deny-all", "outage", "changed-trust", "wrong-purpose", "outer-signature", "outer-revision", "expired", "future"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			f.value.Peers = []coordinator.Peer{}
			if name == "denial" {
				f.value.Node.Status = "revoked"
				f.value.Node.ApprovalState = "pending"
			}
			raw := f.sign(t, nil, f.now)
			switch name {
			case "outage":
				v.config.Announcements = announcementsFunc(func(context.Context, string) (control.Announcement, error) {
					return control.Announcement{}, errors.New("secret-trust-diagnostic")
				})
			case "changed-trust":
				f.trust.ID = "sha256:other"
			case "wrong-purpose":
				var trust signing.ServerKeyResponse
				_ = json.Unmarshal(f.trust.Bundle, &trust)
				key := trust.RelayTrustBundle.ActiveKeyID
				payload, err := coordinator.NetworkMapSigningPayload(f.value, key, f.now)
				if err != nil {
					t.Fatal(err)
				}
				hash := sha256.Sum256(payload)
				var event coordinator.MapStreamEvent
				_ = json.Unmarshal(raw, &event)
				sig := event.Snapshot.MapSignature
				sig.KeyID = key
				sig.PayloadHash = hex.EncodeToString(hash[:])
				sig.Signature = base64.RawURLEncoding.EncodeToString(testwire.MLDSASignature(f.relayPrivate, payload))
				event.ResultSignature = sig
				raw, _ = json.Marshal(event)
			case "outer-signature":
				var event coordinator.MapStreamEvent
				_ = json.Unmarshal(raw, &event)
				event.ResultSignature.Signature = "changed"
				raw, _ = json.Marshal(event)
			case "outer-revision":
				var event coordinator.MapStreamEvent
				_ = json.Unmarshal(raw, &event)
				event.To.Network++
				raw, _ = json.Marshal(event)
			case "expired":
				f.now = f.now.Add(time.Minute)
			case "future":
				f.now = f.now.Add(-time.Second)
			}
			m, err := v.Verify(context.Background(), raw, nil)
			if name == "denial" || name == "deny-all" || name == "expired" {
				if err != nil || m.Denied() != (name == "denial") {
					t.Fatal("denial/deny-all semantics lost", err)
				}
			} else if err == nil || m.snapshot.MapSignature != nil || strings.Contains(err.Error(), "secret") {
				t.Fatal("unsafe authority became new map or leaked diagnostics", err)
			}
		})
	}
}

func TestVerifierRejectsRollbackAndDoesNotPromoteControlEvents(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	first, err := v.Verify(context.Background(), f.sign(t, nil, f.now), nil)
	if err != nil {
		t.Fatal(err)
	}
	cursor := first.Cursor()
	if _, err := v.Verify(t.Context(), f.sign(t, &cursor, f.now.Add(-time.Second)), &cursor); !errors.Is(err, ErrMapIssueRollback) {
		t.Fatal("older signed issue time lost its reason", err)
	}
	f.value.Peers[0].EndpointGeneration++
	if _, err := v.Verify(t.Context(), f.sign(t, &cursor, f.now), &cursor); !errors.Is(err, ErrMapContentConflict) {
		t.Fatal("conflicting signed payload at identical revision and issue time lost its reason", err)
	}
	f.value.Revision.Network--
	f.value.Network.Revision = f.value.Revision.Network
	if _, err := v.Verify(context.Background(), f.sign(t, &cursor, f.now), &cursor); !errors.Is(err, ErrMapRevisionRollback) {
		t.Fatal("network rollback accepted", err)
	}
	for _, kind := range []string{"heartbeat", "checkpoint"} {
		event := coordinator.MapStreamEvent{Type: kind, ProtocolVersion: 3, Capabilities: []string{"snapshot", "signed-delta", "checkpoint", "resync", "heartbeat"}, EventID: "event", From: cursor.Revision, To: cursor.Revision}
		raw, _ := json.Marshal(event)
		if _, err := v.Verify(context.Background(), raw, &cursor); !errors.Is(err, ErrNoMap) {
			t.Fatal("control event became authoritative confirmation", err)
		}
	}
}

func TestVerifierCancellationProtocolRecoveryAndSafeDiagnostics(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%+v %#v", v, v), base64.StdEncoding.EncodeToString(f.profile.Keys.IdentityPrivate)) {
		t.Fatal("verifier formatting exposes credential")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := v.Verify(ctx, f.sign(t, nil, f.now), nil); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled map accepted", err)
	}
	event := coordinator.MapStreamEvent{Type: "delta", ProtocolVersion: 3, Capabilities: []string{"snapshot", "signed-delta", "checkpoint", "resync", "heartbeat"}, EventID: "delta", BaseHash: strings.Repeat("a", 64), Delta: &coordinator.MapDelta{}, ResultSignature: &coordinator.MapSignature{}}
	raw, _ := json.Marshal(event)
	if _, err := v.Verify(context.Background(), raw, nil); !errors.Is(err, ErrResync) {
		t.Fatal("unreconstructed delta became authority", err)
	}
	if _, err := NewVerifier(state.Profile{}, f.config); !errors.Is(err, ErrConfig) {
		t.Fatal("unbound verifier accepted")
	}
}

func TestMapAndEndpointKeepBootstrapOutageSeparateFromTrust(t *testing.T) {
	f := newMapFixture(t)
	current := f.trust
	var bundle signing.ServerKeyResponse
	if err := json.Unmarshal(current.Bundle, &bundle); err != nil {
		t.Fatal(err)
	}
	private := testwire.MLDSAKey(bytes.Repeat([]byte{65}, 32))
	public := private.PublicKey().Bytes()
	digest := sha256.Sum256(public)
	key := &bundle.TrustBundle.Keys[0]
	key.KeyID = "ml-dsa-65:" + base64.RawURLEncoding.EncodeToString(digest[:])
	key.PublicKey = base64.RawURLEncoding.EncodeToString(public)
	bundle.TrustBundle.ActiveKeyID = key.KeyID
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := control.DecodeAnnouncement(current.Origin, raw, f.now)
	if err != nil || changed.ID == current.ID || changed.KeyID == current.KeyID {
		t.Fatalf("expected a valid changed identity: %v", err)
	}
	for _, scope := range []string{"node:map", "node:endpoint"} {
		t.Run(scope, func(t *testing.T) {
			config := f.config
			var announcement control.Announcement
			var fetchErr error
			config.Announcements = announcementsFunc(func(context.Context, string) (control.Announcement, error) {
				return announcement, fetchErr
			})
			v, err := NewVerifier(f.profile, config)
			if err != nil {
				t.Fatal(err)
			}
			for _, tc := range []struct {
				name         string
				announcement control.Announcement
				fetchErr     error
				want         error
			}{
				{"503", control.Announcement{}, control.ErrBootstrapUnavailable, ErrUnavailable},
				{"upstream rejected", control.Announcement{}, control.ErrBootstrapProtocol, ErrProtocol},
				{"local checkpoint", control.Announcement{}, errors.Join(control.ErrBootstrapState, state.ErrUncertain), control.ErrBootstrapState},
				{"recovered", current, nil, nil},
				{"unauthorized key change", changed, nil, ErrTrust},
				{"rejected bootstrap", control.Announcement{}, control.ErrBootstrap, ErrTrust},
			} {
				t.Run(tc.name, func(t *testing.T) {
					announcement, fetchErr = tc.announcement, tc.fetchErr
					trust, err := v.currentTrust(t.Context())
					if !errors.Is(err, tc.want) || trust.announcement.ID != tc.announcement.ID && err == nil ||
						err != nil && trust.announcement.ID != "" {
						t.Errorf("trust = %q, error = %v, expected %v", trust.announcement.ID, err, tc.want)
					}
				})
			}
		})
	}
}

func TestSignedDirectoryRequiresMatchingOutboundGrant(t *testing.T) {
	f := newMapFixture(t)
	f.config.ResolverDNS = true
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	p := f.value.Peers[0]
	f.value.Network.Services = []coordinator.AdvertisedService{{ID: "docs", Name: "Docs", DNSName: "docs.internal", Ports: []coordinator.ServicePort{{Protocol: "tcp", Port: 443}}, Hosts: []coordinator.ServiceHost{{NodeID: p.ID, PublicKey: p.PublicKey}}}}
	check := func(valid bool) {
		t.Helper()
		raw := f.sign(t, nil, f.now)
		_, err := v.Verify(t.Context(), raw, nil)
		if valid && err != nil || !valid && !errors.Is(err, ErrMap) {
			t.Fatal("directory verification", valid, err)
		}
	}
	check(true)
	s := &f.value.Network.Services[0]
	s.Ports[0] = coordinator.ServicePort{Protocol: "udp", Port: 53}
	check(false)
	s.Ports[0] = coordinator.ServicePort{Protocol: "tcp", Port: 443}
	s.Hosts[0].PublicKey = f.value.Node.PublicKey
	check(false)
}
func TestDeviceLoginAfterFortyHoursDiscardsCachedControlAndRelay(t *testing.T) {
	f := newMapFixture(t)
	var trust signing.ServerKeyResponse
	if err := json.Unmarshal(f.trust.Bundle, &trust); err != nil {
		t.Fatal(err)
	}
	until := f.now.Add(48 * time.Hour)
	for _, bundle := range []*signing.BootstrapTrustBundle{&trust.TrustBundle, &trust.RelayTrustBundle} {
		bundle.Keys[0].NotAfter = &until
	}
	raw, err := json.Marshal(trust)
	if err != nil {
		t.Fatal(err)
	}
	f.trust, err = control.DecodeAnnouncement(f.profile.ControlOrigin, raw, f.now)
	if err != nil {
		t.Fatal(err)
	}
	f.profile.Trust = state.ServerTrust{KeyID: f.trust.KeyID, AnnouncementID: f.trust.ID, Bundle: raw}
	tr := transportFixture(t, f, nil)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	old, err := tr.deviceSession(t.Context(), v)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := tr.getDeviceRelayAccess(t.Context(), v, old)
	if err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(40 * time.Hour)
	if grant.ExpiresAt.After(f.now) {
		t.Fatal("fixture grant still valid")
	}
	fresh, err := tr.getDeviceRelayAccess(t.Context(), v, old)
	if err != nil || fresh.SessionID != grant.SessionID || !fresh.ExpiresAt.After(f.now) {
		t.Fatal("registered device could not renew its relay grant", err)
	}

}

func TestLargeSignedMapBounds(t *testing.T) {
	f := newMapFixture(t)
	for i := 3; i <= 180; i++ {
		p := f.value.Peers[0]
		seed := sha256.Sum256([]byte(fmt.Sprint(i)))
		key, err := ecdh.X25519().NewPrivateKey(seed[:])
		if err != nil {
			t.Fatal(err)
		}
		p.PublicKey = base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
		p.ID = fmt.Sprintf("peer-%03d", i)
		p.AllowedIPs = []string{fmt.Sprintf("100.70.0.%d/32", i)}
		p.ACLGrants = []coordinator.ACLGrant{{DestinationCIDRs: p.AllowedIPs, AllowedPorts: p.ACLGrants[0].AllowedPorts}}
		f.value.Peers = append(f.value.Peers, p)
	}
	raw := f.sign(t, nil, f.now)
	if len(raw) <= 65536 {
		t.Fatal("small fixture")
	}
	for _, tc := range []struct {
		name               string
		peers, rules, size int
	}{
		{"default", DefaultMaxPeers, DefaultMaxRules, DefaultMaxMapBytes},
		{"bytes", DefaultMaxPeers, DefaultMaxRules, 65536},
		{"peers", len(f.value.Peers) - 1, DefaultMaxRules, DefaultMaxMapBytes},
		{"rules", DefaultMaxPeers, 32, DefaultMaxMapBytes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := f.config
			cfg.MaxPeers, cfg.MaxRules, cfg.MaxBytes = tc.peers, tc.rules, tc.size
			v, err := NewVerifier(f.profile, cfg)
			if err != nil {
				t.Fatal(err)
			}
			_, err = v.Verify(t.Context(), raw, nil)
			if (err == nil) != (tc.name == "default") {
				t.Fatal("unexpected admission", err)
			}
		})
	}
}
