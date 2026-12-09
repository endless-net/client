//go:build integration

package remotechannel

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/tls"
	"net"
	"testing"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestMLDSA65RegistrationMutualTLSBindsPeerAndExporter(t *testing.T) {
	a, b := bytes.Repeat([]byte{27}, 32), bytes.Repeat([]byte{28}, 32)
	now := time.Now()
	ac, err := registrationTLS(a, false, now)
	if err != nil {
		t.Fatal(err)
	}
	bc, err := registrationTLS(b, true, now)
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
	const session = "34d3fe8d-b8fa-4e8d-848e-fc74a89c83e9"
	const stream = "0cab6f54-7ce1-443c-9d4b-c80fa40a25e5"
	cs, ss := client.ConnectionState(), server.ConnectionState()
	caller, err := boundChannel(cs, session, stream, "target", false)
	if err != nil {
		t.Fatal(err)
	}
	target, err := boundChannel(ss, session, stream, "source", true)
	if err != nil {
		t.Fatal(err)
	}
	ak, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), a)
	if err != nil {
		t.Fatal(err)
	}
	bk, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(caller.PeerIdentityPublicKey, bk.PublicKey().Bytes()) || !bytes.Equal(target.PeerIdentityPublicKey, ak.PublicKey().Bytes()) || len(caller.PeerIdentityPublicKey) != coordinator.IdentityPublicKeySize || len(caller.ChannelBinding) != 32 || !bytes.Equal(caller.ChannelBinding, target.ChannelBinding) {
		t.Fatal("channel lost peer identity or shared exporter")
	}
	resumed := cs
	resumed.DidResume = true
	if _, err := boundChannel(resumed, session, stream, "target", false); err == nil {
		t.Fatal("resumed connection reused identity authority")
	}
	_, old, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registrationTLS(old, false, now); err == nil {
		t.Fatal("legacy registration key accepted")
	}
}
