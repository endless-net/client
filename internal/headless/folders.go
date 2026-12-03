package headless

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	files "github.com/endless-net/client/api/client/files/v1"
	api "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const FolderHelp = "endlessnet folders list owned|received\nendlessnet folders ls -grant ID -revision N [ИМЯ_ПОДПАПКИ ...]\nendlessnet folders get -grant ID -revision N -to ПУТЬ [-id ID] [ПОДПАПКА ...] ФАЙЛ\nendlessnet folders put -grant ID -revision N -from ПУТЬ [-replace] [-id ID] ПУТЬ_В_ПАПКЕ\nendlessnet folders rename -grant ID -revision N [-id ID] ФАЙЛ НОВЫЙ_ПУТЬ\nendlessnet folders delete -grant ID -revision N [-id ID] ФАЙЛ\nendlessnet folders result ID\nendlessnet folders set -user USER -mode read|write [-node NODE] [-path ПАПКА] [-folder ID] [-grant ID] [-revision N] [-until RFC3339] [-command ID]\nendlessnet folders revoke -grant ID -revision N [-command ID]"

type FolderClient interface {
	StartSharedFileOperation(context.Context, *api.StartSharedFileOperationRequest, ...grpc.CallOption) (*api.StartSharedFileOperationResponse, error)
	GetSharedFileResult(context.Context, *api.GetSharedFileResultRequest, ...grpc.CallOption) (*api.GetSharedFileResultResponse, error)
	ListSharedFolderEntries(context.Context, *api.ListSharedFolderEntriesRequest, ...grpc.CallOption) (*api.ListSharedFolderEntriesResponse, error)
	GetStatus(context.Context, *api.GetStatusRequest, ...grpc.CallOption) (*api.GetStatusResponse, error)
	ListSharedFolderGrants(context.Context, *api.ListSharedFolderGrantsRequest, ...grpc.CallOption) (*api.ListSharedFolderGrantsResponse, error)
	SetSharedFolderGrant(context.Context, *api.SetSharedFolderGrantRequest, ...grpc.CallOption) (*api.SetSharedFolderGrantResponse, error)
	RevokeSharedFolderGrant(context.Context, *api.RevokeSharedFolderGrantRequest, ...grpc.CallOption) (*api.RevokeSharedFolderGrantResponse, error)
}

// ParseFolderSet is also used before starting the CLI's local OS selection.
func ParseFolderSet(args []string) (*api.SetSharedFolderGrantRequest, error) {
	usage := errors.New(FolderHelp)
	fs := flag.NewFlagSet("folders set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	r := &api.SetSharedFolderGrantRequest{Recipient: new(api.FileRecipient)}
	fs.StringVar(&r.Recipient.UserId, "user", "", "")
	fs.StringVar(&r.Recipient.NodeId, "node", "", "")
	fs.StringVar(&r.FolderId, "folder", "", "")
	fs.StringVar(&r.GrantId, "grant", "", "")
	fs.StringVar(&r.CommandId, "command", "", "")
	fs.StringVar(&r.LocalFolder, "path", "", "")
	fs.Uint64Var(&r.ExpectedRevision, "revision", 0, "")
	mode := fs.String("mode", "", "")
	until := fs.String("until", "", "")
	if fs.Parse(args) != nil || fs.NArg() != 0 || r.Recipient.UserId == "" {
		return nil, usage
	}
	switch *mode {
	case "read":
		r.Mode = api.FolderAccessMode_FOLDER_ACCESS_MODE_READ
	case "write":
		r.Mode = api.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE
	default:
		return nil, usage
	}
	if r.ExpectedRevision != 0 && (r.LocalFolder != "" || r.FolderId == "" || r.GrantId == "") || r.LocalFolder == "" && r.FolderId == "" {
		return nil, usage
	}
	for _, id := range []*string{&r.FolderId, &r.GrantId, &r.CommandId} {
		if *id == "" {
			*id = uuid.NewString()
		} else if !fileID(*id) {
			return nil, usage
		}
	}
	if *until != "" {
		expires, e := time.Parse(time.RFC3339, *until)
		if e != nil {
			return nil, usage
		}
		r.ExpiresAt = timestamppb.New(expires)
	}
	return r, nil
}

func printFolder(out io.Writer, g *api.SharedFolderGrant) error {
	if g == nil || !fileID(g.GrantId) || !fileID(g.FolderId) || g.Recipient.GetUserId() == "" || g.Revision == 0 || g.AppliedRevision > g.Revision {
		return errors.New("служба вернула неполное назначение")
	}
	mode := "Только чтение"
	switch g.Mode {
	case api.FolderAccessMode_FOLDER_ACCESS_MODE_READ:
	case api.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE:
		mode = "Чтение и запись"
	default:
		return errors.New("неизвестный режим папки")
	}
	action := "Назначено"
	if g.RevokedAt != nil {
		action = "Отозвано"
	}
	if g.AppliedRevision != g.Revision {
		action = "Изменение ожидает подтверждения устройства"
		if g.RevokedAt != nil {
			action = "Отзыв ожидает подтверждения устройства"
		}
	}
	expires := "без срока"
	if g.ExpiresAt != nil {
		expires = g.ExpiresAt.AsTime().UTC().Format(time.RFC3339)
		if !time.Now().Before(g.ExpiresAt.AsTime()) {
			action = "Срок истёк"
		}
	}
	_, err := fmt.Fprintf(out, "%s  папка %s %q  получатель %q %q  %s  %s  %s  версия %d (применена %d)\n", g.GrantId, g.FolderId, g.DisplayName, g.Recipient.UserId, g.Recipient.NodeId, mode, action, expires, g.Revision, g.AppliedRevision)
	return err
}

func Folders(ctx context.Context, c FolderClient, args []string, out io.Writer) error {
	usage := errors.New(FolderHelp)
	if len(args) == 0 {
		return usage
	}
	s, err := c.GetStatus(ctx, &api.GetStatusRequest{})
	if err != nil {
		return publicError(err)
	}
	st := s.GetStatus()
	meta := st.GetMetadata()
	if st.GetActiveProfileId() == "" || meta.GetInstanceId() == "" || meta.GetRevision() == 0 {
		return errors.New("нужен активный профиль владельца")
	}
	profile := &api.ProfileRef{ProfileId: st.ActiveProfileId}
	mutation := &api.MutationContext{ExpectedInstanceId: meta.InstanceId, ExpectedRevision: meta.Revision}
	switch args[0] {
	case "result":
		if len(args) != 2 || !fileID(args[1]) {
			return usage
		}
		reply, e := c.GetSharedFileResult(ctx, &api.GetSharedFileResultRequest{Profile: profile, OperationId: args[1]})
		if e != nil {
			return publicError(e)
		}
		return printSharedResult(out, args[1], reply.GetResult())
	case "get", "put", "rename", "delete":
		r, e := parseFolderCommand(args[0], args[1:])
		if e != nil {
			return e
		}
		r.Profile, r.Mutation = profile, mutation
		if _, e = fmt.Fprintln(out, "ID операции", r.OperationId); e != nil {
			return e
		}
		reply, e := c.StartSharedFileOperation(ctx, r)
		if e != nil {
			return publicError(e)
		}
		return printSharedResult(out, r.OperationId, reply.GetResult())
	case "ls":
		fs := flag.NewFlagSet("folders ls", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		r := &api.ListSharedFolderEntriesRequest{Profile: profile, PageSize: 100}
		fs.StringVar(&r.GrantId, "grant", "", "")
		fs.Uint64Var(&r.GrantRevision, "revision", 0, "")
		if fs.Parse(args[1:]) != nil || !fileID(r.GrantId) || r.GrantRevision == 0 {
			return usage
		}
		r.Directory = &api.SharedFolderPath{Components: fs.Args()}
		if !fileexchange.ValidDirectory(r.Directory) {
			return usage
		}
		seen := map[string]bool{}
		for {
			page, e := c.ListSharedFolderEntries(ctx, r)
			if e != nil {
				switch status.Code(e) {
				case codes.Unavailable, codes.DeadlineExceeded:
					return errors.New("папка временно недоступна, попробуйте открыть её позже")
				case codes.PermissionDenied:
					return errors.New("доступ к папке запрещён")
				}
				return publicError(e)
			}
			if page == nil || fileexchange.ValidateFolderPage(&files.BrowseFolderResponse{Entries: page.Entries, NextPageToken: page.NextPageToken}, r.PageSize, r.PageToken) != nil || seen[page.NextPageToken] {
				return errors.New("служба вернула неверную страницу каталога")
			}
			for _, entry := range page.Entries {
				if entry.Directory {
					_, e = fmt.Fprintf(out, "папка  %q\n", entry.Name)
				} else {
					_, e = fmt.Fprintf(out, "файл   %q  %d Б\n", entry.Name, entry.SizeBytes)
				}
				if e != nil {
					return e
				}
			}
			if page.NextPageToken == "" {
				return nil
			}
			r.PageToken = page.NextPageToken
			seen[r.PageToken] = true
		}
	case "list":
		if len(args) != 2 {
			return usage
		}
		r := &api.ListSharedFolderGrantsRequest{Profile: profile, PageSize: 100}
		switch args[1] {
		case "owned":
			r.View = api.SharedFolderView_SHARED_FOLDER_VIEW_OWNED
		case "received":
			r.View = api.SharedFolderView_SHARED_FOLDER_VIEW_RECEIVED
		default:
			return usage
		}
		seen := map[string]bool{}
		for {
			page, e := c.ListSharedFolderGrants(ctx, r)
			if e != nil {
				return publicError(e)
			}
			if page == nil {
				return errors.New("служба не вернула список папок")
			}
			for _, g := range page.Grants {
				if e = printFolder(out, g); e != nil {
					return e
				}
			}
			if page.NextPageToken == "" {
				return nil
			}
			if len(page.NextPageToken) > 4096 || seen[page.NextPageToken] {
				return errors.New("неверное продолжение списка папок")
			}
			r.PageToken = page.NextPageToken
			seen[r.PageToken] = true
		}
	case "set":
		r, e := ParseFolderSet(args[1:])
		if e != nil {
			return e
		}
		r.Profile, r.Mutation = profile, mutation
		if _, e = fmt.Fprintln(out, "ID команды", r.CommandId, "папка", r.FolderId, "назначение", r.GrantId); e != nil {
			return e
		}
		reply, e := c.SetSharedFolderGrant(ctx, r)
		if e != nil {
			return publicError(e)
		}
		return printFolder(out, reply.GetGrant())
	case "revoke":
		fs := flag.NewFlagSet("folders revoke", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		r := &api.RevokeSharedFolderGrantRequest{Profile: profile, Mutation: mutation}
		fs.StringVar(&r.GrantId, "grant", "", "")
		fs.StringVar(&r.CommandId, "command", uuid.NewString(), "")
		fs.Uint64Var(&r.ExpectedRevision, "revision", 0, "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || r.ExpectedRevision == 0 || !fileID(r.GrantId) || !fileID(r.CommandId) {
			return usage
		}
		if _, e := fmt.Fprintln(out, "ID команды", r.CommandId); e != nil {
			return e
		}
		reply, e := c.RevokeSharedFolderGrant(ctx, r)
		if e != nil {
			return publicError(e)
		}
		return printFolder(out, reply.GetGrant())
	}
	return usage
}

func ParseFolderRead(args []string) (*api.StartSharedFileOperationRequest, error) {
	return parseFolderCommand("get", args)
}

func ParseFolderWrite(args []string) (*api.StartSharedFileOperationRequest, error) {
	return parseFolderCommand("put", args)
}

func parseFolderCommand(action string, args []string) (*api.StartSharedFileOperationRequest, error) {
	fs := flag.NewFlagSet("folders "+action, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	write := new(api.WriteSharedFile)
	read := new(api.ReadSharedFile)
	r := &api.StartSharedFileOperationRequest{Action: &api.StartSharedFileOperationRequest_Read{Read: read}}
	fs.StringVar(&r.GrantId, "grant", "", "")
	fs.Uint64Var(&r.GrantRevision, "revision", 0, "")
	switch action {
	case "get":
		fs.StringVar(&read.LocalDestination, "to", "", "")
	case "put":
		fs.StringVar(&write.LocalSource, "from", "", "")
		fs.BoolVar(&write.Replace, "replace", false, "")
	}
	fs.StringVar(&r.OperationId, "id", uuid.NewString(), "")
	if fs.Parse(args) != nil || action == "get" && read.LocalDestination == "" || !fileID(r.OperationId) || !fileID(r.GrantId) || r.GrantRevision == 0 {
		return nil, errors.New(FolderHelp)
	}
	switch action {
	case "put":
		if fs.NArg() != 1 || write.LocalSource == "" {
			return nil, errors.New(FolderHelp)
		}
		r.Path = &api.SharedFolderPath{Components: strings.Split(fs.Arg(0), "/")}
		r.Action = &api.StartSharedFileOperationRequest_Write{Write: write}
	case "get":
		r.Path = &api.SharedFolderPath{Components: fs.Args()}
	case "rename", "delete":
		if fs.NArg() != 1 && action == "delete" || fs.NArg() != 2 && action == "rename" {
			return nil, errors.New(FolderHelp)
		}
		r.Path = &api.SharedFolderPath{Components: strings.Split(fs.Arg(0), "/")}
		if action == "rename" {
			to := &api.SharedFolderPath{Components: strings.Split(fs.Arg(1), "/")}
			if !fileexchange.ValidFilePath(to) || fs.Arg(0) == fs.Arg(1) {
				return nil, errors.New(FolderHelp)
			}
			r.Action = &api.StartSharedFileOperationRequest_Rename{Rename: &api.RenameSharedFile{Destination: to}}
		} else {
			r.Action = &api.StartSharedFileOperationRequest_Delete{Delete: &api.DeleteSharedFile{}}
		}
	default:
		return nil, errors.New(FolderHelp)
	}
	if !fileexchange.ValidFilePath(r.Path) {
		return nil, errors.New(FolderHelp)
	}
	return r, nil
}
func printSharedResult(out io.Writer, id string, r *api.SharedFileResult) error {
	if r == nil || r.OperationId != id {
		return errors.New("служба не вернула результат операции")
	}
	switch {
	case !r.OutcomeConfirmed:
		_, e := fmt.Fprintln(out, "Результат пока не подтверждён")
		return e
	case !r.Completed:
		return fmt.Errorf("операция завершилась с ошибкой %s", r.ErrorCode)
	default:
		_, e := fmt.Fprintln(out, "Операция выполнена")
		return e
	}
}
