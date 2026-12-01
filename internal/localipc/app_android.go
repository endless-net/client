package localipc

import (
	"context"
	"os"
	"strconv"

	"google.golang.org/grpc/peer"
)

// Bound to the private child process launched by the APK. No network listener.
func AndroidAppContext(ctx context.Context) context.Context {
	return peer.NewContext(ctx, &peer.Peer{AuthInfo: AuthInfo{principal: Principal{SID: "uid:" + strconv.Itoa(os.Getuid())}, transport: "android-app"}})
}
