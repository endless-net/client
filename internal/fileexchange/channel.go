package fileexchange

import (
	"context"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	rpc "github.com/endless-net/client/api/client/files/v1/filesv1connect"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

// FilePort is the overlay destination checked by the Coordinator's directed ACL.
const FilePort = 56466
const operationSuffix = ".files.invalid"

type PeerLease struct {
	Operation, Grant, Resource string
	Revision                   uint64
	Action                     wire.FileOperationAction
	PeerKey                    [sha256.Size]byte
	Until                      time.Time
}

func (l PeerLease) valid(now time.Time) bool {
	return validID(l.Operation) && validID(l.Grant) && validID(l.Resource) && l.Revision != 0 &&
		l.Action >= wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE && l.Action <= wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE &&
		l.PeerKey != [sha256.Size]byte{} && now.Before(l.Until)
}

func EndpointFingerprint(seed []byte) ([sha256.Size]byte, error) {
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		return [sha256.Size]byte{}, ErrAccess
	}
	der, err := x509.MarshalPKIXPublicKey(key.Public())
	if err != nil {
		return [sha256.Size]byte{}, ErrAccess
	}
	return sha256.Sum256(der), nil
}

func endpointCertificate(seed []byte, l PeerLease, now time.Time) (tls.Certificate, error) {
	own, err := EndpointFingerprint(seed)
	if err != nil || !l.valid(now) || own == l.PeerKey {
		return tls.Certificate{}, ErrAccess
	}
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		return tls.Certificate{}, ErrAccess
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, err
	}
	leaf := &x509.Certificate{SerialNumber: serial, NotBefore: now.Truncate(time.Second), NotAfter: l.Until,
		DNSNames: []string{l.Operation + operationSuffix}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, key.Public(), key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

func verifyPeer(cs tls.ConnectionState, l PeerLease, now time.Time, usage x509.ExtKeyUsage) error {
	if !l.valid(now) || cs.Version != tls.VersionTLS13 || cs.NegotiatedProtocol != "h2" || cs.ServerName != l.Operation+operationSuffix || len(cs.PeerCertificates) != 1 {
		return ErrAccess
	}
	leaf := cs.PeerCertificates[0]
	if leaf == nil || sha256.Sum256(leaf.RawSubjectPublicKeyInfo) != l.PeerKey || leaf.IsCA || leaf.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return ErrAccess
	}
	public, ok := leaf.PublicKey.(*mldsa.PublicKey)
	if !ok || public.Parameters() != mldsa.MLDSA65() || leaf.SignatureAlgorithm != x509.MLDSA65 {
		return ErrAccess
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	_, err := leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: cs.ServerName, CurrentTime: now, KeyUsages: []x509.ExtKeyUsage{usage}})
	if err != nil {
		return ErrAccess
	}
	return nil
}

func operationTLS(seed []byte, l PeerLease, now func() time.Time, server bool) (*tls.Config, error) {
	cert, err := endpointCertificate(seed, l, now())
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, NextProtos: []string{"h2"}, SessionTicketsDisabled: true, Time: now}
	usage := x509.ExtKeyUsageClientAuth
	if server {
		cfg.ClientAuth = tls.RequireAnyClientCert
	} else {
		cfg.ServerName = l.Operation + operationSuffix
		// Coordinator authenticates the exact SPKI. VerifyConnection installs
		// that single pinned peer as the trust root and checks the operation SAN.
		cfg.InsecureSkipVerify = true //nolint:gosec // VerifyConnection requires the Coordinator's exact SPKI and operation SAN.
		usage = x509.ExtKeyUsageServerAuth
	}
	cfg.VerifyConnection = func(cs tls.ConnectionState) error { return verifyPeer(cs, l, now(), usage) }
	return cfg, nil
}

// PeerClient opens only the supplied pair of overlay IPs. SNI selects the
// operation, never a DNS destination. No system proxy or redirect is allowed.
func PeerClient(seed []byte, l PeerLease, local, remote netip.Addr, now func() time.Time) (rpc.FileExchangeServiceClient, func(), error) {
	if now == nil || !local.Is4() || !remote.Is4() || local == remote || !local.IsGlobalUnicast() || !remote.IsGlobalUnicast() {
		return nil, nil, ErrAccess
	}
	config, err := operationTLS(seed, l, now, false)
	if err != nil {
		return nil, nil, err
	}
	dialer := &net.Dialer{LocalAddr: net.TCPAddrFromAddrPort(netip.AddrPortFrom(local, 0))}
	protocols := new(http.Protocols)
	protocols.SetHTTP2(true)
	transport := &http.Transport{DialContext: dialer.DialContext, TLSClientConfig: config, Protocols: protocols, DisableCompression: true, MaxConnsPerHost: 1, MaxIdleConnsPerHost: 1}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return ErrAccess }}
	origin := "https://" + netip.AddrPortFrom(remote, FilePort).String()
	return rpc.NewFileExchangeServiceClient(client, origin, connect.WithReadMaxBytes(2*ChunkSize), connect.WithSendMaxBytes(2*ChunkSize)), transport.CloseIdleConnections, nil
}

type ChannelAuthority func(context.Context, string) ([]byte, PeerLease, error)

// PeerServerTLS resolves the registered operation from SNI. It fails the
// handshake before accepting any request if the lease or key has changed.
func PeerServerTLS(resolve ChannelAuthority, now func() time.Time) *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"h2"}, SessionTicketsDisabled: true,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			op, ok := strings.CutSuffix(hello.ServerName, operationSuffix)
			if !ok || !validID(op) || resolve == nil || now == nil {
				return nil, ErrAccess
			}
			key, lease, err := resolve(hello.Context(), op)
			if err != nil || lease.Operation != op {
				return nil, ErrAccess
			}
			return operationTLS(key, lease, now, true)
		}}
}

type channelContext struct{}

// BindPeer annotates each HTTP/2 stream with the operation and proven TLS key.
// ResolveOffer and folder authority must match these to the current decision.
func BindPeer(next http.Handler, resolve ChannelAuthority, now func() time.Time, enter func(string, func()) (func(), error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cs := r.TLS
		if cs == nil || cs.Version != tls.VersionTLS13 || cs.NegotiatedProtocol != "h2" || len(cs.PeerCertificates) != 1 || cs.PeerCertificates[0] == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		op, ok := strings.CutSuffix(cs.ServerName, operationSuffix)
		if !ok || !validID(op) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		peer := sha256.Sum256(cs.PeerCertificates[0].RawSubjectPublicKeyInfo)
		key, lease, err := resolve(r.Context(), op)
		clear(key)
		if err != nil || !lease.valid(now()) || lease.Operation != op || lease.PeerKey != peer {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		until := lease.Until
		if certEnd := cs.PeerCertificates[0].NotAfter; certEnd.Before(until) {
			until = certEnd
		}
		ctx, cancel := context.WithDeadline(r.Context(), until)
		defer cancel()
		leave, err := enter(op, cancel)
		if err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		defer leave()
		stop := context.AfterFunc(ctx, func() { _ = r.Body.Close() })
		defer stop()
		controller := http.NewResponseController(w)
		if ctx.Err() != nil || controller.SetReadDeadline(until) != nil || controller.SetWriteDeadline(until) != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, channelContext{}, lease)))
	})
}

func VerifyChannel(ctx context.Context, l PeerLease, now time.Time) error {
	b, ok := ctx.Value(channelContext{}).(PeerLease)
	if !ok || ctx.Err() != nil || !b.valid(now) || !l.valid(now) || l.Operation != b.Operation || l.Grant != b.Grant || l.Resource != b.Resource || l.Revision != b.Revision || l.Action != b.Action || b.PeerKey != l.PeerKey {
		return ErrAccess
	}
	return nil
}

// The HTTP/2 peer proves possession of its key. The RPC must also be the
// precise operation authorized for that connection, including the action.
func permitsRPC(ctx context.Context, b *files.FileOperationBinding, action wire.FileOperationAction) bool {
	l, ok := ctx.Value(channelContext{}).(PeerLease)
	return ok && ctx.Err() == nil && l.valid(time.Now()) && validBinding(b) &&
		l.Operation == b.OperationId && l.Grant == b.GrantId && l.Resource == b.ResourceId && l.Revision == b.GrantRevision && l.Action == action
}
