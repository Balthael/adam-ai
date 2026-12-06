package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

type cardRecords struct {
	testRecords
	e    core.Engagement
	gone bool
}

func (s *cardRecords) Get(id string) (core.Engagement, error) {
	if s.gone || id != s.e.ID {
		return core.Engagement{}, errors.New("not found")
	}
	return s.e, nil
}

func TestCardLabInformedChoices(t *testing.T) {
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	e, err := sampleForm(now).build(now)
	if err != nil {
		t.Fatal(err)
	}
	e.Status, e.Authorization = "approved", "declared"
	s := &cardRecords{e: e}
	w, h := 110, 48
	d := &reviewDisplay{size: func() (int, int, error) { return w, h, nil }}
	m := menu{width: w, height: h, eng: engagementFlow{store: s, record: e, now: func() time.Time { return now }, display: d, screen: "record"}}
	send := func(msg tea.Msg) {
		n, cmd := m.Update(msg)
		if cmd != nil {
			t.Fatal("unexpected command")
		}
		m = n.(menu)
	}
	key := func(r rune) { send(tea.KeyPressMsg{Code: r, Text: string(r)}) }
	esc := func() { send(tea.KeyPressMsg{Code: tea.KeyEscape}) }
	deliver := func() {
		v := m.View()
		if v.WindowTitle == "" {
			t.Fatal("no frame title", v.Content)
		}
		out := reviewOutput{new(frameFile), d}
		out.Write([]byte(ansi.SetWindowTitle(v.WindowTitle)))
	}
	key('p')
	if m.eng.screen != "record" {
		t.Fatal("U4 opened U5")
	}
	m.eng.cards = new(cardLab)
	key('p')
	key('c')
	esc()
	if m.eng.cards.gate != nil {
		t.Fatal("cancel submitted request")
	}
	key('c')
	key('r')
	if m.eng.screen != "card-review" {
		t.Fatal(m.eng.screen)
	}
	m.View()
	key('a')
	if m.eng.cards.last.State != "pending" {
		t.Fatal("proposed frame accepted")
	}
	deliver()
	key('b')
	key('l')
	key('r')
	key('a')
	if m.eng.cards.last.State != "pending" {
		t.Fatal("edit retained visual approval")
	}
	deliver()
	h = 9
	send(tea.WindowSizeMsg{Width: w, Height: h})
	key('a')
	if m.eng.cards.last.State != "pending" {
		t.Fatal("resize retained visual approval")
	}
	h = 48
	send(tea.WindowSizeMsg{Width: w, Height: h})
	deliver()
	key('a')
	if m.eng.cards.last.State != "valid" || !strings.Contains(m.View().Content, "Policy satisfied") {
		t.Fatal(m.View().Content)
	}
	key('r')
	deliver()
	key('x')
	if m.eng.cards.last.State != "revoked" {
		t.Fatal(m.eng.cards.last)
	}
	key('c')
	key('r')
	deliver()
	key('n')
	if m.eng.cards.last.Reason != "human_denied" {
		t.Fatal(m.eng.cards.last)
	}
	key('c')
	key('r')
	deliver()
	s.gone = true
	key('a')
	if m.eng.screen != "error" || m.eng.cards.gate != nil {
		t.Fatal("read failure retained review")
	}
	if len(s.entries) != 0 {
		t.Fatal("card decision wrote to store")
	}
}
