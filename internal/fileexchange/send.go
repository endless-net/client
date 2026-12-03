package fileexchange

import (
	"context"
	"io"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	rpc "github.com/endless-net/client/api/client/files/v1/filesv1connect"
	client "github.com/endless-net/client/api/client/v0"
)

// SendTransfer offers metadata over a peer channel bound to the authorized
// operation. open must return the selected OS object under the owner's rights.
// Even a successful write awaits reconciliation with the Coordinator receipt.
func SendTransfer(ctx context.Context, peer rpc.FileExchangeServiceClient, header *files.FileWriteHeader, open func(context.Context) (io.ReadCloser, error), check func(context.Context) error) (client.FileDeliveryState, error) {
	if err := validHeader(header); err != nil {
		return 0, err
	}
	if header.GetTransfer() == nil || peer == nil || open == nil || check == nil {
		return 0, ErrProtocol
	}
	if err := check(ctx); err != nil {
		return 0, err
	}
	reply, err := peer.OfferFile(ctx, connect.NewRequest(&files.OfferFileRequest{
		Binding: header.Binding, File: header.GetTransfer(), SizeBytes: header.SizeBytes,
	}))
	if err != nil {
		return 0, err
	}
	if reply == nil || reply.Msg == nil || len(reply.Msg.ProtoReflect().GetUnknown()) != 0 {
		return 0, ErrProtocol
	}
	switch reply.Msg.State {
	case client.FileDeliveryState_FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE, client.FileDeliveryState_FILE_DELIVERY_STATE_CANCELLED,
		client.FileDeliveryState_FILE_DELIVERY_STATE_RESTRICTED, client.FileDeliveryState_FILE_DELIVERY_STATE_FAILED:
		return reply.Msg.State, nil
	case client.FileDeliveryState_FILE_DELIVERY_STATE_DELIVERED, client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED:
		return client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED, nil
	case client.FileDeliveryState_FILE_DELIVERY_STATE_ACCEPTED:
	default:
		return 0, ErrProtocol
	}
	if err := check(ctx); err != nil {
		return 0, err
	}
	source, err := open(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = source.Close() }()
	return sendFileStream(ctx, peer, header, source, check)
}

func SendFolderFile(ctx context.Context, peer rpc.FileExchangeServiceClient, header *files.FileWriteHeader, source io.Reader, check func(context.Context) error) error {
	if e := validHeader(header); e != nil {
		return e
	}
	if header.GetFolder() == nil || peer == nil || source == nil || check == nil {
		return ErrProtocol
	}
	if e := check(ctx); e != nil {
		return e
	}
	_, e := sendFileStream(ctx, peer, header, source, check)
	return e
}

func sendFileStream(ctx context.Context, peer rpc.FileExchangeServiceClient, header *files.FileWriteHeader, source io.Reader, check func(context.Context) error) (client.FileDeliveryState, error) {
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream := peer.WriteFile(streamCtx)
	outcome, err := writeTransfer(streamCtx, stream, header, source, check)
	if err != nil && outcome == 0 {
		cancel()
		if conn, e := stream.Conn(); e == nil {
			_ = conn.CloseRequest()
			_ = conn.CloseResponse()
		}
		outcome = client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED
	}
	return outcome, err
}

type transferStream interface {
	Send(*files.WriteFileRequest) error
	CloseAndReceive() (*connect.Response[files.WriteFileResponse], error)
}

func writeTransfer(ctx context.Context, stream transferStream, header *files.FileWriteHeader, source io.Reader, check func(context.Context) error) (client.FileDeliveryState, error) {
	if err := stream.Send(&files.WriteFileRequest{Frame: &files.WriteFileRequest_Header{Header: header}}); err != nil {
		return 0, err
	}
	err := sendPayload(ctx, source, header.SizeBytes, check, func(c *files.FilePayloadChunk) error {
		return stream.Send(&files.WriteFileRequest{Frame: &files.WriteFileRequest_Chunk{Chunk: c}})
	}, func(end *files.FilePayloadEnd) error {
		return stream.Send(&files.WriteFileRequest{Frame: &files.WriteFileRequest_End{End: end}})
	})
	if err != nil {
		return 0, err
	}
	// Close can publish the file even if its reply is lost. Reconcile before
	// retrying a stream or announcing delivery.
	const awaiting = client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED
	reply, err := stream.CloseAndReceive()
	if err != nil {
		return awaiting, err
	}
	if reply == nil || reply.Msg == nil || len(reply.Msg.ProtoReflect().GetUnknown()) != 0 || reply.Msg.OperationId != header.Binding.OperationId {
		return awaiting, ErrProtocol
	}
	return awaiting, nil
}
