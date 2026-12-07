package localapi

import (
	"testing"

	clientv0 "github.com/endless-net/client/api/client/v0"
)

func TestSelectedPathStatisticsAreDetachedAndWithdrawnWithTheSnapshot(t *testing.T) {
	value := &clientv0.PeerTransportStatus{SelectedPath: clientv0.PathKind_PATH_KIND_RELAY,
		SelectedCandidate: &clientv0.PathCandidate{Kind: clientv0.PathKind_PATH_KIND_RELAY, ProbeStatistics: &clientv0.PathProbeStatistics{Completed: 3, TimedOut: 1}}}
	current := publicPeerTransport(value, true, nil)
	current.SelectedCandidate.ProbeStatistics.Completed = 99
	if value.SelectedCandidate.ProbeStatistics.Completed != 3 {
		t.Fatal("reader changed source counters")
	}
	if publicPeerTransport(value, false, nil).SelectedCandidate != nil {
		t.Fatal("stale status retained selected counters")
	}
}
