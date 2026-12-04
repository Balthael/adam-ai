package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSetupProgressiveDisclosure(t *testing.T) {
	m := menu{width: 92, height: 30}
	reviews, applied := 0, 0
	m.setup.review = func(remove bool) (setupPlan, error) {
		reviews++
		if remove {
			t.Fatal("unexpected removal")
		}
		return setupPlan{lines: []string{"Installation Plan", "Ownership record: /private/record", "Expected content SHA-256: fixture-digest", "Create directory (0700): /private"}, apply: func() error { applied++; return nil }}, nil
	}
	press := func(keys ...string) {
		for _, k := range keys {
			m.input(k)
		}
	}
	frame := func() string { return ansi.Strip(m.view(observation{}, 92, 30)) }
	check := func(want ...string) {
		t.Helper()
		for _, s := range want {
			if !strings.Contains(frame(), s) {
				t.Fatalf("missing %q:\n%s", s, frame())
			}
		}
	}
	simple := func() {
		t.Helper()
		for _, s := range []string{"/private", "fixture-digest", "0700", "Ownership record", "SHA-256"} {
			if strings.Contains(frame(), s) {
				t.Fatalf("technical detail %q leaked:\n%s", s, frame())
			}
		}
	}
	press("1", "select", "select")
	check("Installation Plan", "OpenCode", "Project", "Engagement Intake", "Skill", "Install", "View details", "Cancel")
	simple()
	press("d")
	check("Advanced details", "fixture-digest", "/private")
	press("y", "select")
	if applied != 0 {
		t.Fatal("advanced details accepted approval")
	}
	press("back")
	check("Installation Plan")
	simple()
	press("select")
	check("Approve installation?")
	simple()
	press("d", "back", "y", "y")
	check("Installation complete", "File verified", "Finish", "View details")
	simple()
	if reviews != 1 || applied != 1 {
		t.Fatalf("reviews=%d applies=%d", reviews, applied)
	}
	press("d")
	check("Advanced details", "fixture-digest")
	press("back")
	check("Installation complete")
	press("select")
	if m.page != 0 {
		t.Fatal("Finish did not return to menu")
	}
}

func TestConfirmationFollowsTerminalSize(t *testing.T) {
	for _, operation := range []string{"install", "remove"} {
		t.Run(operation, func(t *testing.T) {
			remove := operation == "remove"
			calls := 0
			m := menu{page: 1}
			p := setupPlan{workspace: "/lab/workspace", managed: remove, present: remove, apply: func() error { calls++; return nil }}
			m.setup.planView(p, remove, true)
			resize := func(w, h int) string {
				model, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				m = model.(menu)
				return ansi.Strip(m.View().Content)
			}
			sign := "[Y] Confirm"
			large := resize(80, 24)
			for _, s := range []string{component, "OpenCode", p.workspace, p.change(remove), p.notice(), sign} {
				if !strings.Contains(large, s) {
					t.Fatalf("missing %q:\n%s", s, large)
				}
			}
			for _, size := range [][2]int{{40, 10}, {18, 4}, {8, 2}} {
				s := resize(size[0], size[1])
				if !strings.Contains(s, "Resize") || strings.Contains(s, sign) {
					t.Fatalf("confirmation not visibly blocked at %v:\n%s", size, s)
				}
				m.input("Y")
				if calls != 0 || m.setup.screen != "confirm" {
					t.Fatal("approval applied or consumed while essential information did not fit")
				}
			}
			if s := resize(80, 24); !strings.Contains(s, sign) {
				t.Fatal("larger terminal did not restore confirmation", s)
			}
			m.input("y")
			m.input("y")
			if calls != 1 {
				t.Fatalf("applied %d times", calls)
			}
		})
	}
}

func TestManageReviewsRemovalOnRequest(t *testing.T) {
	for _, changed := range []bool{false, true} {
		m := menu{width: 92, height: 30}
		reviews, applied := 0, 0
		m.setup.review = func(remove bool) (setupPlan, error) {
			if !remove {
				t.Fatal("unexpected install review")
			}
			reviews++
			p := setupPlan{managed: true, present: true, verified: true, lines: []string{"fresh details"}, apply: func() error { applied++; return nil }}
			if changed && reviews == 2 {
				p.conflict = "file changed or replaced; preserved"
				p.apply = nil
			}
			return p, nil
		}
		m.input("6")
		m.input("r")
		frame := func() string { return ansi.Strip(m.View().Content) }
		if reviews != 2 || strings.Contains(frame(), "[Enter] Remove") == changed {
			t.Fatalf("reviews=%d\n%s", reviews, frame())
		}
		if changed && !strings.Contains(frame(), "Conflict: the skill file was edited") {
			t.Fatal(frame())
		}
		m.input("d")
		if !strings.Contains(frame(), "fresh details") {
			t.Fatal(frame())
		}
		m.input("back")
		m.input("select")
		m.input("y")
		want := 1
		if changed {
			want = 0
		}
		if reviews != 2 || applied != want {
			t.Fatalf("reviews=%d applied=%d want=%d", reviews, applied, want)
		}
	}
}

func TestCancelledOffersOnlyFinish(t *testing.T) {
	m := menu{width: 80, height: 24}
	m.setup.review = func(bool) (setupPlan, error) { return setupPlan{}, nil }
	m.input("1")
	m.input("select")
	m.input("select")
	m.input("n")
	before := m.View().Content
	m.input("v")
	if before != m.View().Content {
		t.Fatal("unadvertised verify action is active")
	}
}
