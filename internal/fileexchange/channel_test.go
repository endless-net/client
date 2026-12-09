package fileexchange

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"testing"
	"time"

	files "github.com/endless-net/client/api/client/files/v1"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func TestBothPeersPinTheExactOperationAndDeadline(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	now := func() time.Time { return at }
	op := offered(0).GetHeader().Binding.OperationId
	a := make([]byte, 32)
	if _, err := rand.Read(a); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	pa, _ := EndpointFingerprint(a)
	pb, _ := EndpointFingerprint(b)
	h := offered(0).GetHeader().Binding
	caller := PeerLease{Operation: op, Grant: h.GrantId, Resource: h.ResourceId, Revision: h.GrantRevision, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE, PeerKey: pb, Until: at.Add(time.Minute)}
	server := caller
	server.PeerKey = pa
	ac, err := operationTLS(a, caller, now, false)
	if err != nil {
		t.Fatal(err)
	}
	bc, err := operationTLS(b, server, now, true)
	if err != nil {
		t.Fatal(err)
	}
	check := func(config, remote *tls.Config) tls.ConnectionState {
		c, err := x509.ParseCertificate(remote.Certificates[0].Certificate[0])
		if err != nil {
			t.Fatal(err)
		}
		cs := tls.ConnectionState{Version: tls.VersionTLS13, ServerName: op + operationSuffix, NegotiatedProtocol: "h2", PeerCertificates: []*x509.Certificate{c}}
		if err = config.VerifyConnection(cs); err != nil {
			t.Fatal("correct operation refused", err)
		}
		wrong := cs
		wrong.ServerName = "another" + operationSuffix
		if config.VerifyConnection(wrong) == nil {
			t.Fatal("different operation accepted")
		}
		return cs
	}
	cs := check(ac, bc)
	check(bc, ac)
	if ac.VerifyConnection(check(bc, ac)) == nil {
		t.Fatal("sender accepted its own key")
	}
	bound := context.WithValue(t.Context(), channelContext{}, caller)
	if VerifyChannel(bound, caller, at) != nil || VerifyChannel(bound, server, at) == nil || VerifyChannel(t.Context(), caller, at) == nil {
		t.Fatal("request not bound to TLS evidence")
	}
	at = caller.Until
	if ac.VerifyConnection(cs) == nil || VerifyChannel(bound, caller, at) == nil {
		t.Fatal("expired operation allowed")
	}
	if _, err := operationTLS(b, PeerLease{Operation: op, PeerKey: [sha256.Size]byte{}, Until: at.Add(time.Minute)}, now, true); err == nil {
		t.Fatal("missing peer pin accepted")
	}
}

func authorizedUnit(ctx context.Context, b *files.FileOperationBinding, action wire.FileOperationAction) context.Context {
	l := PeerLease{Operation: b.OperationId, Grant: b.GrantId, Resource: b.ResourceId, Revision: b.GrantRevision, Action: action, PeerKey: [32]byte{1}, Until: time.Now().Add(time.Minute)}
	return context.WithValue(ctx, channelContext{}, l)
}
