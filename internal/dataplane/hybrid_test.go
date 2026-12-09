package dataplane

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/endless-net/client/api/transport"
	wg "github.com/endless-net/tunnel-go/wireguard/device"
)

func TestDirectTrackerRequiresActualHybridKeypair(t *testing.T) {
	m, _ := engineMap(t)
	tracker := newDirectTracker()
	if err := tracker.configure(m.Peers, primaryPeerBindings(m.Peers, nil)); err != nil {
		t.Fatal(err)
	}
	key := peerKey(t, m.Peers[0].PublicKey)
	config := tracker.config.Load()
	endpoint := config.peers[[32]byte(key)].endpoint
	tracker.session(key, wg.PeerSessionEstablished, false)
	tracker.authenticated([32]byte(key), endpoint, config, time.Now())
	paths, _, _ := tracker.snapshot()
	if paths[0].Authenticated || paths[0].EstablishedCryptoSuite != "" || paths[0].RequestedCryptoSuite != transport.HybridSuite {
		t.Fatal("classical keypair or requested suite was treated as hybrid")
	}
	tracker.session(key, wg.PeerSessionEstablished, true)
	tracker.authenticated([32]byte(key), endpoint, config, time.Now())
	paths, _, _ = tracker.snapshot()
	if !paths[0].Authenticated || paths[0].EstablishedCryptoSuite != transport.HybridSuite {
		t.Fatal("hybrid keypair was not tied to authenticated transport")
	}
	tracker.session(key, wg.PeerSessionExpired, false)
	paths, _, _ = tracker.snapshot()
	if paths[0].Authenticated || paths[0].EstablishedCryptoSuite != "" {
		t.Fatal("expired keypair retained hybrid transport evidence")
	}
}

func TestHandshakeRetransmitRecognizesOnlyExactHybridFrames(t *testing.T) {
	for _, kind := range []uint32{wg.MessageInitiationType, wg.MessageResponseType} {
		size, legacy := wg.MessageHybridInitiationSize, wg.MessageInitiationSize
		if kind == wg.MessageResponseType {
			size, legacy = wg.MessageHybridResponseSize, wg.MessageResponseSize
		}
		for _, n := range []int{legacy, size - 1, size, size + 1} {
			packet := make([]byte, n)
			binary.LittleEndian.PutUint32(packet, kind)
			if wireGuardHandshakePacket(packet) != (n == size) {
				t.Fatal("wrong handshake retransmit classification", kind, n)
			}
		}
	}
}
