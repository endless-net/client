package dataplane

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// Only the session owns the cache. A lookup can complete after withdrawal,
// but its private result channel is then unreachable from the new session.
type stunResolver struct {
	lookup func(context.Context, string, string) ([]netip.Addr, error)
	names  map[string]*stunName
}

type stunName struct {
	ips    []netip.Addr
	next   time.Time
	cancel context.CancelFunc
	result <-chan []netip.Addr
	used   bool
}

func (r *stunResolver) prune() {
	for name, entry := range r.names {
		if !entry.used {
			if entry.cancel != nil {
				entry.cancel()
			}
			delete(r.names, name)
		}
		entry.used = false
	}
}

func (r *stunResolver) clear() {
	for _, entry := range r.names {
		entry.used = false
	}
	r.prune()
}

func (r *stunResolver) resolve(ctx context.Context, host string) []netip.Addr {
	if r.names == nil {
		r.names = make(map[string]*stunName)
	}
	entry := r.names[host]
	if entry == nil {
		entry = &stunName{}
		r.names[host] = entry
	}
	entry.used = true
	select {
	case ips := <-entry.result:
		entry.ips = ips
		entry.result = nil
		entry.cancel = nil
		entry.next = time.Now().Add(stunRefresh)
	default:
	}
	if entry.result == nil && !time.Now().Before(entry.next) {
		lookup := r.lookup
		if lookup == nil {
			lookup = net.DefaultResolver.LookupNetIP
		}
		query, cancel := context.WithTimeout(ctx, stunRefresh)
		result := make(chan []netip.Addr, 1)
		entry.cancel, entry.result = cancel, result
		go func() {
			defer cancel()
			// An absolute name must never be expanded using local search suffixes.
			ips, err := lookup(query, "ip4", host+".")
			if err != nil || query.Err() != nil {
				ips = nil
			}
			result <- ips
		}()
	}
	return entry.ips
}

func (s *sessionUDP) discoverEndpoints(ctx context.Context, endpoints []coordinator.STUNEndpoint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var servers []netip.AddrPort
	for _, endpoint := range endpoints {
		if addr, err := netip.ParseAddrPort(endpoint.Addr); err == nil {
			servers = append(servers, addr)
			continue
		}
		host, port, err := net.SplitHostPort(endpoint.Addr)
		n, portErr := strconv.ParseUint(port, 10, 16)
		if err != nil || portErr != nil || n == 0 || s.port == 0 {
			continue
		}
		for _, ip := range s.stunDNS.resolve(ctx, strings.ToLower(host)) {
			if ip = ip.Unmap(); ip.Is4() && ip.IsGlobalUnicast() {
				servers = append(servers, netip.AddrPortFrom(ip, uint16(n)))
			}
		}
	}
	s.stunDNS.prune()
	s.discoverLocked(servers)
}
