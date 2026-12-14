package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

// An explicitly simulated decision in a test, never a switch of the operator
// binary. A verifier may mount a fresh private output directory at this fixed
// location to retain the raw artifacts after the namespace exits.
func TestSyntheticFixtureToEvidence(t *testing.T) {
	if err := isolated(); err != nil {
		t.Skip("isolated network namespace required:", err)
	}
	root := t.TempDir() + "/lab"
	if os.Getenv("ADAM_U8_KEEP_TEST_EVIDENCE") == "1" {
		root = "/tmp/adam-u8-proof"
	} else if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	home, work := root+"/home", root+"/workspace"
	for _, p := range []string{home, work} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	eng, err := engagementstore.New(root, home, work, "")
	if err != nil {
		t.Fatal(err)
	}
	es, err := evidencestore.New(root, home, work, home+"/.local/share")
	if err != nil {
		t.Fatal(err)
	}
	seed := syntheticEngagement(time.Now().UTC())
	if err := eng.Create(seed); err != nil {
		t.Fatal(err)
	}
	before, err := eng.Get(seed.ID)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, _ := json.Marshal(before)
	f, err := serveFixture(http.HandlerFunc(fixtureResponse))
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	file, id, err := qualifiedCurl()
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	r := fixedRequest("synthetic-proof")
	p, err := preview(before, r, id, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := p.recordDecision(es, work, r, time.Now()); err != nil {
		t.Fatal(err)
	}
	decision, state := es.Verify(r.Engagement, p.decisionRecord)
	if state != core.IntegrityIntact || decision.Declared.Kind != "decision" {
		t.Fatal("decision not durably recorded before launch")
	}
	current, err := eng.Get(r.Engagement)
	if err != nil {
		t.Fatal(err)
	}
	c, out, diag, err := f.execute(context.Background(), p, current, r, "approve")
	if err != nil || !c.Started || c.State != "complete" || c.ExitCode == nil || *c.ExitCode != 0 || c.HTTPStatus != 200 {
		t.Fatalf("capture %+v: %v", c, err)
	}
	record, err := saveCapture(es, work, &c, out, diag)
	if err != nil {
		t.Fatal(err)
	}
	for id, b := range map[string][]byte{c.StdoutEvidence: out, c.StderrEvidence: diag} {
		e, state := es.Verify(r.Engagement, id)
		if state != core.IntegrityIntact {
			t.Fatal(state)
		}
		got, err := os.ReadFile(e.ManagedPath)
		if err != nil || !bytes.Equal(got, b) {
			t.Fatal("original mismatch", err)
		}
	}
	var receipt capture
	b, err := os.ReadFile(record.ManagedPath)
	if err != nil || json.Unmarshal(b, &receipt) != nil || receipt.StdoutSHA256 != c.StdoutSHA256 || receipt.Request != r || receipt.Provenance == "" {
		t.Fatal("receipt mismatch")
	}
	if receipt.DecisionEvidence != decision.ID || receipt.ReviewSubject != p.subject || receipt.DecisionAt.After(receipt.Start) {
		t.Fatal("decision not linked")
	}
	after, err := eng.Get(seed.ID)
	got, _ := json.Marshal(after)
	if err != nil || !bytes.Equal(got, snapshot) {
		t.Fatal("engagement was altered")
	}
	if _, err := os.Stat(filepath.Join(home, ".engram")); !os.IsNotExist(err) {
		t.Fatal("unexpected memory directory")
	}
	t.Logf("decision=simulated-test starts=1 HTTP=200 exit=0 receipt=%s stdout=%s stderr=%s", record.ID, c.StdoutSHA256, c.StderrSHA256)
}
