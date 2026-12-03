package app

import (
	"testing"
	"time"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
)

func TestFileAddressesRequireCurrentRouteToTheChosenPeer(t *testing.T) {
	now := time.Now()
	p := state.Profile{ID: "p", Connection: &state.ConnectionState{Intent: state.IntentConnected, Generation: 2}}
	peer := &ipc.Peer{Id: "chosen", OverlayAddresses: []string{"100.64.0.2"}, SelectedPath: ipc.PathKind_PATH_KIND_DIRECT}
	v := connectivity.Observation{Profile: "p", Generation: 2, Intent: state.IntentConnected, Phase: connectivity.PhaseConnected, Local: connectivity.LocalObservation{Address: "100.64.0.1", Peers: []*ipc.Peer{peer}, MapRevision: 1, Known: true, Applied: true, Permission: connectivity.Permission{NewFlows: true, ExpiresAt: now.Add(time.Second)}}}
	if local, remote, ok := fileAddresses(p, v, "chosen", now); !ok || local.String() != "100.64.0.1" || remote.String() != "100.64.0.2" {
		t.Fatal("active route", local, remote, ok)
	}
	if _, _, ok := fileAddresses(p, v, "outsider", now); ok {
		t.Fatal("foreign peer")
	}
	if _, _, ok := fileAddresses(p, v, "chosen", v.Local.Permission.ExpiresAt); ok {
		t.Fatal("expired lease")
	}
	v.Local.PeerTransports = []*ipc.PeerTransportStatus{{PeerId: "chosen"}}
	if _, _, ok := fileAddresses(p, v, "chosen", now); ok {
		t.Fatal("lost route appeared online")
	}
}
