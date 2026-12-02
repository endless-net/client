package testwire

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"

	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	relay "github.com/endless-net/relay/api/wire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const RegistrationID = "registration-fixture"

func HasDeviceProof(h http.Header) bool {
	_, err := coordinator.DeviceProofChallenge(h.Get("Authorization"))
	return err == nil
}

type DeviceLogin struct {
	RelayKey                                     ed25519.PrivateKey
	Origin, Network, Node, WireGuard, RelayKeyID string
	Identity                                     ed25519.PublicKey
	Now                                          func() time.Time
	RelayLifetime                                time.Duration
}

type loginTransport func(*http.Request) (*http.Response, error)

func (f loginTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func DeviceLoginTransport(f DeviceLogin, next func(*http.Request) (*http.Response, error)) http.RoundTripper {
	var mu sync.Mutex
	pending := make(map[string]time.Time)
	return loginTransport(func(r *http.Request) (*http.Response, error) {
		path := r.URL.Path
		challenge := path == publicqueryv1connect.ConnectivityServiceGetDeviceChallengeProcedure
		access := path == publicqueryv1connect.ConnectivityServiceGetDeviceRelayAccessProcedure
		if !challenge && !access {
			return next(r)
		}
		if r.URL.Scheme+"://"+r.URL.Host != f.Origin || r.Header.Get("X-EndlessNet-Node-Credential") != "" {
			return nil, errors.New("unexpected origin or credential")
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		now := f.Now()
		for k, due := range pending {
			if !now.Before(due) {
				delete(pending, k)
			}
		}
		if challenge {
			req := new(wire.GetDeviceChallengeRequest)
			if r.Header.Get("Authorization") != "" || proto.Unmarshal(raw, req) != nil || req.NodeId != f.Node || req.NetworkId != f.Network {
				return nil, errors.New("invalid challenge request")
			}
			nonce := make([]byte, 32)
			if _, err := rand.Read(nonce); err != nil {
				return nil, err
			}
			due := now.Add(time.Minute)
			pending[string(nonce)] = due
			return UnaryResponse(r, &wire.GetDeviceChallengeResponse{Challenge: nonce, RegistrationId: RegistrationID, ExpiresAt: timestamppb.New(due)})
		}
		req := new(wire.GetDeviceRelayAccessRequest)
		if proto.Unmarshal(raw, req) != nil || req.NodeId != f.Node || req.NetworkId != f.Network {
			return nil, errors.New("invalid relay access request")
		}
		identityID := coordinator.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(f.Identity)
		reg := coordinator.DeviceRegistration{Origin: f.Origin, Network: f.Network, Node: f.Node, WireGuardKey: f.WireGuard, IdentityKey: identityID, RegistrationID: RegistrationID}
		err = reg.VerifyAndConsume(r.Context(), r.Header.Get("Authorization"), path, req, func(_ context.Context, _ coordinator.DeviceRegistration, nonce []byte) error {
			if _, ok := pending[string(nonce)]; !ok {
				return errors.New("unknown challenge")
			}
			delete(pending, string(nonce))
			return nil
		})
		if err != nil {
			return nil, err
		}
		lifetime := f.RelayLifetime
		if lifetime == 0 {
			lifetime = time.Minute
		}
		token := relay.Credential{DeviceClaims: relay.DeviceClaims{Algorithm: relay.CredentialAlgorithm, KeyID: f.RelayKeyID, Issuer: f.Origin, Audience: relay.RelayAudience, Scope: relay.RelayConnectScope, NetworkID: req.NetworkId, NodeID: req.NodeId, WireGuardPublicKey: f.WireGuard, IdentityPublicKey: identityID, SessionID: RegistrationID, AccessRevision: 1, ExpiresAt: f.Now().Add(lifetime)}}
		payload, err := relay.CredentialSigningPayload(token.DeviceClaims)
		if err != nil {
			return nil, err
		}
		token.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(f.RelayKey, payload))
		raw, err = json.Marshal(token)
		if err != nil {
			return nil, err
		}
		return UnaryResponse(r, &wire.GetDeviceRelayAccessResponse{RelayAccess: &wire.DeviceRelayAccess{Revision: 1, SignedCredentialJson: raw}})
	})
}
func (f DeviceLogin) Mount(mux *http.ServeMux) {
	serve := DeviceLoginTransport(f, nil)
	handle := func(w http.ResponseWriter, r *http.Request) {
		request := r.Clone(r.Context())
		if request.TLS != nil {
			request.URL.Scheme = "https"
		}
		request.URL.Host = request.Host
		resp, err := serve.RoundTrip(request)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		defer func() { _ = resp.Body.Close() }()
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}
	mux.HandleFunc(publicqueryv1connect.ConnectivityServiceGetDeviceChallengeProcedure, handle)
	mux.HandleFunc(publicqueryv1connect.ConnectivityServiceGetDeviceRelayAccessProcedure, handle)
}
