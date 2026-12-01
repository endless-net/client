package connectivity

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/endless-net/client/api/transport"
	"github.com/endless-net/client/internal/testwire"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
)

func TestVerifiedMapSendsAndReceivesDirectSignalViaCoordinator(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := f.sign(t, nil, f.now, f.now.Add(time.Minute))
	key := func(b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)) }
	peer := "z-" + v.node
	value := transport.Control{Version: 1, Kind: transport.Prepare, AccountID: "account", NetworkID: v.network, SourceNodeID: v.node, DestinationNodeID: peer, SourcePublicKey: key(1), DestinationPublicKey: key(2), SourceGeneration: 1, DestinationGeneration: 1, NetworkRevision: 1, ProfileDigest: strings.Repeat("a", 64), CandidateID: strings.Repeat("1", 32), Nonce: bytes.Repeat([]byte{3}, 32)}
	committed := value
	committed.Kind = transport.Committed
	committed.DestinationNodeID = "a-" + v.node
	sent := make(chan struct{}, 1)
	committedRetried := make(chan struct{})
	var committedCalls atomic.Int32
	unary := connect.NewUnaryHandler(rpc.ConnectivityServiceSendDirectSignalProcedure, func(ctx context.Context, req *connect.Request[wire.SendDirectSignalRequest]) (*connect.Response[wire.SendDirectSignalResponse], error) {
		got, err := coordinator.DecodeDirectSignal(req.Msg.Signal.Control)
		if err != nil || got.SourceNodeID != value.SourceNodeID || !bytes.Equal(got.Nonce, value.Nonce) {
			t.Error("wrong outgoing signal", err)
		}
		if got.Kind == transport.Committed {
			switch committedCalls.Add(1) {
			case 1:
				return nil, connect.NewError(connect.CodeUnavailable, nil)
			case 2:
				close(committedRetried)
			}
			return connect.NewResponse(&wire.SendDirectSignalResponse{}), nil
		}
		sent <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	})
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close() }()
	defer func() { _ = writer.Close() }()
	tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
		assertNodeRequest(t, r, f)
		if r.URL.Path == rpc.ConnectivityServiceSendDirectSignalProcedure {
			rec := httptest.NewRecorder()
			unary.ServeHTTP(rec, r)
			return rec.Result(), nil
		}
		req := watchRequest(t, r)
		opening := fixtureFrames(t, f.openingRecord(t, snapshot, req.Nonce))
		return testwire.StreamResponse(r, io.NopCloser(io.MultiReader(bytes.NewReader(opening), reader))), nil
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	maps := make(chan Map, 1)
	done := make(chan error, 1)
	go func() { done <- tr.Stream(ctx, v, nil, func(_ context.Context, m Map) error { maps <- m; return nil }) }()
	var m Map
	select {
	case m = <-maps:
	case err := <-done:
		t.Fatal(err)
	case <-time.After(time.Second):
		t.Fatal("opening map missing")
	}
	if err := m.DirectSignals().Send(value); err != nil {
		t.Fatal(err)
	}
	select {
	case <-sent:
	case <-time.After(time.Second):
		t.Fatal("missing unary RPC")
	}
	if err := m.DirectSignals().Send(committed); err != nil {
		t.Fatal(err)
	}
	// Both calls must arrive while PREPARE is still in flight.
	select {
	case <-committedRetried:
	case <-time.After(time.Second):
		t.Fatal("COMMITTED was blocked by PREPARE or was not retried")
	}
	reply := value
	reply.Kind = transport.Prepared
	reply.SourceNodeID, reply.DestinationNodeID = value.DestinationNodeID, value.SourceNodeID
	reply.SourceGeneration, reply.DestinationGeneration = value.DestinationGeneration, value.SourceGeneration
	reply.SourcePublicKey, reply.DestinationPublicKey = value.DestinationPublicKey, value.SourcePublicKey
	payload, err := transport.MarshalControl(reply)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := testwire.Frame(&wire.WatchMapsResponse{EventId: "direct-signal", From: &wire.MapRevision{Network: m.Cursor().Revision.Network}, Update: &wire.WatchMapsResponse_DirectSignal{DirectSignal: &wire.DirectSignal{Control: payload}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = writer.Write(frame); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-m.DirectSignals().Receive():
		if !transport.MatchesReply(value, got) {
			t.Fatal("wrong incoming signal")
		}
	case err := <-done:
		t.Fatal(err)
	case <-time.After(time.Second):
		t.Fatal("missing watch signal")
	}
	cancel()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	<-done
	if m.DirectSignals().Send(value) == nil {
		t.Fatal("closed stream retained")
	}
}
