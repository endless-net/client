//go:build windows

package app

import (
	"context"
	"fmt"
	"net/netip"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

var recoveryPowerTargets sync.Map
var recoveryPowerSequence atomic.Uintptr
var recoveryPowerCallback = windows.NewCallback(func(id, kind, _ uintptr) uintptr {
	// PBT_APMRESUMEAUTOMATIC is delivered for every resume, including unattended
	// wake. Ignore RESUMESUSPEND to avoid a second attempt for the same wake.
	if kind == 0x12 {
		if value, ok := recoveryPowerTargets.Load(id); ok {
			w := value.(*ConnectionWorker)
			v := w.Observe()
			w.Recover(v.Profile, v.Generation)
		}
	}
	return 0
})

// underlaySnapshot reads only default IPv4 routes and addresses on their NICs.
// Client's split /32 overlay routes/adapter never participate, so Restore and
// cleanup cannot trigger a self-sustaining recovery loop. Nothing is logged.
func underlaySnapshot(maxRows, maxInterfaces int) (string, error) {
	routes, err := winipcfg.GetIPForwardTable2(windows.AF_INET)
	if err != nil || len(routes) > maxRows {
		return "", ErrConnectionWorker
	}
	parts, indices := underlayRoutes(routes)
	if len(indices) > maxInterfaces {
		return "", ErrConnectionWorker
	}
	if len(indices) == 0 {
		return "", nil
	}
	// InterfaceByIndex and Interface.Addrs each enumerate every adapter.
	// Read one table per poll, retaining IPv6 and anycast for the row limit.
	const flags = winipcfg.GAAFlagSkipMulticast | winipcfg.GAAFlagSkipDNSServer | winipcfg.GAAFlagSkipFriendlyName | winipcfg.GAAFlagSkipDNSInfo
	adapters, err := winipcfg.GetAdaptersAddresses(windows.AF_UNSPEC, flags)
	if err != nil {
		return "", ErrConnectionWorker
	}
	return underlayFingerprint(parts, indices, adapters, maxRows)
}

func underlayFingerprint(parts []string, indices map[uint32]bool, adapters []*winipcfg.IPAdapterAddresses, maxRows int) (string, error) {
	seen := make(map[uint32]bool, len(indices))
	for _, nic := range adapters {
		index := nic.IfIndex
		if index == 0 {
			index = nic.IPv6IfIndex
		}
		if !indices[index] {
			continue
		}
		if seen[index] {
			return "", ErrConnectionWorker
		}
		seen[index] = true
		parts = append(parts, fmt.Sprintf("%d/%t/%d/%d", index, nic.OperStatus == winipcfg.IfOperStatusUp, nic.IfType, nic.MTU))
		rows := 0
		for a := nic.FirstUnicastAddress; a != nil; a = a.Next {
			rows++
			if rows > maxRows || a.Address.Sockaddr == nil {
				return "", ErrConnectionWorker
			}
			ip, ok := netip.AddrFromSlice(a.Address.IP())
			if !ok || int(a.OnLinkPrefixLength) > ip.BitLen() {
				return "", ErrConnectionWorker
			}
			if ip.Is4() {
				parts = append(parts, fmt.Sprintf("%d/%s/%d", index, ip, a.OnLinkPrefixLength))
			}
		}
		for a := nic.FirstAnycastAddress; a != nil; a = a.Next {
			rows++
			if rows > maxRows || a.Address.Sockaddr == nil || a.Address.IP() == nil {
				return "", ErrConnectionWorker
			}
		}
	}
	if len(seen) != len(indices) {
		return "", ErrConnectionWorker
	}
	sort.Strings(parts)
	return strings.Join(parts, "|"), nil
}

func underlayRoutes(routes []winipcfg.MibIPforwardRow2) ([]string, map[uint32]bool) {
	indices := make(map[uint32]bool)
	var parts []string
	for _, route := range routes {
		prefix := route.DestinationPrefix.Prefix()
		if prefix.IsValid() && prefix.Bits() == 0 && !route.Loopback {
			indices[route.InterfaceIndex] = true
			parts = append(parts, fmt.Sprintf("%d/%s/%d", route.InterfaceIndex, route.NextHop.Addr(), route.Metric))
		}
	}
	return parts, indices
}

// Select the node's registration endpoint separately from the transport
// advertisement, which contains all prepared LAN addresses.
func underlayEndpoint(configured netip.AddrPort, maxRows, maxInterfaces int) (netip.AddrPort, error) {
	routes, err := winipcfg.GetIPForwardTable2(windows.AF_INET)
	if err != nil || len(routes) > maxRows {
		return netip.AddrPort{}, ErrConnectionWorker
	}
	_, indices := underlayRoutes(routes)
	if len(indices) > maxInterfaces {
		return netip.AddrPort{}, ErrConnectionWorker
	}
	addresses, err := dataplane.LANIPv4Interfaces()
	if err != nil || len(addresses) > maxRows {
		return netip.AddrPort{}, ErrConnectionWorker
	}
	return endpointOnDefaultInterface(configured, addresses, indices)
}

// A previous interface may remain up for LAN traffic after the default
// route moves. Prefer addresses on the new underlay for registration.
func endpointOnDefaultInterface(configured netip.AddrPort, addresses map[netip.Addr]uint32, indices map[uint32]bool) (netip.AddrPort, error) {
	var candidates, connected []netip.Addr
	for address, index := range addresses {
		connected = append(connected, address)
		if indices[index] {
			candidates = append(candidates, address)
		}
	}
	if len(candidates) == 0 {
		candidates = connected
	}
	return selectUnderlayEndpoint(configured, candidates)
}

func selectUnderlayEndpoint(configured netip.AddrPort, candidates []netip.Addr) (netip.AddrPort, error) {
	var first netip.Addr
	for _, address := range candidates {
		if !address.Is4() || !address.IsGlobalUnicast() {
			continue
		}
		if address == configured.Addr() {
			return configured, nil
		}
		if !first.IsValid() || address.Less(first) {
			first = address
		}
	}
	if !first.IsValid() {
		return netip.AddrPort{}, connectivity.FailurePath
	}
	return netip.AddrPortFrom(first, configured.Port()), nil
}

// RunWindows owns read-only native event registration for the worker lifetime.
// It does not install services, mutate routes, or perform a network probe.
func (w *ConnectionWorker) RunWindows(ctx context.Context, maxRows, maxInterfaces int) error {
	if maxRows <= 0 || maxInterfaces <= 0 {
		return ErrConnectionWorker
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	power := windows.NewLazySystemDLL("powrprof.dll")
	register := power.NewProc("PowerRegisterSuspendResumeNotification")
	unregister := power.NewProc("PowerUnregisterSuspendResumeNotification")
	if register.Find() != nil || unregister.Find() != nil {
		return ErrConnectionWorker
	}
	id := recoveryPowerSequence.Add(1)
	if id == 0 {
		return ErrConnectionWorker
	}
	recoveryPowerTargets.Store(id, w)
	defer recoveryPowerTargets.Delete(id)
	parameters := struct{ Callback, Context uintptr }{recoveryPowerCallback, id}
	var handle windows.Handle
	result, _, _ := register.Call(2, uintptr(unsafe.Pointer(&parameters)), uintptr(unsafe.Pointer(&handle)))
	if result != 0 || handle == 0 {
		if result != 0 {
			diagnostics.Report(ctx, "power.subscribe", windows.Errno(result))
		}
		return ErrConnectionWorker
	}
	defer func() {
		if result, _, _ := unregister.Call(uintptr(handle)); result != 0 {
			diagnostics.Report(ctx, "power.unsubscribe", windows.Errno(result))
		}
		runtime.KeepAlive(parameters)
	}()
	previous, err := underlaySnapshot(maxRows, maxInterfaces)
	if err != nil {
		return err
	}
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- w.Run(run) }()
	poll := time.NewTicker(w.config.PollInterval)
	defer poll.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-poll.C:
			current, err := underlaySnapshot(maxRows, maxInterfaces)
			if err != nil {
				diagnostics.Report(ctx, "underlay.snapshot", err)
				// A changing native table is unknown, never a fabricated event.
				continue
			}
			if current != previous {
				if w.config.Logger != nil {
					w.config.Logger.InfoContext(ctx, "client.connection.underlay_changed")
				}
				previous = current
				v := w.Observe()
				if v.Intent == state.IntentConnected {
					w.recoveryHint(v.Profile, v.Generation, true)
				}
			}
		}
	}
}
