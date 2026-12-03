package localapi

import (
	"context"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestListPeersRequiresOwnerAndCurrentMap(t *testing.T) {
	c, _, _, now, caller := connectionFixture(t)
	ctx := context.Background()
	if _, err := c.connect(ctx, caller, &clientv0.ConnectRequest{Mutation: connectionMutation(3), Async: true}); err != nil {
		t.Fatal(err)
	}
	c.config.LogPageKey = [32]byte{1}
	c.config.LogResponseBytes = 65536
	observation := &observedConnection{value: connectivity.Observation{
		Profile: activeFixtureID(t, c), Generation: 1, Intent: state.IntentConnected, Phase: connectivity.PhaseConnected,
		Local: connectivity.LocalObservation{
			Known: true, Applied: true, MapRevision: 8, PeerCount: 2,
			Permission: connectivity.Permission{NewFlows: true},
			Peers: []*clientv0.Peer{
				{Id: "first", Hostname: "Laptop", OverlayAddresses: []string{"100.64.0.8"}},
				{Id: "second", Hostname: "Desktop", OverlayAddresses: []string{"100.64.0.9"}},
			},
		},
	}}
	c.config.ConnectionObservations = observation
	observation.value.Local.PeerTransports = []*clientv0.PeerTransportStatus{{
		PeerId: "first", SelectedPath: clientv0.PathKind_PATH_KIND_RELAY,
		SearchState: clientv0.TransportSearchState_TRANSPORT_SEARCH_STATE_SEARCHING,
		DirectAttempt: &clientv0.DirectAttemptObservation{
			AttemptId: "trial", ReceivedProbePort: 64012, ConfirmedReplyPort: 64012,
			EncryptedExchange: clientv0.DirectExchangeState_DIRECT_EXCHANGE_STATE_AWAITING_REPLY,
			ExpiresAt:         timestamppb.New(now.Add(time.Second)),
		},
	}}
	req := &clientv0.ListPeersRequest{Page: &clientv0.PageRequest{PageSize: 1}}
	if _, err := c.listPeers(ctx, localipc.Principal{SID: "other", Administrator: true}, req); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("foreign administrator read peers: %v", err)
	}
	first, err := c.listPeers(ctx, caller, req)
	if err != nil || len(first.GetPeers()) != 1 || first.Peers[0].GetHostname() != "Laptop" ||
		first.GetSnapshotState() != clientv0.AgentSnapshotState_AGENT_SNAPSHOT_STATE_CURRENT ||
		first.GetPage().GetNextPageToken() == "" {
		t.Fatalf("first page: %v, %v", first, err)
	}
	req.Page.PageToken = first.Page.NextPageToken
	transport := first.Peers[0].Transport
	if transport.GetDirectAttempt().GetReceivedProbePort() != 64012 || transport.GetSelectedPath() != clientv0.PathKind_PATH_KIND_RELAY {
		t.Fatal("live UDP evidence changed or hid the selected Relay", transport)
	}
	second, err := c.listPeers(ctx, caller, req)
	if err != nil || len(second.GetPeers()) != 1 || second.Peers[0].GetId() != "second" || second.GetPage().GetNextPageToken() != "" {
		t.Fatalf("second page: %v, %v", second, err)
	}
	if second.Peers[0].GetTransport().GetDirectAttempt() != nil {
		t.Fatal("observation crossed a peer boundary")
	}
	*now = now.Add(time.Second)
	expired, err := c.listPeers(ctx, caller, &clientv0.ListPeersRequest{})
	if err != nil || len(expired.GetPeers()) != 2 || expired.Peers[0].Transport.DirectAttempt != nil || expired.Peers[0].SelectedPath != clientv0.PathKind_PATH_KIND_RELAY {
		t.Fatal("expired trial must disappear independently of the route", expired, err)
	}
	observation.value.Local.MapRevision++
	if _, err := c.listPeers(ctx, caller, req); status.Code(err) != codes.Aborted {
		t.Fatalf("cursor survived a map change: %v", err)
	}
	observation.value.Local.Permission.NewFlows = false
	stale, err := c.listPeers(ctx, caller, &clientv0.ListPeersRequest{})
	if err != nil || len(stale.GetPeers()) != 0 || stale.GetSnapshotState() != clientv0.AgentSnapshotState_AGENT_SNAPSHOT_STATE_PREVIOUS {
		t.Fatalf("stale map exposed peer data: %v, %v", stale, err)
	}
}
