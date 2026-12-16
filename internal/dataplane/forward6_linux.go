package dataplane

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

const ipv6Conf = "/proc/sys/net/ipv6/conf"

func sysctlValue(root, iface, key string) string {
	raw, err := os.ReadFile(filepath.Join(root, iface, key))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

// Keep the names in a comparable receipt, including default for new interfaces.
func prepareIPv6(root, tunnel string) (string, error) {
	switch sysctlValue(root, "all", "forwarding") {
	case "1":
		return "", nil
	case "0":
	default:
		return "", ErrConfiguration
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	names := []string{"all"}
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "all" && entry.Name() != "lo" && entry.Name() != tunnel && sysctlValue(root, entry.Name(), "accept_ra") == "1" {
			names = append(names, entry.Name())
		}
	}
	return strings.Join(names, "\x00"), nil
}
func changeIPv6(root, iface, key, from, to string) error {
	if !filepath.IsLocal(iface) || iface == "." || filepath.Base(iface) != iface {
		return ErrConfiguration
	}
	value := sysctlValue(root, iface, key)
	if value != from {
		if value == "" {
			if _, err := os.Stat(filepath.Join(root, iface)); !os.IsNotExist(err) {
				return ErrConfiguration
			}
		}
		return nil
	}
	return os.WriteFile(filepath.Join(root, iface, key), []byte(to), 0600)
}
func applyIPv6(root, saved string) error {
	if saved == "" {
		return nil
	}
	for _, name := range strings.Split(saved, "\x00")[1:] {
		if err := changeIPv6(root, name, "accept_ra", "1", "2"); err != nil {
			return err
		}
	}
	return changeIPv6(root, "all", "forwarding", "0", "1")
}
func restoreIPv6(root, saved string) error {
	if saved == "" {
		return nil
	}
	if err := changeIPv6(root, "all", "forwarding", "1", "0"); err != nil {
		return err
	}
	for _, name := range strings.Split(saved, "\x00")[1:] {
		if err := changeIPv6(root, name, "accept_ra", "2", "1"); err != nil {
			return err
		}
	}
	return nil
}
func (s *LinuxSession) forwardIPv6(ctx context.Context, root string, on bool) error {
	next := s.receipt
	if on {
		if next.IPv6Forward != "" {
			return nil
		}
		saved, err := prepareIPv6(root, s.receipt.Table)
		if err != nil || saved == "" {
			return err
		}
		next.IPv6Forward = saved
	} else {
		if next.IPv6Forward == "" {
			return nil
		}
		if err := restoreIPv6(root, next.IPv6Forward); err != nil {
			return err
		}
		next.IPv6Forward = ""
	}
	if err := s.ledger.Replace(ctx, s.receipt, next); err != nil {
		return err
	}
	s.receipt = next
	if err := applyIPv6(root, next.IPv6Forward); err != nil {
		if rollback := s.forwardIPv6(ctx, root, false); rollback != nil {
			return rollback
		}
		return err
	}
	return nil
}
