package remotechannel

import "syscall"

// This is an overlay connection. Android must route it through VpnService.
func protectCarrierSocket(_, _ string, _ syscall.RawConn) error { return nil }
