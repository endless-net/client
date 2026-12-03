package headless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	api "github.com/endless-net/client/api/client/v0"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type FileClient interface {
	GetStatus(context.Context, *api.GetStatusRequest, ...grpc.CallOption) (*api.GetStatusResponse, error)
	ListFileTransfers(context.Context, *api.ListFileTransfersRequest, ...grpc.CallOption) (*api.ListFileTransfersResponse, error)
	GetFileTransfer(context.Context, *api.GetFileTransferRequest, ...grpc.CallOption) (*api.GetFileTransferResponse, error)
	StartFileTransfer(context.Context, *api.StartFileTransferRequest, ...grpc.CallOption) (*api.StartFileTransferResponse, error)
	AcceptFileTransfer(context.Context, *api.AcceptFileTransferRequest, ...grpc.CallOption) (*api.AcceptFileTransferResponse, error)
	CancelFileTransfer(context.Context, *api.CancelFileTransferRequest, ...grpc.CallOption) (*api.CancelFileTransferResponse, error)
}

const FileHelp = "endlessnet files list | show ID | send USER NODE ПУТЬ [ID] | accept ID ПУТЬ [ID_КОМАНДЫ] | cancel ID [ID_КОМАНДЫ]"

func fileID(id string) bool {
	v, e := uuid.Parse(id)
	return e == nil && v != uuid.Nil && id == v.String()
}

func deliveryLabel(state api.FileDeliveryState) string {
	switch state {
	case api.FileDeliveryState_FILE_DELIVERY_STATE_PENDING:
		return "Ожидает связи"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE:
		return "Ожидает решения адресата"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_ACCEPTED:
		return "Принято к сохранению"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_TRANSFERRING:
		return "Передаётся"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED:
		return "Доставка не подтверждена"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_DELIVERED:
		return "Доставлено"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_FAILED:
		return "Ошибка доставки"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_CANCELLED:
		return "Отменено"
	case api.FileDeliveryState_FILE_DELIVERY_STATE_RESTRICTED:
		return "Доступ прекращён"
	default:
		return ""
	}
}

func printDelivery(out io.Writer, v *api.FileDelivery) error {
	label := deliveryLabel(v.GetState())
	if !fileID(v.GetOperationId()) || label == "" || v.GetSender().GetUserId() == "" || v.GetRecipient().GetUserId() == "" {
		return errors.New("служба вернула неполное состояние передачи")
	}
	_, err := fmt.Fprintf(out, "%s  %s  %q  %d байт  %q → %q\n", v.OperationId, label, v.DisplayName, v.SizeBytes, v.Sender.UserId, v.Recipient.UserId)
	if err == nil && v.State == api.FileDeliveryState_FILE_DELIVERY_STATE_DELIVERED && v.ReceivedLocalPath != "" {
		_, err = fmt.Fprintf(out, "Сохранённый файл %q\n", v.ReceivedLocalPath)
	}
	return err
}

func Files(ctx context.Context, c FileClient, args []string, out io.Writer) error {
	usage := errors.New(FileHelp)
	if len(args) == 0 || c == nil || out == nil {
		return usage
	}
	n := len(args)
	switch args[0] {
	case "list":
		if n != 1 {
			return usage
		}
	case "show":
		if n != 2 || !fileID(args[1]) {
			return usage
		}
	case "accept":
		if n < 3 || n > 4 || !fileID(args[1]) {
			return usage
		}
	case "cancel":
		if n < 2 || n > 3 || !fileID(args[1]) {
			return usage
		}
	case "send":
		if n < 4 || n > 5 || args[1] == "" || args[2] == "" {
			return usage
		}
	default:
		return usage
	}
	status, err := c.GetStatus(ctx, &api.GetStatusRequest{})
	if err != nil {
		return publicError(err)
	}
	s := status.GetStatus()
	meta := s.GetMetadata()
	if s.GetActiveProfileId() == "" || meta.GetInstanceId() == "" || meta.GetRevision() == 0 {
		return errors.New("для файлов нужен активный профиль владельца")
	}
	profile := &api.ProfileRef{ProfileId: s.ActiveProfileId}
	mutation := &api.MutationContext{ExpectedInstanceId: meta.InstanceId, ExpectedRevision: meta.Revision}
	if args[0] == "list" {
		req := &api.ListFileTransfersRequest{Profile: profile, PageSize: 100}
		for {
			r, e := c.ListFileTransfers(ctx, req)
			if e != nil {
				return publicError(e)
			}
			if r == nil {
				return errors.New("служба вернула неполный список передач")
			}
			for _, v := range r.Transfers {
				if e := printDelivery(out, v); e != nil {
					return e
				}
			}
			if r.NextPageToken == "" {
				return nil
			}
			if !fileID(r.NextPageToken) || r.NextPageToken <= req.PageToken {
				return errors.New("служба вернула неверное продолжение списка")
			}
			req.PageToken = r.NextPageToken
		}
	}
	if args[0] == "show" {
		r, e := c.GetFileTransfer(ctx, &api.GetFileTransferRequest{Profile: profile, OperationId: args[1]})
		if e != nil {
			return publicError(e)
		}
		if r.GetTransfer().GetOperationId() != args[1] {
			return errors.New("служба вернула результат другой передачи")
		}
		return printDelivery(out, r.GetTransfer())
	}
	required := map[string]int{"send": 4, "accept": 3, "cancel": 2}[args[0]]
	command := uuid.NewString()
	if n > required {
		command = args[required]
		if !fileID(command) {
			return usage
		}
	}
	// Print the correlation before dispatch so a lost reply can be reconciled.
	if _, err = fmt.Fprintln(out, "ID команды", command); err != nil {
		return err
	}
	var delivery *api.FileDelivery
	switch args[0] {
	case "send":
		path, e := filePath(args[3])
		if e != nil {
			return e
		}
		r, e := c.StartFileTransfer(ctx, &api.StartFileTransferRequest{Profile: profile, Mutation: mutation, OperationId: command, Recipient: &api.FileRecipient{UserId: args[1], NodeId: args[2]}, LocalSource: path})
		delivery, err = r.GetTransfer(), e
	case "accept":
		path, e := filePath(args[2])
		if e != nil {
			return e
		}
		r, e := c.AcceptFileTransfer(ctx, &api.AcceptFileTransferRequest{Profile: profile, Mutation: mutation, OperationId: args[1], CommandId: command, LocalDestination: path})
		delivery, err = r.GetTransfer(), e
	case "cancel":
		r, e := c.CancelFileTransfer(ctx, &api.CancelFileTransferRequest{Profile: profile, Mutation: mutation, OperationId: args[1], CommandId: command})
		delivery, err = r.GetTransfer(), e
	}
	if err != nil {
		return publicError(err)
	}
	expected := args[1]
	if args[0] == "send" {
		expected = command
	}
	if delivery.GetOperationId() != expected {
		return errors.New("служба вернула результат другой передачи")
	}
	return printDelivery(out, delivery)
}

func filePath(name string) (string, error) {
	if name == "" {
		return "", errors.New("укажите путь к файлу")
	}
	value, err := filepath.Abs(name)
	if err != nil || filepath.Dir(value) == value {
		return "", errors.New("укажите путь к файлу")
	}
	return value, nil
}
