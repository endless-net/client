package app

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"time"

	"github.com/endless-net/client/internal/androidvpn"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/dataplane"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// AndroidVPNRoutes are passed to the owner of the VpnService after verification.
// Only the participating IPv4 peers are routed through this adapter.
type AndroidVPNRoutes struct {
	Local netip.Prefix
	Peers []netip.Prefix
	MTU   int
}

type OpenAndroidTunnel func(context.Context, AndroidVPNRoutes) (*androidvpn.Tunnel, *androidvpn.Bridge, error)

// RunAndroidVPN follows the live, verified map stream for one durable intent.
// Android supplies the TUN after user consent. The stored cursor is only a
// rollback floor and carries no authority to open the VPN.
func RunAndroidVPN(ctx context.Context, store *state.Store, transport *connectivity.Transport,
	verifierConfig connectivity.VerifierConfig, relayConfig dataplane.AndroidRelayConfig,
	resources *dataplane.TransportResources, open OpenAndroidTunnel) error {
	if ctx == nil || store == nil || transport == nil || resources == nil || open == nil {
		return connectivity.ErrConfig
	}
	initial, err := store.Load(ctx)
	if err != nil {
		return err
	}
	relayConfig.Preferences = store
	defer clearConnectionKeys(initial)
	profile := initial.Profiles[initial.ActiveProfileID]
	if profile.Attempt == nil || profile.Attempt.Phase != enrollment.Registered ||
		profile.Connection == nil || profile.Connection.Intent != state.IntentConnected {
		return connectivity.ErrDenied
	}
	verifier, err := connectivity.NewVerifier(profile, verifierConfig)
	if err != nil {
		return err
	}
	clearConnectionKeys(initial)
	generation := profile.Connection.Generation
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go watchAndroidIntent(ctx, store, profile.ID, generation, cancel)
	cursor := profile.Connection.MapCursor
	var active *dataplane.AndroidRelay
	var currentRoutes AndroidVPNRoutes
	var renewedAt time.Time
	defer func() {
		if active != nil {
			_ = active.Close()
		}
	}()

	apply := func(call context.Context, value connectivity.Map) error {
		if value.CandidateSerial() != 0 {
			if active != nil && cursor != nil && *cursor == value.Cursor() {
				active.RefreshCandidates(value)
			}
			return nil
		}

		if value.Denied() {
			if active != nil {
				_ = active.Close()
				active = nil
			}
			return connectivity.ErrRevoked
		}
		if err := connectivity.PersistCursor(call, store, generation, value); err != nil {
			return err
		}
		current, err := store.Load(call)
		if err != nil {
			return err
		}
		defer clearConnectionKeys(current)
		owned := current.Profiles[profile.ID]
		if current.ActiveProfileID != profile.ID || value.CheckBinding(owned, generation) != nil {
			return state.ErrStale
		}
		routes, err := androidVPNRoutes(value, relayConfig.MTU)
		if err != nil {
			return err
		}
		sameRoutes := active != nil && currentRoutes.Local == routes.Local &&
			currentRoutes.MTU == routes.MTU && slices.Equal(currentRoutes.Peers, routes.Peers)
		if sameRoutes {
			if err := active.Refresh(value); err != nil {
				return err
			}
		} else {
			if active != nil {
				err := active.Close()
				active = nil
				if err != nil {
					return err
				}
			}
			device, bridge, err := open(call, routes)
			if err != nil {
				return err
			}
			active, err = dataplane.OpenAndroidRelay(ctx, value, owned, device, bridge, resources, relayConfig)
			if err != nil {
				return err
			}
			currentRoutes = routes
			renewedAt = time.Time{}
		}
		if time.Since(renewedAt) >= 30*time.Second {
			_, err := announceAndroidEndpoint(call, store, transport, verifierConfig, owned, active)
			if err != nil {
				return err
			}
			renewedAt = time.Now()
		}

		if err := connectivity.RecordAppliedMap(call, store, generation, value); err != nil {
			return err
		}
		next := value.Cursor()
		cursor = &next
		return nil
	}
	err = transport.StreamSnapshot(ctx, verifier, cursor, apply)
	for errors.Is(err, connectivity.ErrMapStreamRotation) {
		err = transport.Stream(ctx, verifier, cursor, apply)
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return err
}

func announceAndroidEndpoint(ctx context.Context, store *state.Store, transport *connectivity.Transport,
	config connectivity.VerifierConfig, profile state.Profile, active *dataplane.AndroidRelay) (coordinator.UpdateNodeEndpointResponse, error) {
	const writeBudget = time.Second
	conn := *profile.Connection
	intent := conn.Generation
	if pending := conn.EndpointRequest; pending != nil && pending.IntentGeneration == intent && pending.Receipt == nil {
		return connectivity.SendEndpoint(ctx, writeBudget, store, transport, config, profile.ID, intent, conn.EndpointGeneration)
	}
	endpoint, ad, err := active.Endpoint(ctx, intent)
	if err != nil {
		return coordinator.UpdateNodeEndpointResponse{}, err
	}
	generation, err := conn.NextEndpointGeneration()
	if err != nil {
		return coordinator.UpdateNodeEndpointResponse{}, err
	}
	request := coordinator.UpdateNodeEndpointRequest{
		Endpoint: endpoint.String(), Generation: generation, Status: "online", TTL: "2m0s", Transport: &ad,
	}
	sources := state.EndpointSources{Interface: []string{endpoint.Addr().String()}}
	if err := connectivity.PrepareEndpoint(ctx, store, profile.ID, intent, request, sources); err != nil {
		return coordinator.UpdateNodeEndpointResponse{}, err
	}
	return connectivity.SendEndpoint(ctx, writeBudget, store, transport, config, profile.ID, intent, generation)
}

func watchAndroidIntent(ctx context.Context, store *state.Store, profileID string, generation uint64, stop context.CancelCauseFunc) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		read, cancel := context.WithTimeout(ctx, time.Second)
		current, err := store.Load(read)
		cancel()
		if err != nil {
			stop(err)
			return
		}
		profile := current.Profiles[profileID]
		active := current.ActiveProfileID == profileID && profile.Attempt != nil &&
			profile.Attempt.Phase == enrollment.Registered && profile.Connection != nil &&
			profile.Connection.Intent == state.IntentConnected && profile.Connection.Generation == generation
		clearConnectionKeys(current)
		if !active {
			stop(state.ErrStale)
			return
		}
	}
}

func androidVPNRoutes(value connectivity.Map, mtu int) (AndroidVPNRoutes, error) {
	snapshot, err := value.Snapshot()
	if err != nil {
		return AndroidVPNRoutes{}, err
	}
	local, err := netip.ParseAddr(snapshot.Node.AssignedIP)
	if err != nil || !local.Is4() || mtu < 576 {
		return AndroidVPNRoutes{}, connectivity.ErrConfig
	}
	routes := AndroidVPNRoutes{Local: netip.PrefixFrom(local, 32), MTU: mtu}
	for _, peer := range value.WithOfflineRouteGuards(snapshot).Peers {
		if peer.Status != "offline" && len(peer.ACLGrants) == 0 && len(peer.IngressACLGrants) == 0 {
			continue
		}
		if len(peer.AllowedIPs) != 1 {
			return AndroidVPNRoutes{}, connectivity.ErrMap
		}
		prefix, err := netip.ParsePrefix(peer.AllowedIPs[0])
		if err != nil || prefix.Bits() != 32 || !prefix.Addr().Is4() || prefix.Addr() == local {
			return AndroidVPNRoutes{}, connectivity.ErrMap
		}
		routes.Peers = append(routes.Peers, prefix)
	}
	slices.SortFunc(routes.Peers, func(a, b netip.Prefix) int { return a.Addr().Compare(b.Addr()) })
	if len(routes.Peers) == 0 {
		return AndroidVPNRoutes{}, connectivity.ErrDenied
	}
	return routes, nil
}
