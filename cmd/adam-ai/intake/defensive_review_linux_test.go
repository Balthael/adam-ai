package intake

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"
)

// Exercise the production plan, not just the Markdown in the source tree.
func TestDefensiveReviewDelivery(t *testing.T) {
	for _, mode := range []string{"user", "project"} {
		t.Run(mode, func(t *testing.T) {
			lab := labSite(t)
			s, err := NewUserSite(lab.home, "", "")
			if mode == "project" {
				s, err = NewProjectSite(lab.workspace, lab.home, "")
			}
			if err != nil {
				t.Fatal(err)
			}
			coreApply(t, s, corePreview(t, s, CoreConfig{}, false))
			primary := u7Resource(t, s, "adam-orchestrator", "")
			b, err := os.ReadFile(primary.target())
			if err != nil {
				t.Fatal(err)
			}
			header, body, ok := strings.Cut(string(b), "\n---\n")
			// Only project Core may read or edit, and only adam-work/ with ask.
			work := `{"action":"read","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/resume/*","effect":"deny"}`
			reads, edits := 0, 0
			if mode == "project" {
				reads, edits = 1, 2
			}
			if !ok || strings.Count(header, `"action":"read"`) != reads || strings.Count(header, `"action":"edit"`) != edits ||
				mode == "project" && !strings.Contains(header, work) || strings.Count(header, `"action":"skill"`) != 17 {
				t.Fatal("changed production permissions")
			}
			for _, mark := range []string{"one grouped question", "confirmed in this session", "not evidence of a call", "audit_event.py", "source inspection only",
				"Exploitation and Post-Exploitation are reserved"} {
				if !strings.Contains(body, mark) {
					t.Errorf("missing operator contract: %s", mark)
				}
			}
		})
	}
}

// Pin the rendered files measured on the released generation, independently
// of the embeds used by the upgrade fixture.
func TestDefensiveReviewPriorGenerationBytes(t *testing.T) {
	for _, tc := range []struct{ mode, model, want string }{
		{"user", "fixture/prior#low", "847a66e67277462b5390610b16ec26742eb93fc1479ceddfa380778dce8d94e5"},
		{"user", "", "0527e682fdffe51996f641a951b00e4c4079649720645cb51fc00b11a3f407c3"},
		{"project", "fixture/prior#low", "03bc35e261ef2b4e54c113a5b7b214fe26423d6eecaa50adf3bed89043cbd341"},
		{"project", "", "c4a03bc4e6e41e0865096c2cbde7cd98bba1a9bddbc0d18f2517af513692f7c2"},
	} {
		t.Run(tc.mode+"/"+tc.model, func(t *testing.T) {
			old := u7Resource(t, labSite(t), "adam-orchestrator", tc.model)
			r := &old.resource
			r.contextualSkills, r.documentProposal = true, tc.mode == "project"
			r.agent.Skills = append(append([]string{}, projectSkillIDs[:]...), httpTransportID, cookieReviewID)
			r.body = previousUserIntro
			if r.documentProposal {
				r.body = previousProjectIntro + "\n" + projectInstructions
			}
			r.body += "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
			if got := fmt.Sprintf("%x", sha256.Sum256([]byte(r.content(tc.model)))); got != tc.want {
				t.Fatalf("prior definition changed: %s", got)
			}
		})
	}
}

func TestDefensiveReviewOwnedUpgrade(t *testing.T) {
	for _, mode := range []string{"user", "project"} {
		for _, action := range []string{"update", "withdraw", "edited"} {
			t.Run(mode+"/"+action, func(t *testing.T) {
				lab := labSite(t)
				s, err := NewUserSite(lab.home, "", "")
				if mode == "project" {
					s, err = NewProjectSite(lab.workspace, lab.home, "")
				}
				if err != nil {
					t.Fatal(err)
				}
				const model = "fixture/prior#low"
				old := u7Resource(t, s, "adam-orchestrator", model)
				r := &old.resource
				r.contextualSkills, r.documentProposal = true, mode == "project"
				r.agent.Skills = append(append([]string{}, projectSkillIDs[:]...), httpTransportID, cookieReviewID)
				r.body = previousUserIntro
				if r.documentProposal {
					r.body = previousProjectIntro + "\n" + projectInstructions
				}
				r.body += "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
				if err := old.install(preview(t, old, false)); err != nil {
					t.Fatal(err)
				}
				if action == "edited" {
					write(t, old.target(), "local edit")
				}
				before := image(t, lab.lab)
				p := corePreview(t, s, CoreConfig{Common: model}, action == "withdraw")
				if action == "edited" {
					if p.Conflict == "" || s.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, lab.lab)) {
						t.Fatal("edited file not preserved")
					}
					return
				}
				coreApply(t, s, p)
				if action == "withdraw" {
					assertAbsent(t, old.target())
					return
				}
				b, err := os.ReadFile(old.target())
				if err != nil || !strings.Contains(string(b), `model: "fixture/prior#low"`) ||
					!strings.Contains(string(b), operatorContract) {
					t.Fatal("missing updated contract or recorded model")
				}
			})
		}
	}
}
