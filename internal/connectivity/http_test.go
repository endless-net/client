package connectivity

import (
	"bytes"
	"context"

	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"

	"encoding/json"
	"errors"

	relay "github.com/endless-net/relay/api/wire"
	signing "github.com/endless-net/signing/api/contract"

	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
	"github.com/endless-net/client/internal/testwire"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDeviceChallengeDenial(t *testing.T) {
	for _, tc := range []struct {
		media, body, step string
		want              error
	}{
		{"text/plain", "forbidden\n", "http_access_denied", ErrUnavailable},
		{"application/json", `{"code":"permission_denied"}`, "call", ErrDenied},
	} {
		t.Run(tc.media, func(t *testing.T) {
			transport := &Transport{config: HTTPConfig{CallTimeout: time.Second, MaxRequestBytes: 65536, MaxResponseBytes: 65536}}
			transport.calls = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != publicqueryv1connect.ConnectivityServiceGetDeviceChallengeProcedure {
					t.Fatal("unexpected RPC", r.URL.Path)
				}
				return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"Content-Type": {tc.media}}, Body: io.NopCloser(strings.NewReader(tc.body)), Request: r}, nil
			})}
			session := &deviceSession{binding: deviceBinding{origin: "https://control.example", network: "net", node: "node"}}
			header := http.Header{}
			err := transport.authorizeDeviceRequest(t.Context(), session, publicqueryv1connect.ConnectivityServiceWatchMapsProcedure, &wire.WatchMapsRequest{}, header)
			var failure *DeviceLoginFailure
			if !errors.Is(err, tc.want) || !errors.As(err, &failure) || failure.Step != tc.step || header.Get("Authorization") != "" {
				t.Fatal("unexpected challenge outcome", err)
			}
		})
	}
}

func transportFixture(t *testing.T, f *mapFixture, roundTrip roundTripFunc) *Transport {
	t.Helper()
	var trust signing.ServerKeyResponse
	if err := json.Unmarshal(f.trust.Bundle, &trust); err != nil {
		t.Fatal(err)
	}
	login := testwire.DeviceLogin{RelayKey: testwire.MLDSAKey(bytes.Repeat([]byte{63}, 32)), Origin: f.trust.Origin, Network: f.value.Network.ID, Node: f.value.Node.ID, WireGuard: f.value.Node.PublicKey, Identity: testwire.MLDSAKey(f.profile.Keys.IdentityPrivate).PublicKey().Bytes(), RelayKeyID: trust.RelayTrustBundle.ActiveKeyID, Now: f.config.Now}
	transport, err := NewTransport(&http.Client{Transport: testwire.DeviceLoginTransport(login, roundTrip)}, HTTPConfig{CallTimeout: time.Second, ReadIdleTimeout: time.Second, MaxRequestBytes: 65536, MaxResponseBytes: 65536, MaxRecords: 8, MaxCalls: 1, MaxStreams: 1})
	if err != nil {
		t.Fatal(err)
	}
	return transport
}

func watchRequest(t *testing.T, r *http.Request) *wire.WatchMapsRequest {
	t.Helper()
	message, err := testwire.ReadWatch(r)
	if err != nil || r.URL.Path != publicqueryv1connect.ConnectivityServiceWatchMapsProcedure || message.NodeId != "node" ||
		coordinator.ValidateMapStreamNonce(message.Nonce) != nil {
		t.Fatal("invalid generated WatchMaps request", err)
	}
	return message
}

func fixtureFrames(t *testing.T, records ...[]byte) []byte {
	t.Helper()
	var frames []byte
	for _, record := range records {
		var event coordinator.MapStreamEvent
		if err := json.Unmarshal(record, &event); err != nil {
			t.Fatal(err)
		}
		frame, err := testwire.Frame(testwire.Update(event))
		if err != nil {
			t.Fatal(err)
		}
		frames = append(frames, frame...)
	}
	return frames
}
func assertNodeRequest(t *testing.T, r *http.Request, f *mapFixture) {
	t.Helper()
	if r.URL.Scheme != "https" || r.URL.Host != "control.example" || r.Header.Get("X-EndlessNet-Node-Credential") != "" || !testwire.HasDeviceProof(r.Header) || r.Header.Get("Cookie") != "" {
		t.Fatal("node request changed origin/credential class")
	}
	if _, ok := r.Context().Deadline(); !ok && r.URL.Path != publicqueryv1connect.ConnectivityServiceWatchMapsProcedure {
		t.Fatal("unbounded node request")
	}
}

func TestTransportStreamsMapsWithoutPromotingReplayAndPreservesRevocation(t *testing.T) {
	f := newMapFixture(t)
	var responses int
	f.config.OnStreamResponse = func(at time.Time, window time.Duration) {
		if !at.Equal(f.now) || window <= 0 {
			t.Fatal("invalid local control observation")
		}
		responses++
	}
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	first := f.sign(t, nil, f.now)
	cursor := state.MapCursor{Revision: f.value.Revision, PayloadHash: f.value.MapSignature.PayloadHash, IssuedAt: f.now}
	// A new revision may revoke access within the same clock tick.
	f.value.Revision.Network++
	f.value.Network.Revision = f.value.Revision.Network
	f.value.Node.Status = "revoked"
	f.value.Peers = []coordinator.Peer{}
	last := f.sign(t, &cursor, f.now)
	calls := 0
	transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		calls++
		assertNodeRequest(t, r, f)
		request := watchRequest(t, r)
		if request.Cursor != nil {
			t.Fatal("initial stream unexpectedly bound a cursor")
		}
		opening := f.openingRecord(t, first, request.Nonce)
		heartbeat, err := json.Marshal(coordinator.MapStreamEvent{Type: "heartbeat", EventID: "heartbeat", From: cursor.Revision})
		if err != nil {
			t.Fatal(err)
		}
		body := fixtureFrames(t, opening, heartbeat, first, last)
		return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(body))), nil
	})
	var received []Map
	err = transport.Stream(context.Background(), v, nil, func(_ context.Context, m Map) error {
		received = append(received, m)
		if m.Denied() {
			return state.ErrUncertain
		}
		return nil
	})
	if responses != 3 {
		t.Fatalf("got %d validated control records", responses)
	}
	if !errors.Is(err, ErrRevoked) || !errors.Is(err, state.ErrUncertain) || calls != 1 || len(received) != 2 || received[0].Denied() || !received[1].Denied() || len(transport.activeStreams) != 0 {
		t.Fatal("stream lost revoke/callback uncertainty or promoted replay", err, len(received))
	}
}

func TestFullStreamReplayWaitsForNewMapWithoutRenewing(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	raw := f.sign(t, nil, f.now)
	first, err := v.Verify(t.Context(), raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	cursor := first.Cursor()
	f.value.Network.Revision++
	f.value.Revision.Network++
	next := f.sign(t, &cursor, f.now)
	tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		opening := f.openingRecord(t, raw, watchRequest(t, r).Nonce)
		return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(fixtureFrames(t, opening, next)))), nil
	})
	stop := errors.New("received replacement")
	err = tr.StreamSnapshot(t.Context(), v, &cursor, func(_ context.Context, m Map) error {
		if m.Cursor().Revision.Network != cursor.Revision.Network+1 {
			t.Fatal("replayed map reached native apply")
		}
		return stop
	})
	if !errors.Is(err, stop) {
		t.Fatal(err)
	}
}

func TestWatchRotationRequiresVerifiedMapAndSuccessfulEnd(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mapFirst    bool
		trailer     string
		wantRotated bool
	}{
		{"rotation", true, `{"metadata":{"Endlessnet-Watch-End":["connection_rotation"]}}`, true},
		{"ordinary-end", true, `{}`, false},
		{"unconfirmed-map", false, `{"metadata":{"Endlessnet-Watch-End":["connection_rotation"]}}`, false},
		{"stream-error", true, `{"metadata":{"Endlessnet-Watch-End":["connection_rotation"]},"error":{"code":"internal"}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMapFixture(t)
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
				req := watchRequest(t, r)
				var body []byte
				if tc.mapFirst {
					body = fixtureFrames(t, f.openingRecord(t, f.sign(t, nil, f.now), req.Nonce))
				}
				body = append(body, 2) // Connect end-stream envelope.
				body = binary.BigEndian.AppendUint32(body, uint32(len(tc.trailer)))
				body = append(body, tc.trailer...)
				return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(body))), nil
			})
			err = tr.Stream(t.Context(), v, nil, func(context.Context, Map) error { return nil })
			if errors.Is(err, ErrMapStreamRotation) != tc.wantRotated || err == nil {
				t.Fatalf("unexpected end of WatchMaps: %v", err)
			}
		})
	}
}

func TestWatchReconnectAfterPartialFrame(t *testing.T) {
	for _, cut := range []struct {
		name string
		size int
	}{{"prefix", 2}, {"payload", 6}} {
		t.Run(cut.name, func(t *testing.T) {
			f := newMapFixture(t)
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			initial := f.sign(t, nil, f.now)
			sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}})
			var cursor state.MapCursor
			var firstNonce string
			calls := 0
			tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
				calls++
				control.ObserveHTTPSpan(trace.ContextWithSpanContext(r.Context(), sc))
				assertNodeRequest(t, r, f)
				req := watchRequest(t, r)
				if req.Cursor != nil {
					t.Fatal("full snapshot request sent a cursor")
				}
				if calls == 1 {
					firstNonce = req.Nonce
					opening := fixtureFrames(t, f.openingRecord(t, initial, req.Nonce))
					next := fixtureFrames(t, initial)
					return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(append(opening, next[:cut.size]...)))), nil
				}
				if calls != 2 || req.Nonce == firstNonce {
					t.Fatal("recovery did not open a new stream with a fresh challenge")
				}
				fresh := f.sign(t, nil, f.now)
				return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(fixtureFrames(t, f.openingRecord(t, fresh, req.Nonce))))), nil
			})
			err = tr.StreamSnapshot(t.Context(), v, nil, func(_ context.Context, m Map) error {
				if cursor.Revision.Network != 0 {
					t.Fatal("applied an incomplete frame")
				}
				cursor = m.Cursor()
				return nil
			})
			var interrupted *MapStreamFailure
			if !errors.Is(err, ErrUnavailable) || !errors.As(err, &interrupted) || interrupted.Records != 1 || cursor.Revision.Network == 0 {
				t.Fatalf("partial frame after a valid map must allow recovery: %v", err)
			}
			if interrupted.HTTPSpan.TraceID() != sc.TraceID() || interrupted.HTTPSpan.SpanID() != sc.SpanID() ||
				interrupted.ReceiveBytes != int64(cut.size) ||
				interrupted.BodyReadOutcome != "eof" || interrupted.PreviousRevision != cursor.Revision.Network || interrupted.FrameKind != "" {
				t.Fatal("missing or misleading diagnostics for interrupted receive")
			}

			// A new snapshot at the same revision must still meet the durable floor.
			f.profile.Connection.MapCursor = &cursor
			v, err = NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			f.now = f.now.Add(time.Second)
			applied := errors.New("fresh map reached apply")
			err = tr.StreamSnapshot(t.Context(), v, &cursor, func(_ context.Context, m Map) error {
				fresh := m.Cursor()
				if fresh.Revision != cursor.Revision || !fresh.IssuedAt.After(cursor.IssuedAt) || fresh.PayloadHash == cursor.PayloadHash {
					t.Fatal("recovery did not verify a freshly signed map")
				}
				return applied
			})
			if !errors.Is(err, applied) || calls != 2 {
				t.Fatalf("registered device did not recover: %v", err)
			}
		})
	}
}

func TestTransportResumesExactUint64CursorAndClosesOnCancellation(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	_, err = v.Verify(context.Background(), f.sign(t, nil, f.now), nil)
	if err != nil {
		t.Fatal(err)
	}
	cursor := state.MapCursor{Revision: f.value.Revision, PayloadHash: f.value.MapSignature.PayloadHash, IssuedAt: f.now}
	f.now = f.now.Add(time.Second)
	end := f.now.Add(time.Minute)
	f.value.Peers[0].EndpointExpiresAt = &end
	raw := append(f.sign(t, &cursor, f.now), '\n')
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	closed := false
	received := 0
	transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		assertNodeRequest(t, r, f)
		request := watchRequest(t, r)
		if request.Cursor.GetRevision().GetNetwork() != 9007199254740993 || request.Cursor.GetMapHash() != cursor.PayloadHash || request.Cursor.GetRevision().GetGlobal() != 0 {
			t.Fatal("durable cursor rounded or omitted")
		}
		opening := f.openingRecord(t, raw, request.Nonce)
		return testwire.StreamResponse(r, &closeReader{Reader: bytes.NewReader(fixtureFrames(t, opening)), close: func() { closed = true }}), nil
	})
	err = transport.Stream(ctx, v, &cursor, func(context.Context, Map) error { received++; cancel(); return nil })
	if !errors.Is(err, context.Canceled) || received != 1 || !closed || len(transport.activeStreams) != 0 {
		t.Fatal("cancellation continued/left body or capacity open", err)
	}
}

type closeReader struct {
	io.Reader
	close func()
}

func (b *closeReader) Close() error { b.close(); return nil }

type streamDeadlineReader struct{ ctx context.Context }

func (r streamDeadlineReader) Read([]byte) (int, error) {
	<-r.ctx.Done()
	return 0, r.ctx.Err()
}

func TestWatchStaysOpenAcrossMinuteAndRecordBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newMapFixture(t)
		snapshot := f.sign(t, nil, f.now)
		heartbeat, err := json.Marshal(coordinator.MapStreamEvent{Type: "heartbeat", EventID: "heartbeat", From: f.value.Revision})
		if err != nil {
			t.Fatal(err)
		}
		beat := fixtureFrames(t, heartbeat)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		observed := 0
		f.config.OnStreamResponse = func(time.Time, time.Duration) {
			observed++
			if observed == 132 {
				cancel()
			}
		}
		v, err := NewVerifier(f.profile, f.config)
		if err != nil {
			t.Fatal(err)
		}
		tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
			req := watchRequest(t, r)
			open := fixtureFrames(t, f.openingRecord(t, snapshot, req.Nonce))
			reader, writer := io.Pipe()
			go func() {
				defer func() { _ = writer.Close() }()
				if _, err := writer.Write(open); err != nil {
					return
				}
				for i := 0; i < 131; i++ {
					time.Sleep(500 * time.Millisecond)
					if _, err := writer.Write(beat); err != nil {
						return
					}
				}
			}()
			return testwire.StreamResponse(r, reader), nil
		})
		applied := 0
		err = tr.Stream(ctx, v, nil, func(context.Context, Map) error { applied++; return nil })
		if !errors.Is(err, context.Canceled) || observed != 132 || applied != 1 {
			t.Fatalf("observed=%d applied=%d err=%v", observed, applied, err)
		}
	})
}

func TestWatchHonorsIdleAndParentDeadline(t *testing.T) {
	for _, name := range []string{"parent-deadline", "peer-endpoint-deadline", "early-eof", "idle", "empty-update", "partial-record"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newMapFixture(t)
				expiry := f.now.Add(time.Minute)
				if name == "peer-endpoint-deadline" {
					expiry = f.now.Add(time.Hour)
					f.now = expiry.Add(-500 * time.Millisecond)
					f.value.Peers[0].EndpointExpiresAt = &expiry
				}
				v, err := NewVerifier(f.profile, f.config)
				if err != nil {
					t.Fatal(err)
				}
				raw := append(f.sign(t, nil, f.now), '\n')
				transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
					opening := f.openingRecord(t, raw, watchRequest(t, r).Nonce)
					body := io.MultiReader(bytes.NewReader(fixtureFrames(t, opening)), streamDeadlineReader{ctx: r.Context()})
					switch name {
					case "early-eof":
						body = bytes.NewReader(fixtureFrames(t, opening))
					case "idle":
						return testwire.StreamResponse(r, io.NopCloser(streamDeadlineReader{ctx: r.Context()})), nil
					case "empty-update":
						event, err := json.Marshal(coordinator.MapStreamEvent{Type: "heartbeat", ProtocolVersion: 3, Capabilities: []string{"snapshot", "signed-delta", "checkpoint", "resync", "heartbeat"}, EventID: "heartbeat"})
						if err != nil {
							t.Fatal(err)
						}
						body = io.MultiReader(bytes.NewReader(fixtureFrames(t, event)), streamDeadlineReader{ctx: r.Context()})
					case "partial-record":
						body = io.MultiReader(bytes.NewReader(fixtureFrames(t, opening)), strings.NewReader("{"), streamDeadlineReader{ctx: r.Context()})
					}
					return testwire.StreamResponse(r, io.NopCloser(body)), nil
				})
				ctx := context.Background()
				want := ErrUnavailable
				switch name {
				case "parent-deadline":
					parent, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
					defer cancel()
					ctx = parent
					want = context.DeadlineExceeded
				case "idle":
					transport.config.ReadIdleTimeout = 500 * time.Millisecond
				case "empty-update":
					want = ErrMap
				}
				received := 0
				err = transport.StreamSnapshot(ctx, v, nil, func(context.Context, Map) error { received++; return nil })
				wantReceived := 1
				if name == "idle" || name == "empty-update" {
					wantReceived = 0
				}
				if !errors.Is(err, want) || received != wantReceived || len(transport.activeStreams) != 0 {
					t.Fatalf("stream result = %v, maps = %d, active streams = %d; want %v, %d, 0", err, received, len(transport.activeStreams), want, wantReceived)
				}
			})
		})
	}
}

func TestTransportRejectsBadStreamsAndBoundsIdleRecordsAndCapacity(t *testing.T) {
	for _, name := range []string{"media", "oversize", "truncated", "malformed", "wire-invalid", "denied", "outage", "records", "capacity", "idle", "header-timeout"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			raw := append(f.sign(t, nil, f.now), '\n')
			calls, received := 0, 0
			transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
				calls++
				if name == "outage" {
					return nil, errors.New("secret-network-diagnostic")
				}
				if name == "header-timeout" {
					<-r.Context().Done()
					return nil, r.Context().Err()
				}
				opening := f.openingRecord(t, raw, watchRequest(t, r).Nonce)
				frame := fixtureFrames(t, opening)
				response := testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(frame)))
				switch name {
				case "media":
					response.Header.Set("Content-Type", "application/json")
				case "oversize":
					prefix := []byte{0, 0, 1, 0, 1}
					response.Body = io.NopCloser(io.MultiReader(bytes.NewReader(prefix), strings.NewReader(strings.Repeat("x", 65537))))
				case "truncated":
					response.Body = io.NopCloser(bytes.NewReader(frame[:len(frame)-1]))
				case "malformed":
					// The body returned all bytes of an invalid protobuf frame.
					// EOF delivered with the final bytes does not make it retryable.
					response.Body = io.NopCloser(iotest.DataErrReader(bytes.NewReader([]byte{0, 0, 0, 0, 1, 0xff})))
				case "wire-invalid":
					end := `{"error":{"code":"invalid_argument","message":"secret-network-diagnostic"}}`
					response.Body = io.NopCloser(io.MultiReader(bytes.NewReader([]byte{2, 0, 0, 0, byte(len(end))}), strings.NewReader(end)))
				case "denied":
					response.StatusCode = http.StatusForbidden
					response.Header.Set("Content-Type", "application/json")
					response.Body = io.NopCloser(strings.NewReader(`{"code":"permission_denied"}`))
				case "records":
					frame = append(frame, bytes.Repeat(fixtureFrames(t, raw), 10)...)
					response.Body = io.NopCloser(bytes.NewReader(frame))
				case "idle":
					response.Body = io.NopCloser(streamDeadlineReader{ctx: r.Context()})
				}
				return response, nil
			})
			if name == "capacity" {
				transport.activeStreams <- struct{}{}
				defer func() { <-transport.activeStreams }()
			}
			if name == "idle" {
				transport.config.ReadIdleTimeout = 10 * time.Millisecond
			}
			if name == "header-timeout" {
				transport.config.CallTimeout = 10 * time.Millisecond
			}
			err = transport.Stream(context.Background(), v, nil, func(context.Context, Map) error { received++; return nil })
			want := ErrMap
			if name == "denied" {
				var detail *MapStreamFailure
				if !errors.As(err, &detail) || detail.RPCCode != "permission_denied" || detail.Records != 0 {
					t.Fatalf("missing stream failure context: %+v", detail)
				}
				want = ErrDenied
			}
			if name == "media" || name == "outage" || name == "records" || name == "capacity" || name == "idle" || name == "header-timeout" {
				want = ErrUnavailable
			}
			if name == "truncated" {
				want = ErrMapStreamRead
			}
			if name == "malformed" {
				want = ErrMapFrame
			}
			if name == "wire-invalid" {
				want = ErrProtocol
			}
			wantReceived := 0
			if name == "records" {
				wantReceived = 1
			}
			if !errors.Is(err, want) || received != wantReceived || strings.Contains(err.Error(), "secret") {
				t.Fatal("unsafe stream accepted or diagnostic leaked", err, received)
			}
			if name == "capacity" && calls != 0 {
				t.Fatal("over-capacity stream sent request")
			}
		})
	}
}

func TestDeviceProofChangesForIdenticalRequestsAfterSleep(t *testing.T) {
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
	req := &wire.WatchMapsRequest{NodeId: v.node}
	var previous string
	for i := 0; i < 2; i++ {
		h := make(http.Header)
		if err := tr.authorizeDeviceRequest(t.Context(), session, publicqueryv1connect.ConnectivityServiceWatchMapsProcedure, req, h); err != nil {
			t.Fatal(err)
		}
		if !testwire.HasDeviceProof(h) || h.Get("Authorization") == previous {
			t.Fatal("missing or reused proof")
		}
		previous = h.Get("Authorization")
		f.now = f.now.Add(24 * time.Hour)
	}
}

func TestEndpointTransportUsesNodeClassExactACKAndNeverRetriesUncertainMutation(t *testing.T) {
	for _, name := range []string{"valid", "offline", "outage", "malformed", "foreign", "oversize", "denied", "stale", "wrong-intent", "wrong-generation", "redirect"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			f.profile.Connection.EndpointGeneration = 9007199254740993
			status := "online"
			if name == "offline" {
				_, _ = f.profile.Connection.AcceptIntent(state.IntentDisconnected, f.now)
				status = "offline"
			}
			input := coordinator.UpdateNodeEndpointRequest{Endpoint: "192.0.2.1:51820", Generation: f.profile.Connection.EndpointGeneration, Status: status, TTL: "30s"}
			calls := 0
			transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
				calls++
				assertNodeRequest(t, r, f)
				if r.Method != http.MethodPost || r.URL.Path != publicqueryv1connect.ConnectivityServiceUpdateNodeEndpointProcedure || r.URL.RawQuery != "" {
					t.Fatal("endpoint route changed")
				}
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				request, err := testwire.EndpointRequest(raw)
				if err != nil || request.Generation != input.Generation || request.Status != status || request.Endpoint != input.Endpoint || request.TTL != input.TTL {
					t.Fatal("endpoint immutable request changed", err)
				}
				if name == "outage" {
					return nil, errors.New("secret-network-diagnostic")
				}
				ack := coordinator.UpdateNodeEndpointResponse{SchemaVersion: 2, NodeID: "node", NetworkID: "network", Endpoint: input.Endpoint, Generation: input.Generation, Online: status == "online", UpdatedAt: f.now, ExpiresAt: f.now.Add(30 * time.Second), Revision: coordinator.MapRevision{Network: 9007199254740994}}
				if name == "foreign" {
					ack.NetworkID = "other"
				}
				raw, _ = proto.Marshal(testwire.EndpointReceipt(ack))
				if name == "malformed" {
					raw = []byte(`{"credential":"secret-credential"}`)
				}
				if name == "oversize" {
					raw = bytes.Repeat([]byte{'x'}, 65537)
				}
				response := &http.Response{StatusCode: 200, Request: r, Header: http.Header{"Content-Type": {"application/proto"}}, Body: io.NopCloser(bytes.NewReader(raw))}
				switch name {
				case "denied":
					response.StatusCode = 403
					response.Header.Set("Content-Type", "application/json")
					response.Body = io.NopCloser(strings.NewReader(`{"code":"permission_denied"}`))
				case "stale":
					response.StatusCode = 409
					response.Header.Set("Content-Type", "application/json")
					response.Body = io.NopCloser(strings.NewReader(`{"code":"aborted"}`))
				case "redirect":
					response.StatusCode = 307
					response.Header.Set("Location", "https://other.example"+publicqueryv1connect.ConnectivityServiceUpdateNodeEndpointProcedure)
				}
				return response, nil
			})
			if name == "wrong-intent" {
				input.Status = "offline"
			}
			if name == "wrong-generation" {
				input.Generation++
			}
			raw, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			if name == "valid" {
				raw = append([]byte(" \n"), raw...)
			}
			f.profile.Connection.EndpointRequest = &state.EndpointRequest{IntentGeneration: f.profile.Connection.Generation, Request: raw, Sent: true}
			result, err := transport.UpdateEndpoint(context.Background(), f.profile, f.config)
			if name == "valid" || name == "offline" {
				if err != nil || result.Generation != input.Generation || result.Online != (status == "online") || calls != 1 {
					t.Fatal("valid exact endpoint ACK rejected", err)
				}
				return
			}
			want := ErrEndpointUncertain
			if name == "denied" {
				want = ErrDenied
			}
			if name == "stale" {
				want = ErrControlConflict
			}
			if name == "wrong-intent" || name == "wrong-generation" {
				want = ErrConfig
				if calls != 0 {
					t.Fatal("invalid endpoint sent")
				}
			} else if calls != 1 {
				t.Fatal("endpoint request retried or followed redirect", calls)
			}
			if !errors.Is(err, want) || result.Generation != 0 || strings.Contains(err.Error(), "secret") {
				t.Fatal("uncertain endpoint accepted or diagnostic leaked", err)
			}
		})
	}
}

func TestTransportRequiresBoundedPublicHTTPPolicy(t *testing.T) {
	c := HTTPConfig{CallTimeout: time.Second, ReadIdleTimeout: time.Second, MaxRequestBytes: 1024, MaxResponseBytes: 1024, MaxRecords: 2, MaxCalls: 1, MaxStreams: 1}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, client := range []*http.Client{nil, {Jar: jar}, {Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}, {Transport: &http.Transport{TLSClientConfig: &tls.Config{Certificates: []tls.Certificate{{}}}}}} {
		if _, err := NewTransport(client, c); !errors.Is(err, ErrConfig) {
			t.Fatal("unsafe HTTP source accepted")
		}
	}
	if _, err := NewTransport(&http.Client{}, HTTPConfig{}); !errors.Is(err, ErrConfig) {
		t.Fatal("unbounded config accepted")
	}
}

func TestOpeningMapUsesSignedTimeAndRejectsInvalidAuthority(t *testing.T) {
	for _, name := range []string{"ahead", "behind", "resync", "missing", "nonce", "hash", "proof-signature", "map-signature", "rollback", "delivery-delay", "cancel"} {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture(t)
			clock := &leaseClock{sample: ClockSample{Wall: f.now, Uptime: time.Hour, UpperUptime: time.Hour, Epoch: "fixture-runtime"}}
			f.config.Clock = clock
			issued := f.now.Add(1200 * time.Millisecond)
			if name == "behind" {
				issued = f.now.Add(-1200 * time.Millisecond)
			}

			raw := f.sign(t, nil, issued)
			if name == "rollback" {
				f.profile.Connection.MapCursor = &state.MapCursor{
					Revision: coordinator.MapRevision{Network: f.value.Revision.Network + 1}, PayloadHash: strings.Repeat("a", 64), IssuedAt: issued,
				}
			}
			if name == "resync" {
				raw = bytes.ReplaceAll(raw, []byte(`"type":"snapshot"`), []byte(`"type":"resync"`))
			}
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			requests, received := 0, 0
			transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
				requests++
				nonce := watchRequest(t, r).Nonce
				if coordinator.ValidateMapStreamNonce(nonce) != nil {
					t.Fatal("invalid outgoing nonce")
				}
				if name == "nonce" {
					nonce = strings.Repeat("A", 43)
				}
				opening := f.openingRecord(t, raw, nonce)
				switch name {
				case "missing":
					opening = append(bytes.Clone(raw), '\n')
				case "hash":
					opening = bytes.Replace(opening, []byte(`"map_hash":"`+f.value.MapSignature.PayloadHash), []byte(`"map_hash":"`+strings.Repeat("a", 64)), 1)
				case "proof-signature":
					var event coordinator.MapStreamEvent
					if err := json.Unmarshal(opening, &event); err != nil {
						t.Fatal(err)
					}
					opening = bytes.Replace(opening, []byte(event.TimeProof.Signature), []byte(strings.Repeat("A", 86)), 1)
				case "map-signature":
					opening = bytes.ReplaceAll(opening, []byte(f.value.MapSignature.Signature), []byte(strings.Repeat("A", 86)))
				case "delivery-delay":
					clock.advance(0, 30*time.Second)
				case "cancel":
					cancel()
				}
				return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(fixtureFrames(t, opening)))), nil
			})
			done := errors.New("received verified map")
			err = transport.StreamSnapshot(ctx, v, nil, func(_ context.Context, m Map) error {
				received++
				if m.Cursor().IssuedAt != issued || m.timeProof.serverTime != issued {
					t.Fatal("signed times were altered")
				}
				return done
			})
			want, wantReceived := ErrMap, 0
			switch name {
			case "ahead", "behind", "resync", "delivery-delay":
				want, wantReceived = done, 1
			case "rollback":
				want = ErrStale
			case "cancel":
				want = context.Canceled
			}
			if !errors.Is(err, want) || received != wantReceived || requests != 1 {
				t.Fatalf("stream = %v, maps = %d, requests = %d; want %v, %d, 1", err, received, requests, want, wantReceived)
			}
		})
	}
}

func TestOpeningMapLeaseCountsRoundTripSleepAndRestart(t *testing.T) {
	f := newMapFixture(t)
	clock := &leaseClock{sample: ClockSample{Wall: f.now, Uptime: time.Hour, UpperUptime: time.Hour, Epoch: "fixture-runtime"}}
	f.config.Clock = clock
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	lease, err := NewLease(t.Context(), clock, f.profile.ID, f.profile.Connection.Generation)
	if err != nil {
		t.Fatal(err)
	}
	issued := f.now.Add(1200 * time.Millisecond)

	raw := f.sign(t, nil, issued)
	var firstNonce string
	var first []byte
	var received int
	var calls int
	transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		calls++
		nonce := watchRequest(t, r).Nonce
		if calls == 1 {
			firstNonce = nonce
			first = f.openingRecord(t, raw, nonce)
			clock.advance(0, 2*time.Second)
		} else if nonce == firstNonce {
			t.Fatal("reconnect reused challenge")
		}
		return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(fixtureFrames(t, first)))), nil
	})
	var accepted Map
	applied := errors.New("applied")
	err = transport.Stream(t.Context(), v, nil, func(_ context.Context, m Map) error {
		accepted = m
		if err := lease.Confirm(m); err != nil {
			return err
		}
		return applied
	})
	if !errors.Is(err, applied) {
		t.Fatal("opening map was not applied", err)
	}
	nestedEnd := issued.Add(5 * time.Second)
	if !lease.ExpiryCurrent(accepted, nestedEnd, f.now) || !lease.Permit(false) {
		t.Fatal("unexpired deadline rejected")
	}
	clock.advance(0, 3*time.Second)
	if lease.ExpiryCurrent(accepted, nestedEnd, f.now) || !lease.Permit(true) {
		t.Fatal("shorter interval did not expire independently of map")
	}
	lease.Unavailable()
	clock.advance(0, 25*time.Second)
	if !lease.Permit(true) || lease.ExpiryCurrent(accepted, nestedEnd, f.now) {
		t.Fatal("offline peer policy or explicit credential deadline lost")
	}
	// A later map can restore the lease while the original Relay credential
	// remains expired on its original time bound.
	f.now = f.now.Add(2 * time.Second)
	clock.advance(2*time.Second, 0)
	cursor := accepted.Cursor()
	updated, err := v.Verify(t.Context(), f.sign(t, &cursor, f.now), &cursor)
	if err != nil || lease.Confirm(updated) != nil || !lease.Permit(true) || lease.OriginalExpiryCurrent(accepted, nestedEnd, f.now) {
		t.Fatal("map refresh renewed the original Relay credential", err)
	}
	err = transport.Stream(t.Context(), v, nil, func(context.Context, Map) error {
		received++
		return applied
	})
	if !errors.Is(err, ErrMap) || received != 0 || calls != 2 {
		t.Fatal("old proof was accepted in a new stream", err)
	}
	restarted := &leaseClock{sample: ClockSample{Wall: f.now, Uptime: time.Hour, UpperUptime: time.Hour, Epoch: "restarted-runtime"}}
	next, err := NewLease(t.Context(), restarted, f.profile.ID, f.profile.Connection.Generation)
	if err != nil || !errors.Is(next.Confirm(accepted), ErrClock) || next.Permit(true) {
		t.Fatal("restart restored authority from old proof", err)
	}
}

func TestStreamClockUsesOpeningWithoutReusingProof(t *testing.T) {
	for _, test := range []struct {
		name   string
		replay bool
		offset time.Duration
	}{{"later issued time", false, 0}, {"repeated proof", true, 0}, {"slow clock", false, -2 * time.Minute}, {"fast clock", false, 2 * time.Minute}, {"future", false, 0}, {"epoch", false, 0}, {"rollback", false, 0}} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newMapFixture(t)
				started := time.Now()
				epoch := "fixture-runtime"
				f.config.Now = func() time.Time { return f.now.Add(test.offset).Add(time.Since(started)) }
				f.config.Clock = clockFunc(func() (ClockSample, error) {
					uptime := time.Hour + time.Since(started)
					return ClockSample{Wall: f.config.Now(), Uptime: uptime, UpperUptime: uptime, Epoch: epoch}, nil
				})
				first := f.sign(t, nil, f.now)
				cursor := state.MapCursor{Revision: f.value.Revision, PayloadHash: f.value.MapSignature.PayloadHash, IssuedAt: f.now}
				issued := f.now.Add(50 * time.Millisecond)
				if test.name == "future" {
					issued = f.now.Add(31 * time.Second)
				}
				later := f.sign(t, &cursor, issued)
				v, err := NewVerifier(f.profile, f.config)
				if err != nil {
					t.Fatal(err)
				}
				transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
					opening := f.openingRecord(t, first, watchRequest(t, r).Nonce)
					second := append(bytes.Clone(later), '\n')
					if test.replay {
						second = opening
					}
					return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(fixtureFrames(t, opening, second)))), nil
				})
				received := 0
				finished := errors.New("received later record")
				lease, err := NewLease(t.Context(), f.config.Clock, f.profile.ID, f.profile.Connection.Generation)
				if err != nil {
					t.Fatal(err)
				}
				err = transport.Stream(t.Context(), v, nil, func(_ context.Context, m Map) error {
					if err := lease.Confirm(m); err != nil {
						t.Fatal(err)
					}
					received++
					if test.name == "epoch" {
						epoch = "next"
					}
					if test.name == "rollback" {
						test.offset = -time.Second
					}
					if received == 2 {
						if time.Since(started) < 50*time.Millisecond || time.Since(started) > time.Second {
							t.Fatal("unattested map applied before issued_at")
						}
						// Direct plans carry the issue time of their own signed snapshot.
						now := f.config.Now()
						end := issued.Add(5 * time.Minute)
						if !lease.ExpiryCurrent(m, end, now) {
							t.Fatal("Direct plan from verified later snapshot rejected")
						}
						if lease.ExpiryCurrent(m, issued, now) {
							t.Fatal("expired Direct plan accepted")
						}
						return finished
					}
					return nil
				})
				want, wantReceived := finished, 2
				if test.name == "future" {
					want, wantReceived = ErrMapNotYetValid, 1
				}
				if test.name == "epoch" || test.name == "rollback" {
					want, wantReceived = ErrClock, 1
				}
				if test.replay {
					want, wantReceived = ErrMap, 1
				}
				if !errors.Is(err, want) || received != wantReceived {
					t.Fatal("later record violated its authorization boundary", err, received)
				}
			})
		})
	}
}

func TestMapStreamFailureClassification(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err, want error
	}{
		{"missing procedure", connect.NewWireError(connect.CodeUnimplemented, nil), ErrProtocol},
		{"damaged upstream frame", connect.NewWireError(connect.CodeDataLoss, nil), ErrProtocol},
		{"invalid configuration", connect.NewWireError(connect.CodeFailedPrecondition, nil), ErrProtocol},
		{"TLS hostname rejected", &url.Error{Err: x509.HostnameError{Certificate: &x509.Certificate{}}}, ErrTrust},
		{"server limit", connect.NewWireError(connect.CodeResourceExhausted, nil), ErrUnavailable},
		{"local size limit", connect.NewError(connect.CodeResourceExhausted, nil), ErrMap},
		{"outage", connect.NewWireError(connect.CodeUnavailable, nil), ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := connectivityCallError(tc.err, false); !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDeviceStreamRotatesAndBlocksWithoutMovingMapCursor(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	raw := f.sign(t, nil, f.now)
	var access *deviceSession
	var before state.MapCursor
	var mapped Map
	var calls int
	tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		assertNodeRequest(t, r, f)
		req := watchRequest(t, r)
		frames := fixtureFrames(t, f.openingRecord(t, raw, req.Nonce))
		token := access.relay
		token.ExpiresAt = token.ExpiresAt.Add(-10 * time.Second)
		payload, err := relay.CredentialSigningPayload(token.DeviceClaims)
		if err != nil {
			t.Fatal(err)
		}
		token.Signature = base64.RawURLEncoding.EncodeToString(testwire.MLDSASignature(testwire.MLDSAKey(bytes.Repeat([]byte{63}, 32)), payload))
		data, err := json.Marshal(token)
		if err != nil {
			t.Fatal(err)
		}
		revision := &wire.MapRevision{Network: f.value.Revision.Network}
		rotate := &wire.WatchMapsResponse{EventId: "relay:fixture", From: revision, Update: &wire.WatchMapsResponse_RelayAccess{RelayAccess: &wire.DeviceRelayAccess{Revision: token.AccessRevision, SignedCredentialJson: data}}}
		block := &wire.WatchMapsResponse{EventId: "block:2", From: revision, Update: &wire.WatchMapsResponse_AccessBlocked{AccessBlocked: &wire.DeviceAccessBlocked{NetworkId: v.network, NodeId: v.node, SessionId: token.SessionID, Revision: 2}}}
		for _, msg := range []*wire.WatchMapsResponse{rotate, block} {
			frame, err := testwire.Frame(msg)
			if err != nil {
				t.Fatal(err)
			}
			frames = append(frames, frame...)
		}
		return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(frames))), nil
	})
	access, err = tr.deviceSession(t.Context(), v)
	if err != nil {
		t.Fatal(err)
	}
	access.relay, err = tr.getDeviceRelayAccess(t.Context(), v, access)
	if err != nil {
		t.Fatal(err)
	}
	old := access.relay
	err = tr.Stream(t.Context(), v, nil, func(ctx context.Context, m Map) error { calls++; mapped = m; before = m.Cursor(); return nil })
	after, allowed := mapped.CurrentRelayCredential()
	if !errors.Is(err, ErrRevoked) || allowed || calls != 1 || before != mapped.Cursor() || !after.ExpiresAt.Equal(old.ExpiresAt.Add(-10*time.Second)) {
		t.Fatal("stream lost rotation, revocation or cursor isolation", err, calls)
	}
	if _, err = tr.deviceSession(t.Context(), v); !errors.Is(err, ErrRevoked) {
		t.Fatal("blocked session reused", err)
	}
}
func TestWatchOpeningReportsBlockBeforeAnyMap(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	tr := transportFixture(t, f, func(req *http.Request) (*http.Response, error) {
		assertNodeRequest(t, req, f)
		_ = watchRequest(t, req)
		event := &wire.WatchMapsResponse{EventId: "block:2", Update: &wire.WatchMapsResponse_AccessBlocked{AccessBlocked: &wire.DeviceAccessBlocked{NetworkId: v.network, NodeId: v.node, Revision: 2}}}
		frame, err := testwire.Frame(event)
		if err != nil {
			return nil, err
		}
		return testwire.StreamResponse(req, io.NopCloser(bytes.NewReader(frame))), nil
	})
	err = tr.Stream(t.Context(), v, nil, func(context.Context, Map) error { t.Fatal("blocked watch applied a map"); return nil })
	if !errors.Is(err, ErrRevoked) {
		t.Fatalf("expected registration revocation, got %v", err)
	}
	if _, err = tr.deviceSession(t.Context(), v); !errors.Is(err, ErrRevoked) {
		t.Fatal("reused blocked session", err)
	}
}
