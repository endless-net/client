package state

import (
	"path/filepath"
	"testing"

	ipc "github.com/endless-net/client/api/client/v0"
)

func TestSharedReadReceiptIsImmutableAndNeverConfirmsUnpublishedData(t *testing.T) {
	const id = "44af0458-24ad-409b-86d2-a96ce0b80dcc"
	r := SharedFileCommand{Request: [32]byte{1}, Grant: "09a64961-f704-4c16-875e-33b178df487a", Revision: 1, Account: "a", Network: "n", Registration: "r", User: "u", Node: "node", Destination: filepath.Join(t.TempDir(), "copy")}
	profile := func(r SharedFileCommand) Profile { return Profile{SharedFiles: map[string]SharedFileCommand{id: r}} }
	a := profile(r)
	if !validSharedFiles(a) || !validSharedFileUpdate(Profile{}, a) {
		t.Fatal("valid intent denied")
	}
	r.Resource, r.OwnerNode = "78ed1ae7-a3f6-4b82-87a2-860d65dff298", "owner"
	granted := profile(r)
	if !validSharedFileUpdate(a, granted) {
		t.Fatal("could not bind authorized resource")
	}
	r.Confirmed, r.Completed = true, true
	if validSharedFiles(profile(r)) {
		t.Fatal("published without prepared object")
	}
	r.Confirmed, r.Completed = false, false
	r.Parent, r.Candidate = "directory", "complete-object"
	prepared := profile(r)
	r.Confirmed, r.Completed = true, true
	done := profile(r)
	if !validSharedFiles(done) || !validSharedFileUpdate(granted, prepared) || !validSharedFileUpdate(prepared, done) {
		t.Fatal("valid publication denied")
	}
	changed := r
	changed.Destination += "other"
	if validSharedFileUpdate(done, profile(changed)) {
		t.Fatal("terminal path changed")
	}
	r.Reported = true
	if !validSharedFileUpdate(done, profile(r)) {
		t.Fatal("cannot acknowledge terminal receipt")
	}
	r.Completed = false
	r.Error = ipc.ErrorCode_ERROR_CODE_PERMISSION_REQUIRED
	if validSharedFileUpdate(done, profile(r)) {
		t.Fatal("success became failure")
	}
}
