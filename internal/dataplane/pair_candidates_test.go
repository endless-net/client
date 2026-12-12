package dataplane

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/testwire"
	api "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/proto"
)

func streamCandidateChanges(t *testing.T, f *candidateFixture, changed string, receive func(context.Context, connectivity.Map) error) error {
	t.Helper()
	s := f.snapshot
	now := s.MapSignature.IssuedAt
	v, err := connectivity.NewVerifier(f.profile, connectivity.VerifierConfig{Now: func() time.Time { return now }, Clock: f.clock, CallTimeout: time.Second, MaxBytes: 65536, MaxPeers: 8, MaxRules: 16, MaxCredentialBytes: 8192, Announcements: candidateAnnouncements{f.trust}})
	if err != nil {
		t.Fatal(err)
	}
	login := f.loginFixture(now)
	client := &http.Client{Transport: testwire.DeviceLoginTransport(login, func(req *http.Request) (*http.Response, error) {
		watch, err := testwire.ReadWatch(req)
		if err != nil {
			return nil, err
		}
		proof := api.MapTimeProof{Nonce: watch.Nonce, MapHash: s.MapSignature.PayloadHash, ServerTime: now}
		payload, err := api.MapTimeProofSigningPayload(proof, *s.MapSignature)
		if err != nil {
			return nil, err
		}
		proof.Signature = base64.RawURLEncoding.EncodeToString(testwire.MLDSASignature(f.mapKey, payload))
		open := testwire.Update(api.MapStreamEvent{EventID: "map", Type: "snapshot", Snapshot: &s, TimeProof: &proof})
		body, err := testwire.Frame(open)
		if err != nil {
			return nil, err
		}
		plan := testwire.Map(s).Peers[0].Transport
		plan.Profiles[0].PeerEndpoints = []string{changed}
		for _, ep := range plan.PeerAdvertisement.Endpoints {
			if ep.ProfileId == plan.Profiles[0].Profile.Id && ep.ProfileDigest == plan.Profiles[0].Digest {
				ep.Endpoint = changed
			}
		}
		update := &wire.PairCandidates{StreamNonce: watch.Nonce, MapHash: proof.MapHash, Sequence: 1, Plan: plan}
		for i := 0; i < 4; i++ {
			if i == 2 {
				update.Sequence++
				for _, offer := range plan.Profiles {
					offer.PeerEndpoints = nil
				}
				plan.PeerAdvertisement.Endpoints = nil
			}
			if i == 3 {
				update.Sequence++
				update.Plan.PeerNodeId = "unrelated"
			}
			raw, err := proto.Marshal(update)
			if err != nil {
				return nil, err
			}
			frame := &wire.SignedPairCandidates{KeyId: s.MapSignature.KeyID, Payload: raw, Signature: testwire.MLDSASignature(f.mapKey, api.PairCandidatesSigningPayload(raw))}
			data, err := testwire.Frame(&wire.WatchMapsResponse{EventId: "pair-candidates", From: plan.Revision, Update: &wire.WatchMapsResponse_PairCandidates{PairCandidates: frame}})
			if err != nil {
				return nil, err
			}
			body = append(body, data...)
		}
		return testwire.StreamResponse(req, io.NopCloser(bytes.NewReader(body))), nil
	})}
	tr, err := connectivity.NewTransport(client, connectivity.HTTPConfig{CallTimeout: time.Second, ReadIdleTimeout: time.Second, MaxRequestBytes: 65536, MaxResponseBytes: 65536, MaxRecords: 8, MaxCalls: 1, MaxStreams: 1})
	if err != nil {
		t.Fatal(err)
	}
	return tr.StreamSnapshot(t.Context(), v, nil, receive)
}

func TestWatchPairCandidatesKeepMapAuthority(t *testing.T) {
	f := newCandidateFixture(t)
	s := f.snapshot
	now := s.MapSignature.IssuedAt
	const changed = "192.0.2.20:47994"
	count := 0
	err := streamCandidateChanges(t, f, changed, func(ctx context.Context, m connectivity.Map) error {
		count++
		if count == 1 {
			return nil
		}
		if m.Cursor() != f.verified.Cursor() || m.CandidateSerial() != uint64(count-1) {
			t.Fatal("signal changed map authority")
		}
		base, err := m.Snapshot()
		if err != nil {
			return err
		}
		if base.Peers[0].Transport.Profiles[0].PeerEndpoints[0] == changed {
			t.Fatal("signed map was modified")
		}
		current, err := m.TransportSnapshot()
		if err != nil {
			return err
		}
		candidates := observedPeerCandidates(m, f.lease, current.Peers[0], now)
		if count == 2 && (len(candidates) != 1 || candidates[0].Endpoint != changed) || count == 3 && len(candidates) != 0 {
			t.Fatalf("unexpected peer candidates after signal %d: %v", count, candidates)
		}
		if count == 3 {
			view, err := m.TransportSnapshot()
			if err != nil || len(view.Peers[0].Transport.Profiles[0].PeerEndpoints) != 0 {
				t.Fatal("withdrawn candidate survived", err)
			}
			return nil
		}
		assignment, err := newCandidateAssignment(m, f.lease, "peer", s.Peers[0].Transport.Profiles[0].Profile.ID, now)
		if err != nil || assignment.offer.PeerEndpoints[0] != changed {
			t.Fatalf("candidate unavailable: %v", err)
		}
		return nil
	})
	if count != 3 || !errors.Is(err, connectivity.ErrMapEvent) {
		t.Fatalf("received %d callbacks, error %v", count, err)
	}
}

func TestExpiredSignedPairCandidatesRequireFullMap(t *testing.T) {
	f := newCandidateFixture(t)
	expires := f.snapshot.Peers[0].Transport.ExpiresAt
	elapsed := expires.Sub(f.snapshot.MapSignature.IssuedAt)
	received := 0
	err := streamCandidateChanges(t, f, "192.0.2.20:47994", func(_ context.Context, m connectivity.Map) error {
		received++
		// The local wall time still precedes the deadline, but the
		// suspend-inclusive upper bound has already reached it.
		f.clock.advance(elapsed-time.Second, elapsed)
		return nil
	})
	var expired *connectivity.PairCandidatesExpired
	if received != 1 || !errors.Is(err, connectivity.ErrResync) || errors.Is(err, connectivity.ErrMapEvent) ||
		!errors.As(err, &expired) || !expired.ExpiresAt.Equal(expires) ||
		!expired.LocalTime.Before(expires) || !expired.ServerTimeUpper.Equal(expires) {
		t.Fatalf("received %d callbacks, error %v", received, err)
	}
}

func TestExpiredInvalidPairCandidatesRemainTerminal(t *testing.T) {
	f := newCandidateFixture(t)
	received := 0
	err := streamCandidateChanges(t, f, "invalid-endpoint", func(_ context.Context, m connectivity.Map) error {
		received++
		elapsed := f.snapshot.Peers[0].Transport.ExpiresAt.Sub(f.snapshot.MapSignature.IssuedAt)
		f.clock.advance(elapsed, elapsed)
		return nil
	})
	if received != 1 || errors.Is(err, connectivity.ErrResync) || !errors.Is(err, connectivity.ErrMap) {
		t.Fatalf("received %d callbacks, error %v", received, err)
	}
}

func (f *candidateFixture) loginFixture(now time.Time) testwire.DeviceLogin {
	s := f.snapshot
	issuer := testwire.MLDSAKey(bytes.Repeat([]byte{83}, 32))
	digest := sha256.Sum256(issuer.PublicKey().Bytes())
	return testwire.DeviceLogin{Origin: f.profile.ControlOrigin, Network: s.Network.ID, Node: s.Node.ID, WireGuard: s.Node.PublicKey, Identity: testwire.MLDSAKey(f.profile.Keys.IdentityPrivate).PublicKey().Bytes(), RelayKey: issuer, RelayKeyID: "ml-dsa-65:" + base64.RawURLEncoding.EncodeToString(digest[:]), Now: func() time.Time { return now }, RelayLifetime: f.loginRelayTTL}
}

func (f *candidateFixture) openDeviceMap(t *testing.T, v *connectivity.Verifier) error {
	t.Helper()
	snap := f.snapshot
	at := snap.MapSignature.IssuedAt
	login := f.loginFixture(at)
	client := &http.Client{Transport: testwire.DeviceLoginTransport(login, func(req *http.Request) (*http.Response, error) {
		w, err := testwire.ReadWatch(req)
		if err != nil {
			return nil, err
		}
		proof := api.MapTimeProof{Nonce: w.Nonce, MapHash: snap.MapSignature.PayloadHash, ServerTime: at}
		payload, err := api.MapTimeProofSigningPayload(proof, *snap.MapSignature)
		if err != nil {
			return nil, err
		}
		proof.Signature = base64.RawURLEncoding.EncodeToString(testwire.MLDSASignature(f.mapKey, payload))
		frame, err := testwire.Frame(testwire.Update(api.MapStreamEvent{EventID: "map", Type: "snapshot", Snapshot: &snap, TimeProof: &proof}))
		if err != nil {
			return nil, err
		}
		return testwire.StreamResponse(req, io.NopCloser(bytes.NewReader(frame))), nil
	})}
	tr, err := connectivity.NewTransport(client, connectivity.HTTPConfig{CallTimeout: time.Second, ReadIdleTimeout: time.Second, MaxRequestBytes: 65536, MaxResponseBytes: 65536, MaxRecords: 8, MaxCalls: 1, MaxStreams: 1})
	if err != nil {
		return err
	}
	delivered := errors.New("opening snapshot consumed")
	err = tr.StreamSnapshot(t.Context(), v, nil, func(_ context.Context, m connectivity.Map) error { f.verified = m; return delivered })
	if errors.Is(err, delivered) {
		return nil
	}
	return err
}
