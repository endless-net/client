package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/localipc"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	grpccodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func ipcOperation(method string) string {
	if descriptor := localipc.MethodDescriptor(method); descriptor != nil {
		return string(descriptor.Name())
	}
	return "unsupported"
}

func rpcTraceContext(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	carrier := propagation.MapCarrier{}
	for _, key := range []string{"traceparent", "tracestate"} {
		values := md.Get(key)
		if len(values) == 1 && len(values[0]) <= 512 {
			carrier[key] = values[0]
		}
	}
	// W3C validates the trace syntax. Baggage is deliberately not extracted;
	// neither a trace ID nor metadata is a caller/owner authorization source.
	return (propagation.TraceContext{}).Extract(ctx, carrier)
}

func rpcOutcome(err error) (string, string) {
	code := status.Code(err)
	if errors.Is(err, context.Canceled) {
		code = grpccodes.Canceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		code = grpccodes.DeadlineExceeded
	}
	if code > grpccodes.Unauthenticated {
		code = grpccodes.Unknown
	}
	outcome := "failure"
	switch code {
	case grpccodes.OK:
		outcome = "success"
	case grpccodes.Canceled:
		outcome = "cancelled"
	case grpccodes.DeadlineExceeded:
		outcome = "deadline"
	case grpccodes.PermissionDenied, grpccodes.Unauthenticated:
		outcome = "denied"
	case grpccodes.ResourceExhausted:
		outcome = "limited"
	}
	return code.String(), outcome
}

func (s *Signals) Unary(ctx context.Context, request any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	if !s.valid() || info == nil || next == nil {
		return nil, ErrSignals
	}
	ctx, finish := s.request(rpcTraceContext(ctx), "ipc", ipcOperation(info.FullMethod), trace.SpanKindServer)
	response, err := next(ctx, request)
	code, outcome := rpcOutcome(err)
	finish(code, outcome)
	return response, err
}

type requestStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *requestStream) Context() context.Context { return s.ctx }

func (s *Signals) Stream(server any, stream grpc.ServerStream, info *grpc.StreamServerInfo, next grpc.StreamHandler) error {
	if !s.valid() || stream == nil || info == nil || next == nil {
		return ErrSignals
	}
	ctx, finish := s.request(rpcTraceContext(stream.Context()), "ipc", ipcOperation(info.FullMethod), trace.SpanKindServer)
	err := next(server, &requestStream{ServerStream: stream, ctx: ctx})
	code, outcome := rpcOutcome(err)
	finish(code, outcome)
	return err
}

// Call sites supply fixed transport/catalog values; raw method, URL, status
// messages, request/response bodies, metadata and credentials never enter here.
func (s *Signals) request(ctx context.Context, transport, operation string, kind trace.SpanKind, extra ...any) (context.Context, func(string, string, ...any)) {
	attributes := []attribute.KeyValue{attribute.String("transport", transport), attribute.String("operation", operation)}
	ctx, span := s.tracer.Start(ctx, "client.request", trace.WithSpanKind(kind), trace.WithAttributes(attributes...))
	started := time.Now()
	fields := []any{"transport", transport, "operation", operation}
	fields = append(fields, extra...)
	if sc := span.SpanContext(); sc.IsValid() {
		fields = append(fields, "trace_id", sc.TraceID().String(), "span_id", sc.SpanID().String())
	}
	logger := s.logger
	endpoint := transport == "http" && operation == "update_node_endpoint"
	if endpoint {
		if generation, ok := connectivity.EndpointCallGeneration(ctx); ok {
			fields = append(fields, "endpoint_generation", generation)
		}
	}
	switch transport {
	case "http":
		logger = s.httpLogger
		if deadline, ok := ctx.Deadline(); ok {
			fields = append(fields, "remaining_timeout_ms", max(int64(0), deadline.Sub(started).Milliseconds()))
		}
		event := "client.http.request_started"
		if endpoint {
			event = "client.endpoint.request_started"
		}
		logger.InfoContext(ctx, event, fields...)
	case "ipc":
		ctx = diagnostics.New(logger, operationFailureCode).Context(ctx)
		logger.InfoContext(ctx, "client.ipc.request_started", append(fields, "outcome", "started")...)
	}
	return ctx, func(code, outcome string, details ...any) {
		defer span.End()
		labels := append(attributes, attribute.String("outcome", outcome), attribute.String("code", code))
		span.SetAttributes(attribute.String("outcome", outcome), attribute.String("code", code))
		level := slog.LevelInfo
		if outcome != "success" && outcome != "cancelled" {
			span.SetStatus(codes.Error, "client.request.failed")
			level = slog.LevelWarn
		}
		s.requests.Add(ctx, 1, metric.WithAttributes(labels...))
		s.requestDuration.Record(ctx, time.Since(started).Seconds(), metric.WithAttributes(labels...))
		fields = append(fields, "outcome", outcome, "code", code, "elapsed_ms", time.Since(started).Milliseconds())
		fields = append(fields, details...)
		if transport == "http" {
			if endpoint && outcome == "deadline" {
				fields = append(fields, "detail", "UpdateNodeEndpoint: время ожидания ответа истекло")
			}
		}
		logger.Log(ctx, level, "client.request", fields...)
	}
}
