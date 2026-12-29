package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"runtime"
	"time"

	"github.com/endless-net/client/internal/diagnostics"
)

// Packaging verifies these opaque pins against the resolved immutable SDK.
const clientAPIRevision = "b651bddc6c6f3b6e30e59e91446d3b550925cc06"
const clientContractSHA256 = "9bb77d9a404c339180f5a76988d3e6dad40df0ffdb8063adfcc4279efe94cf66"

// Set only by the owner build helper from the selected clean commit/tag.
var version, commit, buildDate string
var defaultMode string
var versionPattern = regexp.MustCompile(`^(v0\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)|[0-9a-f]{12})$`)
var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func commandLogger(output io.Writer) *slog.Logger {
	v, revision := version, commit
	if !versionPattern.MatchString(v) {
		v = "unknown"
	}
	if !commitPattern.MatchString(revision) {
		revision = "unknown"
	}
	return diagnostics.WithBuild(slog.New(slog.NewJSONHandler(output, nil)), v, revision).With("service", "client", "component", "app", "client_api_revision", clientAPIRevision)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "print-contract" {
		_, _ = fmt.Fprintln(os.Stdout, clientContractSHA256)
		return
	}
	mode := defaultMode
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	logger := commandLogger(commandOutput(mode))
	assistance := runtime.GOOS == "windows" && (mode == "assist-view" || mode == "assist-control")
	if len(os.Args) > 2 || (len(os.Args) == 2 && !assistance && mode != "init-state" && mode != "installed-init" && mode != "installed-run" && mode != "validate-config" && (runtime.GOOS != "linux" || mode != "publication-proxy")) {
		logger.Error("client command rejected")
		os.Exit(1)
	}
	date, dateErr := time.Parse(time.RFC3339, buildDate)
	digest, digestErr := hex.DecodeString(clientContractSHA256)
	if !versionPattern.MatchString(version) || !commitPattern.MatchString(commit) || dateErr != nil || date.IsZero() || digestErr != nil || len(digest) != 32 {
		logger.Error("client build identity rejected")
		os.Exit(1)
	}
	if !runPlatform(logger, mode, [32]byte(digest)) {
		os.Exit(1)
	}
}
