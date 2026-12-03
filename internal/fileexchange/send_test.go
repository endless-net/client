package fileexchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"testing"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	rpc "github.com/endless-net/client/api/client/files/v1/filesv1connect"
	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
)

type offerPeer struct {
	rpc.FileExchangeServiceClient
	decision client.FileDeliveryState
	offer    *files.OfferFileRequest
}

func (p *offerPeer) OfferFile(_ context.Context, r *connect.Request[files.OfferFileRequest]) (*connect.Response[files.OfferFileResponse], error) {
	p.offer = r.Msg
	return connect.NewResponse(&files.OfferFileResponse{State: p.decision}), nil
}

func TestSenderOpensSourceOnlyAfterExplicitAcceptance(t *testing.T) {
	h := offered(4).GetHeader()
	for _, decision := range []client.FileDeliveryState{state.FilePending, state.FileCancelled, state.FileRestricted, state.FileFailed, state.FileDelivered, state.FileAccepted, 99} {
		peer := &offerPeer{decision: decision}
		opens := 0
		got, err := SendTransfer(t.Context(), peer, h, func(context.Context) (io.ReadCloser, error) {
			opens++
			return nil, ErrStorage
		}, func(context.Context) error { return nil })
		switch decision {
		case state.FileAccepted:
			if opens != 1 || !errors.Is(err, ErrStorage) {
				t.Fatal("accepted", opens, err)
			}
		case 99:
			if opens != 0 || !errors.Is(err, ErrProtocol) {
				t.Fatal("unknown disposition", opens, err)
			}
		default:
			want := decision
			if decision == state.FileDelivered {
				want = client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED
			}
			if opens != 0 || err != nil || got != want {
				t.Fatal(decision, opens, got, err)
			}
		}
		if peer.offer.GetFile().GetDisplayName() != "notes.txt" || peer.offer.SizeBytes != 4 || peer.offer.Binding != h.Binding {
			t.Fatal("changed offer")
		}
	}
}

type outgoingStream struct {
	frames []*files.WriteFileRequest
	reply  string
	err    error
	closed bool
}

func (s *outgoingStream) Send(f *files.WriteFileRequest) error {
	s.frames = append(s.frames, f)
	return nil
}
func (s *outgoingStream) CloseAndReceive() (*connect.Response[files.WriteFileResponse], error) {
	s.closed = true
	return connect.NewResponse(&files.WriteFileResponse{OperationId: s.reply}), s.err
}

func TestSentPayloadAwaitsVerifiedReceiptEvenAfterPeerReply(t *testing.T) {
	h := offered(4).GetHeader()
	data := []byte("test")
	digest := sha256.Sum256(data)
	for _, stream := range []*outgoingStream{{reply: h.Binding.OperationId}, {reply: "other"}, {err: io.ErrUnexpectedEOF}} {
		got, err := writeTransfer(t.Context(), stream, h, bytes.NewReader(data), func(context.Context) error { return nil })
		if !stream.closed || got != client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED || (err == nil) != (stream.reply == h.Binding.OperationId) {
			t.Fatal(got, err)
		}
		if len(stream.frames) != 3 || stream.frames[0].GetHeader() != h || !bytes.Equal(stream.frames[1].GetChunk().Data, data) || !bytes.Equal(stream.frames[2].GetEnd().Sha256, digest[:]) {
			t.Fatal("incorrect outgoing frames")
		}
	}
	short := new(outgoingStream)
	if _, err := writeTransfer(t.Context(), short, h, bytes.NewReader(data[:3]), func(context.Context) error { return nil }); !errors.Is(err, ErrIntegrity) || short.closed || len(short.frames) != 1 {
		t.Fatal("partial send committed", err)
	}
}
