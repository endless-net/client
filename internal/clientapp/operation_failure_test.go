//go:build windows || linux

package clientapp

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
)

type failedListener struct{ net.Listener }

func (failedListener) Accept() (net.Conn, error) {
	return nil, fmt.Errorf("private-fixture: %w", fs.ErrPermission)
}
func (failedListener) Addr() net.Addr { return &net.TCPAddr{} }
func (failedListener) Close() error   { return nil }

func TestUnexpectedIPCServeFailureIsLogged(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	var ipc *IPC
	var err error
	ipc, err = newIPC(&hooks{}, signals, grpc.NewServer(), func() (net.Listener, error) { return failedListener{}, nil }, func(ctx context.Context) error {
		select {
		case <-ipc.served:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err = ipc.start(budget(t)); !errors.Is(err, ErrIPC) {
		t.Fatal(err)
	}
	assertOperationFailure(t, logs.Bytes(), "ipc.serve", "permission_denied")
}

func TestIPCListenFailureIsLogged(t *testing.T) {
	signals, _, logs, _ := requestSignals(t)
	ipc, err := newIPC(&hooks{}, signals, grpc.NewServer(), func() (net.Listener, error) { return nil, fmt.Errorf("private-fixture: %w", fs.ErrPermission) }, nil, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := ipc.start(budget(t)); !errors.Is(err, ErrIPC) {
		t.Fatal(err)
	}
	assertOperationFailure(t, logs.Bytes(), "ipc.listen", "permission_denied")
}
