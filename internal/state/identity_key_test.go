package state

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"errors"
	"testing"
)

func TestIdentitySigningKeyUsesOnlyMLDSA65Seed(t *testing.T) {
	original, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	key, err := (Keys{IdentityPrivate: original.Bytes()}).IdentitySigningKey()
	if err != nil || !key.Equal(original) {
		t.Fatal("identity seed did not retain key", err)
	}
	message := []byte("client identity ownership fixture")
	signature, err := key.Sign(nil, message, nil)
	if err != nil || len(signature) != mldsa.MLDSA65SignatureSize || mldsa.Verify(original.PublicKey(), message, signature, nil) != nil {
		t.Fatal("identity signature does not verify", err)
	}
	for _, raw := range [][]byte{nil, original.Bytes()[:31], append(original.Bytes(), 0), ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))} {
		if got, err := (Keys{IdentityPrivate: raw}).IdentitySigningKey(); got != nil || !errors.Is(err, ErrCorrupt) {
			t.Fatal("non-current identity format admitted")
		}
	}
}
