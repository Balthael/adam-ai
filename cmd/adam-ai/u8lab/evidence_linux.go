package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

// A decision record is evidence of the operator's choice, never a bearer
// token or proof of Start. If the process is killed before a result is
// published, this record identifies the uncertain request without replay.
func (p *review) recordDecision(s *evidencestore.Store, workspace string, r request, at time.Time) error {
	if p == nil || p.used || p.decisionRecord != "" || at.Before(p.opened) || !at.Before(p.expires) {
		return fmt.Errorf("review is absent, expired or used")
	}
	b, err := json.Marshal(struct {
		Schema, State, Subject string
		Request                request
		DecisionAt             time.Time
	}{"adam.fixture-decision/v1", "outcome unverified without matching capture; do not retry", p.subject, r, at.UTC()})
	if err != nil {
		return err
	}
	e, err := saveArtifact(s, workspace, r.Engagement, "decision", append(b, '\n'))
	if err != nil {
		p.used = true
		return err
	}
	p.decisionRecord, p.decisionAt = e.ID, at.UTC()
	return nil
}

// The lab is fresh and private. Keep intermediate exports on failures: never
// retry an ambiguous publication. The independent store copy is the evidence.
func saveArtifact(s *evidencestore.Store, workspace, engagement, kind string, b []byte) (core.Evidence, error) {
	var zero core.Evidence
	f, err := os.CreateTemp(workspace, "u8-"+kind+"-")
	if err != nil {
		return zero, err
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return zero, err
	}
	if closeErr != nil {
		return zero, closeErr
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(b))
	p, err := s.Preview(engagement, filepath.Base(f.Name()), core.EvidenceDeclaration{Kind: kind, Provenance: "U8 synthetic lab export; measured execution fields are in the linked capture receipt"})
	if err != nil {
		return zero, err
	}
	if p.Evidence.SHA256 != hash {
		return zero, fmt.Errorf("export hash mismatch for %s", kind)
	}
	e, err := s.Import(p)
	if err != nil {
		return e, err
	}
	v, state := s.Verify(engagement, e.ID)
	if state != core.IntegrityIntact || v.SHA256 != hash {
		return e, fmt.Errorf("capture %s is unverifiable: %s", e.ID, state)
	}
	return e, nil
}

func saveCapture(s *evidencestore.Store, workspace string, c *capture, stdout, stderr []byte) (core.Evidence, error) {
	out, err := saveArtifact(s, workspace, c.Request.Engagement, "stdout", stdout)
	if err != nil {
		return out, err
	}
	c.StdoutEvidence, c.StdoutSHA256 = out.ID, out.SHA256
	diag, err := saveArtifact(s, workspace, c.Request.Engagement, "stderr", stderr)
	if err != nil {
		return diag, err
	}
	c.StderrEvidence, c.StderrSHA256 = diag.ID, diag.SHA256
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return core.Evidence{}, err
	}
	return saveArtifact(s, workspace, c.Request.Engagement, "receipt", append(b, '\n'))
}
