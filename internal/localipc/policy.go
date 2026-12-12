// Package localipc implements the authenticated local Client boundary. It does
// not accept caller identities or administrator flags from RPC metadata.
package localipc

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
	"strings"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var ErrPipeAuthentication = errors.New("local pipe authentication failed")
var ErrSocketAccess = errors.New("invalid or inaccessible Client Unix socket")

type Principal struct {
	ConsoleSession uint32
	SID            string
	Administrator  bool
}

// AuthInfo carries the principal checked by the local OS transport.
type AuthInfo struct {
	credentials.CommonAuthInfo
	principal Principal
	transport string
	// Captured only when a local client explicitly opens a file-selection
	// channel. Generic IPC clients use identification-only credentials.
	selectFile     func(func() error) error
	bindCommit     func(func() error) (func() error, func(), error)
	selectedSource func() (*os.File, error)
}

func (a AuthInfo) AuthType() string {
	if a.transport == "" {
		return "windows-named-pipe"
	}
	return a.transport
}

func Caller(ctx context.Context) (Principal, error) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return Principal{}, status.Error(codes.Unauthenticated, "local OS caller required")
	}
	info, ok := p.AuthInfo.(AuthInfo)
	if !ok || info.principal.SID == "" {
		return Principal{}, status.Error(codes.Unauthenticated, "local OS caller required")
	}
	return info.principal, nil
}

// SelectFileAsCaller runs one local filesystem selection under the OS identity
// already authenticated for this RPC. It cannot promote an identification token.
func SelectFileAsCaller(ctx context.Context, owner Principal, selectFile func() error) error {
	p, ok := peer.FromContext(ctx)
	if !ok || selectFile == nil || ctx.Err() != nil {
		return ErrPipeAuthentication
	}
	info, ok := p.AuthInfo.(AuthInfo)
	if !ok || info.principal != owner || owner.SID == "" || info.selectFile == nil {
		return ErrPipeAuthentication
	}
	return info.selectFile(selectFile)
}

// BindDestinationCommit retains only the exact operation supplied by the
// accept handler. Generic pipe connections cannot request impersonation.
func BindDestinationCommit(ctx context.Context, owner Principal, commit func() error) (func() error, func(), error) {
	method, _ := grpc.Method(ctx)
	if method == clientv0.ClientService_StartSharedFileOperation_FullMethodName {
		return bindFileCall(ctx, owner, method, commit)
	}
	return bindFileCall(ctx, owner, clientv0.ClientService_AcceptFileTransfer_FullMethodName, commit)
}

// BindDirectoryAccess retains the provider bound to the root
// explicitly selected over the authenticated file-selection pipe.
func BindDirectoryAccess(ctx context.Context, owner Principal, access func() error) (func() error, func(), error) {
	return bindFileCall(ctx, owner, clientv0.ClientService_SetSharedFolderGrant_FullMethodName, access)
}

func bindFileCall(ctx context.Context, owner Principal, expected string, commit func() error) (func() error, func(), error) {
	method, ok := grpc.Method(ctx)
	p, hasPeer := peer.FromContext(ctx)
	if !ok || method != expected || !hasPeer || commit == nil || ctx.Err() != nil {
		return nil, nil, ErrPipeAuthentication
	}
	info, ok := p.AuthInfo.(AuthInfo)
	if !ok || info.principal != owner || owner.SID == "" || info.bindCommit == nil {
		return nil, nil, ErrPipeAuthentication
	}
	return info.bindCommit(commit)
}

// OwnerReader reads the durable installation owner. Empty means unclaimed,
// not a wildcard. Handlers with an initial-claim annotation must atomically
// claim ownership with the first persisted mutation; this interceptor cannot
// replace that transaction.
type OwnerReader func(context.Context) (string, error)

// Observation surrounds authorization without replacing it. The application
// supplies both interceptors; test fixtures explicitly supply their own sinks.
type Observation struct {
	Unary  grpc.UnaryServerInterceptor
	Stream grpc.StreamServerInterceptor
}

// MethodDescriptor resolves a full gRPC method name against the pinned Client contract.
func MethodDescriptor(method string) protoreflect.MethodDescriptor {
	const prefix = "/client.v0.ClientService/"
	name, ok := strings.CutPrefix(method, prefix)
	if !ok {
		return nil
	}
	service := clientv0.File_client_v0_service_proto.Services().ByName("ClientService")
	return service.Methods().ByName(protoreflect.Name(name))
}

func Authorize(ctx context.Context, method string, readOwner OwnerReader) error {
	caller, err := Caller(ctx)
	if err != nil {
		return err
	}
	descriptor := MethodDescriptor(method)
	if descriptor == nil || !proto.HasExtension(descriptor.Options(), clientv0.E_Access) {
		return status.Error(codes.PermissionDenied, "unknown local operation")
	}
	access := proto.GetExtension(descriptor.Options(), clientv0.E_Access).(clientv0.Access)
	switch access {
	case clientv0.Access_ACCESS_OBSERVER:
		return nil
	case clientv0.Access_ACCESS_ADMINISTRATOR:
		if caller.Administrator {
			return nil
		}
	case clientv0.Access_ACCESS_OWNER:
		if readOwner == nil {
			return status.Error(codes.Unavailable, "owner store unavailable")
		}
		owner, err := readOwner(ctx)
		if err != nil {
			return status.Error(codes.Unavailable, "owner store unavailable")
		}
		if owner == caller.SID {
			return nil
		}
		initial := proto.GetExtension(descriptor.Options(), clientv0.E_AllowsInitialOwnershipClaim).(bool)
		if owner == "" && initial {
			return nil
		}
	}
	return status.Error(codes.PermissionDenied, "local operation not authorized")
}

func Unary(readOwner OwnerReader) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if err := Authorize(ctx, info.FullMethod, readOwner); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

func Stream(readOwner OwnerReader) grpc.StreamServerInterceptor {
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := Authorize(stream.Context(), info.FullMethod, readOwner); err != nil {
			return err
		}
		return handler(srv, stream)
	}
}

// CheckRuntimeInfo uses the already published bootstrap fields. IPC version 0 is
// an intentional version, not an unspecified value. A mismatched pair fails
// before the caller exposes mutation methods or attempts enrollment.
func CheckRuntimeInfo(info *clientv0.RuntimeInfo, instance string, digest [32]byte) error {
	if info == nil || instance == "" || digest == [32]byte{} || info.InstanceId != instance ||
		info.Protocol != "endlessnet-client-ipc" || info.IpcVersion != 0 ||
		info.ContractSha256 != hex.EncodeToString(digest[:]) {
		return status.Error(codes.FailedPrecondition, "local Client contract mismatch")
	}
	return nil
}
