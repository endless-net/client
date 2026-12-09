package control

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func pqIdentityProfile(t *testing.T, selected bool) state.Profile {
	t.Helper()
	keys, err := state.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := keys.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a, err := enrollment.New(enrollment.Binding{AttemptID: "487fb261-c50e-4fad-8e3a-47622509959b", RequestID: "b8c8f430-ce98-444d-84c5-61dcd346b4b5", ProfileID: "862e4ef0-fe90-4b89-bbbd-6e5f67bf8c56", Owner: "fixture-owner", ControlOrigin: "https://control.example", DeviceKeyHash: fingerprint}, now)
	if err != nil {
		t.Fatal(err)
	}
	a, err = a.LoginSucceeded(now)
	if err != nil {
		t.Fatal(err)
	}
	if selected {
		a, err = a.Select("account", "network", now)
		if err != nil {
			t.Fatal(err)
		}
	}
	return state.Profile{ID: a.ProfileID, ControlOrigin: a.ControlOrigin, Hostname: "device", Keys: keys, Attempt: &a, Secrets: state.RemoteSecrets{RegistrationID: "83e11eba-fd12-46ba-a977-9038c0f6a2f0", Access: strings.Repeat("a", 43), SessionExpiresAt: now.Add(time.Hour)}}
}

func TestMLDSARegistrationReplaysOriginalBytesAndRejectsChangedContext(t *testing.T) {
	for _, join := range []bool{false, true} {
		t.Run(map[bool]string{false: "native", true: "join"}[join], func(t *testing.T) {
			p := pqIdentityProfile(t, true)
			token := strings.Repeat("j", 43)
			var first []byte
			var err error
			if join {
				p.Secrets.Access = ""
				p.Secrets.SessionExpiresAt = time.Time{}
				p.JoinTokenDigest = state.CredentialDigest(token)
				first, err = PrepareJoinRegistration(p, token)
			} else {
				first, err = PrepareRegistration(p)
			}
			if err != nil {
				t.Fatal(err)
			}
			request, err := coordinator.DecodeRegisterNodeRequest(first, len(first))
			if err != nil || coordinator.VerifyRegisterNodeIdentityProof(request) != nil {
				t.Fatal("fresh proof rejected", err)
			}
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, first, "", "  "); err != nil {
				t.Fatal(err)
			}
			first = pretty.Bytes()
			p.Secrets.RegistrationRequest = string(first)
			p.RemoteInFlight = true
			p.InFlightAt = p.Attempt.CreatedAt
			for range 3 {
				again, err := PrepareRegistration(p)
				if err != nil || !bytes.Equal(first, again) {
					t.Fatal("replay changed signed request", err)
				}
			}
			p.Hostname = "other-device"
			if _, err := PrepareRegistration(p); err == nil {
				t.Fatal("changed context reused old signature")
			}
			p.Hostname = "device"
			bad := request
			signature, err := base64.RawURLEncoding.Strict().DecodeString(bad.IdentitySignature)
			if err != nil {
				t.Fatal(err)
			}
			signature[0] ^= 1
			bad.IdentitySignature = base64.RawURLEncoding.EncodeToString(signature)
			raw, err := json.Marshal(bad)
			if err != nil {
				t.Fatal(err)
			}
			p.Secrets.RegistrationRequest = string(raw)
			if _, err := PrepareRegistration(p); err == nil {
				t.Fatal("damaged signature accepted")
			}
			other, err := state.GenerateKeys()
			if err != nil {
				t.Fatal(err)
			}
			otherKey, err := other.IdentitySigningKey()
			if err != nil {
				t.Fatal(err)
			}
			bad = request
			if err := coordinator.SetRegisterNodeIdentityProof(&bad, otherKey); err != nil {
				t.Fatal(err)
			}
			raw, err = json.Marshal(bad)
			if err != nil {
				t.Fatal(err)
			}
			p.Secrets.RegistrationRequest = string(raw)
			if _, err := PrepareRegistration(p); err == nil {
				t.Fatal("foreign identity accepted")
			}

		})
	}
}

func TestMLDSADefaultTargetReplaysOriginalBytes(t *testing.T) {
	p := pqIdentityProfile(t, false)
	first, err := PrepareDefaultTarget(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) <= coordinator.DefaultTargetMaxBytes || len(first) > coordinator.DefaultTargetRequestMaxBytes {
		t.Fatal("fixture did not exercise separate request budget", len(first))
	}
	p.DefaultTarget = &state.DefaultTargetProgress{Request: string(first)}
	p.RemoteInFlight = true
	for range 3 {
		again, err := PrepareDefaultTarget(p)
		if err != nil || !bytes.Equal(first, again) {
			t.Fatal("resolver replay changed signature", err)
		}
	}
	p.Secrets.Access = strings.Repeat("b", 43)
	if _, err := PrepareDefaultTarget(p); err == nil {
		t.Fatal("different native session reused proof")
	}
}

func TestMLDSAApprovalReplaysOriginalBytes(t *testing.T) {
	p := pqIdentityProfile(t, false)
	target := ApprovalTarget{AccountID: "account", NetworkID: "network"}
	frozen, err := PrepareApprovalState(p, target, "https://console.example", p.Attempt.CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	original := []byte(frozen.Secrets.RegistrationRequest)
	frozen.RemoteInFlight = true
	for range 3 {
		again, err := PrepareApproval(frozen, target)
		if err != nil || !bytes.Equal(original, again) {
			t.Fatal("approval replay changed signature", err)
		}
	}
	target.NetworkID = "foreign"
	if _, err := PrepareApproval(frozen, target); err == nil {
		t.Fatal("approval target changed")
	}
}

func TestMLDSAInFlightPreparationNeverReconstructsMissingOriginal(t *testing.T) {
	p := pqIdentityProfile(t, true)
	p.RemoteInFlight = true
	if _, err := PrepareRegistration(p); err == nil {
		t.Fatal("in-flight registration silently re-signed missing original")
	}
	q := pqIdentityProfile(t, false)
	q.RemoteInFlight = true
	if _, err := PrepareDefaultTarget(q); err == nil {
		t.Fatal("in-flight resolver silently re-signed missing original")
	}
	if _, err := PrepareApproval(q, ApprovalTarget{AccountID: "account", NetworkID: "network"}); err == nil {
		t.Fatal("in-flight approval silently re-signed missing original")
	}
}
