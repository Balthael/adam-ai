package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencememory"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
)

func TestDocumentHelperOperatorProtocol(t *testing.T) {
	for _, tc := range []struct {
		name, initial, decision, status string
		available, publish              bool
		code                            int
		memory, failSave, expire        bool
		references                      string
	}{
		{name: "empty model proposal", initial: "{}\n", status: "invalid-request", available: true, code: 1, memory: true},
		{name: "model supplied choice", initial: "select /tmp/arbitrary other\n", status: "invalid-request", available: true, code: 1, memory: true},
		{name: "model supplied approval", initial: "confirm\n", status: "invalid-request", available: true, code: 1, memory: true},
		{name: "locate while disabled", initial: "locate\n", status: "references-off", available: true},
		{name: "pipelined selection and approval", initial: "select inventory demo\nconfirm\n", status: "invalid-request", available: true, code: 1, memory: true},
		{name: "cancel", initial: "select inventory demo\n", decision: "cancel\n", status: "cancelled", available: true, memory: true},
		{name: "disconnect", initial: "select inventory demo\n", status: "cancelled", available: true, memory: true},
		{name: "installation changed", initial: "select inventory demo\n", decision: "confirm\n", status: "installation-changed", code: 1, memory: true},
		{name: "expired", initial: "select inventory demo\n", decision: "confirm\n", status: "approval-unavailable", available: true, code: 1, memory: true, expire: true},
		{name: "confirm while disabled", initial: "select inventory demo\n", decision: "confirm\n", status: "verified", available: true, publish: true},
		{name: "confirm while enabled", initial: "select inventory demo\n", decision: "confirm\n", status: "verified", available: true, publish: true, memory: true, references: "confirmed"},
		{name: "readback failed", initial: "select inventory demo\n", decision: "confirm\n", status: "verified", available: true, publish: true, memory: true, failSave: true, references: "unconfirmed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			cfg := projectdocs.Config{Workspace: filepath.Join(root, "project"), Home: filepath.Join(root, "home")}
			for _, dir := range []string{cfg.Workspace, cfg.Home} {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			const source = evidencestore.InventoryFixtureText
			inventory := filepath.Join(cfg.Workspace, "inventory.txt")
			if err := os.WriteFile(inventory, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			cfg.Now = func() time.Time { return now }
			svc, err := projectdocs.Open(cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer svc.Close()
			if err := svc.InitializeDemo(); err != nil {
				t.Fatal(err)
			}
			input, request := io.Pipe()
			output, response := io.Pipe()
			done := make(chan int, 1)
			store := &protocolReferences{failSave: tc.failSave}
			memory := documentMemory{lock: func(use func()) bool {
				if tc.available {
					use()
				}
				return tc.available
			}}
			if tc.memory {
				memory.store = store
			}
			go func() {
				done <- serveDocument(svc, func() bool { return tc.available }, input, response, memory)
				_ = response.Close()
			}()
			t.Cleanup(func() { _ = request.Close(); _ = output.Close() })
			dec := json.NewDecoder(output)
			send := func(s string) {
				t.Helper()
				if _, err := io.WriteString(request, s); err != nil {
					t.Fatal(err)
				}
			}
			read := func() documentReply {
				t.Helper()
				var reply documentReply
				if err := dec.Decode(&reply); err != nil {
					t.Fatal(err)
				}
				return reply
			}
			send(tc.initial)
			var id string
			checkMissing := func() {
				t.Helper()
				if _, err := os.Stat(filepath.Join(cfg.Home, ".local", "share")); !os.IsNotExist(err) {
					t.Fatalf("unexpected evidence storage: %v", err)
				}
			}
			if tc.initial == "select inventory demo\n" {
				q := read()
				if q.Status != "review" || q.Receipt != nil || q.Review == nil || q.Review.Size != int64(len(source)) ||
					q.Review.Document != projectdocs.Inventory || q.Review.EngagementID != "demo" {
					t.Fatalf("unexpected review: %+v", q)
				}
				id = q.Review.EvidenceID
				checkMissing()
				if store.saves != 0 || store.reads != 0 {
					t.Fatal("review accessed the reference store")
				}
				if tc.expire {
					now = q.Review.ExpiresAt
				}
				if tc.decision != "" {
					send(tc.decision)
				}
			}
			_ = request.Close()
			q := read()
			if code := <-done; q.Status != tc.status || q.Review != nil || q.References != tc.references ||
				(q.Receipt != nil) != tc.publish || code != tc.code {
				t.Fatalf("unexpected final result: %+v", q)
			}
			if q.References != "" {
				want := evidencememory.Reference{EngagementID: "demo", EvidenceID: id, SHA256: q.Receipt.SHA256}
				if store.saves != 1 || store.reads != 0 || store.saved != want {
					t.Fatalf("unexpected reference registration: %+v", store)
				}
			} else if store.saves != 0 || store.reads != 0 {
				t.Fatal("an unapproved or disabled action accessed the reference store")
			}
			if err := dec.Decode(new(documentReply)); err != io.EOF {
				t.Fatalf("extra output: %v", err)
			}
			if !tc.publish {
				checkMissing()
			} else {
				svc.Close()
				reopened, err := projectdocs.Open(cfg)
				if err != nil {
					t.Fatal(err)
				}
				defer reopened.Close()
				var verified strings.Builder
				if rc := serveDocument(reopened, func() bool { return true }, strings.NewReader("verify "+id+"\n"), &verified, documentMemory{}); rc != 0 {
					t.Fatalf("verify after reopening: %d: %s", rc, &verified)
				}
				var reopenedReply documentReply
				if err := json.Unmarshal([]byte(verified.String()), &reopenedReply); err != nil ||
					reopenedReply.Status != "verified" || reopenedReply.Integrity != core.IntegrityIntact ||
					reopenedReply.Receipt == nil || *reopenedReply.Receipt != *q.Receipt {
					t.Fatalf("receipt was not preserved: %+v %v", reopenedReply, err)
				}
				if q.References == "confirmed" {
					testLocateDocument(t, reopened, cfg, memory, store, *q.Receipt)
				}
			}
			if bytes, err := os.ReadFile(inventory); err != nil || string(bytes) != source {
				t.Fatalf("source changed: %v", err)
			}
		})
	}
}

type protocolReferences struct {
	saves, reads int
	failSave     bool
	saved        evidencememory.Reference
	references   []evidencememory.Reference
}

func (r *protocolReferences) Save(owner, id, digest string) error {
	r.saves++
	r.saved = evidencememory.Reference{EngagementID: owner, EvidenceID: id, SHA256: digest}
	if r.failSave {
		return errors.New("fixture readback failure")
	}
	return nil
}

func (r *protocolReferences) List(owner string) ([]evidencememory.Reference, error) {
	r.reads++
	if owner != "demo" {
		return nil, errors.New("unexpected engagement")
	}
	return r.references, nil
}

func testLocateDocument(t *testing.T, svc *projectdocs.Service, cfg projectdocs.Config,
	memory documentMemory, store *protocolReferences, want projectdocs.Receipt) {
	t.Helper()
	read := func(status string, count int) documentReply {
		t.Helper()
		var out strings.Builder
		code := serveDocument(svc, func() bool { return true }, strings.NewReader("locate\n"), &out, memory)
		var response documentReply
		if err := json.Unmarshal([]byte(out.String()), &response); err != nil ||
			code != 0 || response.Status != status || len(response.Matches) != count || response.Receipt != nil {
			t.Fatalf("locate = %s (code %d, decode %v)", out.String(), code, err)
		}
		return response
	}
	wrongOwner, wrongHash := store.saved, store.saved
	wrongOwner.EngagementID = "other"
	wrongHash.SHA256 = strings.Repeat("0", 64)
	store.references = []evidencememory.Reference{wrongOwner, wrongHash, store.saved}
	if found := read("located", 1); found.Matches[0] != want {
		t.Fatalf("unexpected match: %+v", found)
	}
	session := projectdocs.NewSession()
	plan, review, err := svc.Select(session, projectdocs.Selection{Document: projectdocs.Inventory, EngagementID: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Confirm(session, plan, review)
	if err != nil {
		t.Fatal(err)
	}
	store.references = append(store.references, evidencememory.Reference{
		EngagementID: second.EngagementID, EvidenceID: second.EvidenceID, SHA256: second.SHA256,
	})
	if found := read("located", 2); found.Matches[0] != want || found.Matches[1] != second {
		t.Fatalf("distinct copies were not separately locatable: %+v", found)
	}
	path := filepath.Join(cfg.Home, ".local", "share", "adam-ai", "projects", want.ProjectKey,
		"engagements", "demo", "evidence", want.EvidenceID, "artifact")
	if err := os.WriteFile(path, []byte("modified fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if found := read("located", 1); found.Matches[0] != second {
		t.Fatalf("modified copy survived discovery: %+v", found)
	}
	if store.reads != 3 || store.saves != 1 {
		t.Fatal("discovery did not remain read-only")
	}
}
