package localipc

import (
	"context"
	"net"
	"os"
	"strconv"
	"syscall"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/google/uuid"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

const DarwinDirectory = "/private/var/run/endlessnet-client"
const DarwinSocket = DarwinDirectory + "/client.sock"
const DarwinInstance = DarwinDirectory + "/instance"

func validDarwinDirectory() bool {
	var st unix.Stat_t
	return unix.Lstat(DarwinDirectory, &st) == nil && st.Mode&unix.S_IFMT == unix.S_IFDIR && st.Uid == 0 && st.Mode&0022 == 0
}

// Local credentials are provided by the kernel on both ends. Only the
// installing UID can make the initial owner claim, even on a shared Mac.
type darwinCredentials struct{ uid uint32 }

func (darwinCredentials) Info() credentials.ProtocolInfo {
	return credentials.ProtocolInfo{SecurityProtocol: "unix-peer-credentials"}
}
func (d darwinCredentials) Clone() credentials.TransportCredentials { return d }
func (darwinCredentials) OverrideServerName(string) error           { return ErrSocketAccess }
func (d darwinCredentials) ClientHandshake(ctx context.Context, _ string, c net.Conn) (net.Conn, credentials.AuthInfo, error) {
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	return darwinPeer(c, 0)
}
func (d darwinCredentials) ServerHandshake(c net.Conn) (net.Conn, credentials.AuthInfo, error) {
	return darwinPeer(c, d.uid)
}
func darwinPeer(c net.Conn, allowed uint32) (net.Conn, credentials.AuthInfo, error) {
	sc, ok := c.(syscall.Conn)
	if !ok || c.LocalAddr().Network() != "unix" {
		return nil, nil, ErrSocketAccess
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return nil, nil, ErrSocketAccess
	}
	var peer *unix.Xucred
	var failure error
	err = raw.Control(func(fd uintptr) { peer, failure = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED) })
	if err != nil || failure != nil || peer == nil || peer.Uid != 0 && peer.Uid != allowed {
		return nil, nil, ErrSocketAccess
	}
	return c, AuthInfo{CommonAuthInfo: credentials.CommonAuthInfo{SecurityLevel: credentials.PrivacyAndIntegrity},
		principal: Principal{SID: "uid:" + strconv.FormatUint(uint64(peer.Uid), 10), Administrator: peer.Uid == 0}, transport: "unix-peer-credentials"}, nil
}
func DarwinServer(uid uint32, owner OwnerReader, svc clientv0.ClientServiceServer, obs Observation, maxBytes int) *grpc.Server {
	srv := grpc.NewServer(grpc.Creds(darwinCredentials{uid}),
		grpc.ChainUnaryInterceptor(obs.Unary, Unary(owner)), grpc.ChainStreamInterceptor(obs.Stream, Stream(owner)),
		grpc.ConnectionTimeout(time.Second), grpc.MaxConcurrentStreams(16), grpc.MaxRecvMsgSize(maxBytes), grpc.MaxSendMsgSize(maxBytes))
	clientv0.RegisterClientServiceServer(srv, svc)
	return srv
}

// Called with the lifetime lock held, so only a previous crashed daemon
// can have left a socket in this root-owned directory.
func ListenDarwin() (net.Listener, error) {
	if os.Geteuid() != 0 || !validDarwinDirectory() {
		return nil, ErrSocketAccess
	}
	if info, err := os.Lstat(DarwinSocket); err == nil {
		if info.Mode()&os.ModeSocket == 0 || os.Remove(DarwinSocket) != nil {
			return nil, ErrSocketAccess
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: DarwinSocket, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err = os.Chmod(DarwinSocket, 0666); err != nil {
		_ = listener.Close()
		return nil, err
	}
	return listener, nil
}

func PublishDarwin(instance string) error {
	if !validDarwinDirectory() {
		return ErrSocketAccess
	}
	f, err := os.CreateTemp(DarwinDirectory, ".instance-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.WriteString(instance)
	closeErr := f.Close()
	if err != nil || closeErr != nil || os.Chmod(f.Name(), 0644) != nil {
		return ErrSocketAccess
	}
	return os.Rename(f.Name(), DarwinInstance)
}

func OpenDarwin(ctx context.Context, digest [32]byte) (*grpc.ClientConn, error) {
	if !validDarwinDirectory() {
		return nil, ErrSocketAccess
	}
	data, err := os.ReadFile(DarwinInstance)
	if err != nil {
		return nil, err
	}
	return ConnectDarwin(ctx, string(data), digest)
}
func ConnectDarwin(ctx context.Context, instance string, digest [32]byte) (*grpc.ClientConn, error) {
	id, err := uuid.Parse(instance)
	if err != nil || id == uuid.Nil || id.String() != instance || !validDarwinDirectory() {
		return nil, ErrSocketAccess
	}
	var dialer net.Dialer
	channel, err := grpc.NewClient("passthrough:///endlessnet-local", grpc.WithTransportCredentials(darwinCredentials{}),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", DarwinSocket)
		}))
	if err != nil {
		return nil, err
	}
	call, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	info, err := clientv0.NewClientServiceClient(channel).GetRuntimeInfo(call, &clientv0.GetRuntimeInfoRequest{})
	if err == nil {
		err = CheckRuntimeInfo(info.GetRuntime(), instance, digest)
	}
	if err != nil {
		_ = channel.Close()
		return nil, err
	}
	return channel, nil
}
