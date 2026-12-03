package state

import (
	"path/filepath"
	"testing"
)

func TestDeliveredCopyReceiptSurvivesRestrictionAndCannotBeRebound(t *testing.T) {
	const op = "800f508d-dfd8-41c7-9283-46aea81fa175"
	p := Profile{}
	o := FileOffer{Operation: op, Grant: "021bd239-ed77-4d22-a000-b3be4332597b", Resource: "11618a95-4359-434c-a23b-d7f2e31ee18a", Revision: 1, Account: "account", Network: "network", SenderUser: "a", SenderNode: "node-a", RecipientUser: "b", RecipientNode: "node-b", Name: "x", Size: 0}
	r, _, err := p.ReceiveOffer(o)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "chosen")
	if changed, e := r.DecideFile("f574116c-40a1-4811-a564-5b382093775c", path, true); e != nil || !changed {
		t.Fatal(e)
	}
	r.DestinationParent = "verified-parent"
	if d := r.Projection(); d.ReceivedLocalPath != "" || d.State != FileAccepted {
		t.Fatal("premature success", d)
	}
	p.IncomingFiles[op] = r
	done := r
	done.State = FileDelivered
	after := Profile{IncomingFiles: map[string]FileReceipt{op: done}}
	if !validFileUpdate(p, after) || !validFileReceipts(after) || done.Projection().ReceivedLocalPath != path {
		t.Fatal("published copy has no durable receipt")
	}
	for _, change := range []func(*FileReceipt){func(x *FileReceipt) { x.State = FileRestricted }, func(x *FileReceipt) { x.DestinationParent = "other" }, func(x *FileReceipt) { x.Offer.RecipientUser = "other" }} {
		next := done
		change(&next)
		if validFileUpdate(after, Profile{IncomingFiles: map[string]FileReceipt{op: next}}) {
			t.Fatal("rewrote terminal publication", next)
		}
	}
}
