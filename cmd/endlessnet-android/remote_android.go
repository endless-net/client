package main

import (
	"context"
	"net"
	"os"
	"path/filepath"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/net/netutil"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type androidListener struct{ *net.UnixListener }

func (l androidListener) Accept() (net.Conn, error) {
	for {
		c, e := l.AcceptUnix()
		if e != nil {
			return nil, e
		}
		raw, e := c.SyscallConn()
		var cred *unix.Ucred
		if e == nil && raw.Control(func(fd uintptr) { cred, _ = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) }) == nil && cred != nil && int(cred.Uid) == os.Getuid() {
			return c, nil
		}
		_ = c.Close()
	}
}

type androidStream struct{ grpc.ServerStream }

func (s androidStream) Context() context.Context {
	return localipc.AndroidAppContext(s.ServerStream.Context())
}

// Only the app UID can reach this socket. Expose the RDP subset of the
// existing service, including its bidirectional stream and owner checks.
func serveRemote(dir string, store *state.Store, c *localapi.Controller) (func(), error) {
	path := filepath.Join(dir, "rdp.sock")
	if info, e := os.Lstat(path); e == nil && info.Mode()&os.ModeSocket != 0 {
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return nil, e
	}
	server := grpc.NewServer(grpc.MaxConcurrentStreams(8), grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		switch info.FullMethod {
		case api.ClientService_GetRuntimeInfo_FullMethodName, api.ClientService_GetStatus_FullMethodName,
			api.ClientService_GetSession_FullMethodName, api.ClientService_StartSessionLogin_FullMethodName,
			api.ClientService_GetSessionLogin_FullMethodName:
		case api.ClientService_ListRemoteAccessOptions_FullMethodName, api.ClientService_PrepareRemoteAccess_FullMethodName, api.ClientService_SubmitRemoteAccessCode_FullMethodName, api.ClientService_ActivateRemoteAccess_FullMethodName, api.ClientService_GetRemoteAccessState_FullMethodName, api.ClientService_CloseRemoteAccess_FullMethodName:
		default:
			return nil, status.Error(codes.PermissionDenied, "unsupported Android operation")
		}
		ctx = localipc.AndroidAppContext(ctx)
		if err := localipc.Authorize(ctx, info.FullMethod, store.Owner); err != nil {
			return nil, err
		}
		return next(ctx, req)
	}), grpc.StreamInterceptor(func(srv any, s grpc.ServerStream, info *grpc.StreamServerInfo, next grpc.StreamHandler) error {
		if info.FullMethod != api.ClientService_OpenRemoteAccessStream_FullMethodName {
			return status.Error(codes.PermissionDenied, "unsupported Android stream")
		}
		bound := androidStream{s}
		if err := localipc.Authorize(bound.Context(), info.FullMethod, store.Owner); err != nil {
			return err
		}
		return next(srv, bound)
	}))
	api.RegisterClientServiceServer(server, c)
	go func() { _ = server.Serve(netutil.LimitListener(androidListener{l}, 8)) }()
	return server.Stop, nil
}
