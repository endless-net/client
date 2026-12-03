package app

import (
	"context"
	"fmt"
	"strings"
	"testing"

	ipc "github.com/endless-net/client/api/client/v0"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestFileRPCDiagnosticsExcludePathNameContentAndCredentials(t *testing.T) {
	s, recorder, logs, reader := requestSignals(t)
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "fixture-private-credential"))
	req := &ipc.StartFileTransferRequest{LocalSource: "/fixture-private-directory/fixture-private-name"}
	_, err := s.Unary(ctx, req, &grpc.UnaryServerInfo{FullMethod: ipc.ClientService_StartFileTransfer_FullMethodName},
		func(context.Context, any) (any, error) {
			return nil, status.Error(codes.PermissionDenied, "fixture-private-content")
		})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatal("file refusal lost")
	}
	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(ctx, &metrics); err != nil {
		t.Fatal(err)
	}
	spans := recorder.Ended()
	if len(spans) != 1 || !strings.Contains(logs.String(), "denied") {
		t.Fatal("file refusal was not observable")
	}
	signals := fmt.Sprint(logs.String(), spans[0].Name(), spans[0].Attributes(), spans[0].Events(), spans[0].Status(), metrics)
	for _, marker := range []string{"fixture-private-directory", "fixture-private-name", "fixture-private-content", "fixture-private-credential"} {
		if strings.Contains(signals, marker) {
			t.Fatal("private file data entered diagnostics")
		}
	}
}
