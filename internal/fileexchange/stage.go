package fileexchange

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"

	files "github.com/endless-net/client/api/client/files/v1"
	"github.com/endless-net/client/internal/state"
)

// PublishTransfer runs under the local restriction fence. It uses the proven
// parent identity in the receipt, publishes exclusively and records the result.
// The private source is complete, rewound and remains owned by the daemon.
type PublishTransfer func(context.Context, state.FileReceipt, *os.File, [sha256.Size]byte) error

func (w consentWrite) Stage(ctx context.Context, h *files.FileWriteHeader) (Staged, error) {
	if h.GetTransfer() == nil {
		if w.WriteAuthority == nil {
			return nil, ErrAccess
		}
		return w.WriteAuthority.Stage(ctx, h)
	}
	if w.publish == nil {
		return nil, ErrAccess
	}
	r, err := w.inbox.accepted(ctx, h)
	if err != nil {
		return nil, err
	}
	var finish func(bool)
	if w.begin != nil {
		finish, err = w.begin(ctx, r)
		if err != nil {
			return nil, err
		}
	}
	f, err := w.inbox.Store.NewFileStage(ctx)
	if err != nil {
		if finish != nil {
			finish(false)
		}
		return nil, ErrStorage
	}
	return &incomingStage{file: f, receipt: r, publish: w.publish, finish: finish, check: func(ctx context.Context) error {
		current, err := w.inbox.accepted(ctx, h)
		if err != nil {
			return err
		}
		if current != r {
			return ErrAccess
		}
		return nil
	}}, nil
}

type incomingStage struct {
	file    *os.File
	receipt state.FileReceipt
	publish PublishTransfer
	check   func(context.Context) error
	finish  func(bool)
}

func (s *incomingStage) Write(p []byte) (int, error) { return s.file.Write(p) }

func (s *incomingStage) Abort() error {
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	if s.finish != nil {
		s.finish(false)
		s.finish = nil
	}
	return err
}

func (s *incomingStage) Publish(ctx context.Context, n uint64, digest [sha256.Size]byte) (err error) {
	defer func() { err = errors.Join(err, s.Abort()) }()
	if n != s.receipt.Offer.Size {
		return ErrIntegrity
	}
	if err := s.file.Sync(); err != nil {
		return ErrStorage
	}
	if _, err := s.file.Seek(0, io.SeekStart); err != nil {
		return ErrStorage
	}
	if err := s.check(ctx); err != nil {
		return err
	}
	err = s.publish(ctx, s.receipt, s.file, digest)
	if err == nil && s.finish != nil {
		s.finish(true)
		s.finish = nil
	}
	return err
}
