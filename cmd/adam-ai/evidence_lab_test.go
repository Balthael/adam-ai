//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

func TestManualEvidenceReview(t *testing.T) {
	lab, err := os.MkdirTemp("/tmp", "adam-u6-test.")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(lab) })
	home, work := filepath.Join(lab, "home"), filepath.Join(lab, "workspace")
	for _, dir := range []string{home, work} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	s, err := evidencestore.New(lab, home, work, filepath.Join(home, ".local/share"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(work, "sample.txt")
	if err := os.WriteFile(file, []byte("synthetic sample\n"), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2031, 2, 3, 4, 5, 6, 0, time.UTC)
	e, err := sampleForm(now).build(now)
	if err != nil {
		t.Fatal(err)
	}
	r := &cardRecords{e: e}
	f := engagementFlow{record: e, store: r, screen: "record", now: func() time.Time { return now }}
	press := func(k rune) { f.key(tea.KeyPressMsg{Code: k, Text: string(k)}, 96, 48) }
	back := func() { f.key(tea.KeyPressMsg{Code: tea.KeyEscape}, 96, 48) }
	list := func(n int) {
		t.Helper()
		ids, err := s.List(e.ID)
		if err != nil || len(ids) != n {
			t.Fatalf("got %v, %v; want %d entries", ids, err, n)
		}
	}
	press('v')
	if f.screen != "record" {
		t.Fatal("evidence available outside its profile")
	}
	f.cards = new(cardLab)
	f.evidence = newEvidenceLab(s, nil)
	present := func() {
		f.display = &reviewDisplay{size: func() (int, int, error) { return 96, 48, nil }}
		body, title := f.frame(96, 48)
		if !strings.Contains(body, "Y Import copy") {
			t.Fatal(body)
		}
		out := reviewOutput{new(frameFile), f.display}
		if _, err := out.Write([]byte(ansi.SetWindowTitle(title))); err != nil {
			t.Fatal(err)
		}
	}
	press('v')
	press('i')
	press('r')
	if f.screen != "ev-review" {
		t.Fatalf("no preview: %s (%s)", f.screen, f.notice)
	}
	press('y')
	list(0) // A proposed or unseen frame is not confirmation.
	back()
	list(0)
	press('i')
	press('r')
	present()
	if err := os.WriteFile(file, []byte("replaced\n"), 0600); err != nil {
		t.Fatal(err)
	}
	press('y')
	list(0)
	back()
	press('i')
	press('r')
	present()
	r.e.Name = "Another synthetic name"
	press('y')
	list(0)
	if f.screen != "ev-error" {
		t.Fatal("changed engagement retained confirmation")
	}
	back()
	press('i')
	press('r')
	present()
	press('y')
	list(1)
	if !strings.Contains(f.view(96, 48), "Intact") || f.cards.gate != nil || len(r.entries) != 0 {
		t.Fatal("manual copy was not verified independently", f.view(96, 48))
	}
	press('m')
	if !strings.Contains(f.view(96, 48), "unavailable") {
		t.Fatal("missing memory adapter reported success")
	}
	list(1)
}
