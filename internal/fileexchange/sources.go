package fileexchange

import (
	"context"
	"io"
	"os"
	"sync"

	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
)

type sourceKey struct{ profile, operation string }
type selectedSource struct {
	file     *os.File
	identity string
	size     uint64
	path     string
}
type OpenSelection func(context.Context, localipc.Principal, string) (*os.File, string, uint64, error)

type Sources struct {
	mu       sync.Mutex
	selected map[sourceKey]selectedSource
	reserved int
	closed   bool
	max      int
	open     OpenSelection
}

func NewSources(max int, open OpenSelection) *Sources {
	return &Sources{max: max, open: open, selected: make(map[sourceKey]selectedSource)}
}

// Bind reserves capacity before opening an OS handle. The caller transfers
// ownership only after the protected StartFileTransfer record has committed.
func (s *Sources) Bind(ctx context.Context, owner localipc.Principal, profile, op, path string) (string, uint64, func(bool), error) {
	key := sourceKey{profile, op}
	s.mu.Lock()
	if s.closed || s.open == nil || len(s.selected)+s.reserved >= s.max {
		s.mu.Unlock()
		return "", 0, nil, ErrStorage
	}
	s.reserved++
	s.mu.Unlock()
	f, identity, size, err := s.open(ctx, owner, path)
	if err != nil || f == nil || identity == "" || size > MaxFileSize {
		if f != nil {
			_ = f.Close()
		}
		s.mu.Lock()
		s.reserved--
		s.mu.Unlock()
		if size > MaxFileSize {
			return "", size, nil, ErrSize
		}
		return "", 0, nil, ErrStorage
	}
	s.mu.Lock()
	s.reserved--
	if _, exists := s.selected[key]; s.closed || exists {
		s.mu.Unlock()
		_ = f.Close()
		return "", 0, nil, ErrStorage
	}
	s.selected[key] = selectedSource{f, identity, size, path}
	s.mu.Unlock()
	var once sync.Once
	return identity, size, func(commit bool) {
		once.Do(func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if !commit && s.selected[key].file == f {
				delete(s.selected, key)
				_ = f.Close()
			}
		})
	}, nil
}
func (s *Sources) DropOtherProfiles(profile string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, v := range s.selected {
		if key.profile != profile {
			delete(s.selected, key)
			_ = v.file.Close()
		}
	}
}

// Read uses the caller-opened object even if its path is subsequently rebound.
// The receiver's size and integrity checks still apply independently.
func (s *Sources) Read(profile string, send state.FileSend) (io.ReadCloser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.selected[sourceKey{profile, send.Offer.Operation}]
	if !ok || v.identity != send.Source.Identity || v.path != send.Source.Path || v.size != send.Offer.Size {
		return nil, ErrStorage
	}
	// The registry owns the handle. Revocation/teardown can close it to
	// interrupt a current section reader. Length checking includes the EOF probe.
	return io.NopCloser(io.NewSectionReader(v.file, 0, int64(MaxFileSize)+1)), nil
}

func (s *Sources) Has(profile string, send state.FileSend) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.selected[sourceKey{profile, send.Offer.Operation}]
	return ok && v.identity == send.Source.Identity && v.path == send.Source.Path && v.size == send.Offer.Size
}

func (s *Sources) Release(profile, op string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := sourceKey{profile, op}
	if v, ok := s.selected[key]; ok {
		delete(s.selected, key)
		_ = v.file.Close()
	}
}
func (s *Sources) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for k, v := range s.selected {
		delete(s.selected, k)
		_ = v.file.Close()
	}
}

// OpenFolderSource binds the caller's OS selection before the IPC request ends.
// The shared command worker owns this handle until its stream finishes.
func (s *Sources) OpenFolderSource(ctx context.Context, owner localipc.Principal, path string) (*os.File, uint64, error) {
	f, id, size, e := s.open(ctx, owner, path)
	if e != nil || f == nil || id == "" || size > MaxFileSize {
		if f != nil {
			_ = f.Close()
		}
		if size > MaxFileSize {
			return nil, 0, ErrSize
		}
		return nil, 0, ErrStorage
	}
	return f, size, nil
}
