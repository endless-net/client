package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const clientSDK = "github.com/endless-net/client/api"
const clientSDKVersion = "v0.22.0"

var digestPattern = regexp.MustCompile("^[0-9a-f]{64}$")

type modulePin struct{ Path, Version string }
type moduleMetadata struct {
	Require []modulePin
	Replace []struct{ Old, New modulePin }
}

func (r runner) metadata(ctx context.Context, where string) (moduleMetadata, error) {
	var result moduleMetadata
	err := r.goJSON(ctx, where, &result, "mod", "edit", "-json")
	return result, err
}

func (r runner) goJSON(ctx context.Context, where string, result any, args ...string) error {
	data, err := r.run(ctx, where, goEnvironment(), append([]string{"go"}, args...)...)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, result)
}

func extractConstant(file, key string, length int) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	pattern := regexp.MustCompile(fmt.Sprintf("const %s = \"([0-9a-f]{%d})\"", key, length))
	matches := pattern.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 1 {
		return "", fmt.Errorf("ambiguous contract constant %s", key)
	}
	return matches[0][1], nil
}

func (r runner) verifyClientContract(ctx context.Context) error {
	main := filepath.Join(r.root, "cmd/client/main.go")
	revision, err := extractConstant(main, "clientAPIRevision", 40)
	if err != nil {
		return err
	}
	digest, err := extractConstant(main, "clientContractSHA256", 64)
	if err != nil {
		return err
	}
	console, err := extractConstant(filepath.Join(r.root, "cmd/endlessnet/main.go"), "contractSHA256", 64)
	if err != nil {
		return err
	}
	if console != digest {
		return errors.New("console contract differs from Client service")
	}
	var module struct {
		Version, Dir string
		Replace      *modulePin
	}
	if err := r.goJSON(ctx, r.root, &module, "list", "-m", "-json", clientSDK); err != nil {
		return err
	}
	if module.Replace != nil || module.Version != clientSDKVersion || module.Dir == "" {
		return errors.New("the Client SDK pin differs from compiled identity")
	}
	var download downloadInfo
	if err := r.goJSON(ctx, r.root, &download, "mod", "download", "-json", clientSDK+"@"+clientSDKVersion); err != nil {
		return err
	}
	if download.Path != clientSDK || download.Version != clientSDKVersion {
		return errors.New("the Client SDK download identity differs")
	}
	origin, err := download.verifiedOrigin()
	if err != nil {
		return err
	}
	if origin["Hash"] != revision {
		return errors.New("the Client SDK origin differs from compiled identity")
	}
	moduleDir, err := filepath.EvalSymlinks(module.Dir)
	if err != nil {
		return err
	}
	downloadDir, err := filepath.EvalSymlinks(download.Dir)
	if err != nil {
		return err
	}
	if moduleDir != downloadDir {
		return errors.New("the Client SDK resolved directory differs")
	}
	actual, err := fileDigest(filepath.Join(moduleDir, "client.binpb"))
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", actual) != digest {
		return errors.New("compiled Client contract digest differs from published descriptor")
	}
	return nil
}

type downloadInfo struct {
	Path, Version, Dir, Info, Zip, Sum, GoModSum string
	Origin                                       json.RawMessage
}

func (d downloadInfo) verifiedOrigin() (map[string]string, error) {
	var info struct {
		Version string
		Origin  map[string]string
	}
	data, err := os.ReadFile(d.Info)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}
	var origin map[string]string
	if d.Origin != nil {
		if err := json.Unmarshal(d.Origin, &origin); err != nil {
			return nil, err
		}
	}
	if info.Version != d.Version || len(info.Origin) == 0 ||
		(d.Origin != nil && !maps.Equal(origin, info.Origin)) {
		return nil, errors.New("published module origin differs")
	}
	return info.Origin, nil
}

const tunnelModule = "github.com/endless-net/tunnel-go"

var tunnelVersion = regexp.MustCompile(`^v0\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func (r runner) tunnelSource(ctx context.Context, metadata moduleMetadata) (downloadInfo, error) {
	var source downloadInfo
	for _, required := range metadata.Require {
		if required.Path != tunnelModule {
			continue
		}
		if !tunnelVersion.MatchString(required.Version) {
			return source, errors.New("tunnel-go requires a released v0 version")
		}
		if err := r.goJSON(ctx, r.root, &source, "mod", "download", "-json", tunnelModule+"@"+required.Version); err != nil {
			return source, err
		}
		origin, err := source.verifiedOrigin()
		if err != nil || source.Path != tunnelModule || source.Version != required.Version || source.Dir == "" || source.Sum == "" || source.GoModSum == "" ||
			origin["VCS"] != "git" || origin["URL"] != "https://github.com/endless-net/tunnel-go" || !commitSHA.MatchString(origin["Hash"]) || origin["Ref"] != "refs/tags/"+required.Version {
			return source, errors.New("tunnel-go module provenance differs from the release pin")
		}
		return source, nil
	}
	return source, errors.New("tunnel-go module pin is missing")
}

func (r runner) cryptoNotices(ctx context.Context) ([]archiveEntry, error) {
	metadata, err := r.metadata(ctx, r.root)
	if err != nil {
		return nil, err
	}
	source, err := r.tunnelSource(ctx, metadata)
	if err != nil {
		return nil, err
	}
	licenses := []struct{ file, archive string }{
		{"LICENSE", "tunnel-go-LICENSE.txt"},
		{"wireguard/LICENSE", "wireguard-LICENSE.txt"},
		{"amneziawg/LICENSE", "amneziawg-LICENSE.txt"},
	}
	entries := make([]archiveEntry, 0, len(licenses)+1)
	for _, license := range licenses {
		file, err := os.ReadFile(filepath.Join(source.Dir, license.file))
		if err != nil {
			return nil, err
		}
		entries = append(entries, archiveEntry{name: "licenses/" + license.archive, content: file, mode: 0o644})
	}
	origin, err := source.verifiedOrigin()
	if err != nil {
		return nil, err
	}
	provenance := []map[string]any{{"path": source.Path, "version": source.Version, "sum": source.Sum, "origin": origin}}
	data, err := json.Marshal(provenance)
	if err != nil {
		return nil, err
	}
	return append(entries, archiveEntry{name: "crypto-sources.json", content: append(data, '\n'), mode: 0o644}), nil
}

func zipContents(file *zip.File) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(reader)
	return data, errors.Join(err, reader.Close())
}

type driverFile struct {
	Entry  string
	Size   int64
	SHA256 string
}
type driverManifest struct {
	Version, URL, SHA256 string
	Size                 int64
	Files                map[string]driverFile
}

type driverSource struct {
	manifest      string
	archivePrefix string
	directory     string
	dll           string
	license       string
	version       *regexp.Regexp
}

var windowsDrivers = []driverSource{
	{
		manifest: "manifest.json", archivePrefix: "https://www.wintun.net/builds/wintun-",
		directory: "wintun", dll: "wintun.dll", license: "WINTUN-LICENSE.txt",
		version: regexp.MustCompile(`^[0-9]+[.][0-9]+[.][0-9]+$`),
	},
	{
		manifest: "wireguard-nt.json", archivePrefix: "https://download.wireguard.com/wireguard-nt/wireguard-nt-",
		directory: "wireguard-nt", dll: "wireguard.dll", license: "WIREGUARD-NT-LICENSE.txt",
		version: regexp.MustCompile(`^[0-9]+[.][0-9]+$`),
	},
}

func windowsDriverEntries(ctx context.Context, root string, t target) ([]archiveEntry, error) {
	if t != (target{OS: "windows", Arch: "amd64"}) {
		return nil, errors.New("the Windows drivers require Windows amd64")
	}
	var files []archiveEntry
	for _, source := range windowsDrivers {
		entries, err := downloadDriverEntries(ctx, root, source)
		if err != nil {
			return nil, err
		}
		files = append(files, entries...)
	}
	return files, nil
}

func downloadDriverEntries(ctx context.Context, root string, source driverSource) ([]archiveEntry, error) {
	var manifest driverManifest
	data, err := os.ReadFile(filepath.Join(root, "internal/wintundriver", source.manifest))
	if err != nil {
		return nil, err
	}
	if err := decodeJSON(data, &manifest); err != nil {
		return nil, err
	}
	if !source.version.MatchString(manifest.Version) || manifest.URL != source.archivePrefix+manifest.Version+".zip" ||
		manifest.Size <= 0 || !digestPattern.MatchString(manifest.SHA256) || len(manifest.Files) != 2 {
		return nil, fmt.Errorf("invalid pinned %s manifest", source.directory)
	}
	expected := map[string]string{source.dll: source.directory + "/bin/amd64/" + source.dll, source.license: source.directory + "/LICENSE.txt"}
	for name, path := range expected {
		file := manifest.Files[name]
		if file.Entry != path || file.Size <= 0 || file.Size > manifest.Size || !digestPattern.MatchString(file.SHA256) {
			return nil, fmt.Errorf("invalid pinned file %s", name)
		}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, manifest.URL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "EndlessNet-Client-Build")
	client := http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	data, err = io.ReadAll(io.LimitReader(response.Body, manifest.Size+1))
	if err = errors.Join(err, response.Body.Close()); err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK || int64(len(data)) != manifest.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != manifest.SHA256 {
		return nil, fmt.Errorf("pinned %s archive mismatch", source.directory)
	}
	return extractDriver(data, manifest)
}

func extractDriver(data []byte, manifest driverManifest) ([]archiveEntry, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	files := make(map[string]*zip.File)
	for _, file := range archive.File {
		if files[file.Name] != nil {
			return nil, errors.New("duplicate driver archive entry")
		}
		files[file.Name] = file
	}
	var entries []archiveEntry
	for name, expected := range manifest.Files {
		file := files[expected.Entry]
		if file == nil || file.FileInfo().IsDir() || file.UncompressedSize64 != uint64(expected.Size) {
			return nil, errors.New("pinned driver entry size differs")
		}
		content, err := zipContents(file)
		if err != nil {
			return nil, err
		}
		if fmt.Sprintf("%x", sha256.Sum256(content)) != expected.SHA256 {
			return nil, errors.New("pinned driver entry checksum differs")
		}
		entries = append(entries, archiveEntry{name: name, content: content, mode: 0o644})
	}
	return entries, nil
}
