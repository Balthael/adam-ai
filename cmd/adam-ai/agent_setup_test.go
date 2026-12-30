package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

func TestU7StartOffersCoreNotIndividualComponents(t *testing.T) {
	m := menu{width: 100, height: 32}
	m.setup.review = func(bool) (setupPlan, error) { t.Fatal("old setup path"); return setupPlan{}, nil }
	m.setup.agents = &agentSetup{}
	m.input("1")
	frame := strings.Join(m.setup.lines, "\n")
	if !strings.Contains(frame, "Adam-AI Core") || strings.Contains(frame, "Select component") || !strings.Contains(frame, "Host default") {
		t.Fatalf("unexpected Start setup: %s", frame)
	}
}

func TestU7CoreApprovalDoesNotRunModelOrApplyStaleSelection(t *testing.T) {
	for _, stale := range []bool{false, true} {
		t.Run(map[bool]string{false: "approved", true: "stale"}[stale], func(t *testing.T) {
			calls := 0
			refs := []string{"private/common", "private/choice#deep"}
			a := &agentSetup{workspace: "/tmp/lab/workspace", catalog: func() ([]string, error) { return refs, nil }}
			a.review = func(cfg routing.Preferences, remove bool) (setupPlan, error) {
				if remove || cfg.Common != refs[0] || cfg.Overrides["Enumeration"] != "private/choice#deep" || len(cfg.Overrides) != 1 {
					t.Fatalf("wrong route %+v", cfg)
				}
				return setupPlan{workspace: a.workspace, apply: func() error {
					if err := cfg.Validate(refs); err != nil {
						return err
					}
					calls++
					return nil
				}}, nil
			}
			m := menu{width: 110, height: 40}
			m.setup.review = func(bool) (setupPlan, error) { return setupPlan{}, errors.New("unexpected U3 route") }
			m.setup.agents = a
			for _, k := range []string{"1", "select", "m", "down", "select", "p", "down", "down", "select", "down", "down", "select", "back", "select", "select"} {
				m.input(k)
			}
			text := strings.Join(m.setup.lines, "\n")
			if !strings.Contains(text, "Shared project: Adam-Orchestrator") ||
				!strings.Contains(text, "Private: Analyst and Reviewer. Only the approved recipient is loaded.") {
				t.Fatalf("approval does not disclose where the roles are loaded:\n%s", text)
			}
			if m.setup.screen != "confirm" || calls != 0 || !strings.Contains(text, "Enumeration: private/choice#deep") || !strings.Contains(text, "Human approval") {
				t.Fatalf("unreviewed material %s", text)
			}
			if stale {
				refs = refs[:1]
			}
			m.input("y")
			m.input("y")
			if (calls == 1) == stale || calls > 1 {
				t.Fatalf("stale=%t calls=%d", stale, calls)
			}
			if stale && !strings.Contains(strings.Join(m.setup.lines, "\n"), "no longer advertised") {
				t.Fatal(m.setup.lines)
			}
		})
	}
}

func TestProjectConflictWordingPreservesLab(t *testing.T) {
	const conflict = "unrecognized ownership record"
	review := func(routing.Preferences, bool) (setupPlan, error) {
		return setupPlan{kind: "core", workspace: "/tmp/lab/workspace", conflict: conflict}, nil
	}
	for _, tt := range []struct {
		name, want    string
		selectProject func() (string, error)
	}{
		{name: "lab", want: "No managed Core installation."},
		{name: "product", want: "Partial or conflicting Core installation.", selectProject: func() (string, error) { return "/tmp/project", nil }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := setupFlow{agents: &agentSetup{memory: "m", review: review, selectProject: tt.selectProject}}
			f.corePreview(true, true)
			if f.screen != "manage" || !slices.Contains(f.lines, tt.want) ||
				!slices.Contains(f.lines, "Conflict: "+conflict) || f.plan.actionable() {
				t.Fatalf("unexpected manage screen: %q %q", f.screen, f.lines)
			}
		})
	}
}

func TestCorePlanDisclosesProjectSkillAccess(t *testing.T) {
	for _, project := range []bool{false, true} {
		f := setupFlow{agents: &agentSetup{}}
		if project {
			f.agents.selectProject = func() (string, error) { return "/workspace", nil }
		}
		for _, remove := range []bool{false, true} {
			for _, confirm := range []bool{false, true} {
				f.corePlan(setupPlan{workspace: "/workspace"}, remove, confirm)
				text := strings.Join(f.lines, "\n")
				if strings.Contains(text, "Scope Handling") != project ||
					strings.Contains(text, "No tools or free delegation.") == project ||
					(project && !remove && (!strings.Contains(text, "skill (five Core + two HTTP + ten web IDs + Scan Tools only)") || !strings.Contains(text, "your terminal, asking before each command") ||
						!strings.Contains(text, "/adam-review-http-evidence") ||
						!strings.Contains(text, "document proposals"))) ||
					(project && remove && !strings.Contains(text, "Removal grants no tools")) {
					t.Fatalf("incorrect disclosure (project=%t remove=%t confirm=%t):\n%s", project, remove, confirm, text)
				}
			}
		}
	}
}
