package control

import (
	"crypto/mldsa"
	"testing"
)

// Deterministic unit-only material never enters the release trust catalog.
func fixtureMLDSAKey(t *testing.T, seed []byte) *mldsa.PrivateKey {
	t.Helper()
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
func fixtureMLDSASign(t *testing.T, key *mldsa.PrivateKey, message []byte) []byte {
	t.Helper()
	signature, err := key.Sign(nil, message, nil)
	if err != nil {
		t.Fatal(err)
	}
	return signature
}
