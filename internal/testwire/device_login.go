package testwire

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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

func DeviceControlSession() string {
	return "encs_" + base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{87}, 32))
}

func DeviceControlSessionID() string {
	id := sha256.Sum256([]byte(DeviceControlSession()))
	return hex.EncodeToString(id[:])
}

type DeviceLogin struct {
	RelayKey                                     ed25519.PrivateKey
	Origin, Network, Node, WireGuard, RelayKeyID string
	Identity                                     ed25519.PublicKey
	Now                                          func() time.Time
}

type loginTransport func(*http.Request) (*http.Response, error)

func (f loginTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func DeviceLoginTransport(f DeviceLogin, next func(*http.Request) (*http.Response, error)) http.RoundTripper {
	var mu sync.Mutex
	var pending bool
	return loginTransport(func(r *http.Request) (*http.Response, error) {
		begin := r.URL.Path == publicqueryv1connect.ConnectivityServiceBeginDeviceLoginProcedure
		complete := r.URL.Path == publicqueryv1connect.ConnectivityServiceCompleteDeviceLoginProcedure
		if !begin && !complete {
			return next(r)
		}
		if r.URL.Scheme+"://"+r.URL.Host != f.Origin || r.Header.Get("Authorization") != "" || r.Header.Get("X-EndlessNet-Node-Credential") != "" {
			return nil, errors.New("unexpected origin or credential on device login")
		}
		mu.Lock()
		defer mu.Unlock()
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		nonce := bytes.Repeat([]byte{91}, 32)
		if begin {
			req := new(wire.BeginDeviceLoginRequest)
			if proto.Unmarshal(raw, req) != nil || req.NodeId != f.Node || req.NetworkId != f.Network {
				return nil, errors.New("invalid challenge request")
			}
			pending = true
			return UnaryResponse(r, &wire.BeginDeviceLoginResponse{Challenge: nonce, ExpiresAt: timestamppb.New(f.Now().Add(time.Minute))})
		}
		req := new(wire.CompleteDeviceLoginRequest)
		if !pending || proto.Unmarshal(raw, req) != nil || !bytes.Equal(nonce, req.Challenge) || req.NodeId != f.Node || req.NetworkId != f.Network {
			return nil, errors.New("invalid device login")
		}
		pending = false
		identity := f.Identity
		identityID := coordinator.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(identity)
		payload, err := coordinator.DeviceLoginPayload(f.Origin, req.NetworkId, req.NodeId, f.WireGuard, identityID, nonce)
		if err != nil || !ed25519.Verify(identity, payload, req.Signature) {
			return nil, errors.New("device signature rejected")
		}
		token := relay.Credential{DeviceClaims: relay.DeviceClaims{Algorithm: relay.CredentialAlgorithm, KeyID: f.RelayKeyID, Issuer: f.Origin, Audience: relay.RelayAudience, Scope: relay.RelayConnectScope, NetworkID: req.NetworkId, NodeID: req.NodeId, WireGuardPublicKey: f.WireGuard, IdentityPublicKey: identityID, SessionID: DeviceControlSessionID(), AccessRevision: 1, ExpiresAt: f.Now().Add(time.Minute)}}
		payload, err = relay.CredentialSigningPayload(token.DeviceClaims)
		if err != nil {
			return nil, err
		}
		token.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(f.RelayKey, payload))
		raw, err = json.Marshal(token)
		if err != nil {
			return nil, err
		}
		return UnaryResponse(r, &wire.CompleteDeviceLoginResponse{ControlSession: DeviceControlSession(), ControlExpiresAt: timestamppb.New(f.Now().Add(time.Hour)), RelayAccess: &wire.DeviceRelayAccess{Revision: 1, SignedCredentialJson: raw}})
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
	mux.HandleFunc(publicqueryv1connect.ConnectivityServiceBeginDeviceLoginProcedure, handle)
	mux.HandleFunc(publicqueryv1connect.ConnectivityServiceCompleteDeviceLoginProcedure, handle)
}
