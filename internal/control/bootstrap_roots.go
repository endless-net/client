package control

import (
	"crypto/sha256"
	"encoding/base64"

	"github.com/endless-net/client/internal/bootstrapkey"
	signingcontract "github.com/endless-net/signing/api/contract"
)

// Supplied only by the owner release build from an independently trusted public
// key. No default, server lookup or old-key signature establishes a new root.
var releaseBootstrapPublicKey string

// EmbeddedBootstrapRoots is the release-owned independent public trust catalog.
func EmbeddedBootstrapRoots() map[string]signingcontract.BootstrapRoot {
	return bootstrapRoots(releaseBootstrapPublicKey)
}

func bootstrapRoots(encoded string) map[string]signingcontract.BootstrapRoot {
	key, err := bootstrapkey.Decode(encoded)
	if err != nil {
		return nil
	}
	public := key.Bytes()
	digest := sha256.Sum256(public)
	id := signingcontract.KeyIDPrefix + base64.RawURLEncoding.EncodeToString(digest[:])
	return map[string]signingcontract.BootstrapRoot{"https://api.endlessnet.ru": {KeyID: id, PublicKey: public}}
}
