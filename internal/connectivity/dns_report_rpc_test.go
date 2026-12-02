package connectivity

import (
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/endless-net/client/internal/testwire"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
)

func TestDNSReportBindsCurrentDeviceProofToHistoricalRequestAndChecksReceipt(t *testing.T) {
	f := newMapFixture(t)
	v, err := NewVerifier(f.profile, f.config)
	if err != nil {
		t.Fatal(err)
	}
	m := publicFilterMap()
	s := DNSFilterSourceFromMap(m)
	s.Account, s.Network, s.Node = v.account, v.network, v.node
	now := s.Issued.Add(time.Minute)
	q := NewDNSReportQueue(2, func() time.Time { return now })
	defer q.Close()
	q.Block(s, m.Network.DNSConfig.PublicFilter.Rules[0])
	block := q.next()
	q.Application(s, nil, false, nil)
	status := q.next()
	var previous string
	for _, report := range []*dnsReport{block, status} {
		var calls int
		tr := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
			calls++
			assertNodeRequest(t, r, f)
			if proof := r.Header.Get("Authorization"); proof == previous {
				t.Fatal("reused device proof")
			} else {
				previous = proof
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			id := report.id
			if calls == 1 {
				id = "wrong-receipt"
			}
			if report.block != nil {
				msg := new(wire.ReportDNSBlockRequest)
				if r.URL.Path != publicqueryv1connect.ConnectivityServiceReportDNSBlockProcedure || proto.Unmarshal(body, msg) != nil || !proto.Equal(msg, report.block) {
					t.Fatal("changed block evidence", msg)
				}
				return testwire.UnaryResponse(r, &wire.ReportDNSBlockResponse{ReportId: id})
			}
			msg := new(wire.ReportDNSFilterApplicationRequest)
			if r.URL.Path != publicqueryv1connect.ConnectivityServiceReportDNSFilterApplicationProcedure || proto.Unmarshal(body, msg) != nil || !proto.Equal(msg, report.application) {
				t.Fatal("changed application evidence", msg)
			}
			return testwire.UnaryResponse(r, &wire.ReportDNSFilterApplicationResponse{ReportId: id})
		})
		foreign := *report
		foreign.source.Network = "other"
		if err := tr.reportDNS(t.Context(), v, &foreign); !errors.Is(err, ErrDenied) || calls != 0 {
			t.Fatal("scope mismatch made request", err, calls)
		}
		if err := tr.reportDNS(t.Context(), v, report); !errors.Is(err, ErrUnavailable) {
			t.Fatal("uncertain ack accepted", err)
		}
		if err := tr.reportDNS(t.Context(), v, report); err != nil || calls != 2 {
			t.Fatal("failed matching ack", err, calls)
		}
	}
}
