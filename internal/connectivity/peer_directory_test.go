package connectivity

import (
	"errors"
	"testing"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestPeerDirectoryOnlySignedMap(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*coordinator.DNSConfig)
	}{
		{"generated", nil},
		{"certificates", func(d *coordinator.DNSConfig) { d.HTTPSCertsEnabled = true }},
		{"not magic", func(d *coordinator.DNSConfig) { d.MagicDNSEnabled = false }},
		{"no zone", func(d *coordinator.DNSConfig) { d.Zones = nil }},
		{"other search", func(d *coordinator.DNSConfig) { d.SearchDomains[0] = "other.example" }},
		{"extra zone", func(d *coordinator.DNSConfig) {
			d.Zones = append(d.Zones, coordinator.DNSZone{Name: "other.example.", Version: 1})
		}},
		{"non-peer address", func(d *coordinator.DNSConfig) { d.Zones[0].Records[0].Value = "192.0.2.1" }},
		{"explicit ttl", func(d *coordinator.DNSConfig) { d.Zones[0].Records[0].TTL = 60 }},
		{"nested label", func(d *coordinator.DNSConfig) { d.Zones[0].Records[0].Name = "a.b.lab.example." }},
		{"split resolver", func(d *coordinator.DNSConfig) {
			d.Nameservers = []coordinator.DNSNameserver{{ID: "ns", Scope: "split", Address: "192.0.2.1", SplitDomains: []string{"other.example"}}}
		}},
		{"override", func(d *coordinator.DNSConfig) {
			d.OverrideLocalDNS = true
			d.Nameservers = []coordinator.DNSNameserver{{ID: "ns", Scope: "primary", Address: "192.0.2.1"}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMapFixture(t)
			d := &coordinator.DNSConfig{
				MagicDNSEnabled: true, Suffix: "lab.example", SearchDomains: []string{"lab.example"},
				Zones: []coordinator.DNSZone{{Name: "lab.example.", Version: 1, Records: []coordinator.DNSRecord{
					{Name: "self.lab.example.", Type: "A", Value: f.value.Node.AssignedIP},
					{Name: "desk.lab.example.", Type: "A", Value: "100.70.0.2"},
				}}},
			}
			if tc.edit != nil {
				tc.edit(d)
			}
			f.value.Network.DNSConfig = d
			f.config.PeerDirectoryOnly = true
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			m, err := v.Verify(t.Context(), f.sign(t, nil, f.now), nil)
			if tc.edit == nil {
				if err != nil || m.Cursor().Revision.Network != f.value.Revision.Network {
					t.Fatalf("generated peer directory: %v", err)
				}
			} else if !errors.Is(err, ErrDNSUnsupported) || m.Cursor().Revision.Network != 0 {
				t.Fatalf("expected unsupported DNS and no map, got %v", err)
			}
		})
	}
}
