package clientapp

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"

	"connectrpc.com/connect"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// The generated decoder sees RPC errors and application states that a
// RoundTripper cannot infer from HTTP status or body EOF.
func (t *observedHTTP) RPCInterceptor() connect.Interceptor {
	return &rpcDiagnostics{signals: t.signals}
}

type rpcDiagnostics struct{ signals *Signals }

func (d *rpcDiagnostics) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		ctx, span := d.signals.tracer.Start(ctx, "client.rpc")
		defer span.End()
		response, err := next(ctx, req)
		var msg any
		if err == nil && response != nil {
			msg = response.Any()
		}
		d.record(ctx, req.Spec().Procedure, msg, err)
		return response, err
	}
}

func (d *rpcDiagnostics) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}
func (d *rpcDiagnostics) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		ctx, span := d.signals.tracer.Start(ctx, "client.rpc")
		return &loggedRPCStream{StreamingClientConn: next(ctx, spec), diagnostics: d, ctx: ctx, span: span}
	}
}

type loggedRPCStream struct {
	connect.StreamingClientConn
	diagnostics *rpcDiagnostics
	ctx         context.Context
	span        trace.Span
	end         sync.Once
}

func (s *loggedRPCStream) Receive(msg any) error {
	err := s.StreamingClientConn.Receive(msg)
	s.diagnostics.record(s.ctx, s.Spec().Procedure, msg, err)
	if err != nil {
		s.end.Do(func() { s.span.End() })
	}
	return err
}
func (s *loggedRPCStream) CloseRequest() error {
	err := s.StreamingClientConn.CloseRequest()
	if err != nil {
		s.diagnostics.record(s.ctx, s.Spec().Procedure, nil, err)
		s.end.Do(func() { s.span.End() })
	}
	return err
}

func (s *loggedRPCStream) CloseResponse() error {
	err := s.StreamingClientConn.CloseResponse()
	if err != nil {
		s.diagnostics.record(s.ctx, s.Spec().Procedure, nil, err)
	}
	s.end.Do(func() { s.span.End() })
	return err
}
func (s *loggedRPCStream) Send(msg any) error {
	err := s.StreamingClientConn.Send(msg)
	// Connect uses EOF here to signal that Receive holds the server's answer.
	if err != nil && !errors.Is(err, io.EOF) {
		s.diagnostics.record(s.ctx, s.Spec().Procedure, nil, err)
		s.end.Do(func() { s.span.End() })
	}
	return err
}

func (d *rpcDiagnostics) record(ctx context.Context, procedure string, response any, err error) {
	fields := []any{"procedure", procedure}
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		fields = append(fields, "trace_id", sc.TraceID().String(), "span_id", sc.SpanID().String())
	}
	level := slog.LevelInfo
	switch {
	case errors.Is(err, io.EOF):
		fields = append(fields, "rpc_code", "eof")
	case err != nil:
		level = slog.LevelWarn
		wire := connect.IsWireError(err)
		fields = append(fields, "rpc_code", connect.CodeOf(err).String(), "wire_error", wire)
		var failure *connect.Error
		if wire && errors.As(err, &failure) {
			// Producer-defined public diagnostics. Arbitrary error text can echo credentials.
			switch message := failure.Message(); message {
			case "coordinator connectivity request failed", "coordinator enrollment request failed", "coordinator request failed", "coordinator node request failed",
				"native login admission failed", "native login operation failed", "missing or invalid session credential", "session inactive",
				"dashboard request failed", "billing account operation failed", "billing credential class denied":
				fields = append(fields, "server_message", message)
			default:
				if message != "" {
					fields = append(fields, "server_message_redacted", true)
				}
			}
		}
	default:
		fields = append(fields, "rpc_code", "ok")
		if msg, ok := response.(proto.Message); ok {
			m := msg.ProtoReflect()
			fields = append(fields, "response_type", string(m.Descriptor().FullName()))
			if state := responseState(m); state != "" {
				fields = append(fields, "response_state", state)
			}
			for i := 0; i < m.Descriptor().Oneofs().Len(); i++ {
				oneof := m.Descriptor().Oneofs().Get(i)
				if !oneof.IsSynthetic() {
					if field := m.WhichOneof(oneof); field != nil {
						fields = append(fields, string(oneof.Name()), string(field.Name()))
					}
				}
			}
		}
	}
	d.signals.httpLogger.Log(ctx, level, "client.rpc.response_decoded", fields...)
}

// Only enum names from the local schema may enter the journal.
func responseState(message protoreflect.Message) string {
	fields := message.Descriptor().Fields()
	for _, name := range []protoreflect.Name{"transaction", "operation", "session", "request"} {
		if child := fields.ByName(name); child != nil && !child.IsList() && !child.IsMap() && child.Kind() == protoreflect.MessageKind && message.Has(child) {
			message = message.Get(child).Message()
			break
		}
	}
	field := message.Descriptor().Fields().ByName("state")
	if field == nil || field.Kind() != protoreflect.EnumKind || field.IsList() {
		return ""
	}
	if value := field.Enum().Values().ByNumber(message.Get(field).Enum()); value != nil {
		return string(value.Name())
	}
	return ""
}
