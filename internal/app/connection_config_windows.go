//go:build windows

package app

import (
	"net/netip"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/dataplane"
)

const windowsCleanupTimeout = 30 * time.Second

// Endpoint supplies the registration address preference and UDP port. Direct\n// listeners advertise their own eligible LAN addresses separately.
type ConnectionConfig struct {
	RelayedSwitchDelay string `env:"RELAYED_SWITCH_DELAY" envDefault:"30s"`
	Endpoint           string `env:"ENDPOINT,required" envDefault:""`
	ListenPort         string `env:"LISTEN_PORT" envDefault:""`

	MTU                    int           `env:"MTU" envDefault:"1420"`
	RouteMetric            uint32        `env:"ROUTE_METRIC" envDefault:"7"`
	MaxPeers               int           `env:"MAX_PEERS" envDefault:"501"`
	MaxRules               int           `env:"MAX_RULES" envDefault:"65536"`
	MaxProtected           int           `env:"MAX_PROTECTED" envDefault:"1024"`
	MaxInventoryRows       int           `env:"MAX_INVENTORY_ROWS" envDefault:"1024"`
	MaxInterfaces          int           `env:"MAX_INTERFACES" envDefault:"256"`
	MaxQueuedMaps          int           `env:"MAX_QUEUED_MAPS" envDefault:"8"`
	MaxMapBytes            int           `env:"MAX_MAP_BYTES" envDefault:"1048576"`
	MaxStreamRecords       int           `env:"MAX_STREAM_RECORDS" envDefault:"128"`
	MaxCalls               int           `env:"MAX_CALLS" envDefault:"2"`
	MaxStreams             int           `env:"MAX_STREAMS" envDefault:"1"`
	ReadIdleTimeout        time.Duration `env:"READ_IDLE_TIMEOUT" envDefault:"15s"`
	EndpointTTL            time.Duration `env:"ENDPOINT_TTL" envDefault:"120s"`
	RenewalInterval        time.Duration `env:"RENEWAL_INTERVAL" envDefault:"30s"`
	RetryInterval          time.Duration `env:"RETRY_INTERVAL" envDefault:"1s"`
	ProbeInterval          time.Duration `env:"PROBE_INTERVAL" envDefault:"1s"`
	PollInterval           time.Duration `env:"POLL_INTERVAL" envDefault:"100ms"`
	DADPollInterval        time.Duration `env:"DAD_POLL_INTERVAL" envDefault:"10ms"`
	TransactionWait        time.Duration `env:"TRANSACTION_WAIT" envDefault:"100ms"`
	ApplyTimeout           time.Duration `env:"APPLY_TIMEOUT" envDefault:"20s"`
	RelayDialTimeout       time.Duration `env:"RELAY_DIAL_TIMEOUT" envDefault:"3s"`
	RelayIOTimeout         time.Duration `env:"RELAY_IO_TIMEOUT" envDefault:"5s"`
	RelayHeartbeatInterval time.Duration `env:"RELAY_HEARTBEAT_INTERVAL" envDefault:"1s"`
}

func (c Config) connectionHTTP() connectivity.HTTPConfig {
	d := c.ConnectionConfig
	return connectivity.HTTPConfig{CallTimeout: c.CallTimeout, ReadIdleTimeout: d.ReadIdleTimeout, MaxRequestBytes: c.MaxRequestBytes, MaxResponseBytes: c.MaxResponseBytes, MaxRecords: d.MaxStreamRecords, MaxCalls: d.MaxCalls, MaxStreams: d.MaxStreams}
}

func (c Config) connectionDriver(clock connectivity.Clock, announcements control.Announcements) WindowsConnectionConfig {
	d := c.ConnectionConfig
	endpoint, _ := netip.ParseAddrPort(d.Endpoint)   // Validate rejects invalid/noncanonical input.
	port, random, _ := ParseListenPort(d.ListenPort) // Validate checks the setting.
	return WindowsConnectionConfig{
		Verifier: connectivity.VerifierConfig{UnavailableResourceGuards: true, IPv4ResourceRoutes: true, IPv4ExitRouting: true, IndependentGrantExpiry: true, ResolverDNS: true, Clock: clock, Announcements: announcements, Now: time.Now, CallTimeout: c.CallTimeout, MaxBytes: d.MaxMapBytes, MaxPeers: d.MaxPeers, MaxRules: d.MaxRules, MaxCredentialBytes: c.MaxCredentialBytes},
		Native:   dataplane.WindowsSessionConfig{RelayedSwitchDelay: d.RelayedSwitchDelay, MaxPeers: d.MaxPeers, MaxGrants: d.MaxRules, MaxProtected: d.MaxProtected, MaxInventoryRows: d.MaxInventoryRows, MaxInterfaces: d.MaxInterfaces, MTU: d.MTU, ListenPort: port, RandomListenPort: random, RouteMetric: d.RouteMetric, DADPollInterval: d.DADPollInterval, TransactionWait: d.TransactionWait, ApplyTimeout: d.ApplyTimeout, RelayDialTimeout: d.RelayDialTimeout, RelayIOTimeout: d.RelayIOTimeout, RelayHeartbeatInterval: d.RelayHeartbeatInterval, ProbeInterval: d.ProbeInterval, RelayRetryInterval: d.RetryInterval},
		Endpoint: endpoint, EndpointTTL: d.EndpointTTL, RenewalInterval: d.RenewalInterval, RetryInterval: d.RetryInterval, ProbeInterval: d.ProbeInterval, WriteBudget: c.WriteBudget, MaxQueuedMaps: d.MaxQueuedMaps,
	}
}

func (c Config) validateConnection() error {
	d := c.ConnectionConfig
	if _, _, err := ParseListenPort(d.ListenPort); err != nil {
		return ErrConfig
	}
	driver := c.connectionDriver(nil, nil)
	if d.MaxMapBytes > connectivity.DefaultMaxMapBytes || c.connectionHTTP().Validate() != nil || driver.validateSettings() != nil || driver.Endpoint.String() != d.Endpoint || d.PollInterval < time.Millisecond || d.PollInterval > 10*time.Second {
		return ErrConfig
	}
	return nil
}
