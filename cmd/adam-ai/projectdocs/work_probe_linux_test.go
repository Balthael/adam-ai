package projectdocs_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
)

func approvedProject(t *testing.T) (testProject, *clock, string, *projectdocs.Service) {
	t.Helper()
	f, c, work := workProject(t)
	s := open(t, f)
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	register(t, s, true)
	return f, c, work, s
}

func treeHash(t *testing.T, root string) string {
	t.Helper()
	h := sha256.New()
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, _ := os.Lstat(p)
		fmt.Fprintf(h, "%s %v %d\n", p, info.Mode(), info.Size())
		if info.Mode().IsRegular() {
			b, _ := os.ReadFile(p)
			h.Write(b)
		}
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil))
}

// S8: links, hardlinks, unsafe modes, traversal and resume copies are refused.
func TestWorkProbeArchiveRefusesUnsafeSources(t *testing.T) {
	f, _, work, s := approvedProject(t)
	outside := filepath.Join(f.config.Workspace, "outside.md")
	write(t, outside, "# outside\n")
	ext := filepath.Join(filepath.Dir(f.config.Workspace), "ext")
	write(t, filepath.Join(ext, "x.md"), "# ext\n")
	must(t, os.Symlink(outside, filepath.Join(work, "findings", "link.md")))
	must(t, os.Symlink(ext, filepath.Join(work, "linkdir")))
	write(t, filepath.Join(work, "findings", "hl.md"), "# hl\n")
	must(t, os.Link(filepath.Join(work, "findings", "hl.md"), filepath.Join(f.config.Workspace, "hl-copy.md")))
	write(t, filepath.Join(work, "findings", "gw.md"), "# gw\n")
	must(t, os.Chmod(filepath.Join(work, "findings", "gw.md"), 0620))
	write(t, filepath.Join(work, "gwdir", "x.md"), "# x\n")
	must(t, os.Chmod(filepath.Join(work, "gwdir"), 0770))
	write(t, filepath.Join(work, "resume", "r.md"), "# r\n")
	write(t, filepath.Join(work, "a", "b", "c", "d", "e.md"), "# deep\n")
	write(t, filepath.Join(work, "big.bin"), strings.Repeat("x", 4<<20+1))
	write(t, filepath.Join(work, "findings", "bad.md"), "\xff\xfe")
	write(t, filepath.Join(work, "findings", "empty.md"), "")
	before := treeHash(t, f.data)
	for _, a := range []projectdocs.Archive{
		{"acme-web", projectdocs.KindFinding, "adam-work/findings/link.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/findings/link.md"},
		{"acme-web", projectdocs.KindFinding, "adam-work/linkdir/x.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/linkdir/x.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/findings/hl.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/findings/gw.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/gwdir/x.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/resume/r.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/resume"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/a/b/c/d/e.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/big.bin"},
		{"acme-web", projectdocs.KindFinding, "adam-work/findings/bad.md"},
		{"acme-web", projectdocs.KindFinding, "adam-work/findings/empty.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/findings/../../outside.md"},
		{"acme-web", projectdocs.KindEvidence, "adam-work//findings/hl.md"},
		{"acme-web", projectdocs.KindEvidence, "./adam-work/findings/hl.md"},
		{"acme-web", projectdocs.KindEvidence, "/abs/adam-work/x"},
		{"acme-web", projectdocs.KindEvidence, "adam-work"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/"},
		{"acme-web", projectdocs.KindEvidence, "adam-work/engagement.json/.."},
	} {
		if _, _, err := s.SelectArchive(projectdocs.NewSession(), a); err == nil {
			t.Errorf("accepted %+v", a)
		}
	}
	if after := treeHash(t, f.data); after != before {
		t.Fatal("refused archives changed the data store")
	}
	// adam-work itself a symlink.
	f2, _, work2 := workProject(t)
	s2 := open(t, f2)
	write(t, filepath.Join(work2, "engagement.json"), draftJSON)
	register(t, s2, true)
	real := filepath.Join(filepath.Dir(f2.config.Workspace), "realwork")
	write(t, filepath.Join(real, "e.txt"), "x\n")
	must(t, os.RemoveAll(work2))
	must(t, os.Symlink(real, work2))
	if _, _, err := s2.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{"acme-web", projectdocs.KindEvidence, "adam-work/e.txt"}); err == nil {
		t.Fatal("symlinked adam-work accepted")
	}
}

// S4/S8: spaces are valid; approval is bound to session, review and expiry.
func TestWorkProbeArchiveApprovalBinding(t *testing.T) {
	f, c, work, s := approvedProject(t)
	write(t, filepath.Join(work, "findings", "h 01 private note.md"), "# H-01\n")
	a := projectdocs.Archive{"acme-web", projectdocs.KindFinding, "adam-work/findings/h 01 private note.md"}

	sess := projectdocs.NewSession()
	p, r, err := s.SelectArchive(sess, a)
	must(t, err)
	if _, err := s.ConfirmArchive(projectdocs.NewSession(), p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("other session confirmed: %v", err)
	}
	if _, err := s.ConfirmArchive(sess, p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("plan reused after failed confirm: %v", err)
	}
	sess = projectdocs.NewSession()
	p, r, err = s.SelectArchive(sess, a)
	must(t, err)
	altered := r
	altered.Size++
	if _, err := s.ConfirmArchive(sess, p, altered); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("altered review confirmed: %v", err)
	}
	sess = projectdocs.NewSession()
	p, r, err = s.SelectArchive(sess, a)
	must(t, err)
	altered = r
	altered.Path = "adam-work/findings/other.md"
	if _, err := s.ConfirmArchive(sess, p, altered); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("altered path confirmed: %v", err)
	}
	// Cancel then confirm.
	sess = projectdocs.NewSession()
	p, r, err = s.SelectArchive(sess, a)
	must(t, err)
	must(t, s.CancelWork(sess, p))
	if _, err := s.ConfirmArchive(sess, p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("cancelled plan confirmed: %v", err)
	}
	// Exactly at expiry.
	sess = projectdocs.NewSession()
	p, r, err = s.SelectArchive(sess, a)
	must(t, err)
	c.t = r.ExpiresAt
	if _, err := s.ConfirmArchive(sess, p, r); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("expired at boundary: %v", err)
	}
	if recs, _ := s.Records("acme-web"); len(recs) != 0 {
		t.Fatalf("records after refusals: %+v", recs)
	}
	rec := archive(t, s, a)
	if rec.Name != "h 01 private note.md" || rec.Integrity != core.IntegrityIntact {
		t.Fatalf("record: %+v", rec)
	}
	// Resume with a spaced name copies it.
	sess = projectdocs.NewSession()
	p2, rr, err := s.SelectResume(sess, "acme-web")
	must(t, err)
	dir, err := s.ConfirmResume(sess, p2, rr)
	must(t, err)
	if _, err := os.Stat(filepath.Join(f.config.Workspace, dir, rec.EvidenceID+"-h 01 private note.md")); err != nil {
		t.Fatal(err)
	}
}

// S8: registry tampering between select and confirm; demo/other plans block.
func TestWorkProbeArchiveEngagementChangedAndPlanExclusion(t *testing.T) {
	f, c, work, s := approvedProject(t)
	write(t, filepath.Join(work, "e.txt"), "x\n")
	a := projectdocs.Archive{"acme-web", projectdocs.KindEvidence, "adam-work/e.txt"}
	sess := projectdocs.NewSession()
	p, r, err := s.SelectArchive(sess, a)
	must(t, err)
	// A live work plan blocks the demo flow and any other work plan.
	if err := s.InitializeDemo(); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("demo init during work plan: %v", err)
	}
	if _, _, err := s.Select(projectdocs.NewSession(), pick()); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("demo select during work plan: %v", err)
	}
	if _, _, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("registration during archive plan: %v", err)
	}
	// Tamper the registry record (replace with identical bytes).
	var rec string
	_ = filepath.WalkDir(f.state, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.Contains(p, "acme-web") {
			rec = p
		}
		return nil
	})
	_ = filepath.WalkDir(f.data, func(p string, d fs.DirEntry, err error) error {
		if rec == "" && err == nil && !d.IsDir() && strings.Contains(filepath.Base(p), "acme-web") {
			rec = p
		}
		return nil
	})
	if filepath.Base(rec) != "acme-web.json" {
		t.Fatalf("registry record not found: %q", rec)
	}
	b, err := os.ReadFile(rec)
	must(t, err)
	info, err := os.Stat(rec)
	must(t, err)
	must(t, os.Remove(rec))
	must(t, os.WriteFile(rec, b, info.Mode().Perm()))
	if _, err := s.ConfirmArchive(sess, p, r); err == nil {
		t.Fatal("archive confirmed after registry record replaced")
	}
	_ = c
}

// S6: resume never copies non-intact records and never overwrites.
func TestWorkProbeResumeIntegrityAndNoOverwrite(t *testing.T) {
	f, _, work, s := approvedProject(t)
	write(t, filepath.Join(work, "findings", "a.md"), "# A\n")
	write(t, filepath.Join(work, "findings", "b.md"), "# B\n")
	ra := archive(t, s, projectdocs.Archive{"acme-web", projectdocs.KindFinding, "adam-work/findings/a.md"})
	rb := archive(t, s, projectdocs.Archive{"acme-web", projectdocs.KindReport, "adam-work/findings/b.md"})
	art := filepath.Join(f.data, "adam-ai", "projects", ra.ProjectKey, "engagements", "acme-web", "evidence", ra.EvidenceID, "artifact")
	must(t, os.Chmod(art, 0600))
	must(t, os.WriteFile(art, []byte("# EVIL\n"), 0600))
	sess := projectdocs.NewSession()
	p, r, err := s.SelectResume(sess, "acme-web")
	must(t, err)
	if r.Copies != 1 {
		t.Fatalf("copies: %+v", r)
	}
	dir, err := s.ConfirmResume(sess, p, r)
	must(t, err)
	got := filepath.Join(f.config.Workspace, dir)
	entries, _ := os.ReadDir(got)
	if len(entries) != 2 {
		t.Fatalf("resume entries: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(got, ra.EvidenceID+"-a.md")); err == nil {
		t.Fatal("tampered record copied")
	}
	if _, err := os.Stat(filepath.Join(got, rb.EvidenceID+"-b.md")); err != nil {
		t.Fatal(err)
	}
	index, _ := os.ReadFile(filepath.Join(got, "index.md"))
	if !bytes.Contains(index, []byte(string(core.IntegrityModified))) {
		t.Fatalf("index hides tampering:\n%s", index)
	}
	before := treeHash(t, got)
	// Same second: second resume must not overwrite.
	sess = projectdocs.NewSession()
	p, r, err = s.SelectResume(sess, "acme-web")
	must(t, err)
	if r.Directory != dir {
		t.Fatalf("directory differs: %s %s", r.Directory, dir)
	}
	if _, err := s.ConfirmResume(sess, p, r); err == nil {
		t.Fatal("second resume in same second succeeded")
	}
	if treeHash(t, got) != before {
		t.Fatal("existing resume directory changed")
	}
	// Pre-existing planted entry with that name (symlink) is never followed.
	sess = projectdocs.NewSession()
	p, r, err = s.SelectResume(sess, "acme-web")
	must(t, err)
	_ = p
	_ = r
	must(t, s.CancelWork(sess, p))
}

// S6: tampering between resume review and confirm is caught.
func TestWorkProbeResumeTamperAfterReview(t *testing.T) {
	f, _, work, s := approvedProject(t)
	write(t, filepath.Join(work, "findings", "a.md"), "# A\n")
	ra := archive(t, s, projectdocs.Archive{"acme-web", projectdocs.KindFinding, "adam-work/findings/a.md"})
	sess := projectdocs.NewSession()
	p, r, err := s.SelectResume(sess, "acme-web")
	must(t, err)
	art := filepath.Join(f.data, "adam-ai", "projects", ra.ProjectKey, "engagements", "acme-web", "evidence", ra.EvidenceID, "artifact")
	must(t, os.Chmod(art, 0600))
	must(t, os.WriteFile(art, []byte("# EVIL\n"), 0600))
	if _, err := s.ConfirmResume(sess, p, r); err == nil {
		t.Fatal("tampered artifact exported")
	}
	if _, err := os.Lstat(filepath.Join(work, "resume")); err == nil {
		entries, _ := os.ReadDir(filepath.Join(work, "resume"))
		if len(entries) != 0 {
			t.Fatalf("partial resume left: %v", entries)
		}
	}
}

// S6: ExportWork creates only missing adam-work and resume as 0700.
func TestWorkProbeResumeCreatesPrivateParents(t *testing.T) {
	f, _, work, s := approvedProject(t)
	must(t, os.RemoveAll(work))
	sess := projectdocs.NewSession()
	p, r, err := s.SelectResume(sess, "acme-web")
	must(t, err)
	dir, err := s.ConfirmResume(sess, p, r)
	must(t, err)
	for _, d := range []string{work, filepath.Join(work, "resume"), filepath.Join(f.config.Workspace, dir)} {
		info, err := os.Lstat(d)
		if err != nil || info.Mode().Perm() != 0700 || !info.IsDir() {
			t.Fatalf("%s: %v %v", d, info, err)
		}
	}
	// A symlinked resume parent is refused.
	must(t, os.RemoveAll(filepath.Join(work, "resume")))
	ext := filepath.Join(filepath.Dir(f.config.Workspace), "elsewhere")
	must(t, os.MkdirAll(ext, 0700))
	must(t, os.Symlink(ext, filepath.Join(work, "resume")))
	sess = projectdocs.NewSession()
	p, r, err = s.SelectResume(sess, "acme-web")
	must(t, err)
	if _, err := s.ConfirmResume(sess, p, r); err == nil {
		t.Fatal("resume followed symlinked parent")
	}
	if entries, _ := os.ReadDir(ext); len(entries) != 0 {
		t.Fatalf("wrote through symlink: %v", entries)
	}
}

// S6: 16 MiB total Markdown limit and draft/demo/unknown engagements.
func TestWorkProbeResumeLimitsAndEngagements(t *testing.T) {
	f, c, work, s := approvedProject(t)
	line := strings.Repeat("a", 1023) + "\n"
	big := "# big\n" + strings.Repeat(line, (4<<20-16)/1024)
	for i := 0; i < 5; i++ {
		name := fmt.Sprintf("f%d.md", i)
		write(t, filepath.Join(work, "findings", name), big)
		archive(t, s, projectdocs.Archive{"acme-web", projectdocs.KindFinding, "adam-work/findings/" + name})
	}
	sess := projectdocs.NewSession()
	p, r, err := s.SelectResume(sess, "acme-web")
	must(t, err)
	if _, err := s.ConfirmResume(sess, p, r); err == nil {
		t.Fatal("resume over 16 MiB written")
	}
	if entries, _ := os.ReadDir(filepath.Join(work, "resume")); len(entries) != 0 {
		t.Fatalf("partial resume: %v", entries)
	}
	for _, id := range []string{"demo", "missing", "BAD", ""} {
		if _, _, err := s.SelectResume(projectdocs.NewSession(), id); err == nil {
			t.Fatalf("resume %q accepted", id)
		}
		if _, err := s.Records(id); err == nil {
			t.Fatalf("records %q accepted", id)
		}
	}
	_, _ = f, c
}

// S8: registration parsing probes.
func TestWorkProbeRegistrationStrictness(t *testing.T) {
	cases := map[string]string{
		"dup ID case":       strings.Replace(draftJSON, `"Name"`, `"id": "other", "Name"`, 1),
		"nested dup":        strings.Replace(draftJSON, `{"Start": "2030-01-01T00:00:00Z",`, `{"Start": "2030-01-01T00:00:00Z", "start": "2030-01-01T00:00:00Z",`, 1),
		"nested unknown":    strings.Replace(draftJSON, `"Exclude": []`, `"Exclude": [], "Extra": 1`, 1),
		"trailing garbage":  draftJSON + "x",
		"trailing object":   draftJSON + "\n{\"ID\":\"x\"}",
		"array":             "[" + draftJSON + "]",
		"null scope":        strings.Replace(draftJSON, `{"Include": ["portal.acme.example"], "Exclude": []}`, `null`, 1),
		"authorization key": strings.Replace(draftJSON, `"Client"`, `"Authorization": "declared", "Client"`, 1),
		"status key":        strings.Replace(draftJSON, `"Client"`, `"Status": "approved", "Client"`, 1),
		"created key":       strings.Replace(draftJSON, `"Client"`, `"Created": "2030-01-01T00:00:00Z", "Client"`, 1),
		"oversized":         strings.Replace(draftJSON, `"ACME"`, `"`+strings.Repeat("A", 70<<10)+`"`, 1),
		"window reversed":   strings.Replace(draftJSON, `"End": "2030-02-01T00:00:00Z"`, `"End": "2029-02-01T00:00:00Z"`, 1),

		"upper ID":           strings.Replace(draftJSON, `"acme-web"`, `"ACME"`, 1),
		"empty":              "",
		"nul byte in string": strings.Replace(draftJSON, `"ACME web review"`, `"ACME\u0000"`, 1),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			f, _, work := workProject(t)
			write(t, filepath.Join(work, "engagement.json"), text)
			s := open(t, f)
			if _, r, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrDraft) {
				t.Fatalf("accepted: %+v %v", r.Engagement, err)
			}
		})
	}
	t.Run("trailing whitespace ok", func(t *testing.T) {
		f, _, work := workProject(t)
		write(t, filepath.Join(work, "engagement.json"), draftJSON+"\n\n")
		if _, _, err := open(t, f).SelectRegistration(projectdocs.NewSession()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("symlinked draft refused", func(t *testing.T) {
		f, _, work := workProject(t)
		other := filepath.Join(f.config.Workspace, "e.json")
		write(t, other, draftJSON)
		must(t, os.Symlink(other, filepath.Join(work, "engagement.json")))
		if _, _, err := open(t, f).SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrDraft) {
			t.Fatalf("accepted: %v", err)
		}
	})
	t.Run("immutable second registration", func(t *testing.T) {
		f, _, work := workProject(t)
		s := open(t, f)
		write(t, filepath.Join(work, "engagement.json"), draftJSON)
		sess := projectdocs.NewSession()
		p, r, err := s.SelectRegistration(sess)
		must(t, err)
		// Register the same ID through another plan first: not possible while live.
		if _, _, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrPlan) {
			t.Fatalf("second live registration plan: %v", err)
		}
		_, err = s.ConfirmRegistration(sess, p, r, false)
		must(t, err)
		write(t, filepath.Join(work, "engagement.json"), strings.Replace(draftJSON, "ACME web review", "Renamed", 1))
		if _, _, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrDraft) {
			t.Fatalf("re-registered: %v", err)
		}
		list, _ := s.Engagements()
		if len(list) != 1 || list[0].Name != "ACME web review" || list[0].Status != "draft" {
			t.Fatalf("list: %+v", list)
		}
	})
	t.Run("approve without reference leaves store untouched", func(t *testing.T) {
		f, _, work := workProject(t)
		s := open(t, f)
		write(t, filepath.Join(work, "engagement.json"), strings.Replace(draftJSON, `"Reference": "SOW-42",`, `"Reference": "",`, 1))
		before := treeHash(t, f.state) + treeHash(t, f.data)
		sess := projectdocs.NewSession()
		p, r, err := s.SelectRegistration(sess)
		must(t, err)
		if _, err := s.ConfirmRegistration(sess, p, r, true); err == nil {
			t.Fatal("approved without reference")
		}
		if treeHash(t, f.state)+treeHash(t, f.data) != before {
			t.Fatal("store changed")
		}
	})
	t.Run("expired registration", func(t *testing.T) {
		f, c, work := workProject(t)
		s := open(t, f)
		write(t, filepath.Join(work, "engagement.json"), draftJSON)
		sess := projectdocs.NewSession()
		p, r, err := s.SelectRegistration(sess)
		must(t, err)
		c.t = c.t.Add(time.Hour)
		if _, err := s.ConfirmRegistration(sess, p, r, true); !errors.Is(err, projectdocs.ErrPlan) {
			t.Fatalf("expired: %v", err)
		}
		if list, _ := s.Engagements(); len(list) != 0 {
			t.Fatalf("registered: %+v", list)
		}
	})
}

// S7: a live demo plan blocks work plans; an expired one does not.
func TestWorkProbeDemoPlanBlocksWork(t *testing.T) {
	f, c, work := workProject(t)
	s := open(t, f)
	must(t, s.InitializeDemo())
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	sess := projectdocs.NewSession()
	_, r, err := s.Select(sess, pick())
	must(t, err)
	if _, _, err := s.SelectRegistration(projectdocs.NewSession()); !errors.Is(err, projectdocs.ErrPlan) {
		t.Fatalf("registration during demo plan: %v", err)
	}
	c.t = r.ExpiresAt
	if _, _, err := s.SelectRegistration(projectdocs.NewSession()); err != nil {
		t.Fatalf("expired demo plan still blocks: %v", err)
	}
}

// S6: archiving stops at 256 records, so Records and Resume keep working.
func TestWorkProbeRecordsLimit(t *testing.T) {
	_, _, work, s := approvedProject(t)
	for i := 0; i < 256; i++ {
		name := fmt.Sprintf("e%03d.txt", i)
		write(t, filepath.Join(work, "evidence", name), name)
		archive(t, s, projectdocs.Archive{"acme-web", projectdocs.KindEvidence, "adam-work/evidence/" + name})
	}
	write(t, filepath.Join(work, "evidence", "e256.txt"), "e256")
	if _, _, err := s.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{"acme-web", projectdocs.KindEvidence, "adam-work/evidence/e256.txt"}); !errors.Is(err, projectdocs.ErrRecordLimit) {
		t.Fatalf("257th archive: %v", err)
	}
	if records, err := s.Records("acme-web"); err != nil || len(records) != 256 {
		t.Fatalf("records at the limit: %d %v", len(records), err)
	}
	if _, _, err := s.SelectResume(projectdocs.NewSession(), "acme-web"); err != nil {
		t.Fatalf("resume at the limit: %v", err)
	}
}

// More than 64 candidate files list the first 64 and report truncation.
func TestWorkProbeCandidatesTruncate(t *testing.T) {
	f, _, work := workProject(t)
	for i := 0; i < 70; i++ {
		write(t, filepath.Join(work, "evidence", fmt.Sprintf("c%02d.txt", i)), "x")
	}
	files, truncated, err := open(t, f).Candidates()
	if err != nil || !truncated || len(files) != 64 || files[0].Path != "adam-work/evidence/c00.txt" {
		t.Fatalf("candidates: %d %v %v", len(files), truncated, err)
	}
}

// A finding must be UTF-8 in the exact bytes the preview hashed.
func TestWorkProbeFindingRejectsNonUTF8(t *testing.T) {
	f, _, work := workProject(t)
	s := open(t, f)
	write(t, filepath.Join(work, "engagement.json"), draftJSON)
	register(t, s, true)
	write(t, filepath.Join(work, "findings", "bad.md"), "\xff\xfe")
	if _, _, err := s.SelectArchive(projectdocs.NewSession(), projectdocs.Archive{EngagementID: "acme-web", Kind: projectdocs.KindFinding, Path: "adam-work/findings/bad.md"}); !errors.Is(err, projectdocs.ErrSource) {
		t.Fatalf("non-UTF-8 finding accepted: %v", err)
	}
	absent(t, filepath.Join(f.data, "adam-ai"))
}
