package dataplane

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"

	"github.com/endless-net/client/internal/state"
	"github.com/google/uuid"
	"golang.org/x/sys/unix"
)

// An accept in our priority -30 hook still traverses the host's filter hook.
// Append at the policy boundary so explicit host drops take precedence.
type forwardChain struct {
	Family, Table, Name, Hook, Type string
	Prio                            int
}

// Use the xtables frontend for the shared ip filter table. A native nft
// expression can make the whole chain unreadable to iptables-nft and Docker.
const iptablesNFT = "/usr/sbin/iptables-nft"

// Recovery reconstructs the exact match from the durable session UUID.
func linuxSessionMark(id uuid.UUID) uint32 {
	return binary.BigEndian.Uint32(id[12:]) | 1
}

func hostForward(ctx context.Context) (string, error) {
	// Query nft first: iptables -S alone can create the default filter table.
	data, err := exec.CommandContext(ctx, linuxNFT, "-n", "-j", "list", "chains", "ip").Output()
	if err != nil {
		return "", errors.Join(ErrPolicyPermission, ctx.Err())
	}
	var list struct {
		Entries []struct{ Chain *forwardChain } `json:"nftables"`
	}
	if json.Unmarshal(data, &list) != nil || list.Entries == nil {
		return "", ErrPolicyOwnership
	}
	for _, entry := range list.Entries {
		c := entry.Chain
		if c == nil || c.Family != "ip" || c.Table != "filter" || c.Name != "FORWARD" || c.Type != "filter" || c.Hook != "forward" || c.Prio != 0 {
			continue
		}
		rules, err := exec.CommandContext(ctx, iptablesNFT, "-w", "-S", "FORWARD").Output()
		if err != nil {
			return "", errors.Join(ErrPolicyPermission, ctx.Err())
		}
		return string(rules), nil
	}
	return "", nil
}

// Only generate commands from our own validated session identity. Never
// replay text from the host or delete by a mutable rule position.
func forwardChanges(owner state.LinuxNetworkReceipt, enable bool, listing string) (string, error) {
	id, err := uuid.Parse(owner.Owner)
	if err != nil || id == uuid.Nil || owner.Owner != id.String() || !linuxObjectName.MatchString(owner.Table) {
		return "", ErrPolicyOwnership
	}
	mark := linuxSessionMark(id)
	suffix := fmt.Sprintf(" -m connmark --mark %#x -m comment --comment endlessnet-%s -j ACCEPT", mark, owner.Owner)
	pair := [2]string{
		"FORWARD -i " + owner.Table + " -m conntrack --ctstate NEW,ESTABLISHED --ctdir ORIGINAL" + suffix,
		"FORWARD -o " + owner.Table + " -m conntrack --ctstate ESTABLISHED --ctdir REPLY" + suffix,
	}
	if listing == "" {
		return "", nil
	}
	lines := strings.Split(strings.TrimSpace(listing), "\n")
	if lines[0] != "-P FORWARD DROP" && lines[0] != "-P FORWARD ACCEPT" {
		return "", ErrPolicyOwnership
	}
	enable = enable && lines[0] == "-P FORWARD DROP"
	var changes strings.Builder
	lastHost := -1
	for i, line := range lines {
		if line == "-A "+pair[0] || line == "-A "+pair[1] {
			continue
		}
		// A mismatched rule with this owner's label must not cause
		// repeated insertion or deletion of a modified host rule.
		if strings.Contains(line, "endlessnet-"+owner.Owner) {
			return "", ErrPolicyOwnership
		}
		if !strings.Contains(line, " -m comment --comment endlessnet-") || !strings.HasSuffix(line, " -j ACCEPT") {
			lastHost = i
		}
	}
	for _, rule := range pair {
		found := false
		for i, line := range lines {
			if line != "-A "+rule {
				continue
			}
			if enable && !found && i > lastHost {
				found = true
				continue
			}
			changes.WriteString("-D " + rule + "\n")
		}
		if enable && !found {
			changes.WriteString("-A " + rule + "\n")
		}
	}
	if changes.Len() == 0 {
		return "", nil
	}
	return "*filter\n" + changes.String() + "COMMIT\n", nil
}

func syncForward(ctx context.Context, owner state.LinuxNetworkReceipt, enable bool) error {
	listing, err := hostForward(ctx)
	if err != nil {
		return err
	}
	delta, err := forwardChanges(owner, enable, listing)
	if err != nil || delta == "" {
		return err
	}
	cmd := exec.CommandContext(ctx, iptablesNFT+"-restore", "--noflush", "--wait")
	cmd.Stdin = strings.NewReader(delta)
	if err := cmd.Run(); err != nil {
		return errors.Join(ErrPolicyPermission, ctx.Err())
	}
	return nil
}

// Drain the host-specific notification queue on network change under LinuxSession.mu.
// No extra timer, worker, or nft process when the host rules haven't changed.
type forwardWatch struct{ fd int }

func watchForward() (*forwardWatch, error) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_NONBLOCK|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return nil, err
	}
	if err = unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK, Groups: 1 << (unix.NFNLGRP_NFTABLES - 1)}); err != nil {
		_ = unix.Close(fd)
		return nil, err
	}
	return &forwardWatch{fd: fd}, nil
}

func (s *LinuxSession) stopForwardWatch() {
	if s.forward != nil {
		_ = unix.Close(s.forward.fd)
		s.forward = nil
	}
}

func (w *forwardWatch) changed() (bool, error) {
	var buf [16384]byte
	dirty := false
	for range 32 {
		n, _, err := unix.Recvfrom(w.fd, buf[:], unix.MSG_DONTWAIT)
		if errors.Is(err, unix.EAGAIN) {
			return dirty, nil
		}
		if errors.Is(err, unix.ENOBUFS) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		msgs, err := syscall.ParseNetlinkMessage(buf[:n])
		if err != nil {
			return true, nil
		}
		for _, m := range msgs {
			if m.Header.Type == unix.NLMSG_OVERRUN {
				dirty = true
			}
			if m.Header.Type>>8 != unix.NFNL_SUBSYS_NFTABLES || len(m.Data) < 4 || m.Data[0] != unix.NFPROTO_IPV4 {
				continue
			}
			switch m.Header.Type & 255 {
			case unix.NFT_MSG_NEWCHAIN, unix.NFT_MSG_DELCHAIN, unix.NFT_MSG_NEWRULE, unix.NFT_MSG_DELRULE, unix.NFT_MSG_DELTABLE:
				dirty = true
			}
		}
	}
	return true, nil
}

func (s *LinuxSession) reconcileForward(ctx context.Context) error {
	if s.forward == nil {
		return nil
	}
	changed, err := s.forward.changed()
	if err != nil || !changed {
		return err
	}
	return syncForward(ctx, s.receipt, true)
}
