package main

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

func TestProductModelPicker(t *testing.T) {
	a := &agentSetup{userScope: true, cfg: routing.Preferences{Common: "old/model"},
		selectProject: func() (string, error) { return "", nil },
		discover:      func(context.Context, string) ([]string, error) { return []string{"one/quick", "two/other#deep"}, nil },
	}
	m := menu{page: 1, width: 80, height: 20, setup: setupFlow{agents: a, screen: "core-start"}}
	press := func(k tea.KeyPressMsg) tea.Cmd {
		t.Helper()
		next, cmd := m.Update(k)
		m = next.(menu)
		return cmd
	}
	result := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(menu)
	}
	key := func(c rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: c, Text: string(c)} }
	first := press(key('m'))
	if first == nil {
		t.Fatal("missing discovery command")
	}
	press(tea.KeyPressMsg{Code: tea.KeyEsc})
	current := press(key('m'))
	result(first())
	if len(a.detected) != 0 || a.request == nil || a.cfg.Common != "old/model" {
		t.Fatal("late result crossed picker or changed preference")
	}
	result(current())
	press(key('q'))
	if a.query != "q" || a.options[a.cursor] != "one/quick" {
		t.Fatal("q did not search")
	}
	press(tea.KeyPressMsg{Code: tea.KeyEnter})
	if a.cfg.Common != "one/quick" {
		t.Fatal("common model not selected")
	}
	press(key('p'))
	cmd := press(tea.KeyPressMsg{Code: tea.KeyEnter})
	press(tea.KeyPressMsg{Code: tea.KeyEsc})
	if err := a.cfg.Validate(a.detected); err != nil {
		t.Fatalf("cancel invalidated prior selection: %v", err)
	}
	cmd = press(tea.KeyPressMsg{Code: tea.KeyEnter})
	result(cmd())
	result(tea.PasteMsg{Content: "DeEp"})
	press(tea.KeyPressMsg{Code: tea.KeyEnter})
	if a.cfg.Overrides["Orchestration"] != "two/other#deep" {
		t.Fatal("phase variant not selected")
	}
	cmd = press(tea.KeyPressMsg{Code: tea.KeyEnter})
	result(cmd())
	result(tea.PasteMsg{Content: "missing"})
	if !strings.Contains(strings.Join(m.setup.lines, "\n"), "No matching models") {
		t.Fatal("missing empty search state")
	}
	press(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(a.cfg.Overrides) != 0 || a.cfg.Common != "one/quick" {
		t.Fatal("inheritance changed common or retained override")
	}
}
