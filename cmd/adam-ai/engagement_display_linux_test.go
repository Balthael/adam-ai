package main

import (
	"errors"
	"fmt"
	"os"

	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
)

type vt6Fail struct {
	testRecords
	err error
}

func (s *vt6Fail) Create(core.Engagement) error { return s.err }

// S14: the recovery title and the recovery action are reachable at every size,
// each frame fits the terminal height, and multi-line causes are never dropped.
func TestRecoveryNoticeSmallTerminals(t *testing.T) {
	causes := map[string]error{
		"Save failed: cleanup due": fmt.Errorf("create /tmp/x: %w", errors.Join(errors.New("rename: no space left"), fmt.Errorf("%w: inspect temporary directory .pending-dir-ABC: busy", engagementstore.ErrCleanupPending))),
		"Save unconfirmed":         fmt.Errorf("%w: record demo published; directory sync failed: EIO\nline-two-marker", engagementstore.ErrSyncUnconfirmed),
		"Save failed":              errors.New("first\nsecond\nthird-line-marker"),
	}
	for title, cause := range causes {
		for _, sz := range [][2]int{{96, 48}, {40, 9}, {35, 9}, {30, 6}, {24, 6}, {20, 5}, {16, 4}, {12, 3}} {
			t.Run(fmt.Sprintf("%s/%dx%d", title, sz[0], sz[1]), func(t *testing.T) {
				f := engagementFlow{screen: "review", store: &vt6Fail{err: cause}}
				presentReview(t, &f, 96, 48)
				f.key(rk('y'), 96, 48)
				if f.screen != "save-error" {
					t.Fatalf("screen %q", f.screen)
				}
				w, h := sz[0], sz[1]
				m := menu{eng: f, width: 96, height: 48}
				resized, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				m = resized.(menu)
				_, rows, _, _, _ := f.layout(w, h)
				var frames []string
				for i := 0; i < 80; i++ {
					v := probeANSI.ReplaceAllString(m.View().Content, "")
					lines := strings.Split(v, "\n")
					if len(lines) > h {
						t.Errorf("frame %d has %d lines > height %d: %q", i, len(lines), h, v)
					}
					// AltScreen keeps only the first h lines.
					visible := strings.Join(lines[:min(h, len(lines))], "\n")
					if !strings.Contains(strings.ReplaceAll(visible, "\n", " "), strings.Fields(title)[0]) {
						t.Errorf("frame %d lost the title within %d visible lines: %q", i, h, visible)
					}
					frames = append(frames, visible)
					next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
					m = next.(menu)
				}
				all := strings.Join(frames, "\n")
				for _, r := range rows {
					r = strings.TrimRight(probeANSI.ReplaceAllString(r, ""), " ")
					if !strings.Contains(all, r) {
						t.Errorf("row never visible: %q", r)
					}
				}
			})
		}
	}
}

// S15: the flow distinguishes a mixed listing (warning + valid records) from a
// directory failure (error screen, nothing selectable); opening re-verifies.
func TestFlowMixedVersusDirectoryError(t *testing.T) {
	s, lab := probeStore(t)
	now := time.Date(2030, 1, 1, 0, 30, 0, 0, time.UTC)
	form := sampleForm(now)
	e, err := form.build(now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Create(e); err != nil {
		t.Fatal(err)
	}
	dir := lab + "/home/.local/state/adam-ai/engagements"
	os.WriteFile(dir+"/broken.json", []byte("{"), 0600)
	f := engagementFlow{store: s, now: func() time.Time { return now }}
	f.list()
	for _, sz := range [][2]int{{80, 24}, {35, 9}, {34, 9}, {20, 4}} {
		v := probeANSI.ReplaceAllString(f.view(sz[0], sz[1]), "")
		if !strings.Contains(strings.Join(strings.Fields(v), " "), "1 unverified entry omitted") && !strings.Contains(strings.ReplaceAll(v, "\n", ""), "1unverifiedentryomitted") {
			t.Errorf("%v: mixed warning hidden: %q", sz, v)
		}
	}
	if f.screen != "list" || len(f.items) != 1 {
		t.Fatalf("mixed: %s %v", f.screen, f.items)
	}
	// TOCTOU: corrupt the listed record before opening it.
	b, _ := os.ReadFile(dir + "/" + e.ID + ".json")
	os.WriteFile(dir+"/"+e.ID+".json", []byte(strings.Replace(string(b), "Z\"", "+00:60\"", 1)), 0600)
	f.key(tea.KeyPressMsg{Code: tea.KeyEnter}, 80, 24)
	if f.screen != "error" || f.record.ID != "" {
		t.Fatalf("opened an unverifiable record: %s %+v", f.screen, f.record.ID)
	}
	// Directory failure: unsafe store mode.
	os.WriteFile(dir+"/"+e.ID+".json", b, 0600)
	os.Chmod(dir, 0755)
	f.list()
	if f.screen != "error" || f.items != nil || strings.Contains(f.notice, "unverified") {
		t.Fatalf("directory failure shown as mixed listing: %s %q %v", f.screen, f.notice, f.items)
	}
	v := probeANSI.ReplaceAllString(f.view(80, 24), "")
	if !strings.Contains(v, "Cannot read private engagement state") {
		t.Errorf("directory error not shown: %q", v)
	}
	for _, size := range [][2]int{{35, 9}, {24, 6}, {12, 3}} {
		all := ""
		for i := 0; i < 32; i++ {
			v := probeANSI.ReplaceAllString(f.view(size[0], size[1]), "")
			if len(strings.Split(v, "\n")) > size[1] {
				t.Fatalf("clipped directory error at %v", size)
			}
			all += v + "\n"
			f.key(rk('j'), size[0], size[1])
		}
		if !strings.Contains(all, "Read failed") || !strings.Contains(all, "selected.") {
			t.Errorf("failure or consequence hidden at %v", size)
		}
		f.scroll = 0
	}
	// Evaluation re-verifies too.
	os.Chmod(dir, 0700)
	f.list()
	f.key(tea.KeyPressMsg{Code: tea.KeyEnter}, 80, 24)
	if f.screen != "record" {
		t.Fatalf("valid record not openable: %s", f.screen)
	}
	os.WriteFile(dir+"/"+e.ID+".json", []byte(strings.Replace(string(b), "Z\"", "+00:60\"", 1)), 0600)
	f.key(rk('e'), 80, 24)
	for _, r := range "app.example" {
		f.key(rk(r), 80, 24)
	}
	f.key(tea.KeyPressMsg{Code: tea.KeyEnter}, 80, 24)
	for _, r := range "review" {
		f.key(rk(r), 80, 24)
	}
	f.key(tea.KeyPressMsg{Code: tea.KeyEnter}, 80, 24)
	if f.screen != "error" || f.result.Result != "" {
		t.Fatalf("evaluated a record that no longer verifies: %s %+v", f.screen, f.result)
	}
}

// S13: the form rejects what the store rejects, at every date field.
func TestFormRejectsInvalidZoneEveryField(t *testing.T) {
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, field := range []int{startField, endField, workStartField, workEndField} {
		for _, v := range []string{"2030-01-01T00:30:00+00:60", "2030-01-01T00:30:00-00:60", "2030-01-01T00:30:00+24:00", "2030-01-01T00:30:00+05:75"} {
			f := sampleForm(now)
			f.fields[workStartField] = "2030-01-01T00:00:00Z"
			f.fields[workEndField] = "2030-01-01T01:00:00Z"
			f.fields[field] = v
			if _, err := f.build(now); err == nil || !strings.Contains(err.Error(), fieldNames[field]) {
				t.Errorf("%s=%q: %v", fieldNames[field], v, err)
			}
		}
	}
	// Positive control: the intentionally preserved decimal comma/padding dialect.
	f := sampleForm(now)
	f.fields[startField] = "2030-01-01T00:00:00,5000000000Z"
	e, err := f.build(now)
	if err != nil || e.Window.Start.Nanosecond() != 500000000 {
		t.Fatalf("comma dialect: %v %v", e.Window.Start, err)
	}
}
