package projectdocs_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
)

const draftJSON = `{
  "ID": "acme-web",
  "Name": "ACME web review",
  "Client": "ACME",
  "Objectives": "Review the customer portal",
  "Reference": "SOW-42",
  "Window": {"Start": "2030-01-01T00:00:00Z", "End": "2030-02-01T00:00:00Z"},
  "Scope": {"Include": ["portal.acme.example"], "Exclude": []},
  "Rules": {"Allowed": ["review"], "Prohibited": [], "Restrictions": [], "Limits": [], "Approvals": [],
            "Work": {"Start": "2030-01-01T08:00:00Z", "End": "2030-01-31T18:00:00Z"}}
}`

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func workProject(t *testing.T) (testProject, *clock, string) {
	t.Helper()
	f := setup(t)
	c := &clock{time.Date(2030, 1, 2, 9, 0, 0, 0, time.UTC)}
	f.config.Now = c.now
	work := filepath.Join(f.config.Workspace, "adam-work")
	must(t, os.MkdirAll(filepath.Join(work, "findings"), 0700))
	return f, c, work
}

func write(t *testing.T, path, text string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0700))
	must(t, os.WriteFile(path, []byte(text), 0600))
}

func register(t *testing.T, s *projectdocs.Service, approve bool) core.Engagement {
	t.Helper()
	session := projectdocs.NewSession()
	p, r, err := s.SelectRegistration(session)
	must(t, err)
	e, err := s.ConfirmRegistration(session, p, r, approve)
	must(t, err)
	return e
}

func archive(t *testing.T, s *projectdocs.Service, a projectdocs.Archive) projectdocs.Record {
	t.Helper()
	session := projectdocs.NewSession()
	p, r, err := s.SelectArchive(session, a)
	must(t, err)
	rec, err := s.ConfirmArchive(session, p, r)
	must(t, err)
	return rec
}

func TestRegisterDraftEngagementFromAdamWork(t *testing.T) {
	f, _, work := workProject(t)
	s := open(t, f)
	if _, _, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrDraft) {
		t.Fatalf("missing draft: %v", err)
	}
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	session := projectdocs.NewSession()
	p, r, err := s.SelectRegistration(session)
	must(t, err)
	if r.Engagement.ID != "acme-web" || r.Engagement.Status != "draft" || len(r.SHA256) != 64 {
		t.Fatalf("review: %+v", r)
	}
	absent(t, f.state) // Selection writes nothing.
	e, err := s.ConfirmRegistration(session, p, r, false)
	must(t, err)
	if e.Status != "draft" || e.Authorization != "absent" {
		t.Fatalf("draft registration: %+v", e)
	}
	list, err := s.Engagements()
	must(t, err)
	if len(list) != 1 || list[0].ID != "acme-web" || list[0].Status != "draft" {
		t.Fatalf("engagements: %+v", list)
	}
	if _, _, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrDraft) {
		t.Fatalf("registered twice: %v", err)
	}
}

func TestApprovalRequiresReferenceAndUnchangedDraft(t *testing.T) {
	f, _, work := workProject(t)
	s := open(t, f)
	draft := filepath.Join(work, "engagement.json")
	write(t, draft, strings.Replace(draftJSON, `"Reference": "SOW-42",`, "", 1))
	session := projectdocs.NewSession()
	p, r, err := s.SelectRegistration(session)
	must(t, err)
	if _, err := s.ConfirmRegistration(session, p, r, true); !errors.Is(err, projectdocs.ErrDraft) {
		t.Fatalf("approved without reference: %v", err)
	}
	write(t, draft, draftJSON)
	session = projectdocs.NewSession()
	p, r, err = s.SelectRegistration(session)
	must(t, err)
	write(t, draft, strings.Replace(draftJSON, "ACME web review", "Changed", 1))
	if _, err := s.ConfirmRegistration(session, p, r, true); !errors.Is(err, projectdocs.ErrDraft) {
		t.Fatalf("changed draft registered: %v", err)
	}
	if list, _ := s.Engagements(); len(list) != 0 {
		t.Fatalf("unexpected registration: %+v", list)
	}
}

func TestDraftParsingIsStrict(t *testing.T) {
	for name, text := range map[string]string{
		"unknown key":   strings.Replace(draftJSON, `"Client"`, `"Owner": "x", "Client"`, 1),
		"duplicate key": strings.Replace(draftJSON, `"Client": "ACME",`, `"Client": "ACME", "client": "Other",`, 1),
		"reserved demo": strings.Replace(draftJSON, `"acme-web"`, `"demo"`, 1),
		"trailing data": draftJSON + "{}",
		"bad timestamp": strings.Replace(draftJSON, "2030-01-01T00:00:00Z", "2030-01-01 00:00", 1),
		"empty scope":   strings.Replace(draftJSON, `["portal.acme.example"]`, `[]`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			f, _, work := workProject(t)
			write(t, filepath.Join(work, "engagement.json"), text)
			if _, _, err := open(t, f).SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrDraft) {
				t.Fatalf("accepted: %v", err)
			}
		})
	}
}

func TestArchiveRequiresApprovedEngagement(t *testing.T) {
	f, _, work := workProject(t)
	s := open(t, f)
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	register(t, s, false)
	write(t, filepath.Join(work, "findings", "h01.md"), "# H-01\n")
	_, _, err := s.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindFinding, Path: "adam-work/findings/h01.md"})
	if !errors.Is(err, projectdocs.ErrNotApproved) {
		t.Fatalf("draft engagement accepted work: %v", err)
	}
	if _, _, err := s.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{EngagementID: "demo", Kind: projectdocs.KindEvidence, Path: "adam-work/findings/h01.md"}); !errors.Is(err, projectdocs.ErrEngagement) {
		t.Fatalf("demo accepted work: %v", err)
	}
	absent(t, filepath.Join(f.data, "adam-ai"))
}

func TestArchiveEvidenceFindingAndReport(t *testing.T) {
	f, c, work := workProject(t)
	s := open(t, f)
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	register(t, s, true)
	write(t, filepath.Join(work, "evidence", "headers.txt"), "Set-Cookie: sid=[redacted]\n")
	write(t, filepath.Join(work, "findings", "h01.md"), "# H-01 · Private note returned\n")
	write(t, filepath.Join(work, "reports", "report.md"), "# Report\n\nSee H-01.\n")
	write(t, filepath.Join(work, "findings", "h02.txt"), "not markdown")
	write(t, filepath.Join(work, "resume", "old.md"), "# copy\n")
	write(t, filepath.Join(f.config.Workspace, "outside.md"), "# outside\n")

	for _, bad := range []projectdocs.Archive{
		{EngagementID: "acme-web", Kind: projectdocs.KindFinding, Path: "adam-work/findings/h02.txt"},
		{EngagementID: "acme-web", Kind: projectdocs.KindReport, Path: "adam-work/resume/old.md"},
		{EngagementID: "acme-web", Kind: projectdocs.KindReport, Path: "outside.md"},
		{EngagementID: "acme-web", Kind: projectdocs.KindReport, Path: "adam-work/../outside.md"},
		{EngagementID: "acme-web", Kind: "note", Path: "adam-work/findings/h01.md"},
	} {
		if _, _, err := s.SelectArchive(projectdocs.NewSession(), bad); !errors.Is(err, projectdocs.ErrSource) {
			t.Fatalf("%+v accepted: %v", bad, err)
		}
	}

	ev := archive(t, s, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindEvidence, Path: "adam-work/evidence/headers.txt"})
	fi := archive(t, s, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindFinding, Path: "adam-work/findings/h01.md"})
	re := archive(t, s, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindReport, Path: "adam-work/reports/report.md"})
	if ev.Kind != projectdocs.KindEvidence || fi.Kind != projectdocs.KindFinding || re.Kind != projectdocs.KindReport || fi.Name != "h01.md" {
		t.Fatalf("records: %+v %+v %+v", ev, fi, re)
	}

	// A file changed after review is never published.
	session := projectdocs.NewSession()
	p, r, err := s.SelectArchive(session, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindReport, Path: "adam-work/reports/report.md"})
	must(t, err)
	write(t, filepath.Join(work, "reports", "report.md"), "# Report v2\n")
	if _, err := s.ConfirmArchive(session, p, r); err == nil {
		t.Fatal("changed source archived")
	}
	// An expired review is never published.
	session = projectdocs.NewSession()
	p, r, err = s.SelectArchive(session, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindReport, Path: "adam-work/reports/report.md"})
	must(t, err)
	c.t = c.t.Add(3 * time.Minute)
	if _, err := s.ConfirmArchive(session, p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("expired review: %v", err)
	}

	records, err := s.Records("acme-web")
	must(t, err)
	if len(records) != 3 {
		t.Fatalf("records: %+v", records)
	}
	for _, rec := range records {
		if rec.Integrity != core.IntegrityIntact {
			t.Fatalf("not intact: %+v", rec)
		}
	}
	artifact := filepath.Join(f.data, "adam-ai", "projects", fi.ProjectKey, "engagements", "acme-web", "evidence", fi.EvidenceID, "artifact")
	must(t, os.Chmod(artifact, 0600))
	must(t, os.WriteFile(artifact, []byte("# tampered\n"), 0600))
	records, err = s.Records("acme-web")
	must(t, err)
	modified := 0
	for _, rec := range records {
		if rec.EvidenceID == fi.EvidenceID && rec.Integrity == core.IntegrityModified {
			modified++
		}
	}
	if modified != 1 {
		t.Fatalf("tampering not reported: %+v", records)
	}
}

func TestResumeExportsVerifiedMarkdownToWorkspace(t *testing.T) {
	f, _, work := workProject(t)
	s := open(t, f)
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	register(t, s, true)
	write(t, filepath.Join(work, "evidence", "headers.txt"), "Set-Cookie: sid=[redacted]\n")
	write(t, filepath.Join(work, "findings", "h01.md"), "# H-01\n")
	ev := archive(t, s, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindEvidence, Path: "adam-work/evidence/headers.txt"})
	fi := archive(t, s, projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindFinding, Path: "adam-work/findings/h01.md"})

	// A new session (new Service) recovers the work from the local store.
	s.Close()
	s = open(t, f)
	session := projectdocs.NewSession()
	p, r, err := s.SelectResume(session, "acme-web")
	must(t, err)
	if r.Copies != 1 || len(r.Records) != 2 || r.Directory != "adam-work/resume/acme-web-20300102T090000Z" {
		t.Fatalf("resume review: %+v", r)
	}
	absent(t, filepath.Join(work, "resume"))
	if _, _, err := s.SelectResume(projectdocs.NewSession(), "acme-web"); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("second live plan: %v", err)
	}
	dir, err := s.ConfirmResume(session, p, r)
	must(t, err)
	got := filepath.Join(f.config.Workspace, dir)
	index, err := os.ReadFile(filepath.Join(got, "index.md"))
	must(t, err)
	for _, want := range []string{"# Resume · acme-web", ev.EvidenceID, fi.EvidenceID, "| finding | h01.md |", "Findings remain candidates"} {
		if !strings.Contains(string(index), want) {
			t.Fatalf("index lacks %q:\n%s", want, index)
		}
	}
	copied, err := os.ReadFile(filepath.Join(got, fi.EvidenceID+"-h01.md"))
	must(t, err)
	if string(copied) != "# H-01\n" {
		t.Fatalf("copy: %q", copied)
	}
	absent(t, filepath.Join(got, ev.EvidenceID+"-headers.txt"))
	if info, err := os.Stat(got); err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("resume directory mode: %v %v", info, err)
	}
	// Resume copies are not archivable sources.
	if _, _, err := s.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindFinding, Path: dir + "/" + fi.EvidenceID + "-h01.md"}); !errors.Is(err, projectdocs.ErrSource) {
		t.Fatalf("resume copy archived: %v", err)
	}
}

func TestEngagementWorkStaysInItsProject(t *testing.T) {
	f, _, work := workProject(t)
	s := open(t, f)
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	register(t, s, true)
	second := f
	second.config.Workspace = filepath.Join(filepath.Dir(f.config.Workspace), "second")
	must(t, os.MkdirAll(filepath.Join(second.config.Workspace, "adam-work"), 0700))
	write(t, filepath.Join(second.config.Workspace, "adam-work", "e.txt"), "x\n")
	other := open(t, second)
	if list, err := other.Engagements(); err != nil || len(list) != 0 {
		t.Fatalf("engagement crossed projects: %+v %v", list, err)
	}
	if _, _, err := other.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindEvidence, Path: "adam-work/e.txt"}); !errors.Is(err, projectdocs.ErrEngagement) {
		t.Fatalf("archived into another project's engagement: %v", err)
	}
	if _, err := other.Records("acme-web"); !errors.Is(err, projectdocs.ErrEngagement) {
		t.Fatalf("records crossed projects: %v", err)
	}
}

func TestCandidatesListAdamWorkOnly(t *testing.T) {
	f, _, work := workProject(t)
	write(t, filepath.Join(work, "findings", "h01.md"), "# H-01\n")
	write(t, filepath.Join(work, "resume", "x", "copy.md"), "# copy\n")
	write(t, filepath.Join(work, "shared.md"), "# shared\n")
	must(t, os.Chmod(filepath.Join(work, "shared.md"), 0664))
	write(t, filepath.Join(f.config.Workspace, "notes.md"), "# outside\n")
	list, truncated, err := open(t, f).Candidates()
	must(t, err)
	if truncated || len(list) != 2 || list[0].Path != "adam-work/findings/h01.md" || !list[0].Safe || list[1].Path != "adam-work/shared.md" || list[1].Safe {
		t.Fatalf("candidates: %+v", list)
	}
}
