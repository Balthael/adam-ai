package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

func TestReceiptLinksExactBytesAndKeepsU6Readable(t *testing.T) {
	base := t.TempDir()
	work := base + "/workspace"
	home := base + "/home"
	for _, p := range []string{base, work, home} {
		if p != base {
			if err := os.Mkdir(p, 0700); err != nil {
				t.Fatal(err)
			}
		} else if err := os.Chmod(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	s, err := evidencestore.New(base, home, work, home+"/.local/share")
	if err != nil {
		t.Fatal(err)
	}
	prior, err := saveArtifact(s, work, "u6-prior", "old", []byte("old"))
	if err != nil {
		t.Fatal(err)
	}
	c := capture{Request: fixedRequest("test"), State: "incomplete"}
	record, err := saveCapture(s, work, &c, []byte{0, 1, 255}, []byte("synthetic diagnostic"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{c.StdoutEvidence, c.StderrEvidence, record.ID} {
		if _, state := s.Verify(c.Request.Engagement, id); state != core.IntegrityIntact {
			t.Fatal(state)
		}
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(record.ManagedPath), "artifact"))
	if err != nil || len(data) == 0 {
		t.Fatal(err)
	}
	if _, state := s.Verify("u6-prior", prior.ID); state != core.IntegrityIntact {
		t.Fatal("altered U6 record")
	}
}
