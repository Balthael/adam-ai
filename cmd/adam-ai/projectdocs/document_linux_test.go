package projectdocs_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

const fixture = "Synthetic inventory card. Local demonstration only.\n"

type testProject struct {
	config    projectdocs.Config
	doc, data string
	state     string
}

func setup(t *testing.T) testProject {
	t.Helper()
	base := t.TempDir()
	must(t, os.Chmod(base, 0700))
	home := filepath.Join(base, "home")
	workspace := filepath.Join(home, "projects", "first")
	must(t, os.MkdirAll(workspace, 0700))
	f := testProject{
		config: projectdocs.Config{Workspace: workspace, Home: home, Data: filepath.Join(base, "data"), State: filepath.Join(base, "state")},
		doc:    filepath.Join(workspace, "inventory.txt"),
		data:   filepath.Join(base, "data"),
		state:  filepath.Join(base, "state"),
	}
	must(t, os.WriteFile(f.doc, []byte(fixture), 0600))
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, f testProject) *projectdocs.Service {
	t.Helper()
	s, err := projectdocs.Open(f.config)
	must(t, err)
	t.Cleanup(s.Close)
	return s
}

func pick() projectdocs.Selection {
	return projectdocs.Selection{Document: projectdocs.Inventory, EngagementID: projectdocs.DemoEngagement}
}

func selectPlan(t *testing.T, s *projectdocs.Service, session *projectdocs.Session) (*projectdocs.Plan, projectdocs.Review) {
	t.Helper()
	p, r, err := s.Select(session, pick())
	must(t, err)
	return p, r
}

func absent(t *testing.T, file string) {
	t.Helper()
	if _, err := os.Lstat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected no entry for %s, got %v", file, err)
	}
}

func tree(t *testing.T, root string) map[string]fs.FileMode {
	t.Helper()
	m := map[string]fs.FileMode{}
	must(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		m[strings.TrimPrefix(p, root)] = info.Mode()
		return nil
	}))
	return m
}

func TestProjectDocumentRoundTrip(t *testing.T) {
	f := setup(t)
	f.config.Data, f.config.State = "", ""
	f.data = filepath.Join(f.config.Home, ".local", "share")
	f.state = filepath.Join(f.config.Home, ".local", "state")
	must(t, os.Mkdir(filepath.Join(f.config.Workspace, ".git"), 0700))
	s := open(t, f)
	session := projectdocs.NewSession()
	absent(t, f.state)
	absent(t, f.data)
	if _, _, err := s.Select(session, pick()); !errors.Is(err, projectdocs.ErrEngagement) {
		t.Fatalf("selection without registered engagement: %v", err)
	}
	absent(t, f.state)
	must(t, s.InitializeDemo())
	must(t, s.InitializeDemo())
	key := managedownership.Hash([]byte(f.config.Workspace))
	namespace := "/adam-ai/projects/" + key + "/engagements"
	record := namespace + "/demo.json"
	dirMode := fs.ModeDir | 0700
	if got := tree(t, f.state); !reflect.DeepEqual(got, map[string]fs.FileMode{
		"": dirMode, "/adam-ai": dirMode, "/adam-ai/projects": dirMode, "/adam-ai/projects/" + key: dirMode,
		namespace: dirMode, record: 0600,
	}) {
		t.Fatalf("unexpected state tree: %v", got)
	}
	b, err := os.ReadFile(f.state + record)
	must(t, err)
	var saved struct{ Record core.Engagement }
	must(t, json.Unmarshal(b, &saved))
	must(t, saved.Record.Validate())
	if saved.Record.ID != "demo" || saved.Record.Status != "draft" || saved.Record.Authorization != "absent" {
		t.Fatal("demo is not an explicitly registered unauthorized draft")
	}

	before := tree(t, f.config.Home)
	p, r := selectPlan(t, s, session)
	absent(t, f.data)
	if after := tree(t, f.config.Home); !reflect.DeepEqual(before, after) {
		t.Fatalf("selection changed the project or registry tree: %v", after)
	}
	for path, want := range map[string]string{f.state + record: string(b), f.doc: fixture} {
		got, err := os.ReadFile(path)
		must(t, err)
		if string(got) != want {
			t.Fatalf("selection changed %s", path)
		}
	}
	if r.ProjectKey != key || r.Selection != pick() || r.SHA256 != managedownership.Hash([]byte(fixture)) || r.Size != int64(len(fixture)) {
		t.Fatalf("unexpected confirmation display: %+v", r)
	}
	receipt, err := s.Confirm(session, p, r)
	must(t, err)
	if receipt.ProjectKey != key || receipt.EngagementID != "demo" || receipt.EvidenceID != r.EvidenceID || receipt.SHA256 != r.SHA256 || receipt.Size != r.Size || receipt.ImportedAt.IsZero() {
		t.Fatalf("unexpected receipt: %+v", receipt)
	}
	if _, err := s.Confirm(session, p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("replay: %v", err)
	}
	evidence := namespace + "/demo/evidence"
	item := evidence + "/" + receipt.EvidenceID
	if got := tree(t, f.data); !reflect.DeepEqual(got, map[string]fs.FileMode{
		"": dirMode, "/adam-ai": dirMode, "/adam-ai/projects": dirMode, "/adam-ai/projects/" + key: dirMode,
		namespace: dirMode, namespace + "/demo": dirMode, evidence: dirMode, item: dirMode,
		item + "/artifact": 0600, item + "/metadata.json": 0600,
	}) {
		t.Fatalf("unexpected data tree: %v", got)
	}
	if got := tree(t, f.config.Workspace); !reflect.DeepEqual(got, map[string]fs.FileMode{"": dirMode, "/.git": dirMode, "/inventory.txt": 0600}) {
		t.Fatalf("workspace changed: %v", got)
	}
	for _, path := range []string{f.doc, f.data + item + "/artifact"} {
		b, err := os.ReadFile(path)
		must(t, err)
		if string(b) != fixture {
			t.Fatal("fixture changed")
		}
	}

	s.Close()
	reopened := open(t, f)
	ref := receipt.Reference
	if got, status := reopened.Verify(ref); got != receipt || status != core.IntegrityIntact {
		t.Fatalf("verified after reopen: %+v, %v", got, status)
	}
	for _, v := range []any{receipt, r} {
		out, err := json.Marshal(v)
		must(t, err)
		if strings.Contains(string(out), f.config.Home) || strings.Contains(string(out), f.data) || strings.Contains(string(out), strings.TrimSpace(fixture)) {
			t.Fatalf("unexpected absolute path or document bytes: %s", out)
		}
	}
	wrongHash := ref
	wrongHash.SHA256 = strings.Repeat("0", 64)
	if got, status := reopened.Verify(wrongHash); got != (projectdocs.Receipt{}) || status != core.IntegrityModified {
		t.Fatalf("foreign digest: %+v, %v", got, status)
	}
	must(t, os.WriteFile(f.data+item+"/artifact", []byte(strings.Replace(fixture, "only", "test", 1)), 0600))
	if got, status := reopened.Verify(ref); got != (projectdocs.Receipt{}) || status != core.IntegrityModified {
		t.Fatalf("tampering: %+v, %v", got, status)
	}
	must(t, os.WriteFile(f.data+item+"/artifact", []byte(fixture), 0600))
	meta := f.data + item + "/metadata.json"
	b, err = os.ReadFile(meta)
	must(t, err)
	must(t, os.WriteFile(meta, []byte(strings.Replace(string(b), "selected by the operator", "verified by the operator", 1)), 0600))
	if got, status := reopened.Verify(ref); got != (projectdocs.Receipt{}) || status != core.IntegrityInvalidMetadata {
		t.Fatalf("altered metadata: %+v, %v", got, status)
	}
}

func TestExplicitProjectSelection(t *testing.T) {
	f := setup(t)
	s := open(t, f)
	must(t, s.InitializeDemo())
	session := projectdocs.NewSession()
	for _, tt := range []struct {
		name string
		sel  projectdocs.Selection
		want error
	}{
		{"unregistered engagement", projectdocs.Selection{Document: projectdocs.Inventory, EngagementID: "missing"}, projectdocs.ErrEngagement},
		{"arbitrary path is not a document option", projectdocs.Selection{Document: projectdocs.Document(f.doc), EngagementID: "demo"}, projectdocs.ErrSelection},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if p, r, err := s.Select(session, tt.sel); p != nil || r != (projectdocs.Review{}) || !errors.Is(err, tt.want) {
				t.Fatalf("selection: %v, %+v, %v", p, r, err)
			}
			absent(t, f.data)
		})
	}
	must(t, os.WriteFile(f.doc, []byte(strings.Replace(fixture, "only", "test", 1)), 0600))
	if p, r, err := s.Select(session, pick()); p != nil || r != (projectdocs.Review{}) || !errors.Is(err, projectdocs.ErrSelection) {
		t.Fatalf("nonfixture content: %v, %+v, %v", p, r, err)
	}
	absent(t, f.data)
}

func TestProjectConfirmationFailsClosed(t *testing.T) {
	for _, tt := range []struct {
		name  string
		apply func(*testing.T, testProject, *projectdocs.Service, **projectdocs.Session, *projectdocs.Plan, *projectdocs.Review, *time.Time)
		want  error
	}{
		{"cancel", func(t *testing.T, _ testProject, s *projectdocs.Service, ui **projectdocs.Session, p *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			must(t, s.Cancel(*ui, p))
		}, projectdocs.ErrPlan},
		{"cancel with a different session consumes the original plan", func(t *testing.T, _ testProject, s *projectdocs.Service, ui **projectdocs.Session, p *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			if err := s.Cancel(projectdocs.NewSession(), p); !errors.Is(err, projectdocs.ErrPlan) {
				t.Fatalf("foreign cancel: %v", err)
			}
		}, projectdocs.ErrPlan},
		{"exactly at expiry", func(_ *testing.T, _ testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, r *projectdocs.Review, now *time.Time) {
			*now = r.ExpiresAt
		}, projectdocs.ErrPlan},
		{"different session", func(_ *testing.T, _ testProject, _ *projectdocs.Service, ui **projectdocs.Session, _ *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			*ui = projectdocs.NewSession()
		}, projectdocs.ErrPlan},
		{"changed selection", func(_ *testing.T, _ testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, r *projectdocs.Review, _ *time.Time) {
			r.Selection.Document = "different"
		}, projectdocs.ErrPlan},
		{"changed destination", func(_ *testing.T, _ testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, r *projectdocs.Review, _ *time.Time) {
			r.Selection.EngagementID = "different"
		}, projectdocs.ErrPlan},
		{"changed digest", func(_ *testing.T, _ testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, r *projectdocs.Review, _ *time.Time) {
			r.SHA256 = strings.Repeat("1", 64)
		}, projectdocs.ErrPlan},
		{"engagement record replaced with identical bytes", func(t *testing.T, f testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, r *projectdocs.Review, _ *time.Time) {
			replace(t, filepath.Join(f.state, "adam-ai", "projects", r.ProjectKey, "engagements", "demo.json"))
		}, projectdocs.ErrEngagement},
		{"source replaced with identical bytes", func(t *testing.T, f testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			replace(t, f.doc)
		}, projectdocs.ErrImport},
		{"source rewritten at the same size", func(t *testing.T, f testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			must(t, os.WriteFile(f.doc, []byte(strings.Replace(fixture, "only", "test", 1)), 0600))
		}, projectdocs.ErrImport},
		{"previously absent data root appeared", func(t *testing.T, f testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			must(t, os.Mkdir(f.data, 0700))
		}, projectdocs.ErrImport},
		{"workspace replaced with the same file", func(t *testing.T, f testProject, _ *projectdocs.Service, _ **projectdocs.Session, _ *projectdocs.Plan, _ *projectdocs.Review, _ *time.Time) {
			old := f.config.Workspace + "-old"
			must(t, os.Rename(f.config.Workspace, old))
			must(t, os.Mkdir(f.config.Workspace, 0700))
			must(t, os.Rename(filepath.Join(old, "inventory.txt"), f.doc))
		}, projectdocs.ErrEngagement},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := setup(t)
			now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
			f.config.Now = func() time.Time { return now }
			s := open(t, f)
			must(t, s.InitializeDemo())
			ui := projectdocs.NewSession()
			originalUI := ui
			p, r := selectPlan(t, s, ui)
			original := r
			tt.apply(t, f, s, &ui, p, &r, &now)
			if got, err := s.Confirm(ui, p, r); got != (projectdocs.Receipt{}) || !errors.Is(err, tt.want) {
				t.Fatalf("confirmation: %+v, %v; want %v", got, err, tt.want)
			}
			if _, err := s.Confirm(originalUI, p, original); !errors.Is(err, projectdocs.ErrPlan) {
				t.Fatalf("consumed plan was accepted again: %v", err)
			}
			if tt.name == "previously absent data root appeared" {
				absent(t, filepath.Join(f.data, "adam-ai"))
			} else {
				absent(t, f.data)
			}
		})
	}
}

func TestProjectConfirmationImmediatelyBeforeExpiry(t *testing.T) {
	f := setup(t)
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	f.config.Now = func() time.Time { return now }
	s := open(t, f)
	must(t, s.InitializeDemo())
	ui := projectdocs.NewSession()
	p, r := selectPlan(t, s, ui)
	if want := now.Add(2 * time.Minute); !r.ExpiresAt.Equal(want) {
		t.Fatalf("expires at %s, want %s", r.ExpiresAt, want)
	}
	now = r.ExpiresAt.Add(-time.Nanosecond)
	receipt, err := s.Confirm(ui, p, r)
	must(t, err)
	if got, status := s.Verify(receipt.Reference); got != receipt || status != core.IntegrityIntact {
		t.Fatalf("confirmation before expiry was not verifiable: %+v, %v", got, status)
	}
}

func replace(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	must(t, err)
	must(t, os.WriteFile(path+".replacement", b, 0600))
	must(t, os.Rename(path+".replacement", path))
}

func TestSameEngagementCannotCrossProjects(t *testing.T) {
	f := setup(t)
	a := open(t, f)
	must(t, a.InitializeDemo())
	g := f
	g.config.Workspace += "-second"
	must(t, os.Mkdir(g.config.Workspace, 0700))
	must(t, os.WriteFile(filepath.Join(g.config.Workspace, "inventory.txt"), []byte(fixture), 0600))
	b := open(t, g)
	ui := projectdocs.NewSession()
	if _, _, err := b.Select(ui, pick()); !errors.Is(err, projectdocs.ErrEngagement) {
		t.Fatalf("second project borrowed registration: %v", err)
	}
	must(t, b.InitializeDemo())
	p, r := selectPlan(t, a, ui)
	if _, err := b.Confirm(ui, p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("second project accepted first project's plan: %v", err)
	}
	receipt, err := a.Confirm(ui, p, r)
	must(t, err)
	ref := receipt.Reference
	if got, state := b.Verify(ref); got != (projectdocs.Receipt{}) || state != core.IntegrityUnverifiable {
		t.Fatalf("foreign project receipt: %+v, %v", got, state)
	}
	p, r = selectPlan(t, b, ui)
	absent(t, filepath.Join(f.data, "adam-ai", "projects", r.ProjectKey))
	other, err := b.Confirm(ui, p, r)
	must(t, err)
	if other.ProjectKey == receipt.ProjectKey || other.EvidenceID == receipt.EvidenceID {
		t.Fatal("project/evidence identity crossed")
	}
}

func TestExistingProjectDataRootReplacement(t *testing.T) {
	f := setup(t)
	must(t, os.Mkdir(f.data, 0700))
	s := open(t, f)
	must(t, s.InitializeDemo())
	ui := projectdocs.NewSession()
	p, r := selectPlan(t, s, ui)
	must(t, os.Rename(f.data, f.data+"-old"))
	must(t, os.Mkdir(f.data, 0700))
	if got, err := s.Confirm(ui, p, r); got != (projectdocs.Receipt{}) || !errors.Is(err, projectdocs.ErrImport) {
		t.Fatalf("confirmation followed the replacement: %+v, %v", got, err)
	}
	absent(t, filepath.Join(f.data, "adam-ai"))
	absent(t, filepath.Join(f.data+"-old", "adam-ai"))
}
