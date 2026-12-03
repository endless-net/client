// Package remotechannel implements the peer side of an authorized SSH/RDP stream.
package remotechannel

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math/big"
	"time"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
	"github.com/google/uuid"
)

var errChannel = errors.New("remote access channel unavailable")

const peerName = "remote.endlessnet.invalid"

// Neither an IP address nor a self-signed certificate grants access. TLS
// proves possession of this key. Coordinator must authorize the exact key,
// overlay peer identity and exporter together before any data is forwarded.
func registrationTLS(key ed25519.PrivateKey, server bool, now time.Time) (*tls.Config, error) {
	if len(key) != ed25519.PrivateKeySize || !bytes.Equal(ed25519.NewKeyFromSeed(key[:ed25519.SeedSize]), key) {
		return nil, errChannel
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	leaf := &x509.Certificate{SerialNumber: serial, NotBefore: now.Add(-limits.StepUpLifetime), NotAfter: now.Add(limits.SessionLifetime),
		DNSNames: []string{peerName}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, key.Public(), key)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"h2"}, SessionTicketsDisabled: true,
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	if server {
		cfg.ClientAuth = tls.RequireAnyClientCert
	} else {
		cfg.ServerName = peerName
		cfg.InsecureSkipVerify = true //nolint:gosec // VerifyConnection checks the peer proof; Coordinator pins its raw registration key to the exporter.
	}
	cfg.VerifyConnection = func(cs tls.ConnectionState) error {
		_, err := registrationKey(cs, time.Now(), server)
		return err
	}
	return cfg, nil
}

func registrationKey(cs tls.ConnectionState, now time.Time, server bool) (ed25519.PublicKey, error) {
	if cs.Version != tls.VersionTLS13 || cs.NegotiatedProtocol != "h2" || cs.DidResume || cs.ServerName != peerName || len(cs.PeerCertificates) != 1 {
		return nil, errChannel
	}
	leaf := cs.PeerCertificates[0]
	if leaf == nil || leaf.IsCA || leaf.KeyUsage&x509.KeyUsageDigitalSignature == 0 || now.Before(leaf.NotBefore) || !now.Before(leaf.NotAfter) {
		return nil, errChannel
	}
	key, ok := leaf.PublicKey.(ed25519.PublicKey)
	if !ok || len(key) != ed25519.PublicKeySize || leaf.CheckSignature(leaf.SignatureAlgorithm, leaf.RawTBSCertificate, leaf.Signature) != nil {
		return nil, errChannel
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	usage := x509.ExtKeyUsageServerAuth
	if server {
		usage = x509.ExtKeyUsageClientAuth
	}
	if _, err := leaf.Verify(x509.VerifyOptions{DNSName: peerName, Roots: roots, CurrentTime: now, KeyUsages: []x509.ExtKeyUsage{usage}}); err != nil {
		return nil, errChannel
	}
	return key, nil
}

func idOK(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id != uuid.Nil && id.String() == s
}

func boundChannel(cs tls.ConnectionState, session, stream, otherNode string, server bool) (*wire.RemoteAccessChannelBinding, error) {
	if !cs.HandshakeComplete || !idOK(session) || !idOK(stream) || otherNode == "" {
		return nil, errChannel
	}
	key, err := registrationKey(cs, time.Now(), server)
	if err != nil {
		return nil, err
	}
	exporter, err := cs.ExportKeyingMaterial(limits.ExporterLabel, nil, 32)
	if err != nil {
		return nil, errChannel
	}
	return &wire.RemoteAccessChannelBinding{SessionId: session, StreamId: stream, PeerNodeId: otherNode, ChannelBinding: exporter, PeerIdentityPublicKey: bytes.Clone(key)}, nil
}
