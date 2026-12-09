package state

import (
	"crypto/mldsa"
	"encoding/base64"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

// IdentitySigningKey decodes only the current ML-DSA-65 seed format. Legacy
// identity bytes are migration input, never a signing key in the new protocol.
func (k Keys) IdentitySigningKey() (*mldsa.PrivateKey, error) {
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), k.IdentityPrivate)
	if err != nil {
		return nil, ErrCorrupt
	}
	return key, nil
}

// IdentityPublicKey uses the producer-owned identity encoding, never a seed suffix.
func (k Keys) IdentityPublicKey() (string, error) {
	key, err := k.IdentitySigningKey()
	if err != nil {
		return "", err
	}
	return coordinator.IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}
