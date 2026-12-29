package diagnostics

import (
	"bytes"
	"context"
	"log"
)

// HTTPErrorLog classifies net/http diagnostics at the boundary. The original
// line may contain peer addresses, request data, or a panic stack.
func HTTPErrorLog(ctx context.Context, operation string) *log.Logger {
	return log.New(httpErrorWriter{DetachedContext(ctx), operation}, "", 0)
}

type httpErrorWriter struct {
	ctx       context.Context
	operation string
}

func (w httpErrorWriter) Write(line []byte) (int, error) {
	code := Code("http_server")
	switch {
	case bytes.HasPrefix(line, []byte("http: TLS handshake error")):
		code = "tls_handshake"
	case bytes.HasPrefix(line, []byte("http: panic serving")):
		code = "http_handler_panic"
	}
	Report(w.ctx, w.operation, code)
	return len(line), nil
}
