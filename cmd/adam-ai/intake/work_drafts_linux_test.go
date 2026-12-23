package intake

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The v0.1.5-preview project definition (digests measured on that tag) must
// still be recognized and upgraded to the adam-work contract.
func TestReleasedProjectDefinitionUpgradesToWorkDrafts(t *testing.T) {
	for model, want := range map[string]string{
		"":                  "f6515b93416c503436962690db76fa84e8748d5b95ee2773ce4ebb7bf7ba8b54",
		"fixture/prior#low": "9ebd2d760a05dad54ee0eb098d26d38ad73a8b0ed7867b5428b0d4f7e55e2343",
	} {
		t.Run(model, func(t *testing.T) {
			lab := labSite(t)
			s, err := NewProjectSite(lab.workspace, lab.home, "")
			if err != nil {
				t.Fatal(err)
			}
			old := u7Resource(t, s, "adam-orchestrator", model)
			released := old
			released.resource.agent.Objective = reviewObjective
			released.resource.description = reviewDescription
			released.resource.documentProposal, released.resource.contextualSkills = true, true
			released.resource.agent.Skills = append(append([]string(nil), projectSkillIDs[:]...), httpTransportID, cookieReviewID)
			released.resource.body = projectReviewBody()
			released.resource.workDrafts = false
			if got := fmt.Sprintf("%x", sha256.Sum256([]byte(released.resource.content(model)))); got != want {
				t.Fatalf("not the released definition: %s", got)
			}
			if err := released.install(preview(t, released, false)); err != nil {
				t.Fatal(err)
			}
			cfg := CoreConfig{}
			if model != "" {
				cfg.Common = model
			}
			coreApply(t, s, corePreview(t, s, cfg, false))
			got, err := os.ReadFile(old.target())
			if err != nil || string(got) != oldWithProjectContract(model, old) {
				t.Fatalf("not upgraded to the adam-work contract: %v", err)
			}
			if !strings.Contains(string(got), adamWorkRules) || !strings.Contains(string(got), "adam-work/engagement.json") {
				t.Fatal("missing adam-work rules or instructions")
			}
			if again := corePreview(t, s, cfg, false); !again.Verified || again.Changes() {
				t.Fatal("upgraded definition requested another change")
			}
		})
	}
}

const adamWorkRules = `,{"action":"read","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/resume/*","effect":"deny"}`
