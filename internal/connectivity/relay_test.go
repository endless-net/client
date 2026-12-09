package connectivity

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/testwire"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	relay "github.com/endless-net/relay/api/wire"
	signing "github.com/endless-net/signing/api/contract"
)

func TestMapRelayEndpoints(t *testing.T) {
	for _, name := range []string{"valid", "foreign-protocol", "duplicate-edge", "nine-edges", "ambiguous-port"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			f.value.Relays = []relay.Endpoint{{ID: "edge", Addr: "relay.example:443", Protocol: relay.EndpointProtocolTLS, Priority: 0}}
			switch name {
			case "foreign-protocol":
				f.value.Relays[0].Protocol = "plaintext"
			case "duplicate-edge":
				f.value.Relays = append(f.value.Relays, f.value.Relays[0])
			case "nine-edges":
				for i := 0; i < 8; i++ {
					edge := f.value.Relays[0]
					edge.ID = strings.Repeat("x", i+1)
					f.value.Relays = append(f.value.Relays, edge)
				}
			case "ambiguous-port":
				f.value.Relays[0].Addr = "relay.example:0443"
			}
			verifier, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			raw := f.sign(t, nil, f.now.Add(-time.Second))
			value, err := verifier.Verify(t.Context(), raw, nil)
			if name == "valid" {
				if err != nil {
					t.Fatal("valid Relay map rejected", err)
				}
				snapshot, err := value.Snapshot()
				if err != nil || len(snapshot.Relays) != 1 {
					t.Fatal("Relay projection lost")
				}
				return
			}
			if err == nil {
				t.Fatal("invalid Relay input accepted despite a valid map signature", name)
			}
		})
	}
}

func TestDeviceGrantRequiresSignatureAndDeviceSessionBinding(t *testing.T) {
	f := newMapFixture(t)
	var trust signing.ServerKeyResponse
	if err := json.Unmarshal(f.trust.Bundle, &trust); err != nil {
		t.Fatal(err)
	}
	key := testwire.MLDSAKey(bytes.Repeat([]byte{63}, 32))
	b := deviceBinding{origin: f.trust.Origin, network: f.value.Network.ID, node: f.value.Node.ID, wireGuard: f.value.Node.PublicKey, identity: "enp_" + base64.RawURLEncoding.EncodeToString(testwire.MLDSAKey(f.profile.Keys.IdentityPrivate).PublicKey().Bytes())}
	s := deviceSession{binding: b, id: "session-A", now: f.config.Now, key: testwire.MLDSAKey(f.profile.Keys.IdentityPrivate)}
	base := relay.DeviceClaims{Algorithm: relay.CredentialAlgorithm, KeyID: trust.RelayTrustBundle.ActiveKeyID, Issuer: b.origin, Audience: relay.RelayAudience, Scope: relay.RelayConnectScope, WireGuardPublicKey: b.wireGuard, IdentityPublicKey: b.identity, NetworkID: b.network, NodeID: b.node, SessionID: s.id, AccessRevision: 3, ExpiresAt: f.now.Add(time.Minute)}
	for _, name := range []string{"valid", "issuer", "network", "node", "identity", "wg", "session", "revision", "expired", "signature", "wrong-key"} {
		t.Run(name, func(t *testing.T) {
			c := base
			switch name {
			case "issuer":
				c.Issuer = "https://other.example"
			case "network":
				c.NetworkID = "other"
			case "node":
				c.NodeID = "other"
			case "session":
				c.SessionID = "other"
			case "identity":
				c.IdentityPublicKey = "enp_" + base64.RawURLEncoding.EncodeToString(testwire.MLDSAKey(bytes.Repeat([]byte{69}, 32)).PublicKey().Bytes())
			case "wg":
				c.WireGuardPublicKey = base64.StdEncoding.EncodeToString(make([]byte, 32))
			case "revision":
				c.AccessRevision++
			case "expired":
				c.ExpiresAt = f.now
			case "wrong-key":
				c.KeyID = trust.TrustBundle.ActiveKeyID
			}
			payload, err := relay.CredentialSigningPayload(c)
			if err != nil {
				t.Fatal(err)
			}
			signature := testwire.MLDSASignature(key, payload)
			if name == "signature" {
				signature[0] ^= 1
			}
			token := relay.Credential{DeviceClaims: c, Signature: base64.RawURLEncoding.EncodeToString(signature)}
			raw, err := json.Marshal(token)
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.verifyRelay(&wire.DeviceRelayAccess{Revision: 3, SignedCredentialJson: raw}, trust, f.now)
			if name != "valid" {
				if err == nil {
					t.Fatal("accepted mismatched grant")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			s.relay = got
			proof, err := (Map{access: &s}).RelayProof(got, "relay.example:443", make([]byte, 32), 1)
			if err != nil || !relay.VerifyDeviceProof(got, "relay.example:443", make([]byte, 32), 1, proof) {
				t.Fatal("device proof rejected", err)
			}
		})
	}
}
