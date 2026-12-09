package main

import (
	"archive/zip"
	"bytes"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

func TestCryptoOrigin(t *testing.T) {
	origin := map[string]string{"VCS": "git", "Hash": strings.Repeat("a", 40), "Ref": "refs/tags/v0.1.0", "URL": "https://github.com/example/crypto"}
	for _, tc := range []struct {
		name, version string
		reply         json.RawMessage
		valid         bool
	}{
		{"cold", "v0.1.0", nil, true},
		{"null", "v0.1.0", json.RawMessage("null"), false},
		{"wrong version", "v0.2.0", nil, false},
		{"conflicting reply", "v0.1.0", json.RawMessage(`{"VCS":"git","Hash":"wrong"}`), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "module.info")
			data, err := json.Marshal(map[string]any{"Version": tc.version, "Origin": origin})
			if err != nil {
				t.Fatal(err)
			}
			put(t, file, string(data))
			d := downloadInfo{Info: file, Version: "v0.1.0", Origin: tc.reply}
			found, err := d.verifiedOrigin()
			if (err == nil) != tc.valid || tc.valid && !maps.Equal(origin, found) {
				t.Fatalf("%v %v", found, err)
			}
		})
	}
}

func TestWintunArchive(t *testing.T) {
	var buffer bytes.Buffer
	w := zip.NewWriter(&buffer)
	manifest := driverManifest{Files: make(map[string]driverFile)}
	for name, entry := range map[string]string{"wintun.dll": "wintun/bin/amd64/wintun.dll", "WINTUN-LICENSE.txt": "wintun/LICENSE.txt"} {
		file, err := w.Create(entry)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(name)); err != nil {
			t.Fatal(err)
		}
		manifest.Files[name] = driverFile{Entry: entry, Size: int64(len(name)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(name)))}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := extractDriver(buffer.Bytes(), manifest)
	if err != nil || len(entries) != 2 {
		t.Fatalf("extract Wintun: %v %v", entries, err)
	}
	file := manifest.Files["wintun.dll"]
	file.SHA256 = strings.Repeat("0", 64)
	manifest.Files["wintun.dll"] = file
	if _, err := extractDriver(buffer.Bytes(), manifest); err == nil {
		t.Fatal("accepted changed Wintun bytes")
	}
}

func TestClientBuildRequiresExplicitMLDSA65BootstrapRoot(t *testing.T) {
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), bytes.Repeat([]byte{9}, 32))
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	flag, err := clientBootstrapFlag(encoded)
	if err != nil || len(strings.Fields(flag)) != 2 || !strings.HasSuffix(flag, "="+encoded) {
		t.Fatal("explicit public material lost from release build", err)
	}
	for _, bad := range []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), encoded + " -X injected=value"} {
		if _, err := clientBootstrapFlag(bad); err == nil {
			t.Fatal("missing/classical/injected build root accepted")
		}
	}
}
