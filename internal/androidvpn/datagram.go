package androidvpn

import (
	"encoding/binary"
	"net/netip"
)

// datagram describes the IPv4 traffic currently supported by the Android
// userspace filter. Fragments and unsupported protocols fail closed.
type datagram struct {
	source, destination  netip.Addr
	sourcePort, destPort uint16
	echoID, echoSequence uint16
	protocol, icmpType   byte
}

func parseDatagram(packet []byte) (datagram, bool) {
	if len(packet) < 28 || packet[0] != 0x45 ||
		int(binary.BigEndian.Uint16(packet[2:4])) != len(packet) ||
		binary.BigEndian.Uint16(packet[6:8]) & ^uint16(0x4000) != 0 {
		return datagram{}, false
	}
	d := datagram{
		source:      netip.AddrFrom4([4]byte(packet[12:16])),
		destination: netip.AddrFrom4([4]byte(packet[16:20])),
		protocol:    packet[9],
	}
	switch d.protocol {
	case 6:
		if len(packet) < 40 || packet[32]>>4 < 5 || 20+4*int(packet[32]>>4) > len(packet) ||
			packet[33]&2 != 0 && packet[33]&5 != 0 {
			return datagram{}, false
		}
		d.sourcePort = binary.BigEndian.Uint16(packet[20:22])
		d.destPort = binary.BigEndian.Uint16(packet[22:24])
		if d.sourcePort == 0 || d.destPort == 0 {
			return datagram{}, false
		}
	case 17:
		if int(binary.BigEndian.Uint16(packet[24:26])) != len(packet)-20 {
			return datagram{}, false
		}
		d.sourcePort = binary.BigEndian.Uint16(packet[20:22])
		d.destPort = binary.BigEndian.Uint16(packet[22:24])
		if d.sourcePort == 0 || d.destPort == 0 {
			return datagram{}, false
		}
	case 1:
		d.icmpType = packet[20]
		if packet[21] != 0 || (d.icmpType != 8 && d.icmpType != 0) {
			return datagram{}, false
		}
		d.echoID = binary.BigEndian.Uint16(packet[24:26])
		d.echoSequence = binary.BigEndian.Uint16(packet[26:28])
	default:
		return datagram{}, false
	}
	return d, true
}

func (d datagram) reply() datagram {
	d.source, d.destination = d.destination, d.source
	d.sourcePort, d.destPort = d.destPort, d.sourcePort
	if d.protocol == 1 {
		d.icmpType = 0
	}
	return d
}
