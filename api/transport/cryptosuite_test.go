package transport_test

import (
	"encoding/json"
	"testing"

	"github.com/endless-net/client/api/transport"
)

func TestProfileAndBothCapabilitiesRequireHybridSuite(t *testing.T) {
	profile := wg()
	capability := transport.Capability{Engine: profile.Engine, ProtocolVersion: profile.ProtocolVersion, ProfileVersion: transport.Version, CryptoSuite: transport.HybridSuite}
	left := transport.Capabilities{Version: transport.Version, Engines: []transport.Capability{capability}}
	right := transport.Capabilities{Version: transport.Version, Engines: []transport.Capability{capability}}
	if !transport.CommonProfile(profile, left, right) {
		t.Fatal("mutual hybrid profile rejected")
	}
	for _, suite := range []string{"", "noise-ik-25519-chachapoly-blake2s", "unknown", "NOISE-IKHFS-PSK2-X25519-MLKEM768-CHACHAPOLY-BLAKE2S"} {
		t.Run(suite, func(t *testing.T) {
			changed := profile
			changed.CryptoSuite = suite
			if transport.ValidateProfile(changed) == nil || transport.CommonProfile(changed, left, right) {
				t.Fatal("unsupported profile suite accepted")
			}
			changedCapability := capability
			changedCapability.CryptoSuite = suite
			unsupported := transport.Capabilities{Version: transport.Version, Engines: []transport.Capability{changedCapability}}
			if transport.CommonProfile(profile, left, unsupported) || transport.CommonProfile(profile, unsupported, right) {
				t.Fatal("one-sided or classical capability admitted")
			}
		})
	}
}

func TestCryptoSuiteMustBeExplicitInProfileAndCapabilities(t *testing.T) {
	raw, err := transport.CanonicalProfile(wg())
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	delete(object, "crypto_suite")
	missing, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.DecodeProfile(missing); err == nil {
		t.Fatal("profile without suite silently selected a default")
	}
	const capabilityWithoutSuite = `{"version":2,"engines":[{"engine":"wireguard","protocol_version":"1","profile_version":2}]}`
	if _, err := transport.DecodeCapabilities([]byte(capabilityWithoutSuite)); err == nil {
		t.Fatal("capability without suite silently selected a default")
	}
	control := challenge()
	if control.Version != transport.ControlVersion || transport.ValidateControl(control) != nil {
		t.Fatal("profile version change modified independent control framing")
	}
}
