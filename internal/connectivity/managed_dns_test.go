package connectivity

import (
	"errors"
	"net/netip"
	"testing"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
	"golang.org/x/net/dns/dnsmessage"
)

func TestDeclinedDNSGuardsOnlyPrivateNames(t *testing.T) {
	routes := DNSRoutes{zones: map[string][]netip.Addr{"corp.test": {netip.MustParseAddr("192.0.2.1")}, "": {netip.MustParseAddr("192.0.2.2")}}, services: map[string][]serviceAddress{"only.service.test": {}}}
	guards := routes.PrivateGuards(&coordinator.DNSConfig{SearchDomains: []string{"search.test"}})
	for _, name := range []string{"db.corp.test.", "only.service.test.", "host.search.test.", "public.example."} {
		msg := dnsmessage.Message{Questions: []dnsmessage.Question{{Name: dnsmessage.MustNewName(name), Class: dnsmessage.ClassINET, Type: dnsmessage.TypeA}}}
		wire, err := msg.Pack()
		if err != nil {
			t.Fatal(err)
		}
		answer, err := guards.Exchange(t.Context(), wire, nil)
		if name == "public.example." {
			if !errors.Is(err, ErrDNSUnmanaged) {
				t.Fatal(name, err)
			}
			continue
		}
		if err != nil || !guards.AnswersLocally(wire) {
			t.Fatal(name, err)
		}
		if err := msg.Unpack(answer); err != nil || msg.RCode != dnsmessage.RCodeNameError || len(msg.Answers) != 0 {
			t.Fatal(name, msg.RCode, err)
		}
	}
}
