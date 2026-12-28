package intake

import (
	"maps"
	"os"
	"testing"
)

type probeGen struct {
	name string
	site Site
}

// Every orchestrator generation known to v0.1.6-preview.1, plus its own.
func baselineGenerations(t *testing.T, s Site, mode, model string) []probeGen {
	all := append(append([]string{}, projectSkillIDs[:]...), httpTransportID, cookieReviewID)
	base := projectSkillIDs[:]
	tail := "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
	userBody := userReviewInstructions + "\n" + defensiveReview + tail
	type g struct {
		name                 string
		proposal, contextual bool
		body                 string
		skills               []string
		review               bool
		drafts               draftRules
	}
	list := []g{
		{"user-current", false, true, userBody, all, true, noDrafts},
		{"user-prior", false, true, previousUserIntro + tail, all, false, noDrafts},
	}
	if mode == "project" {
		list = []g{
			{"v0161", true, true, projectReviewBody(), all, true, drafts0161},
			{"v016", true, true, projectReviewBody(), all, true, drafts0160},
			{"v015", true, true, projectReviewBody(), all, true, noDrafts},
			{"v013", true, true, previousProjectIntro + "\n" + projectInstructions + tail, all, false, noDrafts},
			{"retest", true, true, orchestratorBody + "\n" + projectInstructions + "\n" + previousHTTPReview + "\n" + httpRetestInstructions, all, false, noDrafts},
			{"http", true, true, orchestratorBody + "\n" + projectInstructions + "\n" + previousHTTPReview, all, false, noDrafts},
			{"contextual", true, true, orchestratorBody + "\n" + projectInstructions, base, false, noDrafts},
			{"prevproject", true, false, orchestratorBody + "\n" + previousProjectInstructions, base, false, noDrafts},
			{"proposal", true, false, orchestratorBody, base, false, noDrafts},
			{"plain", false, false, orchestratorBody, base, false, noDrafts},
		}
	}
	var out []probeGen
	for _, x := range list {
		old := u7Resource(t, s, "adam-orchestrator", model)
		r := &old.resource
		r.documentProposal, r.contextualSkills, r.body, r.agent.Skills = x.proposal, x.contextual, x.body, x.skills
		r.workDrafts = x.drafts
		if x.review {
			r.description, r.agent.Objective = reviewDescription, reviewObjective
		}
		out = append(out, probeGen{x.name, old})
	}
	return out
}

func TestAllReleasedGenerationsUpgrade(t *testing.T) {
	for _, mode := range []string{"user", "project"} {
		for _, model := range []string{"", "fixture/prior#low"} {
			for n := range map[string]int{"user": 2, "project": 10}[mode] {
				for _, action := range []string{"update", "withdraw", "edited", "edited-withdraw"} {
					lab := labSite(t)
					s, err := NewUserSite(lab.home, "", "")
					if mode == "project" {
						s, err = NewProjectSite(lab.workspace, lab.home, "")
					}
					if err != nil {
						t.Fatal(err)
					}
					g := baselineGenerations(t, s, mode, model)[n]
					t.Run(mode+"/"+model+"/"+g.name+"/"+action, func(t *testing.T) {
						if err := g.site.install(preview(t, g.site, false)); err != nil {
							t.Fatal(err)
						}
						edited := action[0] == 'e'
						if edited {
							b, _ := os.ReadFile(g.site.target())
							write(t, g.site.target(), string(b)+"\nlocal edit\n")
						}
						before := image(t, lab.lab)
						remove := action == "withdraw" || action == "edited-withdraw"
						p := corePreview(t, s, CoreConfig{Common: model}, remove)
						if edited {
							if p.Conflict == "" || s.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, lab.lab)) {
								t.Fatalf("edited not preserved: %q", p.Conflict)
							}
							return
						}
						coreApply(t, s, p)
						if remove {
							assertAbsent(t, g.site.target())
							return
						}
						sites, _ := s.coreSites(CoreConfig{Common: model})
						for _, x := range sites {
							if x.resource.id == "adam-orchestrator" {
								if b, _ := os.ReadFile(x.target()); string(b) != x.resource.content(model) {
									t.Fatal("not current")
								}
							}
						}
						if again := corePreview(t, s, CoreConfig{Common: model}, false); again.Changes() {
							t.Fatal("not idempotent")
						}
					})
				}
			}
		}
	}
}
