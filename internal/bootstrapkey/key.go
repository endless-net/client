// Package bootstrapkey validates an explicit release-owned public trust input.
// It depends only on the standard library, including for public API-only builds.
package bootstrapkey

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"errors"
)

var ErrKey = errors.New("trusted ML-DSA-65 bootstrap public key required")

func Decode(encoded string) (*mldsa.PublicKey, error) {
	if len(encoded) != base64.RawURLEncoding.EncodedLen(mldsa.MLDSA65PublicKeySize) {
		return nil, ErrKey
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != encoded || bytes.Equal(raw, make([]byte, len(raw))) {
		return nil, ErrKey
	}
	key, err := mldsa.NewPublicKey(mldsa.MLDSA65(), raw)
	if err != nil {
		return nil, ErrKey
	}
	return key, nil
}
