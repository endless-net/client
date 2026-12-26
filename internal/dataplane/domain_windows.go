package dataplane

import (
	"context"
	"net/netip"
	"time"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

func (s *WindowsSession) foreignNetworks(ctx context.Context) ([]netip.Prefix, error) {
	rows, err := winipcfg.GetIPForwardTable2(windows.AF_UNSPEC)
	if err != nil {
		return nil, err
	}
	addresses, err := winipcfg.GetUnicastIPAddressTable(windows.AF_UNSPEC)
	if err != nil {
		return nil, err
	}
	var result []netip.Prefix
	for _, a := range addresses {
		if uint64(a.InterfaceLUID) == s.tunnel.Record().LUID {
			continue
		}
		ip := a.Address.Addr()
		if ip.IsGlobalUnicast() {
			result = append(result, netip.PrefixFrom(ip, ip.BitLen()))
		}
	}
	for _, r := range rows {
		p := r.DestinationPrefix.Prefix()
		if uint64(r.InterfaceLUID) != s.tunnel.Record().LUID && p.Bits() > 0 {
			result = append(result, p)
		}
	}
	return result, ctx.Err()
}
func routeHop(p netip.Prefix) netip.Addr {
	if p.Addr().Is6() {
		return netip.IPv6Unspecified()
	}
	return netip.IPv4Unspecified()
}
func domainHost6(p netip.Prefix) bool {
	return p.Bits() == 128 && !p.Addr().Is4In6() && p.Addr().IsGlobalUnicast()
}

// Bind only to this session's ephemeral adapter. Its deletion removes the
// address even after a crash. Never adopt an existing address.
func (s *WindowsSession) syncDomain6(ctx context.Context, p IPPlan) error {
	var desired netip.Prefix
	for prefix := range p.resources {
		if domainHost6(prefix) {
			desired = netip.PrefixFrom(p.address6, 128)
			break
		}
	}
	if !desired.IsValid() && !s.domain6.IsValid() {
		return nil
	}
	if err := s.ip.guard(ctx, p); err != nil {
		return err
	}
	if !desired.IsValid() {
		if err := adapterWrite(ctx, p.adapter.String(), "ipv6_remove", func() error { return p.luid.DeleteIPAddress(s.domain6) }); err != nil {
			return err
		}
		s.domain6 = netip.Prefix{}
		return nil
	}
	if !s.domain6.IsValid() {
		if err := adapterWrite(ctx, p.adapter.String(), "ipv6_add", func() error { return p.luid.AddIPAddress(desired) }); err != nil {
			return err
		}
		s.domain6 = desired
	}
	for {
		row, err := p.luid.IPAddress(desired.Addr())
		if err != nil {
			return err
		}
		if row.InterfaceLUID != p.luid || row.OnLinkPrefixLength != 128 {
			return ErrIPOwnership
		}
		if row.DadState == winipcfg.DadStatePreferred {
			return nil
		}
		if row.DadState != winipcfg.DadStateTentative {
			return ErrIPConflict
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(25 * time.Millisecond):
		}
	}
}
