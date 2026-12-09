package fileexchange

import (
	"crypto"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"testing"
	"time"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func TestOperationRejectsOtherSignatureAlgorithmsEvenWithExactSPKIPin(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	h := offered(0).GetHeader().Binding
	lease := PeerLease{Operation: h.OperationId, Grant: h.GrantId, Resource: h.ResourceId, Revision: h.GrantRevision, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE, Until: at.Add(time.Minute)}
	_, ed, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pq44, err := mldsa.GenerateKey(mldsa.MLDSA44())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []crypto.Signer{ed, pq44} {
		leaf := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: at, NotAfter: lease.Until, DNSNames: []string{lease.Operation + operationSuffix}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
		raw, err := x509.CreateCertificate(rand.Reader, leaf, leaf, key.Public(), key)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := x509.ParseCertificate(raw)
		if err != nil {
			t.Fatal(err)
		}
		lease.PeerKey = sha256.Sum256(cert.RawSubjectPublicKeyInfo)
		cs := tls.ConnectionState{Version: tls.VersionTLS13, NegotiatedProtocol: "h2", ServerName: lease.Operation + operationSuffix, PeerCertificates: []*x509.Certificate{cert}}
		if verifyPeer(cs, lease, at, x509.ExtKeyUsageServerAuth) == nil {
			t.Fatal("foreign signature algorithm accepted with matching pin")
		}
	}
	for _, seed := range [][]byte{nil, ed, make([]byte, 31), make([]byte, 33)} {
		if _, err := EndpointFingerprint(seed); err == nil {
			t.Fatal("non-current seed format accepted")
		}
	}
}
