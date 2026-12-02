package connectivity

import (
	"strings"
	"time"

	contract "github.com/endless-net/coordinator/api/enrollment"
)

// DNSFilterSource identifies one signed delivery, including renewals at the
// same network revision. A report retains the delivery that made its decision.
type DNSFilterSource struct {
	Account, Network, Node string
	Revision               uint64
	Hash                   string
	Issued, Until          time.Time
}

func DNSFilterSourceFromMap(m contract.NetworkMapSnapshot) DNSFilterSource {
	if m.MapSignature == nil {
		return DNSFilterSource{}
	}
	s := DNSFilterSource{Account: m.Network.AccountID, Network: m.Network.ID, Node: m.Node.ID,
		Revision: m.Revision.Network, Hash: m.MapSignature.PayloadHash, Issued: m.MapSignature.IssuedAt}
	if d := m.Network.DNSConfig; d != nil && d.PublicFilter != nil {
		s.Until = d.PublicFilter.ValidUntil
	}
	return s
}

func (m Map) DNSFilterSource() DNSFilterSource {
	return DNSFilterSourceFromMap(m.snapshot)
}

func (r DNSRoutes) publicBlock(name, route string) (contract.DNSFilterRule, bool) {
	if route != "" || r.hasService(name) {
		return contract.DNSFilterRule{}, false
	}
	rule, ok := r.blocks[foldDNSName(strings.TrimSuffix(name, "."))]
	return rule, ok
}

// WithoutPublicFilter retains the signed resolver, local zones, and directory
// on platforms outside the public filtering release.
func (r DNSRoutes) WithoutPublicFilter() DNSRoutes {
	r.blocks = nil
	r.source = DNSFilterSource{}
	return r
}

func (r DNSRoutes) FilterCurrent() bool {
	return r.current != nil && r.current(r.source.Until)
}

// BlockDecision matches the original question. An upstream response code
// can never identify the policy, its version, or a local refusal.
func (r DNSRoutes) BlockDecision(packet []byte) (DNSFilterSource, contract.DNSFilterRule, bool) {
	h, q, err := dnsQuestion(packet)
	if err != nil || h.Response {
		return DNSFilterSource{}, contract.DNSFilterRule{}, false
	}
	name := q.Name.String()
	rule, ok := r.publicBlock(name, r.match(name))
	return r.source, rule, ok
}

// ForeignRouteOverridesPublicDNS reports a competing suffix that can send
// public questions outside the assigned primary. Private zone conflicts
// are checked separately against each managed routing domain.
func (r DNSRoutes) ForeignRouteOverridesPublicDNS(domain string) bool {
	return len(r.blocks) > 0 && domain != "" && r.match(domain) == ""
}
