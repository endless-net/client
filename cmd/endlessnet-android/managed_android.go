package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/androidvpn"
	"github.com/endless-net/client/internal/localapi"
	ms "github.com/endless-net/client/internal/managedsettings"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// The Android owner replaces this app-private file atomically after reading
// RestrictionsManager in its own user. Flutter submits only Client API calls.
func androidPolicyBackend(dir string, gate *androidvpn.InboundPolicy) *localapi.ManagedBackend {
	if _, err := ms.ReadAndroidApp(dir); runtime.GOARCH != "arm64" || errors.Is(err, ms.ErrUnsupportedProfile) {
		return nil
	}
	return &localapi.ManagedBackend{Scope: api.DevicePolicyScope_DEVICE_POLICY_SCOPE_ANDROID_WORK_PROFILE,
		Read: func(context.Context) (*ms.Assignment, error) {
			a, err := ms.ReadAndroidApp(dir)
			if errors.Is(err, ms.ErrUnsupportedProfile) {
				return nil, ms.ErrUnsupported
			}
			return a, err
		}, WithSession: gate.WithSession}
}

type settingsCall struct {
	ID     int64
	Method string
	Data   []byte
}

func serveSettings(ctx context.Context, c *localapi.Controller, managed bool) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 32<<10)
	for scanner.Scan() {
		var req settingsCall
		if json.Unmarshal(scanner.Bytes(), &req) != nil || req.ID < 0 || len(req.Data) > 8192 {
			continue
		}
		if req.Method == "notify" {
			if managed {
				_ = c.RefreshMachine(ctx)
			}
			continue
		}
		result, err := androidSettingRPC(ctx, c, req)
		if err != nil {
			code := "unconfirmed"
			for _, detail := range status.Convert(err).Details() {
				if f, ok := detail.(*api.Failure); ok && f.Code == api.ErrorCode_ERROR_CODE_POLICY_BLOCKED {
					code = "locked"
				}
			}
			fmt.Printf("SETTINGS_ERROR %d %s\n", req.ID, code)
			continue
		}
		data, err := proto.Marshal(result)
		if err != nil {
			fmt.Printf("SETTINGS_ERROR %d unconfirmed\n", req.ID)
			continue
		}
		fmt.Printf("SETTINGS_RESULT %d %s\n", req.ID, base64.StdEncoding.EncodeToString(data))
	}
}

func androidSettingRPC(ctx context.Context, c *localapi.Controller, call settingsCall) (proto.Message, error) {
	switch call.Method {
	case "getFile":
		var req api.GetFileTransferRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.GetFileTransfer(ctx, &req)
	case "listFileTransfers":
		var req api.ListFileTransfersRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.ListFileTransfers(ctx, &req)
	case "sendFile":
		var req api.StartFileTransferRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.StartFileTransfer(ctx, &req)
	case "acceptFile":
		var req api.AcceptFileTransferRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.AcceptFileTransfer(ctx, &req)
	case "cancelFile":
		var req api.CancelFileTransferRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.CancelFileTransfer(ctx, &req)
	case "operateOnFile":
		var req api.StartSharedFileOperationRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.StartSharedFileOperation(ctx, &req)
	case "sharedFileResult":
		var req api.GetSharedFileResultRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.GetSharedFileResult(ctx, &req)
	case "browseFolder":
		var req api.ListSharedFolderEntriesRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.ListSharedFolderEntries(ctx, &req)
	case "listFolders":
		var req api.ListSharedFolderGrantsRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.ListSharedFolderGrants(ctx, &req)
	case "setFolder":
		var req api.SetSharedFolderGrantRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.SetSharedFolderGrant(ctx, &req)
	case "revokeFolder":
		var req api.RevokeSharedFolderGrantRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.RevokeSharedFolderGrant(ctx, &req)
	case "status":
		var req api.GetStatusRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.GetStatus(ctx, &req)
	case "peers":
		var req api.ListPeersRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.ListPeers(ctx, &req)
	case "list":
		var req api.ListManagedSettingsRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.ListManagedSettings(ctx, &req)
	case "set":
		var req api.SetPreferencesRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.SetPreferences(ctx, &req)
	case "reset":
		var req api.ResetPreferencesRequest
		if err := proto.Unmarshal(call.Data, &req); err != nil {
			return nil, err
		}
		return c.ResetPreferences(ctx, &req)
	default:
		return nil, ms.ErrUnsupported
	}
}
