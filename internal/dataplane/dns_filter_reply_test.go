//go:build linux || windows

package dataplane

import (
	"errors"
	"testing"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	contract "github.com/endless-net/coordinator/api/enrollment"
	"golang.org/x/net/dns/dnsmessage"
)

func TestDNSFilterObservesOnlySuccessfulCurrentLocalReply(t *testing.T) {
	issued := time.Now()
	f := &contract.DNSFilterAssignment{ValidUntil: issued.Add(time.Hour), Rules: []contract.DNSFilterRule{{PolicyID: "p", PolicyVersion: 7, RuleID: "r", GroupID: "g", QName: "blocked.example"}}}
	m := contract.NetworkMapSnapshot{Network: contract.Network{DNSConfig: &contract.DNSConfig{OverrideLocalDNS: true, Nameservers: []contract.DNSNameserver{{ID: "primary", Scope: "primary", Address: "192.0.2.5"}}, PublicFilter: f}}, MapSignature: &contract.MapSignature{IssuedAt: issued}}
	for _, tc := range []struct {
		name          string
		writeErr      bool
		authorityLost bool
		renewed       bool
		covered       bool
		currentCalls  int
		code          dnsmessage.RCode
		observed      bool
	}{
		{"successful", false, false, false, true, 3, dnsmessage.RCodeRefused, true},
		{"write failed", true, false, false, true, 3, dnsmessage.RCodeRefused, false},
		{"authority lost at write", false, true, false, true, 3, dnsmessage.RCodeRefused, false},
		{"map replaced at write", false, false, true, true, 3, dnsmessage.RCodeRefused, false},
		{"expired before write", false, false, false, true, 1, dnsmessage.RCodeServerFailure, false},
		{"uncovered path", false, false, false, false, 3, dnsmessage.RCodeServerFailure, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current := 0
			routes, err := connectivity.CompileMapDNS(m, func(time.Time) bool { current++; return current <= tc.currentCalls })
			if err != nil {
				t.Fatal(err)
			}
			active := true
			p := &sessionDNSProxy{ctx: t.Context(), timeout: time.Second, active: func() bool { return active }}
			p.routes.Store(&routes)
			p.unconfirmed.Store(!tc.covered)
			query := dnsmessage.Message{Questions: []dnsmessage.Question{{Name: dnsmessage.MustNewName("BLOCKED.example."), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}}}
			raw, err := query.Pack()
			if err != nil {
				t.Fatal(err)
			}
			writes, observations := 0, 0
			p.reply(raw, func(raw []byte) error {
				writes++
				var reply dnsmessage.Message
				if err := reply.Unpack(raw); err != nil || reply.RCode != tc.code {
					t.Fatal(reply, err)
				}
				if tc.writeErr {
					return errors.New("write failed")
				}
				if tc.authorityLost {
					active = false
				}
				if tc.renewed {
					updated := routes
					p.routes.Store(&updated)
				}
				return nil
			}, func(_ connectivity.DNSFilterSource, rule contract.DNSFilterRule) {
				observations++
				if rule != f.Rules[0] {
					t.Fatal(rule)
				}
			})
			if writes != 1 || (observations == 1) != tc.observed || observations > 1 {
				t.Fatal(writes, observations)
			}
		})
	}
}
