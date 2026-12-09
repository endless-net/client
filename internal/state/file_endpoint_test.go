package state

import (
	"bytes"
	"crypto/mldsa"
	"testing"
)

func TestFileEndpointMLDSA65SeedSurvivesRestartAndSeparatesOperations(t *testing.T) {
	p := Profile{FileTLSSeed: bytes.Repeat([]byte{73}, 32)}
	const first = "2b60c9a7-b3ce-47b6-a2dd-349f6e1d91e9"
	const second = "0f789cd2-6af2-45cf-b2f6-398152ccba9f"
	seed, err := p.FileEndpointKey(first)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(seed)
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		t.Fatal(err)
	}
	restarted := Profile{FileTLSSeed: bytes.Clone(p.FileTLSSeed)}
	again, err := restarted.FileEndpointKey(first)
	if err != nil || !bytes.Equal(seed, again) {
		t.Fatal("restart changed operation identity", err)
	}
	clear(again)
	other, err := p.FileEndpointKey(second)
	if err != nil || bytes.Equal(seed, other) {
		t.Fatal("operations share a key", err)
	}
	defer clear(other)
	if len(key.PublicKey().Bytes()) != mldsa.MLDSA65PublicKeySize || !bytes.Equal(p.FileTLSSeed, bytes.Repeat([]byte{73}, 32)) {
		t.Fatal("derivation changed protected root seed")
	}
	seed[0] ^= 1
	after, err := p.FileEndpointKey(first)
	if err != nil || bytes.Equal(seed, after) {
		t.Fatal("returned seed aliases protected state", err)
	}
	clear(after)
	if _, err := p.FileEndpointKey("bad-operation"); err == nil {
		t.Fatal("unbound operation accepted")
	}
}
