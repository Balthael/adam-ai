package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
)

const helperDraft = `{"ID":"acme-web","Name":"ACME web review","Client":"ACME","Objectives":"Review the portal","Reference":"SOW-42",
"Window":{"Start":"2030-01-01T00:00:00Z","End":"2030-02-01T00:00:00Z"},"Scope":{"Include":["portal.acme.example"],"Exclude":[]},
"Rules":{"Allowed":["review"],"Prohibited":[],"Restrictions":[],"Limits":[],"Approvals":[],"Work":{"Start":"2030-01-01T08:00:00Z","End":"2030-01-31T18:00:00Z"}}}`

// talk runs one helper conversation: the first line, then (after a review)
// the operator's decision. It returns every reply and the exit code.
func talk(t *testing.T, svc *projectdocs.Service, available bool, first, second string) ([]workReply, int) {
	t.Helper()
	return talkWith(t, svc, func() bool { return available }, first, second)
}

func talkWith(t *testing.T, svc *projectdocs.Service, recheck func() bool, first, second string) ([]workReply, int) {
	t.Helper()
	input, request := io.Pipe()
	output, response := io.Pipe()
	done := make(chan int, 1)
	go func() {
		done <- serveDocument(svc, recheck, input, response, documentMemory{})
		_ = response.Close()
	}()
	t.Cleanup(func() { _ = request.Close(); _ = output.Close() })
	// The helper may refuse and exit before consuming an oversized line.
	go func() { _, _ = io.WriteString(request, first) }()
	var replies []workReply
	dec := json.NewDecoder(bufio.NewReader(output))
	for {
		var r workReply
		if err := dec.Decode(&r); err != nil {
			break
		}
		replies = append(replies, r)
		if strings.HasSuffix(r.Status, "review") || r.Status == "registration" {
			if second == "" {
				_ = request.Close()
			} else if _, err := io.WriteString(request, second); err != nil {
				t.Fatal(err)
			}
		}
	}
	return replies, <-done
}

func workService(t *testing.T) (*projectdocs.Service, string) {
	t.Helper()
	root := t.TempDir()
	cfg := projectdocs.Config{Workspace: filepath.Join(root, "project"), Home: filepath.Join(root, "home")}
	for _, dir := range []string{filepath.Join(cfg.Workspace, "adam-work", "findings"), cfg.Home} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2030, 1, 2, 9, 0, 0, 0, time.UTC)
	cfg.Now = func() time.Time { return now }
	svc, err := projectdocs.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	return svc, cfg.Workspace
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestWorkHelperProtocol(t *testing.T) {
	svc, ws := workService(t)
	put(t, filepath.Join(ws, "adam-work", "engagement.json"), helperDraft)
	put(t, filepath.Join(ws, "adam-work", "findings", "h01.md"), "# H-01\n")

	if r, code := talk(t, svc, true, "engagements\n", ""); code != 0 || r[0].Status != "engagements" || len(r[0].Engagements) != 0 {
		t.Fatalf("empty registry: %+v %d", r, code)
	}
	if r, code := talk(t, svc, false, "engagements\n", ""); code != 1 || r[0].Status != "installation-changed" {
		t.Fatalf("changed installation: %+v %d", r, code)
	}
	if r, code := talk(t, svc, true, "register\nconfirm draft\n", ""); code != 1 || r[0].Status != "invalid-request" {
		t.Fatalf("pipelined approval: %+v %d", r, code)
	}
	if r, code := talk(t, svc, true, "register\n", "confirm maybe\n"); code != 1 || r[len(r)-1].Status != "invalid-request" {
		t.Fatalf("unknown decision: %+v %d", r, code)
	}
	if r, code := talk(t, svc, true, "register\n", "cancel\n"); code != 0 || r[1].Status != "cancelled" {
		t.Fatalf("cancel: %+v %d", r, code)
	}
	r, code := talk(t, svc, true, "register\n", "confirm draft\n")
	if code != 0 || r[0].Registration == nil || r[0].Registration.Engagement.ID != "acme-web" || r[1].Status != "registered" || r[1].Engagement.Status != "draft" {
		t.Fatalf("register draft: %+v %d", r, code)
	}
	if r, code := talk(t, svc, true, "archive acme-web finding adam-work/findings/h01.md\n", "confirm\n"); code != 1 || r[0].Status != "engagement-not-approved" {
		t.Fatalf("draft engagement archived: %+v %d", r, code)
	}
	if r, code := talk(t, svc, true, "candidates\n", ""); code != 0 || len(r[0].Files) != 2 {
		t.Fatalf("candidates: %+v %d", r, code)
	}
}

func TestWorkHelperArchiveAndResume(t *testing.T) {
	svc, ws := workService(t)
	put(t, filepath.Join(ws, "adam-work", "engagement.json"), helperDraft)
	put(t, filepath.Join(ws, "adam-work", "findings", "h01.md"), "# H-01\n")
	if r, code := talk(t, svc, true, "register\n", "confirm approved\n"); code != 0 || r[1].Engagement.Status != "approved" {
		t.Fatalf("approve: %+v %d", r, code)
	}
	r, code := talk(t, svc, true, "archive acme-web finding adam-work/findings/h01.md\n", "confirm\n")
	if code != 0 || r[0].Archive == nil || r[1].Status != "archived" || r[1].Record.Integrity != core.IntegrityIntact ||
		r[1].Record.EvidenceID != r[0].Archive.EvidenceID || r[1].Record.Kind != projectdocs.KindFinding {
		t.Fatalf("archive: %+v %d", r, code)
	}
	id := r[1].Record.EvidenceID
	if r, code := talk(t, svc, true, "records acme-web\n", ""); code != 0 || len(r[0].Records) != 1 || r[0].Records[0].EvidenceID != id {
		t.Fatalf("records: %+v %d", r, code)
	}
	r, code = talk(t, svc, true, "resume acme-web\n", "confirm\n")
	if code != 0 || r[0].Resume == nil || r[0].Resume.Copies != 1 || r[1].Status != "resumed" {
		t.Fatalf("resume: %+v %d", r, code)
	}
	copied, err := os.ReadFile(filepath.Join(ws, r[1].Directory, id+"-h01.md"))
	if err != nil || string(copied) != "# H-01\n" {
		t.Fatalf("resume copy: %q %v", copied, err)
	}
	if r, code := talk(t, svc, true, "archive acme-web finding "+strings.Repeat("a", 600)+"\n", ""); code != 1 || r[0].Status != "invalid-request" {
		t.Fatalf("oversized request: %+v %d", r, code)
	}
}
