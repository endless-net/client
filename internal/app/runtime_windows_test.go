//go:build windows

package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/endless-net/signing/api/v1/signingapiconnect"

	"errors"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/bootstrapkey"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/testwire"
	signing "github.com/endless-net/signing/api/contract"
)

func runtimeMetadata(t *testing.T) (*clientv0.BuildIdentity, [32]byte) {
	t.Helper()
	// Published Client API v0.27.0 descriptor, independently checked against the module.
	raw, err := hex.DecodeString("9bb77d9a404c339180f5a76988d3e6dad40df0ffdb8063adfcc4279efe94cf66")
	if err != nil {
		t.Fatal(err)
	}
	var digest [32]byte
	copy(digest[:], raw)
	return &clientv0.BuildIdentity{Version: "fixture", Commit: "fixture", Platform: clientv0.Platform_PLATFORM_WINDOWS, Architecture: runtime.GOARCH}, digest
}

func TestWindowsAssemblyDoesNotAcquireStateOrPipeDuringConstruction(t *testing.T) {
	e := configEnvironment()
	directory := filepath.Join(t.TempDir(), "not-created")
	e["ENDLESSNET_CLIENT_STATE_DIRECTORY"] = directory
	instancePath := filepath.Join(filepath.Dir(directory), "runtime-instance")
	e["ENDLESSNET_CLIENT_RUNTIME_INSTANCE_FILE"] = instancePath
	c, err := ParseWindows(e)
	if err != nil {
		t.Fatal(err)
	}
	build, digest := runtimeMetadata(t)
	var logs bytes.Buffer
	key := testwire.MLDSAKey(bytes.Repeat([]byte{9}, 32)).PublicKey().Bytes()
	hash := sha256.Sum256(key)
	roots := map[string]signing.BootstrapRoot{"https://api.endlessnet.ru": {KeyID: signing.KeyIDPrefix + base64.RawURLEncoding.EncodeToString(hash[:]), PublicKey: key}}
	r, err := newWindows(c, build, digest, &logs, roots)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(instancePath); !os.IsNotExist(err) {
		t.Fatal("constructor published an instance before service startup")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := r.telemetry.stop(ctx); err != nil {
			t.Error(err)
		}
	})
	if r.state.gate.backend != nil || r.ipc.listener != nil || r.workers.Healthy() || logs.Len() != 0 {
		t.Fatal("constructor started resource or logging")
	}
	if r.connection == nil || r.connection.factory == nil || r.connection.config.RuntimeID != r.pipe.InstanceID || r.connection.running || r.workers.connection == nil || r.controller == nil {
		t.Fatal("connection backend missing or started during construction")
	}
	if r.bootstrap == nil {
		t.Fatal("runtime missing strict bootstrap source")
	}
	if announcement, err := r.bootstrap.Fetch(t.Context(), c.ControlOrigin); !errors.Is(err, control.ErrBootstrap) || announcement.VerifiedAt(time.Now()) {
		t.Fatal("actual NewWindows accepted missing independently embedded root", err)
	}
	// Exercise the injected catalog lookup without a live
	// request, private root key, initialized store or SCM operation. Only this
	// fixture-owned catalog/HTTP transport changes; no production key is supplied.
	observed, ok := r.http.Transport.(*observedHTTP)
	if !ok {
		t.Fatal("runtime missing observed public HTTP transport")
	}
	calls := 0
	observed.base = roundTrip(func(request *http.Request) (*http.Response, error) {
		calls++
		if request.Method != http.MethodPost || request.URL.String() != "https://api.endlessnet.ru"+signingapiconnect.BootstrapServiceGetBootstrapProcedure {
			t.Fatal("production assembly selected another bootstrap origin")
		}
		return nil, errors.New("synthetic bootstrap transport refusal")
	})
	if announcement, err := r.bootstrap.Fetch(t.Context(), "https://api.endlessnet.ru"); !errors.Is(err, control.ErrBootstrap) || announcement.VerifiedAt(time.Now()) || calls != 1 {
		t.Fatal("production assembly failed embedded origin lookup or accepted failed transport", calls, err)
	}
	sample, err := r.connection.config.Clock.Sample()
	if err != nil || sample.Epoch != r.pipe.InstanceID {
		t.Fatal("runtime connection clock has a different authority epoch", err)
	}
	if _, err := os.Stat(directory); !os.IsNotExist(err) {
		t.Fatal("constructor created or opened state", err)
	}
	if r.PipeConfig().InstanceID == c.InstallationID || !validConfigID(r.PipeConfig().InstanceID) || r.PipeConfig().ContractDigest != digest {
		t.Fatal("process instance/contract identity invalid")
	}
	if _, err := NewWindows(c, nil, digest, &logs); err != ErrConfig {
		t.Fatal("missing build identity accepted")
	}
	if _, err := NewWindows(c, build, [32]byte{}, &logs); err != ErrConfig {
		t.Fatal("missing contract digest accepted")
	}
	c.AllowedSIDs[0] = "forged"
	if r.config.AllowedSIDs[0] == "forged" {
		t.Fatal("caller mutated IPC admission")
	}

}

func TestWindowsRuntimeRequiresIndependentReleaseRoot(t *testing.T) {
	c, err := ParseWindows(configEnvironment())
	if err != nil {
		t.Fatal(err)
	}
	build, digest := runtimeMetadata(t)
	if _, err := NewWindows(c, build, digest, new(bytes.Buffer)); !errors.Is(err, bootstrapkey.ErrKey) {
		t.Fatal("runtime accepted missing release root", err)
	}
}
