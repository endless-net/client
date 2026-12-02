package main

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"runtime"
	"time"
)

// Packaging verifies these opaque pins against the resolved immutable SDK.
const clientAPIRevision = "0b23c05d6bd30a780efde847cd67547d9e509a7a"
const clientContractSHA256 = "060ca2f68a97da0b370fc9c69b277a880bedd740f6cc322a9b6b237f1224d9db"

// Set only by the owner build helper from the selected clean commit/tag.
var version, commit, buildDate string
var defaultMode string

func main() {
	if len(os.Args) == 2 && os.Args[1] == "print-contract" {
		_, _ = fmt.Fprintln(os.Stdout, clientContractSHA256)
		return
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("service", "client", "component", "app", "client_api_revision", clientAPIRevision)
	mode := defaultMode
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	if len(os.Args) > 2 || (len(os.Args) == 2 && mode != "init-state" && mode != "installed-init" && mode != "installed-run" && mode != "validate-config" && (runtime.GOOS != "linux" || mode != "publication-proxy")) {
		logger.Error("client command rejected")
		os.Exit(1)
	}
	date, dateErr := time.Parse(time.RFC3339, buildDate)
	digest, digestErr := hex.DecodeString(clientContractSHA256)
	if !regexp.MustCompile(`^(v0\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)|[0-9a-f]{12})$`).MatchString(version) || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(commit) || dateErr != nil || date.IsZero() || digestErr != nil || len(digest) != 32 {
		logger.Error("client build identity rejected")
		os.Exit(1)
	}
	if !runPlatform(logger, mode, [32]byte(digest)) {
		os.Exit(1)
	}
}
