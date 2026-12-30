package intake

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testShortcut = ".opencode/commands/adam-review-http-evidence.md"

func TestNativeFirstExportRemainsOperatorOwned(t *testing.T) {
	lab := labSite(t)
	s, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	coreApply(t, s, corePreview(t, s, CoreConfig{}, false))
	slot := filepath.Join(s.state, "selected-response.http")
	raw := "HTTP/1.1 200 OK\r\nSet-Cookie: sid=fixture; HttpOnly\r\n\r\n"
	if err := os.WriteFile(slot, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	if p := corePreview(t, s, CoreConfig{}, false); !p.Verified || p.Changes() {
		t.Fatal("operator export disturbed the settled installation")
	}
	coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
	if b, err := os.ReadFile(slot); err != nil || string(b) != raw {
		t.Fatal("withdrawal changed the operator's export")
	}
}

func TestNativeFirstSkillRoute(t *testing.T) {
	for _, s := range []string{"Prepare redacted HTTP evidence", "Kali", "PortSwigger", "distribution", "do not install"} {
		if !strings.Contains(cookieAttributeReview, s) {
			t.Errorf("cookie review lacks operator route: %q", s)
		}
	}
	if !strings.Contains(httpTransportReview, "already selected") {
		t.Error("HSTS review does not distinguish supplied evidence from a tool request")
	}
}

func firstHTTPProject(t *testing.T, model string) (Site, Site, Site) {
	t.Helper()
	lab := labSite(t)
	s, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	old := u7Resource(t, s, "adam-orchestrator", model)
	old.resource.documentProposal, old.resource.contextualSkills = true, true
	old.resource.agent.Skills = append([]string(nil), projectSkillIDs[:]...)
	old.resource.agent.Skills = append(old.resource.agent.Skills, httpTransportID, cookieReviewID)
	old.resource.body += "\n" + projectInstructions + "\n" + previousHTTPReview
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(old.resource.content("")))); got != "ec8268a090834132f3059d21b4032e78cce27dacd1f446ef509d63dbb227c760" {
		t.Fatalf("unexpected first U10 generation: %s", got)
	}
	if err := old.install(preview(t, old, false)); err != nil {
		t.Fatal(err)
	}
	return lab, s, old
}

func TestU10RetestDraftUpgrade(t *testing.T) {
	const model = "fixture/common"
	lab, s, old := firstHTTPProject(t, model)
	cfg := CoreConfig{Common: model}
	before := image(t, lab.lab)
	plan := corePreview(t, s, cfg, false)
	if s.ApplyCore(plan, false) == nil || !maps.Equal(before, image(t, lab.lab)) {
		t.Fatal("unapproved retest update changed the project")
	}
	coreApply(t, s, plan)
	def, err := os.ReadFile(old.target())
	if err != nil || !strings.Contains(string(def), `model: "fixture/common"`) ||
		!strings.Contains(string(def), "Retest assessment and finding draft") ||
		strings.Count(string(def), `"action":"skill"`) != 18 {
		t.Fatal("upgrade lost model, retest contract or skill permissions")
	}
	if settled := corePreview(t, s, cfg, false); !settled.Verified || settled.Changes() {
		t.Fatal("retest upgrade did not converge")
	}
}

func TestU10RetestOwnership(t *testing.T) {
	t.Run("edited definition", func(t *testing.T) {
		lab, s, old := firstHTTPProject(t, "")
		write(t, old.target(), old.resource.content("")+"\nOperator edit\n")
		before := image(t, lab.lab)
		p := corePreview(t, s, CoreConfig{}, false)
		if p.Conflict == "" || s.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, lab.lab)) {
			t.Fatal("edited first U10 definition was not protected")
		}
	})
	t.Run("owned withdrawal", func(t *testing.T) {
		_, s, old := firstHTTPProject(t, "")
		coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
		assertAbsent(t, old.target())
	})
}

func TestU10AcceptedRetestUpgrade(t *testing.T) {
	lab := labSite(t)
	s, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	old := u7Resource(t, s, "adam-orchestrator", "")
	old.resource.contextualSkills, old.resource.documentProposal = true, true
	old.resource.agent.Skills = append(append([]string(nil), projectSkillIDs[:]...), httpTransportID, cookieReviewID)
	old.resource.body += "\n" + projectInstructions + "\n" + previousHTTPReview + "\n" + httpRetestInstructions
	prior := old.resource.content("")
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(prior))); got != "dc1507cd38ed6b95600fc1014f55ae3cb0cd4b3368d01a30b44b41f8a0853f3e" {
		t.Fatalf("not the accepted Kali primary: %s", got)
	}
	if err := old.install(preview(t, old, false)); err != nil {
		t.Fatal(err)
	}
	shortcut := s
	shortcut.resource = httpReviewResources()[0]
	shortcut.resource.body = `---
description: Review selected HTTP evidence or compare before/after samples
agent: adam-orchestrator
---

Use the HTTP evidence review workflow in your project instructions. Ask for any missing claim, engagement or selected synthetic HTTP evidence in the next ordinary message; never request cookie values. Choose only the procedures pertinent to the operator's question. Return the evidence IDs, a scoped verdict, and its limits. Do not contact a target or record a finding.
`
	if err := shortcut.install(preview(t, shortcut, false)); err != nil {
		t.Fatal(err)
	}
	coreApply(t, s, corePreview(t, s, CoreConfig{}, false))
	def, err := os.ReadFile(old.target())
	front, _, _ := strings.Cut(prior, "\n---\n")
	front = strings.Replace(front, old.resource.description, assessmentDescription, 1)
	// v0.1.6 adds exactly the adam-work ask rules after the inert proposal.
	proposal := `{"action":"adam_propose_document","resource":"proposal","effect":"allow"}`
	front = strings.Replace(front, proposal, proposal+`,{"action":"read","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/resume/*","effect":"deny"}`, 1)
	web := ""
	for _, id := range testWebSkillIDs {
		web += `,{"action":"skill","resource":"` + id + `","effect":"allow"}`
	}
	front = strings.Replace(front, "}]", "}"+web+startRule+mcpAskRules+shellRules+"]", 1)
	if err != nil || !strings.HasPrefix(string(def), front+"\n---\n") || string(def) == prior {
		t.Fatal("expected an updated contract with the prior permissions plus the adam-work, web skill, assessment and MCP rules")
	}
	if b, err := os.ReadFile(shortcut.target()); err != nil || string(b) != httpReviewCommand {
		t.Fatal("accepted shortcut did not upgrade")
	}
	if p := corePreview(t, s, CoreConfig{}, false); !p.Verified || p.Changes() {
		t.Fatal("updated Core did not converge")
	}
}

func TestU10DocumentaryReviewContract(t *testing.T) {
	lab := labSite(t)
	s, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	coreApply(t, s, corePreview(t, s, CoreConfig{}, false))
	for path, phrases := range map[string][]string{
		".opencode/agents/adam-orchestrator.md": {
			"do not block documentary analysis", "pending is not permission",
			"Retest only:", "Report requested:", "Burp",
			"need not name a workflow", "do not invent a specialist", "do not extrapolate",
		},
		testShortcut: {"Do not require administrative fields"},
	} {
		b, err := os.ReadFile(s.workspace + "/" + path)
		if err != nil {
			t.Fatal(err)
		}
		for _, phrase := range phrases {
			if !strings.Contains(string(b), phrase) {
				t.Errorf("%s: missing %q", path, phrase)
			}
		}
		if strings.Contains(string(b), "stop and identify what the operator must supply") ||
			strings.Contains(string(b), "Ask for any missing claim, engagement") {
			t.Errorf("%s: unconditional administrative gate still installed", path)
		}
	}
}

func TestU10ManagedHTTPWorkflow(t *testing.T) {
	for _, scenario := range []string{"install and remove", "manual shortcut", "upgrade U9", "withdraw U9", "edited U9", "manual shortcut on upgrade U9", "manual shortcut on withdraw U9"} {
		t.Run(scenario, func(t *testing.T) {
			lab := labSite(t)
			s, err := NewProjectSite(lab.workspace, lab.home, "")
			if err != nil {
				t.Fatal(err)
			}
			cfg := CoreConfig{}
			if strings.HasSuffix(scenario, "U9") {
				old := u7Resource(t, s, "adam-orchestrator", "fixture/common")
				old.resource.documentProposal, old.resource.contextualSkills = true, true
				old.resource.agent.Skills = []string{"adam-engagement-intake", "adam-scope-handling", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review"}
				old.resource.body += "\n" + projectInstructions
				if got := fmt.Sprintf("%x", sha256.Sum256([]byte(old.resource.content("")))); got != "506585b6b52adceafe84660a7cac112863c07abff82b6b36e5072b598dafc945" {
					t.Fatalf("not the released U9 primary: %s", got)
				}
				cfg.Common = old.model
				if err := old.install(preview(t, old, false)); err != nil {
					t.Fatal(err)
				}
				if scenario == "edited U9" {
					write(t, old.target(), old.resource.content(old.model)+"\nOperator edit\n")
				}
			}
			manual := strings.HasPrefix(scenario, "manual shortcut")
			if manual {
				source, err := os.ReadFile("commands/adam-review-http-evidence.md")
				if err != nil {
					t.Fatal(err)
				}
				write(t, s.workspace+"/"+testShortcut, string(source))
			}
			remove := strings.HasSuffix(scenario, "withdraw U9")
			before := image(t, lab.lab)
			p := corePreview(t, s, cfg, remove)
			if (manual && !remove) || scenario == "edited U9" {
				if p.Conflict == "" || s.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, lab.lab)) {
					t.Fatal("a conflicting resource did not block the transaction intact")
				}
				return
			}
			if s.ApplyCore(p, false) == nil || !maps.Equal(before, image(t, lab.lab)) {
				t.Fatal("unapproved plan changed the project")
			}
			coreApply(t, s, p)
			primary := s.workspace + "/.opencode/agents/adam-orchestrator.md"
			if !remove {
				cmd, err := os.ReadFile(s.workspace + "/" + testShortcut)
				if err != nil || !strings.Contains(string(cmd), "agent: adam-orchestrator") {
					t.Fatal("managed shortcut not installed")
				}
				def, err := os.ReadFile(primary)
				if err != nil || strings.Count(string(def), `"action":"skill"`) != 18 {
					t.Fatal("expected eighteen exact skill permissions")
				}
				for _, id := range []string{"adam-http-transport-review", "adam-cookie-attribute-review"} {
					b, err := os.ReadFile(s.workspace + "/.opencode/skills/" + id + "/SKILL.md")
					if err != nil || !strings.Contains(string(b), "name: "+id) || !strings.Contains(string(def), "`"+id+"`") {
						t.Fatalf("missing procedure or route: %s", id)
					}
				}
				if settled := corePreview(t, s, cfg, false); !settled.Verified || settled.Changes() {
					t.Fatal("managed installation did not converge")
				}
				if cfg.Common != "" && !strings.Contains(string(def), `model: "fixture/common"`) {
					t.Fatal("upgrade lost the selected project model")
				}
				coreApply(t, s, corePreview(t, s, cfg, true))
			}
			assertAbsent(t, primary)
			if manual {
				path := s.workspace + "/" + testShortcut
				if got, ok := image(t, lab.lab)[path]; !ok || got != before[path] {
					t.Fatal("U9 withdrawal changed the operator's shortcut")
				}
			} else {
				assertAbsent(t, s.workspace+"/"+testShortcut)
			}
			assertAbsent(t, s.workspace+"/.opencode/skills/adam-cookie-attribute-review")
			assertAbsent(t, s.workspace+"/.opencode/skills/adam-http-transport-review")
		})
	}
}

func TestU10SpecialistsRequireProjectPrimary(t *testing.T) {
	lab := labSite(t)
	project, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	const allow = `{"action":"skill","resource":"%s","effect":"allow"}`
	ids := []string{"adam-engagement-intake", "adam-scope-handling", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review", "adam-http-transport-review", "adam-cookie-attribute-review"}
	ids = append(ids, testWebSkillIDs...)
	var rules []string
	for _, id := range ids {
		rules = append(rules, fmt.Sprintf(allow, id))
	}
	for _, site := range []Site{lab, project} {
		resources, err := site.coreSites(CoreConfig{})
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range resources {
			r := entry.resource
			if !site.project && (r.id == httpReviewID || r.id == httpTransportID || r.id == cookieReviewID || slices.Contains(testWebSkillIDs, r.id)) {
				t.Fatalf("%s leaked into the laboratory", r.id)
			}
			def := r.content("")
			if site.project && r.id == "adam-orchestrator" {
				if strings.Count(def, `"action":"skill"`) != len(ids) || !strings.Contains(def, strings.Join(rules, ",")) {
					t.Fatal("expected the exact project skill exceptions in order")
				}
			} else if strings.Contains(def, `"action":"skill"`) {
				t.Fatalf("unexpected skill permission in %s", r.id)
			}
		}
	}
}
