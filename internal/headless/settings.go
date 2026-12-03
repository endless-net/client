package headless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/managedsettings"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

type settingsService interface {
	Service
	ListManagedSettings(context.Context, *api.ListManagedSettingsRequest, ...grpc.CallOption) (*api.ListManagedSettingsResponse, error)
	SetPreferences(context.Context, *api.SetPreferencesRequest, ...grpc.CallOption) (*api.SetPreferencesResponse, error)
	ResetPreferences(context.Context, *api.ResetPreferencesRequest, ...grpc.CallOption) (*api.ResetPreferencesResponse, error)
}

// Settings uses the same authenticated local service and revision fence as the UI.
func Settings(ctx context.Context, service settingsService, args []string, out io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	snapshot, err := readStatus(ctx, service)
	if err != nil {
		return publicError(err)
	}
	profile := &api.ProfileRef{ProfileId: snapshot.GetStatus().GetActiveProfileId()}
	if profile.ProfileId == "" {
		return errors.New("нет активного профиля")
	}
	readOnly := len(args) == 0 || len(args) == 1 && args[0] == "--refresh"
	req := &api.ListManagedSettingsRequest{Profile: profile, Refresh: true}
	list, err := service.ListManagedSettings(ctx, req)
	if err != nil {
		return publicError(err)
	}
	if !readOnly {
		if len(args) < 2 || list.GetMetadata().GetInstanceId() == "" {
			return errors.New("для изменения нужны ключ и актуальное состояние Client")
		}
		mut := &api.MutationContext{ExpectedInstanceId: list.Metadata.InstanceId, ExpectedRevision: list.Metadata.Revision}
		key := managedsettings.Key(args[1])
		if !key.Supported(false) {
			return errors.New("неподдерживаемое поле")
		}
		switch {
		case args[0] == "set" && len(args) == 3 && (args[2] == "true" || args[2] == "false"):
			value := args[2] == "true"
			patch := &api.PreferencesPatch{}
			switch key {
			case managedsettings.AllowInbound:
				patch.AllowInbound = &value
			case managedsettings.AcceptDNS:
				patch.AcceptDns = &value
			case managedsettings.AcceptRoutes:
				patch.AcceptRoutes = &value
			}
			_, err = service.SetPreferences(ctx, &api.SetPreferencesRequest{Mutation: mut, Profile: profile, Patch: patch})
		case args[0] == "reset" && len(args) == 2:
			keys := map[managedsettings.Key]api.PreferenceKey{
				managedsettings.AllowInbound: api.PreferenceKey_PREFERENCE_KEY_ALLOW_INBOUND,
				managedsettings.AcceptDNS:    api.PreferenceKey_PREFERENCE_KEY_ACCEPT_DNS,
				managedsettings.AcceptRoutes: api.PreferenceKey_PREFERENCE_KEY_ACCEPT_ROUTES,
			}
			_, err = service.ResetPreferences(ctx, &api.ResetPreferencesRequest{Mutation: mut, Profile: profile, Keys: []api.PreferenceKey{keys[key]}})
		default:
			return errors.New("используйте settings [--refresh | set КЛЮЧ true/false | reset КЛЮЧ]")
		}
		if err != nil {
			for _, detail := range status.Convert(err).Details() {
				if failure, ok := detail.(*api.Failure); ok && failure.Code == api.ErrorCode_ERROR_CODE_POLICY_BLOCKED {
					if failure.ActionOwner == api.ActionOwner_ACTION_OWNER_ACCESS_ADMINISTRATOR {
						return errors.New("поле заблокировано политикой Account; изменяет администратор доступа")
					}
					return errors.New("поле заблокировано политикой устройства; изменяет администратор устройства")
				}
			}
			return publicError(err)
		}
		list, err = service.ListManagedSettings(ctx, req)
		if err != nil {
			return publicError(err)
		}
	}
	if list == nil || list.Observation == nil {
		return errors.New("применение политики на устройстве не подтверждено")
	}
	body, err := (protojson.MarshalOptions{UseProtoNames: true, Indent: "  "}).Marshal(list)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(body))
	return err
}
