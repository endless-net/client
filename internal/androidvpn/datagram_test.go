package androidvpn

import (
	"encoding/binary"
	"testing"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestDatagramRejectsFragmentsAndWrongGrant(t *testing.T) {
	packet := []byte{0x45, 0, 0, 28, 0, 0, 0, 0, 64, 17, 0, 0,
		100, 64, 0, 1, 100, 64, 0, 2, 0, 1, 0, 53, 0, 8, 0, 0}
	d, ok := parseDatagram(packet)
	if !ok {
		t.Fatal("valid UDP packet rejected")
	}
	grant := coordinator.ACLGrant{
		DestinationCIDRs: []string{"100.64.0.2/32"},
		AllowedPorts:     []coordinator.ACLPort{{Protocol: "udp", Port: 53}},
	}
	if !allowsDatagram(grant, d) || allowsDatagram(grant, d.reply()) {
		t.Fatal("grant did not bind direction and destination")
	}
	grant.AllowedPorts[0].Port++
	if allowsDatagram(grant, d) {
		t.Fatal("grant for a different UDP port accepted")
	}
	binary.BigEndian.PutUint16(packet[6:8], 0x2000)
	if _, ok := parseDatagram(packet); ok {
		t.Fatal("fragment accepted")
	}
}

func TestICMPEchoRequiresAllProtocolsGrant(t *testing.T) {
	packet := []byte{0x45, 0, 0, 28, 0, 0, 0, 0, 64, 1, 0, 0,
		100, 64, 0, 1, 100, 64, 0, 2, 8, 0, 0, 0, 0, 1, 0, 3}
	d, ok := parseDatagram(packet)
	if !ok || d.reply().icmpType != 0 || d.reply().echoID != 1 || d.reply().echoSequence != 3 {
		t.Fatal("ICMP request and reply failed to correlate")
	}
	grant := coordinator.ACLGrant{
		DestinationCIDRs: []string{"100.64.0.2/32"},
		AllowedPorts:     []coordinator.ACLPort{{Protocol: "udp", Port: 53}},
	}
	if allowsDatagram(grant, d) {
		t.Fatal("UDP grant matched ICMP")
	}
	grant.AllowedPorts[0] = coordinator.ACLPort{Protocol: coordinator.ProtocolAll}
	if !allowsDatagram(grant, d) {
		t.Fatal("all-protocol grant did not match ICMP")
	}
}
