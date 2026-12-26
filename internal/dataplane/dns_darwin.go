package dataplane

import (
	"context"
	"io"
	"net"
	"net/netip"
	"os/exec"
	"strconv"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

type darwinDNS struct {
	proxy   *sessionDNSProxy
	pipe    io.WriteCloser
	command *exec.Cmd
	done    chan struct{}
}

func (d *darwinDNS) alive() bool {
	select {
	case <-d.done:
		return false
	default:
		return true
	}
}
func (d *darwinDNS) stop() {
	if d.pipe != nil {
		_ = d.pipe.Close()
		select {
		case <-d.done:
		case <-time.After(time.Second):
			_ = d.command.Process.Kill()
			<-d.done
		}
	}
	if d.proxy != nil {
		d.proxy.close()
	}
	*d = darwinDNS{}
}

func (s *DarwinSession) setDNS(ctx context.Context, m connectivity.Map, snapshot coordinator.NetworkMapSnapshot) error {
	config := connectivity.MapDNSConfig(snapshot)
	if config == nil {
		s.dns.stop()
		return nil
	}
	routes, err := connectivity.CompileMapDNS(snapshot, func(end time.Time) bool { return s.lease.GrantDeadlineCurrent(m, end) })
	if err != nil {
		return err
	}
	domains, err := routes.ResolverDomains(config.SearchDomains)
	if err != nil || len(domains) == 0 {
		return connectivity.ErrDNSUnsupported
	}
	for _, d := range domains {
		if d == "~." {
			return connectivity.ErrDNSUnsupported
		}
	}
	proxy, err := openSessionDNSProxy(s.ctx, netip.MustParseAddrPort("127.0.0.1:0"), net.ListenConfig{}, routes, s.config.Relay.IOTimeout, func() bool {
		return s.lease.Permissions().NewFlows && s.lease.MatchesMap(m)
	})
	if err != nil {
		return err
	}
	proxy.packets.Store(s.packets)
	proxy.reports.Store(s.reports.Load())
	cmd := exec.CommandContext(s.ctx, state.DarwinStateDirectory+"/resolver", append([]string{strconv.Itoa(int(proxy.addr.Port()))}, domains...)...)
	input, err := cmd.StdinPipe()
	if err != nil {
		proxy.close()
		return err
	}
	output, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		_ = input.Close()
		proxy.close()
		return err
	}
	d := darwinDNS{proxy, input, cmd, make(chan struct{})}
	ready := make(chan bool, 1)
	done := d.done
	go func() {
		var line [6]byte
		_, err := io.ReadFull(output, line[:])
		ready <- err == nil && string(line[:]) == "ready\n"
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case ok := <-ready:
		if ok {
			s.dns.stop()
			s.dns = d
			return nil
		}
	case <-ctx.Done():
	}
	d.stop()
	return ErrConfiguration
}
