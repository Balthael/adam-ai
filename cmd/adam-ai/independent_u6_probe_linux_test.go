//go:build linux

package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencememory"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
	"golang.org/x/sys/unix"
)

type probeMemory struct {
	saveErr, recallErr error
	found              bool
	calls              []string
}

func (m *probeMemory) Save(e, id, sha string) error {
	m.calls = append(m.calls, "save "+e+" "+id+" "+sha)
	return m.saveErr
}
func (m *probeMemory) Recall(e, id, sha string) (bool, error) {
	m.calls = append(m.calls, "recall "+e+" "+id+" "+sha)
	return m.found, m.recallErr
}

type probeLab struct{ lab, home, work, data string }

func newProbeLab(t *testing.T) probeLab {
	t.Helper()
	lab, err := os.MkdirTemp("/tmp", "adam-u6-indep.")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(lab) })
	l := probeLab{lab, lab + "/home", lab + "/workspace", lab + "/home/.local/share"}
	for _, d := range []string{l.home, l.work} {
		if err := os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(l.work+"/sample.txt", []byte("synthetic probe sample\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return l
}

func probeFlow(t *testing.T, s *evidencestore.Store, m evidenceMemory) (*engagementFlow, *cardRecords, func(rune), func(), func()) {
	t.Helper()
	now := time.Date(2031, 2, 3, 4, 5, 6, 0, time.UTC)
	e, err := sampleForm(now).build(now)
	if err != nil {
		t.Fatal(err)
	}
	r := &cardRecords{e: e}
	f := &engagementFlow{record: e, store: r, screen: "record", now: func() time.Time { return now }}
	f.evidence = newEvidenceLab(s, m)
	press := func(k rune) { f.key(tea.KeyPressMsg{Code: k, Text: string(k)}, 96, 48) }
	back := func() { f.key(tea.KeyPressMsg{Code: tea.KeyEscape}, 96, 48) }
	present := func() {
		f.display = &reviewDisplay{size: func() (int, int, error) { return 96, 48, nil }}
		_, title := f.frame(96, 48)
		if _, err := (reviewOutput{new(frameFile), f.display}).Write([]byte(ansi.SetWindowTitle(title))); err != nil {
			t.Fatal(err)
		}
	}
	return f, r, press, back, present
}

// S5 · engagement removed between preview and confirmation: no copy.
func TestIndependentU6EngagementGoneBeforeConfirmation(t *testing.T) {
	l := newProbeLab(t)
	s, err := evidencestore.New(l.lab, l.home, l.work, l.data)
	if err != nil {
		t.Fatal(err)
	}
	f, r, press, _, present := probeFlow(t, s, nil)
	press('v')
	press('i')
	press('r')
	present()
	r.gone = true
	press('y')
	if _, err := os.Lstat(l.data); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("storage touched after engagement disappeared (screen %s)", f.screen)
	}
	if f.evidence.plan.copy != nil {
		t.Fatal("plan retained after failed reload")
	}
}

// S4/S5 · memory failures are never shown as success; non-intact copies never reach memory.
func TestIndependentU6MemoryStatusFailsClosed(t *testing.T) {
	l := newProbeLab(t)
	s, err := evidencestore.New(l.lab, l.home, l.work, l.data)
	if err != nil {
		t.Fatal(err)
	}
	m := &probeMemory{recallErr: errors.New("synthetic outage")}
	f, _, press, back, present := probeFlow(t, s, m)
	press('v')
	press('i')
	press('r')
	present()
	press('y')
	if f.screen != "ev-status" || !strings.Contains(f.view(96, 48), "Intact") {
		t.Fatalf("import failed: %s %s", f.screen, f.view(96, 48))
	}
	if len(m.calls) != 0 {
		t.Fatalf("import touched memory: %v", m.calls)
	}
	row := f.evidence.row
	press('m')
	if v := f.view(96, 48); !strings.Contains(v, "Memory unavailable") || strings.Contains(v, "recovered") {
		t.Fatalf("recall outage view: %s", v)
	}
	m.saveErr = errors.New("synthetic write failure")
	press('s')
	if v := f.view(96, 48); !strings.Contains(v, "Memory write unconfirmed") {
		t.Fatalf("save failure view: %s", v)
	}
	want := f.record.ID + " " + row.ID + " " + row.SHA256
	for _, c := range m.calls {
		if !strings.HasSuffix(c, want) {
			t.Fatalf("memory call not bound to selected engagement and verified copy: %q", c)
		}
	}
	back()
	if err := os.WriteFile(row.ManagedPath, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	n := len(m.calls)
	m.saveErr, m.recallErr, m.found = nil, nil, true
	press('m')
	press('s')
	if len(m.calls) != n || !strings.Contains(f.view(96, 48), "Reference not checked") {
		t.Fatalf("tampered copy reached memory: %v / %s", m.calls[n:], f.view(96, 48))
	}
	if b, _ := os.ReadFile(l.work + "/sample.txt"); string(b) != "synthetic probe sample\n" {
		t.Fatal("original changed")
	}
}

// S3/S4 · L1 §8: U3 installed first, then evidence and native reference; U3 removal preserves both.
func TestIndependentU6U3RemovalPreservesEvidenceAndEngram(t *testing.T) {
	var mount unix.Statfs_t
	if os.Getenv("HOME") != "/lab/home" || unix.Statfs("/engram", &mount) != nil || mount.Flags&unix.ST_RDONLY == 0 {
		t.Skip("requires the isolated U6 runner with read-only /engram")
	}
	l := newProbeLab(t)
	site, err := intake.NewSite(l.lab, l.home, l.work, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := site.Preview(false)
	if err != nil {
		t.Fatal(err)
	}
	if err := site.Apply(p, true); err != nil {
		t.Fatal(err)
	}
	s, err := evidencestore.New(l.lab, l.home, l.work, l.data)
	if err != nil {
		t.Fatal(err)
	}
	b, err := evidencememory.New(l.lab, l.home, l.work, l.data)
	if err != nil {
		t.Fatal(err)
	}
	pv, err := s.Preview("engagement-a", "sample.txt", core.EvidenceDeclaration{Kind: "note", Provenance: "synthetic"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := s.Import(pv)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Save("engagement-a", e.ID, e.SHA256); err != nil {
		t.Fatal(err)
	}
	rp, err := site.Preview(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := site.Apply(rp, true); err != nil {
		t.Fatalf("U3 removal failed: %v", err)
	}
	if _, st := s.Verify("engagement-a", e.ID); st != core.IntegrityIntact {
		t.Fatalf("evidence after U3 removal: %s", st)
	}
	if found, err := b.Recall("engagement-a", e.ID, e.SHA256); !found || err != nil {
		t.Fatalf("reference after U3 removal: %v %v", found, err)
	}
	if after, err := site.Preview(true); err != nil || after.Changes() {
		t.Fatalf("U3 not withdrawn: %v changes=%v", err, after.Changes())
	}
}
