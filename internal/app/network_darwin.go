package app

import (
	"context"
	"encoding/binary"
	"errors"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/endless-net/client/internal/dataplane"
	"golang.org/x/net/route"
	"golang.org/x/sys/unix"
)

func subscribeNetwork(e *networkEvents) (func() error, error) {
	fd, err := unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)
	if err != nil {
		return nil, err
	}
	unix.CloseOnExec(fd)
	if err := unix.SetNonblock(fd, true); err != nil {
		return nil, errors.Join(err, unix.Close(fd))
	}
	return readNetwork(e, fd)
}
func networkMessage(b []byte) (bool, bool) {
	if len(b) < 4 || int(binary.NativeEndian.Uint16(b)) != len(b) || b[2] != unix.RTM_VERSION {
		return true, true
	}
	switch b[3] {
	case unix.RTM_IFINFO, unix.RTM_IFINFO2, unix.RTM_NEWADDR, unix.RTM_DELADDR, unix.RTM_ADD, unix.RTM_DELETE, unix.RTM_CHANGE, unix.RTM_REDIRECT, unix.RTM_LOSING:
		return true, false
	}
	return false, false
}
func networkSnapshot(ctx context.Context) (string, error) {
	addr, err := dataplane.DarwinUnderlay(ctx)
	if err != nil {
		return "", err
	}
	table, err := route.FetchRIB(syscall.AF_INET, route.RIBTypeRoute, 0)
	if err != nil {
		return "", err
	}
	entries, err := route.ParseRIB(route.RIBTypeRoute, table)
	if err != nil {
		return "", err
	}
	var routes []string
	for _, entry := range entries {
		r, ok := entry.(*route.RouteMessage)
		if !ok || len(r.Addrs) <= syscall.RTAX_GATEWAY || r.Flags&syscall.RTF_HOST != 0 || r.Flags&syscall.RTF_UP == 0 {
			continue
		}
		dst, ok := r.Addrs[syscall.RTAX_DST].(*route.Inet4Addr)
		if !ok || dst.IP != [4]byte{} {
			continue
		}
		gateway := ""
		if gw, ok := r.Addrs[syscall.RTAX_GATEWAY].(*route.Inet4Addr); ok {
			gateway = netip.AddrFrom4(gw.IP).String()
		}
		routes = append(routes, strconv.Itoa(r.Index)+"|"+gateway)
	}
	sort.Strings(routes)
	return addr.String() + "|" + strings.Join(routes, ","), nil
}
