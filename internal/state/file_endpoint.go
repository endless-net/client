package state

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

var errFileKeyPresent = errors.New("file endpoint key already exists")

// EnsureFileKey persists an independent TLS seed before a device registers
// the first endpoint key. Restarting the daemon preserves in-flight bindings.
func (s *Store) EnsureFileKey(ctx context.Context, profile string) error {
	seed := make([]byte, 32)
	defer clear(seed)
	if _, err := rand.Read(seed); err != nil {
		return err
	}
	err := s.UpdateCurrent(ctx, func(current *State) error {
		p, ok := current.Profiles[profile]
		if !ok || current.ActiveProfileID != profile {
			return ErrStale
		}
		if len(p.FileTLSSeed) != 0 {
			return errFileKeyPresent
		}
		p.FileTLSSeed = seed
		current.Profiles[profile] = p
		return nil
	})
	if errors.Is(err, errFileKeyPresent) {
		return nil
	}
	return err
}

func (p Profile) FileEndpointKey(operation string) (ed25519.PrivateKey, error) {
	if len(p.FileTLSSeed) != 32 || !validID(operation) {
		return nil, ErrFileRestricted
	}
	mac := hmac.New(sha256.New, p.FileTLSSeed)
	_, _ = mac.Write([]byte("endlessnet.file-exchange.tls.v1\x00" + operation))
	seed := mac.Sum(nil)
	defer clear(seed)
	return ed25519.NewKeyFromSeed(seed), nil
}
