package localapi

import (
	"testing"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/api/transport"
)

func TestPublicPeerCryptoStatusDoesNotRetainStaleEstablishment(t *testing.T) {
	source := &clientv0.PeerTransportStatus{PeerId: "peer", RequestedCryptoSuite: transport.HybridSuite, EstablishedCryptoSuite: transport.HybridSuite}
	current := publicPeerTransport(source, true, nil)
	stale := publicPeerTransport(source, false, nil)
	if current.EstablishedCryptoSuite != transport.HybridSuite || stale.EstablishedCryptoSuite != "" || stale.RequestedCryptoSuite != transport.HybridSuite {
		t.Fatal("IPC crypto status confused requested configuration and current keypair")
	}
	current.EstablishedCryptoSuite = ""
	if source.EstablishedCryptoSuite != transport.HybridSuite {
		t.Fatal("IPC projection changed runtime crypto observation")
	}
}
