package localipc

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
)

// A cancelled call must not decrement the channel's active RPC count twice.
// Keep the next call pending across several idle periods without real I/O.
func TestCancelledStreamDoesNotIdlePendingIPC(t *testing.T) {
	const idle = 100 * time.Millisecond
	dialing := make(chan struct{}, 1)
	cc, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithIdleTimeout(idle), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		select {
		case dialing <- struct{}{}:
		default:
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cc.Close() }()
	desc := &grpc.StreamDesc{ServerStreams: true}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = cc.NewStream(ctx, desc, "/test/Watch"); err == nil {
		t.Fatal("cancelled stream opened")
	}
	pending, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	done := make(chan error, 1)
	go func() { _, err := cc.NewStream(pending, desc, "/test/Watch", grpc.WaitForReady(true)); done <- err }()
	select {
	case <-dialing:
	case <-pending.Done():
		t.Fatal("dial never started")
	}
	select {
	case err := <-done:
		t.Fatal("stream ended early", err)
	case <-time.After(4 * idle):
		if cc.GetState() == connectivity.Idle {
			t.Fatal("channel went idle with a pending stream")
		}
	}
	stop()
	<-done
}
