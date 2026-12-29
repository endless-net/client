package diagnostics

import (
	"log/slog"
	"runtime"
)

// WithBuild identifies the running binary independently of the API revision.
func WithBuild(logger *slog.Logger, version, commit string) *slog.Logger {
	return logger.With(slog.Group("resource",
		slog.String("service.name", "client"),
		slog.String("service.version", version),
		slog.String("vcs.ref.head.revision", commit),
		slog.String("os.type", runtime.GOOS),
		slog.String("host.arch", runtime.GOARCH),
	))
}
