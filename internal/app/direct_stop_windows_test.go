//go:build windows

package app

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/client/internal/testwire"
	contract "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type observedNative struct{ *connectionNativeFixture }

func (n observedNative) VerifyDirectPathStopped(ctx context.Context) error {
	if n.stops.Load() == 0 {
		return errors.New("packet switch running")
	}
	return ctx.Err()
}

func TestDirectStopDeliveryRecoversAfterRestart(t *testing.T) {
	f := newConnectionBackendFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	owner, err := f.factory.newOwner(ctx, workerProfile, 1)
	if err != nil {
		t.Fatal(err)
	}
	d := owner.(*connectionDriver)
	d.native = observedNative{f.native}
	d.revokedMap.Store(true)
	if err := d.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	// Reopen only the encrypted backend. No native owner, session or volatile
	// observation is transferred into the replacement delivery process.
	block, err := aes.NewCipher(bytes.Repeat([]byte{8}, 32))
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := state.New(f.backend, workerCodec{aead}, workerInstallation, 1<<20, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	value, err := restarted.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p := value.Profiles[workerProfile]
	pending := p.Connection.DirectStop
	if pending == nil || !pending.Matches(p) {
		t.Fatal("lost readback at restart")
	}
	key, err := ecdh.X25519().NewPrivateKey(p.Keys.WireGuardPrivate)
	if err != nil {
		t.Fatal(err)
	}
	identity := contract.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(p.Keys.IdentityPrivate[ed25519.SeedSize:])
	clearConnectionKeys(value)
	ch := &wire.DirectStopChallenge{AccountId: pending.Account, NetworkId: pending.Network, NodeId: pending.Node, RegistrationId: pending.Registration, ClosureId: "closing", PublicKey: base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), PeerKey: base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{12}, 32)), MapHash: strings.Repeat("ab", 32), Nonce: bytes.Repeat([]byte{1}, 32), FencedAt: timestamppb.New(pending.VerifiedAt.Add(-time.Second))}
	available := false
	var saved []byte
	interruptClear := false
	reports := 0
	trip := roundTrip(func(r *http.Request) (*http.Response, error) {
		if !available {
			return nil, errors.New("offline")
		}
		switch r.URL.Path {
		case rpc.ConnectivityServiceGetDirectStopChallengeProcedure:
			reply := &wire.GetDirectStopChallengeResponse{}
			if reports < 2 {
				reply.Challenge = ch
			} else if interruptClear {
				saved = f.backend.data
				f.backend.data = nil
			}
			return testwire.UnaryResponse(r, reply)
		case rpc.ConnectivityServiceReportDirectStopProcedure:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			var req wire.ReportDirectStopRequest
			if err := proto.Unmarshal(body, &req); err != nil {
				t.Fatal(err)
			}
			digest, err := contract.VerifyDirectStop(&req, ch, identity, time.Now())
			if err != nil || !req.Observation.VerifiedAt.AsTime().Equal(pending.VerifiedAt) {
				t.Fatal("invalid recovered observation", err)
			}
			reports++
			ch.MapHash = strings.Repeat("cd", 32)
			return testwire.UnaryResponse(r, &wire.ReportDirectStopResponse{ObservationSha256: digest[:]})
		}
		t.Fatal("unexpected RPC", r.URL.Path)
		return nil, nil
	})
	tr, err := connectivity.NewTransport(&http.Client{Transport: testwire.DeviceLoginTransport(f.login, trip)}, connectivity.HTTPConfig{CallTimeout: time.Second, StreamDuration: time.Second, ReadIdleTimeout: time.Second, MaxRequestBytes: 65536, MaxResponseBytes: 65536, MaxRecords: 8, MaxCalls: 1, MaxStreams: 1})
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	delivery := directStopDelivery{restarted, tr, f.config.Verifier, logger}
	expired, cancelCall := context.WithCancel(ctx)
	cancelCall()
	delivery.deliver(expired)
	assertOperationFailure(t, logs.Bytes(), "direct_stop.load", "cancelled")
	logs.Reset()
	delivery.deliver(ctx)
	assertOperationFailure(t, logs.Bytes(), "direct_stop.report", "unavailable")
	stored, err := restarted.Load(ctx)
	if err != nil || stored.Profiles[workerProfile].Connection.DirectStop == nil {
		t.Fatal("offline delivery discarded evidence", err)
	}
	clearConnectionKeys(stored)
	available = true
	interruptClear = true
	logs.Reset()
	delivery.deliver(ctx)
	assertOperationFailure(t, logs.Bytes(), "direct_stop.clear", "state_missing")
	logs.Reset()
	delivery.deliver(ctx)
	assertOperationFailure(t, logs.Bytes(), "direct_stop.load", "state_missing")
	f.backend.data = saved
	interruptClear = false
	delivery.deliver(ctx)
	stored, err = restarted.Load(ctx)
	if err != nil || stored.Profiles[workerProfile].Connection.DirectStop != nil || reports != 2 {
		t.Fatal("did not finish recovered delivery", reports, err)
	}
	clearConnectionKeys(stored)
}

type deniedReadback struct{ *connectionNativeFixture }

func (deniedReadback) VerifyDirectPathStopped(context.Context) error { return fs.ErrPermission }

func TestCaptureFailureRemainsVisibleAfterNativeTeardown(t *testing.T) {
	f := newConnectionBackendFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var logs bytes.Buffer
	f.factory.diagnostics = diagnostics.New(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})), operationFailureCode)
	owner, err := f.factory.newOwner(ctx, workerProfile, 1)
	if err != nil {
		t.Fatal(err)
	}
	d := owner.(*connectionDriver)
	d.native = deniedReadback{f.native}
	d.revokedMap.Store(true)
	if err := d.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	assertOperationFailure(t, logs.Bytes(), "direct_stop.capture", "permission_denied")
}
