package bootstrapkey

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"errors"
	"testing"
)

func TestReleaseKeyRequiresCanonicalMLDSA65PublicMaterial(t *testing.T) {
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	raw := key.PublicKey().Bytes()
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	decoded, err := Decode(encoded)
	if err != nil || !bytes.Equal(decoded.Bytes(), raw) {
		t.Fatal("valid release root rejected", err)
	}
	for _, bad := range []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, len(raw))),
		base64.RawURLEncoding.EncodeToString(raw[:32]), base64.URLEncoding.EncodeToString(raw),
		encoded + "\n", encoded[:len(encoded)-1], encoded + "A"} {
		if _, err := Decode(bad); !errors.Is(err, ErrKey) {
			t.Fatal("invalid or classical root accepted")
		}
	}
}
