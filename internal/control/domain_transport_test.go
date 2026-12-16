package control

import (
	"testing"

	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestDomainTransportWire(t *testing.T) {
	msg := &wire.MapNetwork{CreatedAt: timestamppb.Now(), DomainTransport: &wire.MapDomainTransport{DnsPort: 22555, Ipv6: map[string]string{"node": "fd12::1", "peer": "fd12::2"}}}
	var d mapDecoder
	n := d.network(msg)
	if !knownRPC(msg.ProtoReflect()) || d.err != nil || n.DomainTransport == nil || n.DomainTransport.DNSPort != 22555 || n.DomainTransport.IPv6["peer"] != "fd12::2" {
		t.Fatal(d.err, n.DomainTransport)
	}
}
