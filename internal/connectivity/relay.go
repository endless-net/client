package connectivity

import (
	"net"
	"strconv"
	"strings"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
	relay "github.com/endless-net/relay/api/wire"
)

func relayMap(value coordinator.NetworkMapSnapshot) error {
	if len(value.Relays) > 8 {
		return ErrMap
	}
	if value.Node.Status == "revoked" && len(value.Relays) > 0 {
		return ErrMap
	}
	seen := map[string]bool{}
	for _, edge := range value.Relays {
		host, port, err := net.SplitHostPort(edge.Addr)
		n, portErr := strconv.ParseUint(port, 10, 16)
		if !identifier(edge.ID) || seen[edge.ID] || edge.Protocol != relay.EndpointProtocolTLS || edge.Priority < 0 || err != nil || portErr != nil || n == 0 || strconv.FormatUint(n, 10) != port || host == "" || host != strings.ToLower(host) || strings.ContainsAny(host, " /?#%@\\\x00\r\n\t") || net.JoinHostPort(host, port) != edge.Addr {
			return ErrMap
		}
		seen[edge.ID] = true
	}
	return nil
}
