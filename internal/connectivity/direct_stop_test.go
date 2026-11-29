package connectivity

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/testwire"
	contract "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type stopReaderFunc func(context.Context) error

func (f stopReaderFunc) VerifyDirectPathStopped(ctx context.Context) error { return f(ctx) }

func stopChallenge(f *mapFixture) *wire.DirectStopChallenge {
	return &wire.DirectStopChallenge{AccountId: f.value.Network.AccountID, NetworkId: f.value.Network.ID, NodeId: f.value.Node.ID, RegistrationId: f.profile.Secrets.RegistrationID, ClosureId: "closing", PublicKey: f.value.Node.PublicKey, PeerKey: f.value.Peers[0].PublicKey, MapHash: strings.Repeat("ab", 32), Nonce: bytes.Repeat([]byte{9}, 32), FencedAt: timestamppb.New(f.now)}
}

func TestDirectStopRefusesUnverifiedEvidence(t *testing.T) {
	for _, name := range []string{"account", "network", "node", "registration", "key", "readback", "cancel during readback", "expired", "future fence"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			ch := stopChallenge(f)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch name {
			case "account":
				ch.AccountId = "other"
			case "network":
				ch.NetworkId = "other"
			case "node":
				ch.NodeId = "other"
			case "registration":
				ch.RegistrationId = "other"
			case "key":
				ch.PublicKey = ch.PeerKey
			case "expired":
				f.now = v.credentialEnds
			case "future fence":
				ch.FencedAt = timestamppb.New(f.now.Add(time.Second))
			}

			readback, captureErr := CaptureDirectStop(ctx, f.profile, f.config, stopReaderFunc(func(context.Context) error {

				if name == "readback" {
					return errors.New("adapter still present")
				}
				if name == "cancel during readback" {
					cancel()
				}
				return nil
			}))
			if name == "readback" || name == "cancel during readback" || name == "expired" {
				if captureErr == nil || readback != nil {
					t.Fatal("captured invalid evidence", captureErr)
				}
				return
			}
			if captureErr != nil {
				t.Fatal(captureErr)
			}
			report, digest, err := observeDirectStop(ctx, f.profile, v, ch, readback)
			if report != nil || digest != ([32]byte{}) || err == nil {
				t.Fatal("produced evidence", err)
			}
		})
	}
}

func TestDirectStopResendsIdenticalSignedObservationAfterLostReply(t *testing.T) {
	f := newMapFixture(t)
	ch := stopChallenge(f)
	identity := contract.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(f.profile.Keys.IdentityPrivate[ed25519.SeedSize:])
	gets, reports, reads := 0, 0, 0
	var first []byte
	tr := transportFixture(t, func(r *http.Request) (*http.Response, error) {
		assertNodeRequest(t, r, f)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		switch r.URL.Path {
		case rpc.ConnectivityServiceGetDirectStopChallengeProcedure:
			gets++
			var req wire.GetDirectStopChallengeRequest
			if proto.Unmarshal(raw, &req) != nil || req.NodeId != ch.NodeId {
				t.Fatal("wrong node")
			}
			reply := &wire.GetDirectStopChallengeResponse{}
			if gets == 1 {
				reply.Challenge = ch
			}
			return testwire.UnaryResponse(r, reply)
		case rpc.ConnectivityServiceReportDirectStopProcedure:
			reports++
			var req wire.ReportDirectStopRequest
			if err := proto.Unmarshal(raw, &req); err != nil {
				t.Fatal(err)
			}
			digest, err := contract.VerifyDirectStop(&req, ch, identity, f.now)
			if err != nil {
				t.Fatal(err)
			}
			if reports == 1 {
				first = raw
				f.now = f.now.Add(time.Second)
				return &http.Response{StatusCode: 503, Header: make(http.Header), Body: http.NoBody, Request: r}, nil
			}
			if !bytes.Equal(raw, first) {
				t.Fatal("changed observation on retry")
			}
			return testwire.UnaryResponse(r, &wire.ReportDirectStopResponse{ObservationSha256: digest[:]})
		default:
			t.Fatalf("unexpected RPC %s", r.URL.Path)
			return nil, nil
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	readback, err := CaptureDirectStop(ctx, f.profile, f.config, stopReaderFunc(func(context.Context) error { reads++; return nil }))
	if err != nil {
		t.Fatal(err)
	}
	err = tr.ReportStoppedDirectPaths(ctx, f.profile, f.config, readback)
	if err != nil || gets != 2 || reports != 2 || reads != 1 {
		t.Fatalf("gets=%d reports=%d reads=%d err=%v", gets, reports, reads, err)
	}
}
