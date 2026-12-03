package connectivity

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/endless-net/client/internal/state"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func endpointProfile(value state.State, profileID string, intentGeneration, endpointGeneration uint64) (state.Profile, error) {
	p, exists := value.Profiles[profileID]
	if !exists || p.Connection == nil || p.Connection.Generation != intentGeneration || p.Connection.EndpointGeneration != endpointGeneration || p.Connection.EndpointRequest == nil || p.Connection.EndpointRequest.IntentGeneration != intentGeneration {
		return state.Profile{}, state.ErrStale
	}
	r, err := coordinator.DecodeUpdateNodeEndpointRequest(p.Connection.EndpointRequest.Request, len(p.Connection.EndpointRequest.Request))
	if err != nil || !validAnnouncement(p, r) {
		return state.Profile{}, state.ErrStale
	}
	return p, nil
}

// PrepareEndpoint is an explicit new announcement/renewal, not retry recovery.
// Its caller chooses the next generation from a current snapshot. Counter and
// exact producer request commit together under the intent and endpoint generations.
func PrepareEndpoint(ctx context.Context, store *state.Store, profileID string, generation uint64, request coordinator.UpdateNodeEndpointRequest, sources state.EndpointSources) error {
	if store == nil || generation == 0 {
		return ErrConfig
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return ErrConfig
	}
	return store.UpdateCurrent(ctx, func(value *state.State) error {
		p := value.Profiles[profileID]
		if p.Connection == nil || p.Connection.Generation != generation {
			return state.ErrStale
		}
		next, err := p.Connection.NextEndpointGeneration()
		if err != nil {
			return err
		}
		if next != request.Generation {
			return state.ErrStale
		}
		if !validAnnouncement(p, request) {
			return ErrConfig
		}
		nextRequest := &state.EndpointRequest{IntentGeneration: generation, Request: raw, Sources: sources}
		if previous := p.Connection.EndpointRequest; previous != nil && previous.IntentGeneration == generation {
			nextRequest.PreviousDispatch = previous.LastDispatch()
			nextRequest.PreviousConfirmedAt = previous.PreviousConfirmedAt
			if previous.Receipt != nil {
				nextRequest.PreviousConfirmedAt = previous.Receipt.UpdatedAt
			}
			if request.Status == "online" {
				if previous.Receipt == nil {
					nextRequest.PreviousOnlineUntil = previous.PreviousOnlineUntil
				} else if previous.Receipt.Online {
					nextRequest.PreviousOnlineUntil = previous.Receipt.ExpiresAt
				}
			}
		}
		p.Connection.EndpointRequest = nextRequest
		value.Profiles[profileID] = p
		return nil
	})
}

// SendEndpoint marks dispatch durably, then makes one transport attempt. A
// subsequent explicit recovery call sends the same frozen request. Known ACKs
// are returned unchanged without network I/O and never count as fresh authority.
func SendEndpoint(ctx context.Context, writeBudget time.Duration, store *state.Store, transport *Transport, config VerifierConfig, profileID string, intentGeneration, endpointGeneration uint64) (coordinator.UpdateNodeEndpointResponse, error) {
	var empty coordinator.UpdateNodeEndpointResponse
	if store == nil || transport == nil || intentGeneration == 0 || endpointGeneration == 0 {
		return empty, ErrConfig
	}
	load := func() (state.State, error) {
		local, cancel := context.WithTimeout(ctx, writeBudget)
		defer cancel()
		return store.Load(local)
	}
	update := func(change func(*state.State) error) error {
		local, cancel := context.WithTimeout(ctx, writeBudget)
		defer cancel()
		return store.UpdateCurrent(local, change)
	}
	before, err := load()
	if err != nil {
		return empty, err
	}
	p, err := endpointProfile(before, profileID, intentGeneration, endpointGeneration)
	if err != nil {
		return empty, err
	}
	if p.Connection.EndpointRequest.Receipt != nil {
		return *p.Connection.EndpointRequest.Receipt, nil
	}
	if !p.Connection.EndpointRequest.Sent {
		err = update(func(value *state.State) error {
			p, err := endpointProfile(*value, profileID, intentGeneration, endpointGeneration)
			if err != nil {
				return err
			}
			p.Connection.EndpointRequest.Sent = true
			value.Profiles[profileID] = p
			return nil
		})
		if err != nil {
			return empty, err
		}
	}
	current, err := load()
	if err != nil {
		return empty, err
	}
	p, err = endpointProfile(current, profileID, intentGeneration, endpointGeneration)
	if err != nil {
		return empty, err
	}
	if receipt := p.Connection.EndpointRequest.Receipt; receipt != nil {
		return *receipt, nil
	}
	original := append([]byte(nil), p.Connection.EndpointRequest.Request...)
	result, err := transport.updateEndpoint(ctx, p, config, func(ctx context.Context) error {
		local, cancel := context.WithTimeout(ctx, writeBudget)
		defer cancel()
		return store.UpdateCurrent(local, func(value *state.State) error {
			current, err := endpointProfile(*value, profileID, intentGeneration, endpointGeneration)
			if err != nil {
				return err
			}
			pending := current.Connection.EndpointRequest
			if !pending.Sent || pending.Receipt != nil || !bytes.Equal(original, pending.Request) {
				return state.ErrStale
			}
			pending.DispatchedAt = config.Now().UTC()
			pending.PreviousDispatch = nil
			value.Profiles[profileID] = current
			return nil
		})
	})
	if err != nil {
		return empty, err
	}
	err = update(func(value *state.State) error {
		p, err := endpointProfile(*value, profileID, intentGeneration, endpointGeneration)
		if err != nil {
			return err
		}
		if !p.Connection.EndpointRequest.Sent || !bytes.Equal(original, p.Connection.EndpointRequest.Request) {
			return state.ErrStale
		}
		p.Connection.EndpointRequest.Receipt = &result
		value.Profiles[profileID] = p
		return nil
	})
	if err != nil {
		return empty, err
	}
	return result, nil
}
