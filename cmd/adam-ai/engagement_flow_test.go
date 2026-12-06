package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

func TestEngagementPasteIsDataNotConfirmation(t *testing.T) {
	for _, screen := range []string{"edit", "target", "method", "review"} {
		t.Run(screen, func(t *testing.T) {
			store := new(testRecords)
			m := menu{eng: engagementFlow{store: store, screen: screen}}
			paste := func(s string) {
				next, cmd := m.Update(tea.PasteMsg{Content: s})
				if cmd != nil {
					t.Fatal("paste emitted command")
				}
				m = next.(menu)
			}
			paste("app.example")
			if screen == "review" {
				paste("a")
				paste("y")
				if m.eng.input != "" || len(store.entries) != 0 || m.eng.screen != screen {
					t.Fatal("paste confirmed review")
				}
				return
			}
			if m.eng.input != "app.example" {
				t.Fatal("printable paste was lost")
			}
			for _, s := range []string{"\na", "\x1b", strings.Repeat("x", 1025)} {
				paste(s)
				if m.eng.input != "app.example" || m.eng.notice == "" || m.eng.screen != screen {
					t.Fatal("invalid paste not rejected visibly")
				}
			}
		})
	}
}

type testRecords struct{ entries []core.Engagement }

func (s *testRecords) Create(e core.Engagement) error { s.entries = append(s.entries, e); return nil }
func (s *testRecords) List() ([]core.Summary, error)  { return nil, nil }
func (s *testRecords) Get(string) (core.Engagement, error) {
	return core.Engagement{}, errors.New("record removed")
}

func TestReviewDoesNotImplicitlyApprove(t *testing.T) {
	now := func() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }
	store := new(testRecords)
	f := engagementFlow{store: store, now: now}
	f.list()
	key := func(r rune, w, h int) { f.key(tea.KeyPressMsg{Code: r, Text: string(r)}, w, h) }
	key('c', 90, 28)
	key('r', 90, 28)
	key('a', 24, 6)
	if len(store.entries) != 0 {
		t.Fatal("hidden summary approved")
	}
	presentReview(t, &f, 96, 48)
	key('y', 96, 48)
	if len(store.entries) != 1 || store.entries[0].Status != "draft" || store.entries[0].Authorization != "absent" {
		t.Fatal("draft acquired authorization")
	}
	f.list()
	key('c', 90, 28)
	f.form.fields[refField] = ""
	key('r', 96, 48)
	presentReview(t, &f, 96, 48)
	key('a', 96, 48)
	if len(store.entries) != 1 || f.screen != "review" {
		t.Fatal("approved without reference")
	}
	f.record = store.entries[0]
	f.screen = "method"
	f.input = "review"
	f.target = "app.example"
	f.key(tea.KeyPressMsg{Code: tea.KeyEnter}, 96, 48)
	if f.screen != "error" {
		t.Fatal("used stale record")
	}
}
