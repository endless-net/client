//go:build integration

package fileexchange

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"testing"
	"time"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func TestMLDSA65OperationMutualTLSHandshake(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	now := func() time.Time { return at }
	a, b := bytes.Repeat([]byte{41}, 32), bytes.Repeat([]byte{42}, 32)
	pa, err := EndpointFingerprint(a)
	if err != nil {
		t.Fatal(err)
	}
	pb, err := EndpointFingerprint(b)
	if err != nil {
		t.Fatal(err)
	}
	h := offered(0).GetHeader().Binding
	caller := PeerLease{Operation: h.OperationId, Grant: h.GrantId, Resource: h.ResourceId, Revision: h.GrantRevision, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE, PeerKey: pb, Until: at.Add(time.Minute)}
	receiver := caller
	receiver.PeerKey = pa
	ac, err := operationTLS(a, caller, now, false)
	if err != nil {
		t.Fatal(err)
	}
	bc, err := operationTLS(b, receiver, now, true)
	if err != nil {
		t.Fatal(err)
	}
	left, right := net.Pipe()
	defer func() { _ = left.Close() }()
	defer func() { _ = right.Close() }()
	client, server := tls.Client(left, ac), tls.Server(right, bc)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- server.HandshakeContext(ctx) }()
	if err := client.HandshakeContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for _, cs := range []tls.ConnectionState{client.ConnectionState(), server.ConnectionState()} {
		if !cs.HandshakeComplete || cs.Version != tls.VersionTLS13 || cs.NegotiatedProtocol != "h2" || len(cs.PeerCertificates) != 1 || cs.PeerCertificates[0].SignatureAlgorithm != x509.MLDSA65 {
			t.Fatal("handshake did not use ML-DSA-65 peer certificates")
		}
	}
	payload := []byte("operation-bound file data")
	if err := left.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := right.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	go func() { _, err := server.Write(payload); done <- err }()
	got := make([]byte, len(payload))
	if _, err := io.ReadFull(client, got); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("TLS payload changed", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
