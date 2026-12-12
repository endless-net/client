package connectivity

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
	"golang.org/x/net/dns/dnsmessage"
)

type dnsTestDialer struct {
	endpoints map[string]string
	calls     []string
}

func (d *dnsTestDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	key := network + "/" + address
	d.calls = append(d.calls, key)
	target, ok := d.endpoints[key]
	if !ok {
		return nil, errors.New("unexpected upstream")
	}
	var dialer net.Dialer
	return dialer.DialContext(ctx, network, target)
}

func TestDNSExchangeConfinesRetriesAndTCPToSelectedZone(t *testing.T) {
	private := netip.MustParseAddr("192.0.2.2")
	backup := netip.MustParseAddr("192.0.2.3")
	primary := netip.MustParseAddr("192.0.2.1")
	routes := DNSRoutes{zones: map[string][]netip.Addr{"corp.example": {private, backup}, "": {primary}}}
	q := dnsmessage.Question{Name: dnsmessage.MustNewName("db.corp.example."), Type: dnsmessage.TypeAAAA, Class: dnsmessage.ClassINET}
	pack := func(h dnsmessage.Header) []byte {
		m := dnsmessage.Message{Header: h, Questions: []dnsmessage.Question{q}}
		wire, err := m.Pack()
		if err != nil {
			t.Fatal(err)
		}
		return wire
	}
	query := pack(dnsmessage.Header{ID: 734, RecursionDesired: true})
	udp := func(reply []byte) string {
		listener, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = listener.Close() })
		go func() {
			var buf [512]byte
			_, from, err := listener.ReadFrom(buf[:])
			if err == nil {
				_, _ = listener.WriteTo(reply, from)
			}
		}()
		return listener.LocalAddr().String()
	}
	tcp := func(reply []byte) string {
		listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = listener.Close() })
		go func() {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			defer func() { _ = conn.Close() }()
			var size [2]byte
			if _, err := io.ReadFull(conn, size[:]); err != nil {
				return
			}
			if _, err := io.CopyN(io.Discard, conn, int64(binary.BigEndian.Uint16(size[:]))); err != nil {
				return
			}
			binary.BigEndian.PutUint16(size[:], uint16(len(reply)))
			_, _ = conn.Write(append(size[:], reply...))
		}()
		return listener.Addr().String()
	}
	failed := pack(dnsmessage.Header{ID: 734, Response: true, RCode: dnsmessage.RCodeServerFailure})
	truncated := pack(dnsmessage.Header{ID: 734, Response: true, Truncated: true})
	nx := pack(dnsmessage.Header{ID: 734, Response: true, RCode: dnsmessage.RCodeNameError})
	first, second, stream := "udp/192.0.2.2:53", "udp/192.0.2.3:53", "tcp/192.0.2.3:53"
	t.Run("failed server is last until retry or move", func(t *testing.T) {
		r := routes
		r.health = &dnsHealth{}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		dial := &dnsTestDialer{endpoints: map[string]string{second: udp(nx)}}
		if _, err := r.Exchange(ctx, query, dial); err != nil || !slices.Equal(dial.calls, []string{first, second}) {
			t.Fatal(err, dial.calls)
		}
		dial.calls = nil
		dial.endpoints[second] = udp(nx)
		if _, err := r.Exchange(ctx, query, dial); err != nil || !slices.Equal(dial.calls, []string{second}) {
			t.Fatal(err, dial.calls)
		}
		zone := "corp.example"
		list := r.zones[zone]
		if got, _ := r.serverOrder(zone, list, time.Now().Add(time.Minute)); !slices.Equal(got, list) {
			t.Fatal("server never retried")
		}
		r.ResetServerHealth()
		r.health.failed(0, zone, private, time.Now())
		if got, _ := r.serverOrder(zone, list, time.Now()); !slices.Equal(got, list) || got[0] != private {
			t.Fatal("old network affected new order")
		}
	})
	t.Run("retry and tcp", func(t *testing.T) {
		dial := &dnsTestDialer{endpoints: map[string]string{first: udp(failed), second: udp(truncated), stream: tcp(nx)}}
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		var logs bytes.Buffer
		reporter := diagnostics.New(slog.New(slog.NewJSONHandler(&logs, nil)), func(err error) string {
			var code diagnostics.Code
			if errors.As(err, &code) {
				return string(code)
			}
			return "unexpected"
		})
		got, err := routes.Exchange(reporter.Context(ctx), query, dial)
		var event struct{ Operation, Code string }
		if err := json.Unmarshal(logs.Bytes(), &event); err != nil || event.Operation != "dns.upstream_udp" || event.Code != "dns_server_failure" {
			t.Fatalf("unexpected DNS diagnostics: %s", logs.Bytes())
		}
		if err != nil || !slices.Equal(got, nx) || !slices.Equal(dial.calls, []string{first, second, stream}) {
			t.Fatal("DNS response or upstream sequence", err, dial.calls)
		}
	})
	t.Run("private servers failed", func(t *testing.T) {
		dial := &dnsTestDialer{endpoints: map[string]string{first: udp(failed), second: udp(failed)}}
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		_, err := routes.Exchange(ctx, query, dial)
		if !errors.Is(err, ErrDNSUpstream) || !slices.Equal(dial.calls, []string{first, second}) {
			t.Fatal("private failure escaped assigned servers", err, dial.calls)
		}
	})
}
func TestDNSExchangeRejectsMalformedQueriesBeforeDial(t *testing.T) {
	routes := DNSRoutes{zones: map[string][]netip.Addr{"": {netip.MustParseAddr("192.0.2.1")}}}
	dial := &dnsTestDialer{}
	q := dnsmessage.Question{Name: dnsmessage.MustNewName("external.example."), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}
	multiple := dnsmessage.Message{Questions: []dnsmessage.Question{q, q}}
	wire, err := multiple.Pack()
	if err != nil {
		t.Fatal(err)
	}
	for _, packet := range [][]byte{nil, {0}, make([]byte, 12), wire} {
		if _, err := routes.Exchange(t.Context(), packet, dial); !errors.Is(err, ErrDNSQuery) {
			t.Fatalf("invalid packet accepted: %v", err)
		}
	}
	if len(dial.calls) != 0 {
		t.Fatal("invalid question reached upstream")
	}
}
