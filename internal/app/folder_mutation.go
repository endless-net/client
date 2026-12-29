package app

import (
	"context"
	"errors"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	files "github.com/endless-net/client/api/client/files/v1"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func (f *fileTransfers) Rename(ctx context.Context, b *files.FileOperationBinding, from, to string) error {
	return f.changeFolder(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME, from, to)
}

func (f *fileTransfers) Delete(ctx context.Context, b *files.FileOperationBinding, path string) error {
	return f.changeFolder(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE, path, "")
}

func (f *fileTransfers) saveMutation(ctx context.Context, k sharedKey, old, next state.FolderMutation) error {
	return f.store.UpdateCurrent(ctx, func(s *state.State) error {
		p := s.Profiles[k.profile]
		if s.ActiveProfileID != k.profile || !next.Matches(p, f.now()) || p.FolderMutations[k.id] != old {
			return state.ErrStale
		}
		if p.FolderMutations == nil {
			p.FolderMutations = make(map[string]state.FolderMutation)
		}
		p.FolderMutations[k.id] = next
		s.Profiles[k.profile] = p
		return nil
	})
}

func (f *fileTransfers) changeFolder(ctx context.Context, b *files.FileOperationBinding, action wire.FileOperationAction, from, to string) error {
	p, d, release, err := f.folderForRPC(ctx, b, action)
	if err != nil {
		return err
	}
	defer release()
	k := sharedKey{p.ID, b.OperationId}
	leave, ok := f.beginShared(k)
	if !ok {
		return fileexchange.ErrUnconfirmed
	}
	defer f.notify()
	defer leave()
	m, err := f.mutationRecord(ctx, p, k, b, action, from, to)
	if err != nil {
		return err
	}
	if prev, ok := p.FolderMutations[k.id]; ok {
		identity := prev
		identity.Attempted, identity.Confirmed, identity.Completed, identity.Reported, identity.Cleaned = false, false, false, false, false
		identity.Object = state.FolderObject{}
		if identity != m {
			return fileexchange.ErrAccess
		}
		if prev.Completed {
			return nil
		}
		if prev.Confirmed {
			return fileexchange.ErrAccess
		}
		return fileexchange.ErrUnconfirmed
	}
	if err = f.saveMutation(ctx, k, state.FolderMutation{}, m); err != nil {
		return err
	}
	object, err := d.Change(ctx, from, to, nil)
	if err == nil {
		next := m
		next.Object, next.Attempted = object, true
		if err = f.saveMutation(ctx, k, m, next); err != nil {
			return err
		}
		m = next
		var current *fileexchange.Directory
		var done func()
		_, current, done, err = f.folderForRPC(ctx, b, action)
		if err == nil {
			if current != d {
				err = fileexchange.ErrAccess
			} else {
				_, err = d.Change(ctx, from, to, &object)
			}
			done()
		}
		if errors.Is(err, fileexchange.ErrUnconfirmed) {
			return err
		}
	}
	final := m
	final.Completed, final.Confirmed = err == nil, true
	local, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if e := f.saveMutation(local, k, m, final); e != nil {
		return fileexchange.ErrUnconfirmed
	}
	return err
}

func (f *fileTransfers) recoverFolderMutations(ctx context.Context, p state.Profile) {
	for id, m := range p.FolderMutations {
		if ctx.Err() != nil {
			return
		}
		if !m.Matches(p, f.now()) || m.Reported && (!m.Completed || m.Cleaned) {
			continue
		}
		k := sharedKey{p.ID, id}
		leave, ok := f.beginShared(k)
		if !ok {
			continue
		}
		f.reconcileFolderMutation(ctx, p, k, m)
		leave()
	}
}

func (f *fileTransfers) reconcileFolderMutation(ctx context.Context, p state.Profile, k sharedKey, m state.FolderMutation) {
	d := f.directory(p, m.Resource)
	if !m.Confirmed {
		next := m
		if m.Attempted {
			if d == nil {
				return
			}
			var completed, known bool
			var e error
			if m.IsWrite() {
				if d.RecoverWrite == nil || d.Drain == nil || d.Drain(ctx, k.id) != nil {
					return
				}
				completed, e = d.RecoverWrite(ctx, m.Source, m.Object)
				known = completed
				if !completed && d.DiscardWrite != nil && m.Object.Stash != "" {
					known, e = d.DiscardWrite(ctx, m.Source, m.Object)
				}
			} else {
				if d.RecoverChange == nil {
					return
				}
				completed, known, e = d.RecoverChange(ctx, m.Source, m.Destination, m.Object, false)
			}
			if e != nil || !known {
				return
			}
			next.Completed = completed
		}
		next.Confirmed = true
		if f.saveMutation(ctx, k, m, next) != nil {
			return
		}
		m = next
	}
	if !m.Reported {
		a := control.FileAccess{Operation: k.id, Grant: m.Grant, Resource: m.Resource, Revision: m.Revision, Action: m.Action, OwnerNode: m.Node, RecipientNode: m.RecipientNode}
		if f.control.ReportFolderOutcome(ctx, p, a, m.Completed) == nil {
			next := m
			next.Reported = true
			if f.saveMutation(ctx, k, m, next) != nil {
				return
			}
			m = next
		}
	}
	if m.Completed && !m.Cleaned {
		if m.IsWrite() && m.Object.Stash != "" {
			if d == nil || d.CleanWrite == nil || d.CleanWrite(ctx, m.Source, m.Object) != nil {
				return
			}
		} else if !m.IsWrite() && m.Destination == "" && m.Object.Stash != "" {
			if d == nil || d.RecoverChange == nil {
				return
			}
			old := m.Object

			completed, known, e := d.RecoverChange(ctx, m.Source, m.Destination, old, true)
			if e != nil || !completed || !known {
				return
			}
		}
		next := m
		next.Cleaned = true
		diagnostics.Report(ctx, "file.folder_mutation.persist", f.saveMutation(ctx, k, m, next))
	}
}

func (f *fileTransfers) mutationRecord(ctx context.Context, p state.Profile, k sharedKey, b *files.FileOperationBinding, action wire.FileOperationAction, from, to string) (state.FolderMutation, error) {
	root := p.SharedRoots[b.ResourceId]
	f.mu.Lock()
	a, found := f.folderOps[k.id]
	f.mu.Unlock()
	if !found || ctx.Err() != nil || a.OwnerNode != root.Node || a.Revision != b.GrantRevision || a.Grant != b.GrantId || a.Resource != b.ResourceId || a.Action != action {
		return state.FolderMutation{}, fileexchange.ErrAccess
	}

	return state.FolderMutation{User: root.User, Node: root.Node, Account: root.Account, Network: root.Network, Registration: p.Secrets.RegistrationID, RecipientNode: a.RecipientNode, Grant: b.GrantId, Resource: b.ResourceId, Revision: b.GrantRevision, Action: action, Source: from, Destination: to}, nil
}
