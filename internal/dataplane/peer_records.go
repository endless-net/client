package dataplane

import (
	"context"
	"encoding/hex"
	"net"
	"net/netip"
	"slices"
	"strings"

	"github.com/miekg/dns"
)

func peerHeader(q dns.Question) dns.RR_Header {
	return dns.RR_Header{Name: q.Name, Rrtype: q.Qtype, Class: dns.ClassINET, Ttl: 60}
}

type recordResolver interface {
	LookupTXT(context.Context, string) ([]string, error)
	LookupNS(context.Context, string) ([]*net.NS, error)
	LookupMX(context.Context, string) ([]*net.MX, error)
	LookupSRV(context.Context, string, string, string) (string, []*net.SRV, error)
	LookupCNAME(context.Context, string) (string, error)
	LookupAddr(context.Context, string) ([]string, error)
}

func lookupRecords(ctx context.Context, r recordResolver, q dns.Question) ([]dns.RR, error) {
	h := peerHeader(q)
	var out []dns.RR
	switch q.Qtype {
	case dns.TypeTXT:
		rows, err := r.LookupTXT(ctx, q.Name)
		if err != nil {
			return nil, err
		}
		for _, txt := range rows {
			var parts []string
			for len(txt) > 255 {
				parts = append(parts, txt[:255])
				txt = txt[255:]
			}
			out = append(out, &dns.TXT{Hdr: h, Txt: append(parts, txt)})
		}
	case dns.TypeMX:
		rows, err := r.LookupMX(ctx, q.Name)
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			out = append(out, &dns.MX{Hdr: h, Mx: dns.Fqdn(v.Host), Preference: v.Pref})
		}
	case dns.TypeNS:
		rows, err := r.LookupNS(ctx, q.Name)
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			out = append(out, &dns.NS{Hdr: h, Ns: dns.Fqdn(v.Host)})
		}
	case dns.TypeSRV:
		_, rows, err := r.LookupSRV(ctx, "", "", q.Name)
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			out = append(out, &dns.SRV{Hdr: h, Target: dns.Fqdn(v.Target), Priority: v.Priority, Weight: v.Weight, Port: v.Port})
		}
	case dns.TypeCNAME:
		v, err := r.LookupCNAME(ctx, q.Name)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(v, q.Name) {
			out = append(out, &dns.CNAME{Hdr: h, Target: dns.Fqdn(v)})
		}
	case dns.TypePTR:
		labels := dns.SplitDomainName(strings.ToLower(q.Name))
		var address string
		switch {
		case len(labels) == 6 && labels[4] == "in-addr" && labels[5] == "arpa":
			slices.Reverse(labels[:4])
			address = strings.Join(labels[:4], ".")
		case len(labels) == 34 && labels[32] == "ip6" && labels[33] == "arpa":
			for _, label := range labels[:32] {
				if len(label) != 1 {
					return nil, nil
				}
			}
			slices.Reverse(labels[:32])
			b, e := hex.DecodeString(strings.Join(labels[:32], ""))
			if e != nil {
				return nil, nil
			}
			address = netip.AddrFrom16([16]byte(b)).String()
		default:
			return nil, nil
		}
		rows, err := r.LookupAddr(ctx, address)
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			out = append(out, &dns.PTR{Hdr: h, Ptr: dns.Fqdn(v)})
		}
	}
	return out, nil
}
