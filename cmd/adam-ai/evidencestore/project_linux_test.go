package evidencestore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

func TestProjectImportRechecksApprovalAtPublication(t *testing.T) {
	base := t.TempDir()
	must(t, os.Chmod(base, 0700))
	home, workspace := filepath.Join(base, "home"), filepath.Join(base, "workspace")
	for _, path := range []string{home, workspace} {
		must(t, os.Mkdir(path, 0700))
	}
	must(t, os.WriteFile(filepath.Join(workspace, ProjectInventoryFile), []byte(InventoryFixtureText), 0600))
	roots, err := projectpaths.Open(workspace, home, "", "")
	must(t, err)
	defer roots.Close()

	withdrawn := errors.New("approval withdrawn")
	active := true
	dest, err := roots.Data("engagements", "demo", "evidence")
	must(t, err)
	s, err := NewProject(roots, dest, "demo", func() error {
		if !active {
			return withdrawn
		}
		return nil
	})
	must(t, err)
	defer s.CloseProject()
	p, err := s.Preview("demo", ProjectInventoryFile, core.EvidenceDeclaration{Kind: "text", Provenance: "fixture"})
	must(t, err)
	s.syncFile = func(step string, f *os.File) error {
		if step == "record" {
			active = false
		}
		return f.Sync()
	}
	if got, err := s.Import(p); got != (core.Evidence{}) || !errors.Is(err, withdrawn) {
		t.Fatalf("import after approval was withdrawn: %+v, %v", got, err)
	}
	entries, err := os.ReadDir(s.project.dest.Path())
	must(t, err)
	if len(entries) != 0 {
		t.Fatalf("unpublished record or staging data remains: %v", entries)
	}

	active = true
	s.syncFile = nil
	e, err := s.Import(p)
	must(t, err)
	if b, err := s.ReadAgentFixture(e.EngagementID, e.ID, e.SHA256); b != nil || !errors.Is(err, ErrAgentFixtureUnverified) {
		t.Fatalf("project evidence entered the lab role-delivery path: %v", err)
	}
}
