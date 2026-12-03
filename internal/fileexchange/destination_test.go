package fileexchange

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
)

func TestOnlyTheCompleteSelectedCopyCanProduceAReceipt(t *testing.T) {
	for _, mode := range []string{"saved", "lost acknowledgement", "foreign replacement", "revoked", "name occupied", "damaged", "unaccepted", "second stream", "restart before publish"} {
		t.Run(mode, func(t *testing.T) {
			b := offered(3).GetHeader().Binding
			offer := state.FileOffer{Operation: b.OperationId, Grant: b.GrantId, Resource: b.ResourceId, Revision: b.GrantRevision, Account: "a", Network: "n", SenderUser: "other", SenderNode: "remote", RecipientUser: "user", RecipientNode: "local", Name: "note", Size: 3}
			r := state.FileReceipt{Offer: offer, State: state.FileAccepted, Destination: "chosen", DestinationParent: "parent"}
			at := time.Now()
			p := state.Profile{ID: "p", Attempt: &enrollment.Attempt{AccountID: "a", NetworkID: "n", NodeID: "local", Phase: enrollment.Registered}, Secrets: state.RemoteSecrets{UserID: "user", Access: "unit", SessionExpiresAt: at.Add(time.Hour)}, IncomingFiles: map[string]state.FileReceipt{offer.Operation: r}}
			store := &offerStore{value: state.State{ActiveProfileID: p.ID, Profiles: map[string]state.Profile{p.ID: p}}}
			object, err := os.CreateTemp(t.TempDir(), "candidate")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = object.Close() }()
			saved, closed := false, false
			d := NewDestinations(store, 1, func(context.Context, localipc.Principal, string) (*Destination, error) {
				return &Destination{ParentID: "parent", CandidateID: "ours", File: object, Close: func() { closed = true }, Commit: func(context.Context) error {
					data := make([]byte, 3)
					if _, e := object.ReadAt(data, 0); e != nil || string(data) != "abc" {
						t.Fatal("incomplete copy", e)
					}
					if store.value.Profiles[p.ID].IncomingFiles[offer.Operation].Publication != "ours" {
						t.Fatal("missing recovery checkpoint")
					}
					if mode == "name occupied" {
						return errNameOccupied
					}
					saved = true
					if mode == "lost acknowledgement" || mode == "foreign replacement" {
						return ErrStorage
					}
					return nil
				}}, nil
			}, func() time.Time { return at })
			defer d.Close()
			current := func() state.FileReceipt { return store.value.Profiles[p.ID].IncomingFiles[offer.Operation] }
			if mode == "restart before publish" {
				if e := d.Reconcile(t.Context(), p.ID, r, nil); e != nil || current().State != state.FileFailed {
					t.Fatal(current(), e)
				}
				return
			}
			if _, finish, e := d.Bind(t.Context(), localipc.Principal{}, p.ID, offer.Operation, "chosen"); e != nil {
				t.Fatal(e)
			} else {
				finish(true)
			}
			end, e := d.Begin(t.Context(), p.ID, r)
			if e != nil {
				t.Fatal(e)
			}
			if mode == "second stream" {
				if _, e := d.Begin(t.Context(), p.ID, r); !errors.Is(e, ErrAccess) {
					t.Fatal("duplicate stream", e)
				}
				end(false)
				if !closed || current().State != state.FileFailed {
					t.Fatal(current())
				}
				return
			}
			src, err := os.Create(filepath.Join(t.TempDir(), "stage"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = src.Close() }()
			if _, err = io.WriteString(src, "abc"); err != nil {
				t.Fatal(err)
			}
			if _, err = src.Seek(0, 0); err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256([]byte("abc"))
			if mode == "damaged" {
				sum[0] ^= 1
			}
			if mode == "unaccepted" {
				r.State = state.FilePending
			}
			checks := 0
			check := func(context.Context) error {
				checks++
				if mode == "revoked" && checks == 2 {
					return ErrAccess
				}
				return nil
			}
			err = d.Publish(t.Context(), p.ID, r, src, sum, check)
			end(err == nil)
			switch mode {
			case "name occupied":
				if !errors.Is(err, errNameOccupied) || saved || current().State != state.FileFailed {
					t.Fatal(current(), err)
				}
			case "saved":
				if err != nil || !saved || !closed || current().State != state.FileDelivered {
					t.Fatal(current(), err)
				}
			case "lost acknowledgement", "foreign replacement":
				if err == nil || !saved || current().State != state.FileAccepted || current().Publication != "ours" {
					t.Fatal(current(), err)
				}
				err = d.Reconcile(t.Context(), p.ID, current(), func(receipt state.FileReceipt) (bool, error) {
					return mode == "lost acknowledgement" && receipt.Publication == "ours", nil
				})
				if mode == "lost acknowledgement" && (err != nil || current().State != state.FileDelivered) || mode == "foreign replacement" && (err == nil || current().State == state.FileDelivered) {
					t.Fatal(current(), err)
				}
			default:
				if err == nil || saved || !closed || current().State == state.FileDelivered {
					t.Fatal(current(), err)
				}
			}
		})
	}
}
