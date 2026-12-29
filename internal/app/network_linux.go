//go:build linux && !android

package app

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func subscribeNetwork(e *networkEvents) (func() error, error) {
	open := func(protocol int, groups uint32) (int, error) {
		fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, protocol)
		if err != nil {
			return -1, err
		}
		if err := unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK, Groups: groups}); err != nil {
			return -1, errors.Join(err, unix.Close(fd))
		}
		return fd, nil
	}
	route, err := open(unix.NETLINK_ROUTE, unix.RTMGRP_LINK|unix.RTMGRP_IPV4_IFADDR|unix.RTMGRP_IPV4_ROUTE|unix.RTMGRP_IPV4_RULE)
	if err != nil {
		return nil, err
	}
	filter, err := open(unix.NETLINK_NETFILTER, 1<<(unix.NFNLGRP_NFTABLES-1))
	if err != nil {
		return nil, errors.Join(err, unix.Close(route))
	}
	return readNetwork(e, route, filter)
}
func networkMessage(b []byte) (bool, bool) {
	messages, err := syscall.ParseNetlinkMessage(b)
	if err != nil || len(messages) == 0 {
		return true, true
	}
	changed := false
	for _, m := range messages {
		switch m.Header.Type {
		case unix.NLMSG_ERROR, unix.NLMSG_OVERRUN:
			return true, true
		case unix.RTM_NEWLINK, unix.RTM_DELLINK, unix.RTM_NEWADDR, unix.RTM_DELADDR, unix.RTM_NEWROUTE, unix.RTM_DELROUTE, unix.RTM_NEWRULE, unix.RTM_DELRULE:
			changed = true
		default:
			if m.Header.Type>>8 == unix.NFNL_SUBSYS_NFTABLES {
				if len(m.Data) < 4 {
					return true, true
				}
				switch m.Data[0] {
				case unix.NFPROTO_INET, unix.NFPROTO_IPV4, unix.NFPROTO_UNSPEC:
					changed = true
				}
			}
		}
	}
	return changed, false
}

// A route lookup alone can hit an on-link subnet instead of the default
// route. Compare the gateways separately, excluding host and overlay routes.
func defaultRoutes(raw []byte) (string, error) {
	var routes []struct {
		linuxRouteInfo
		Metric int `json:"metric"`
	}
	if err := json.Unmarshal(raw, &routes); err != nil {
		return "", err
	}
	parts := make([]string, 0, len(routes))
	for _, r := range routes {
		parts = append(parts, r.Device+"|"+r.Gateway+"|"+strconv.Itoa(r.Metric))
	}
	sort.Strings(parts)
	return strings.Join(parts, ","), nil
}

func networkSnapshot(ctx context.Context) (string, error) {
	raw, err := exec.CommandContext(ctx, "/usr/sbin/ip", "-j", "-4", "route", "show", "default").Output()
	if err != nil {
		return "", err
	}
	defaults, err := defaultRoutes(raw)
	if err != nil {
		return "", err
	}
	r, err := linuxRoute(ctx)
	if err != nil {
		return "", err
	}
	return defaults + "|" + r.Device + "|" + r.Gateway + "|" + r.Source.String(), nil
}
