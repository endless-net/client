package publicationproxy

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/endless-net/client/internal/connectivity"
	contract "github.com/endless-net/coordinator/api/enrollment"
	api "github.com/endless-net/management/api/v1"
	"google.golang.org/protobuf/proto"
)

type socketFixture struct {
	target connectivity.PublicationTarget
	source *api.PublicationPeer
}

func (f socketFixture) ResolveSocket(_ string, _ *api.PublicationSocket, p *api.PublicationPeer) (connectivity.PublicationTarget, error) {
	if !proto.Equal(p, f.source) {
		return connectivity.PublicationTarget{}, connectivity.ErrPublication
	}
	return f.target, nil
}
func (f socketFixture) AdvanceProbe(string, connectivity.PublicationTarget) bool { return false }
func (f socketFixture) ProbeSocket(string, *api.PublicationSocket) (connectivity.PublicationTarget, error) {
	return f.target, nil
}
func (f socketFixture) SocketEventScope(_ string, s *api.PublicationSocket) *api.IngestPublicationEventRequest {
	return &api.IngestPublicationEventRequest{Event: &api.PublicationRequestEvent{Socket: proto.CloneOf(s)}}
}

type packetReply struct {
	net.PacketConn
	reply chan string
}

func (p packetReply) WriteTo(b []byte, _ net.Addr) (int, error) {
	p.reply <- string(b)
	return len(b), nil
}

func TestSocketAdmissionForwardingAndWithdrawal(t *testing.T) {
	for _, protocol := range []string{"tcp", "udp"} {
		t.Run(protocol, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			generation, revoke := context.WithCancel(ctx)
			defer revoke()
			target := connectivity.PublicationTarget{Peer: contract.ServiceHost{NodeID: "backend"}, Address: netip.MustParseAddrPort("100.64.0.2:53"), Generation: generation, Until: time.Now().Add(time.Minute)}
			source := &api.PublicationPeer{NodeId: "client", PublicKey: "approved"}
			sock := &api.PublicationSocket{Protocol: api.PublicationSocketProtocol_PUBLICATION_SOCKET_PROTOCOL_TCP, ListenPort: 1053}
			if protocol == "udp" {
				sock.Protocol = api.PublicationSocketProtocol_PUBLICATION_SOCKET_PROTOCOL_UDP
			}
			route := &api.PublicationRoute{Hostname: "app.example.org", Socket: sock}
			proxySide, service := net.Pipe()
			defer func() { _ = service.Close() }()
			defer func() { _ = proxySide.Close() }()
			_ = service.SetDeadline(time.Now().Add(2 * time.Second))
			events := make(chan *api.PublicationRequestEvent, 2)
			s := &socketListeners{routes: socketFixture{target, source}, identity: func(net.Conn) *api.PublicationPeer { return source },
				dial: func(_ context.Context, p string, d netip.AddrPort) (net.Conn, error) {
					if p != protocol || d != target.Address {
						t.Errorf("dial %s %s", p, d)
					}
					return proxySide, nil
				},
				report: func(_ context.Context, r *api.IngestPublicationEventRequest) error { events <- r.Event; return nil },
			}
			done := make(chan struct{})
			if protocol == "tcp" {
				caller, front := net.Pipe()
				defer func() { _ = caller.Close() }()
				_ = caller.SetDeadline(time.Now().Add(2 * time.Second))
				go func() { defer close(done); s.forwardTCP(ctx, route, front) }()
				go func() { _, _ = caller.Write([]byte("ask")) }()
				b := make([]byte, 3)
				if _, err := io.ReadFull(service, b); err != nil || string(b) != "ask" {
					t.Fatal(string(b), err)
				}
				go func() { _, _ = service.Write([]byte("yes")) }()
				if _, err := io.ReadFull(caller, b); err != nil || string(b) != "yes" {
					t.Fatal(string(b), err)
				}
			} else {
				queue := make(chan []byte, 1)
				queue <- []byte("ask")
				f := packetReply{reply: make(chan string, 1)}
				var last atomic.Pointer[connectivity.PublicationTarget]
				go func() { defer close(done); s.forwardUDP(ctx, route, f, &net.UDPAddr{}, source, queue, &last) }()
				b := make([]byte, 100)
				n, err := service.Read(b)
				if err != nil || string(b[:n]) != "ask" {
					t.Fatal(n, err)
				}
				if last.Load() != nil {
					t.Fatal("reported reachability without a backend packet")
				}
				if _, err = service.Write([]byte("yes")); err != nil {
					t.Fatal(err)
				}
				select {
				case b := <-f.reply:
					if b != "yes" || last.Load() == nil {
						t.Fatal(b)
					}
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			}
			select {
			case event := <-events:
				if !proto.Equal(event.Socket, sock) || event.BackendStatus != nil || event.GetTargetNodeId() != "backend" || event.Outcome != api.PublicationRequestOutcome_PUBLICATION_REQUEST_OUTCOME_FORWARDED {
					t.Fatal(event)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			revoke()
			select {
			case <-done:
			case <-ctx.Done():
				t.Fatal("withdrawal did not drain session")
			}
		})
	}
}

type idleSocketListener struct {
	net.Listener
	once   sync.Once
	closed chan struct{}
}

func (l *idleSocketListener) Accept() (net.Conn, error) { <-l.closed; return nil, net.ErrClosed }
func (l *idleSocketListener) Close() error              { l.once.Do(func() { close(l.closed) }); return nil }

func TestSocketControlRetriesBindThenDrainsBeforeWithdrawalReport(t *testing.T) {
	now := time.Now()
	until := now.Add(time.Minute)
	routes := &testRoutes{e: &api.PublicationExecutor{NodeId: "proxy"}}
	r := &api.PublicationRoute{ServiceId: "app", Hostname: "app.example", Version: 1, Socket: &api.PublicationSocket{Protocol: api.PublicationSocketProtocol_PUBLICATION_SOCKET_PROTOCOL_TCP, ListenPort: 8443}, DomainValidUntil: timestamppb.New(until)}
	service := &publicationControl{s: &api.GetPublicationRoutesResponse{Executor: routes.e, Generation: 1, LeaseId: "one", ValidUntil: timestamppb.New(until), Routes: []*api.PublicationRoute{r}}}
	target := connectivity.PublicationTarget{Until: until, Generation: t.Context(), Address: netip.MustParseAddrPort("100.64.0.2:443")}
	attempts := 0
	listener := &idleSocketListener{closed: make(chan struct{})}
	sockets := &socketListeners{routes: socketFixture{target: target}, bindTCP: func(_ context.Context, port uint16) (net.Listener, error) {
		if port != 8443 {
			t.Fatal(port)
		}
		attempts++
		if attempts == 1 {
			return nil, errors.New("address in use")
		}
		return listener, nil
	}, dial: func(_ context.Context, protocol string, dst netip.AddrPort) (net.Conn, error) {
		if protocol != "tcp" || dst != target.Address {
			t.Error(protocol, dst)
		}
		a, b := net.Pipe()
		_ = b.Close()
		return a, nil
	}}
	defer sockets.stop()
	control := controlLoop{routes: routes, sockets: sockets, management: service, gate: &routeGate{}, now: time.Now}
	update := func() *api.ReportPublicationRoutesRequest {
		t.Helper()
		if err := control.update(t.Context()); err != nil {
			t.Fatal(err)
		}
		return service.reports[len(service.reports)-1]
	}
	if o := update().Observations[0]; o.State != api.PublicationRouteState_PUBLICATION_ROUTE_STATE_TARGET_UNAVAILABLE {
		t.Fatal(o)
	}
	if o := update().Observations[0]; o.State != api.PublicationRouteState_PUBLICATION_ROUTE_STATE_SERVING || o.CertificateValidUntil != nil {
		t.Fatal(o)
	}
	service.s.Generation++
	service.s.LeaseId = "two"
	service.s.Routes = nil
	if report := update(); report.Generation != 2 || len(report.Observations) != 0 || sockets.listening(r.Hostname) {
		t.Fatal(report)
	}
	select {
	case <-listener.closed:
	default:
		t.Fatal("withdrawal acknowledged before listener closed")
	}
}
