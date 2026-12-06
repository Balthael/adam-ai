package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
)

func TestRejectMalformedTimeBeforeReview(t *testing.T) {
	now := time.Date(2032, 2, 29, 12, 0, 0, 0, time.UTC)
	for _, value := range []string{
		"2032-02-29T12:00:00+00:60", "2032-02-29T12:00:00-24:00", "2032-02-29T12:00:00+24:60",
		"2032-02-29T1:00:00Z", "2032-02-29T24:00:00Z", "2032-02-29T12:60:00Z", "2032-02-29T12:00:60Z",
		"2031-02-29T12:00:00Z", "2032-04-31T12:00:00Z", "2032-02-29T12:00:00", "2032-02-29T12:00:00.1234567891Z",
		"2032-02-29T12:00:00+1:30", "2032-02-29T12:00:00Z ", "0000-01-01T00:00:00+01:00",
	} {
		t.Run(value, func(t *testing.T) {
			f := engagementFlow{now: func() time.Time { return now }, store: new(testRecords)}
			f.list()
			f.key(rk('c'), 90, 30)
			f.form.fields[startField] = value
			f.key(rk('r'), 90, 30)
			if f.screen != "form" || f.notice == "" {
				t.Fatalf("invalid timestamp reached %s", f.screen)
			}
		})
	}
}

func TestMixedListPreservesValidNavigation(t *testing.T) {
	s, lab := probeStore(t)
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	form := sampleForm(now)
	e, err := form.build(now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Create(e); err != nil {
		t.Fatal(err)
	}
	dir := lab + "/home/.local/state/adam-ai/engagements"
	for _, n := range []string{"notes.txt", ".pending-unknown", "bad.json"} {
		if err = os.WriteFile(dir+"/"+n, []byte("foreign"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	f := engagementFlow{store: s, now: func() time.Time { return now }}
	f.list()
	if f.screen != "list" || len(f.items) != 1 || f.items[0].ID != e.ID || !strings.Contains(f.view(35, 9), "3 unverified") {
		t.Fatalf("expected selectable record and warning: %s", f.view(35, 9))
	}
	f.key(tea.KeyPressMsg{Code: tea.KeyEnter}, 35, 9)
	if f.screen != "record" || f.record.ID != e.ID {
		t.Fatal("valid record inaccessible")
	}
	if _, err := s.Get("bad"); err == nil {
		t.Fatal("corrupt record adopted")
	}
	for _, n := range []string{"notes.txt", ".pending-unknown", "bad.json"} {
		b, err := os.ReadFile(dir + "/" + n)
		if err != nil || string(b) != "foreign" {
			t.Fatal("foreign entry modified", n)
		}
	}
}

type failedSave struct {
	testRecords
	cause error
}

func (s *failedSave) Create(core.Engagement) error { return s.cause }

func TestSaveFailureKeepsMultilineDetails(t *testing.T) {
	store := &failedSave{cause: errors.New("no space\nsecond-line-marker")}
	f := engagementFlow{screen: "review", store: store}
	presentReview(t, &f, 96, 48)
	f.key(rk('y'), 96, 48)
	for _, size := range [][2]int{{35, 9}, {24, 6}} {
		g := f
		var pages string
		for k := 0; k < 20; k++ {
			pages += g.view(size[0], size[1])
			g.key(rk('j'), size[0], size[1])
		}
		if !strings.Contains(pages, "Save failed") || !strings.Contains(pages, "second-line-marker") || strings.Contains(pages, "Engagement saved") {
			t.Errorf("%v lost failure or technical detail: %s", size, g.view(size[0], size[1]))
		}
	}
}

func TestRecoveryActionStaysVisibleWhileScrolling(t *testing.T) {
	for _, tc := range []struct {
		cause error
		title string
	}{
		{engagementstore.ErrCleanupPending, "Save failed: cleanup due"},
		{engagementstore.ErrSyncUnconfirmed, "Save unconfirmed"},
	} {
		f := engagementFlow{screen: "review", store: &failedSave{cause: errors.Join(errors.New("write did not complete"), tc.cause, errors.New("inspect marker.tmp"))}}
		presentReview(t, &f, 96, 48)
		f.key(rk('y'), 96, 48)
		for _, size := range [][2]int{{24, 6}, {35, 9}} {
			g := f
			g.scroll = 0
			all := ""
			for i := 0; i <= g.maxScroll(size[0], size[1]); i++ {
				v := probeANSI.ReplaceAllString(g.view(size[0], size[1]), "")
				if !strings.Contains(v, tc.title) || len(strings.Split(v, "\n")) > size[1] {
					t.Fatalf("%v: %q", size, v)
				}
				all += v
				g.key(rk('j'), size[0], size[1])
			}
			if !strings.Contains(all, "Inspect") || !strings.Contains(all, "marker.tmp") {
				t.Fatalf("recovery detail inaccessible: %q", all)
			}
		}
	}
}
