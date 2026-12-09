package testwire

import "crypto/mldsa"

// MLDSAKey constructs deterministic unit-only material, never release trust.
func MLDSAKey(seed []byte) *mldsa.PrivateKey {
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		panic("invalid unit ML-DSA-65 seed")
	}
	return key
}

func MLDSASignature(key *mldsa.PrivateKey, message []byte) []byte {
	signature, err := key.Sign(nil, message, nil)
	if err != nil {
		panic("unit ML-DSA-65 signing failed")
	}
	return signature
}
