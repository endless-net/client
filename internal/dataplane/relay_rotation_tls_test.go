package dataplane

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
	relay "github.com/endless-net/relay/api/wire"
)

type rotatingTestGrant struct {
	mu sync.Mutex
	*fixtureRelayGrant
	changed chan struct{}
}

func (g *rotatingTestGrant) WatchRelayCredential() (relay.Credential, <-chan struct{}, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.token, g.changed, true
}

func TestRelayTLSCredentialHandoff(t *testing.T) {
	fixture := httptest.NewTLSServer(http.NotFoundHandler())
	cert := fixture.TLS.Certificates[0]
	roots := x509.NewCertPool()
	roots.AddCert(fixture.Certificate())
	fixture.Close()
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	endpoint := listener.Addr().String()
	now := time.Now().UTC()
	wg := base64.StdEncoding.EncodeToString(make([]byte, 32))
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{37}, 32))
	first := newFixtureRelayGrant("network", "node", wg, key, now.Add(20*time.Second))
	next := newFixtureRelayGrant("network", "node", wg, key, now.Add(time.Minute))
	grant := &rotatingTestGrant{fixtureRelayGrant: first, changed: make(chan struct{})}
	issuer := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{83}, 32)).Public().(ed25519.PublicKey)
	serve := func() error {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()
		if err := conn.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
			return err
		}
		tlsConn := conn.(*tls.Conn)
		if err := tlsConn.HandshakeContext(t.Context()); err != nil {
			return err
		}
		st := tlsConn.ConnectionState()
		exporter, err := st.ExportKeyingMaterial(relay.DeviceProofExporterLabel, nil, 32)
		if err != nil {
			return err
		}
		dec := relay.NewDecoder(conn)
		send := func(m relay.Message) error {
			raw, err := relay.MarshalMessage(m)
			if err != nil {
				return err
			}
			_, err = conn.Write(raw)
			return err
		}
		msg, err := dec.Read()
		if err != nil {
			return err
		}
		hello, ok := msg.(*relay.ClientHello)
		if !ok || !relay.VerifyCredential(hello.Credential, first.token.Issuer, issuer, time.Now()) || !relay.VerifyDeviceProof(hello.Credential, endpoint, exporter, 1, hello.Proof) {
			return errors.New("opening proof rejected")
		}
		if err := send(&relay.Ready{Type: relay.MessageReady, ProtocolVersion: relay.Version, Ready: true}); err != nil {
			return err
		}
		for {
			msg, err = dec.Read()
			if err != nil {
				return err
			}
			if _, ok := msg.(*relay.Heartbeat); ok {
				continue
			}
			update, ok := msg.(*relay.UpdateCredential)
			if !ok || update.Credential != next.token || !relay.VerifyCredential(update.Credential, next.token.Issuer, issuer, time.Now()) || !relay.VerifyDeviceProof(update.Credential, endpoint, exporter, 2, update.Proof) {
				return errors.New("rotation proof rejected")
			}
			if err = send(&relay.CredentialUpdated{Type: relay.MessageCredentialUpdated, ProtocolVersion: relay.Version, Sequence: 2, ExpiresAt: update.Credential.ExpiresAt}); err != nil {
				return err
			}
			return send(&relay.ServerFrame{Type: relay.MessageServerFrame, ProtocolVersion: relay.Version, FromNetworkID: "network", FromNodeID: "peer", Payload: []byte{7}})
		}
	}
	finished := make(chan error, 1)
	go func() { finished <- serve() }()
	snapshot := coordinator.NetworkMapSnapshot{Network: coordinator.Network{ID: "network"}, Node: coordinator.Node{ID: "node"}, Relays: []relay.Endpoint{{ID: "edge", Addr: endpoint, Protocol: relay.EndpointProtocolTLS}}, Peers: []coordinator.Peer{{ID: "peer", NetworkID: "network", ACLGrants: []coordinator.ACLGrant{{DestinationCIDRs: []string{"100.64.0.2/32"}, AllowedPorts: []coordinator.ACLPort{{Protocol: "tcp", Port: 443}}}}}}}
	permission := func() connectivity.Permission {
		return connectivity.Permission{NewFlows: true, ExistingFlows: true, ExpiresAt: now.Add(time.Minute)}
	}
	tr, err := newRelayTransport(t.Context(), snapshot, grant, permission, "edge", RelayConfig{Now: time.Now, Roots: roots, DialTimeout: time.Second, IOTimeout: 3 * time.Second, HeartbeatInterval: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()
	tr.dial = func(ctx context.Context, addr string, config *tls.Config) (relaySocket, error) {
		d := tls.Dialer{NetDialer: &net.Dialer{}, Config: config}
		c, err := d.DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, err
		}
		return c.(*tls.Conn), nil
	}
	if err = tr.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	grant.mu.Lock()
	grant.fixtureRelayGrant = next
	close(grant.changed)
	grant.changed = make(chan struct{})
	grant.mu.Unlock()
	peer, data, err := tr.Receive(t.Context())
	if serverErr := <-finished; serverErr != nil {
		t.Fatal(serverErr)
	}
	if err != nil || peer != "peer" || !bytes.Equal(data, []byte{7}) || !tr.acceptedExpiry().Equal(next.token.ExpiresAt) {
		t.Fatal("frame did not survive rotation", err)
	}
}

func (g *rotatingTestGrant) RelayProof(token relay.Credential, endpoint string, exporter []byte, seq uint32) (relay.DeviceProof, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.fixtureRelayGrant.RelayProof(token, endpoint, exporter, seq)
}
