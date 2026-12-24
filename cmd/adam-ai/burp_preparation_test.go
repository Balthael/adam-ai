package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

func TestOptionalBurpPreparation(t *testing.T) {
	// No Burp, Java, client or packages are required to read the guide.
	t.Setenv("PATH", t.TempDir())
	for _, consult := range []bool{false, true} {
		t.Run(map[bool]string{false: "skip guide", true: "consult guide"}[consult], func(t *testing.T) {
			previews := 0
			m := menu{width: 100, height: 36}
			a := &agentSetup{}
			m.setup.agents = a
			a.selectProject = func() (string, error) {
				a.read = func() (routing.Preferences, error) {
					return routing.Preferences{Common: "fixture/common"}, nil
				}
				a.review = func(cfg routing.Preferences, remove bool) (setupPlan, error) {
					if remove || cfg.Common != "fixture/common" {
						t.Fatal("guide changed the Core selection")
					}
					previews++
					return setupPlan{workspace: "/workspace", kind: "core"}, nil
				}
				return "/workspace", nil
			}
			for _, k := range []string{"1", "select", "select"} {
				m.input(k)
			}
			if consult {
				if !slices.Contains(m.setup.actions(), "I Burp MCP guide") {
					t.Fatal("optional guide is not offered")
				}
				home := slices.Clone(m.setup.lines)
				m.input("i")
				text := strings.Join(m.setup.lines, "\n")
				for _, want := range []string{burpEndpoint, "BApp Store", "check Enabled", "Each call asks you", "Burp asks again", "HttpOnly", "HSTS"} {
					if !strings.Contains(text, want) {
						t.Errorf("missing %q", want)
					}
				}
				m.input("y")
				m.input("select")
				if previews != 0 || m.setup.plan.actionable() || m.setup.screen != "burp-preparation" {
					t.Fatal("consulting the guide should not create or apply a plan")
				}
				m.input("back")
				if !slices.Equal(home, m.setup.lines) {
					t.Fatal("leaving the guide changed the setup screen")
				}
			}
			m.input("select")
			if m.setup.screen != "plan" || previews != 1 {
				t.Fatal("Core preview depends on Burp preparation")
			}
		})
	}
}
