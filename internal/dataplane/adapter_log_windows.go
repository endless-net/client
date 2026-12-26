package dataplane

import (
	"context"
	"strings"
	"sync/atomic"

	"github.com/endless-net/client/internal/diagnostics"
)

type adapterCauseKey struct{}
type adapterCause struct {
	source   string
	primary  string
	revision uint64
}

func withAdapterCause(ctx context.Context, source, primary string, revision uint64) context.Context {
	return context.WithValue(ctx, adapterCauseKey{}, adapterCause{source, primary, revision})
}

var adapterWriteSequence atomic.Uint64

// Pair the native call boundaries with NetworkProfile events by GUID and time.
// Only fixed labels, counts and flags belong here, never addresses or DNS names.
func beginAdapterWrite(ctx context.Context, guid, stage string, fields ...any) *diagnostics.Steps {
	cause, _ := ctx.Value(adapterCauseKey{}).(adapterCause)
	guid = strings.ToLower(strings.Trim(guid, "{}"))
	attrs := []any{"interface_guid", guid, "write_id", adapterWriteSequence.Add(1)}
	if cause.source != "" {
		attrs = append(attrs, "source", cause.source, "primary_guid", cause.primary, "network_revision", cause.revision)
	}
	return diagnostics.Start(ctx, "windows.adapter", stage, append(attrs, fields...)...)
}

func adapterWrite(ctx context.Context, guid, stage string, write func() error, fields ...any) error {
	step := beginAdapterWrite(ctx, guid, stage, fields...)
	err := write()
	step.End(err)
	return err
}
