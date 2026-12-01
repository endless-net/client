package dataplane

import (
	"errors"
	"log/slog"
	"net/netip"
	"sync"
	"syscall"
)

// Bounded observations for one candidate ID, shared by its successive probes.
type attemptUDP struct {
	mu                                   sync.Mutex
	writes, failures, authenticatedReads uint64
	source                               netip.Addr
	destination, from                    netip.AddrPort
	receivedOn                           netip.Addr
	index                                uint32
	lastError                            string
	errno                                syscall.Errno
}

func (u *attemptUDP) sent(source netip.Addr, destination netip.AddrPort, index uint32, err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.source, u.destination, u.index = source, destination, index
	if err == nil {
		u.writes++
		return
	}
	u.failures++
	u.lastError = directAttemptReason(err)
	u.errno = 0
	var code syscall.Errno
	if errors.As(err, &code) {
		u.errno = code
	}
}

func (u *attemptUDP) received(from netip.AddrPort, dst netip.Addr) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.authenticatedReads++
	u.from, u.receivedOn = from, dst
}

func (u *attemptUDP) withFields(logger *slog.Logger) *slog.Logger {
	u.mu.Lock()
	defer u.mu.Unlock()
	logger = logger.With("udp_writes_ok", u.writes, "udp_writes_failed", u.failures, "binding_rx_authenticated", u.authenticatedReads)
	if u.destination.IsValid() {
		logger = logger.With("udp_last_destination", u.destination.String())
	}
	if u.index != 0 {
		logger = logger.With("udp_last_ifindex", u.index)
	}
	if u.source.IsValid() {
		logger = logger.With("udp_last_source", u.source.String())
	}
	if u.failures > 0 {
		logger = logger.With("udp_last_write_error", u.lastError, "udp_last_errno", uint64(u.errno))
	}
	if u.authenticatedReads > 0 {
		logger = logger.With("binding_last_from", u.from.String(), "binding_last_local", u.receivedOn.String())
	}
	return logger
}
