package control

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/endless-net/client/internal/testwire"
	signing "github.com/endless-net/signing/api/contract"
	"github.com/endless-net/signing/api/v1/signingapiconnect"
)

func TestReleaseBootstrapRootBindsCanonicalOriginToExplicitPublicRoot(t *testing.T) {
	const origin = "https://api.endlessnet.ru"
	public := testwire.MLDSAKey(bytes.Repeat([]byte{9}, 32)).PublicKey().Bytes()
	digest := sha256.Sum256(public)
	id := signing.KeyIDPrefix + base64.RawURLEncoding.EncodeToString(digest[:])
	roots := bootstrapRoots(base64.RawURLEncoding.EncodeToString(public))
	root, ok := roots[origin]
	if !ok || len(roots) != 1 || root.KeyID != id || !bytes.Equal(root.PublicKey, public) {
		t.Fatal("canonical API origin lost its independent release root")
	}
	digest = sha256.Sum256(root.PublicKey)
	if signing.KeyIDPrefix+base64.RawURLEncoding.EncodeToString(digest[:]) != root.KeyID {
		t.Fatal("embedded root ID differs from its public material")
	}
	for _, alias := range []string{id, "https://endlessnet.ru", "http://api.endlessnet.ru", origin + "/", "https://API.endlessnet.ru", origin + ":443", origin + ".attacker.invalid"} {
		if _, exists := roots[alias]; exists {
			t.Fatal("catalog accepted a noncanonical or foreign origin")
		}
	}
}

func TestReleaseRootLookupReachesHTTPSButNeverAcceptsForeignSignature(t *testing.T) {
	const origin = "https://api.endlessnet.ru"
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	// Synthetic signing material stays in the test; it is never inserted into
	// the production root catalog or allowed to advance a checkpoint.
	raw, _ := signedFixture(t, origin, now, 1)
	store, _ := bootstrapStore(t)
	before, err := store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	source, err := NewVerifiedBootstrap(&http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPost || r.URL.String() != origin+signingapiconnect.BootstrapServiceGetBootstrapProcedure || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("bootstrap request lost its origin/credential boundary")
		}
		return bootstrapReply(r, raw), nil
	})}, 1<<20, func() time.Time { return now }, bootstrapRoots(base64.RawURLEncoding.EncodeToString(testwire.MLDSAKey(bytes.Repeat([]byte{9}, 32)).PublicKey().Bytes())), store)
	if err != nil {
		t.Fatal(err)
	}
	got, err := source.Fetch(t.Context(), origin)
	if calls != 1 || !errors.Is(err, ErrBootstrap) || got.VerifiedAt(now) {
		t.Fatal("origin root missing or foreign signer accepted", calls, err)
	}
	after, err := store.Load(t.Context())
	if err != nil || after.Revision != before.Revision || len(after.BootstrapCheckpoints) != 0 {
		t.Fatal("foreign signer changed protected checkpoint", err)
	}
	if _, err = source.Fetch(t.Context(), origin+".attacker.invalid"); !errors.Is(err, ErrBootstrap) || calls != 1 {
		t.Fatal("unknown origin reached HTTP")
	}
}

func TestMissingReleaseRootNeverRestoresClassicalCatalog(t *testing.T) {
	if len(EmbeddedBootstrapRoots()) != 0 || len(bootstrapRoots("NUyS36ISrNjTAzf3g+gdJirn4clrb9S/M9qKe+zM7Hs=")) != 0 {
		t.Fatal("missing new root restored a classical anchor")
	}
}

func TestReleaseRootVerifiesBootstrapWithProvidedMLDSAKey(t *testing.T) {
	const origin = "https://api.endlessnet.ru"
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	raw, root := signedFixture(t, origin, now, 1)
	store, _ := bootstrapStore(t)
	source, err := NewVerifiedBootstrap(&http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		return bootstrapReply(r, raw), nil
	})}, 1<<20, func() time.Time { return now }, bootstrapRoots(base64.RawURLEncoding.EncodeToString(root.PublicKey)), store)
	if err != nil {
		t.Fatal(err)
	}
	got, err := source.Fetch(t.Context(), origin)
	if err != nil || !got.VerifiedAt(now) {
		t.Fatal("provided ML-DSA root did not verify bootstrap", err)
	}
}
