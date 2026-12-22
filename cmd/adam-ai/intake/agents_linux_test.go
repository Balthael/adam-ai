package intake

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func u7Resource(t *testing.T, s Site, id, model string) Site {
	t.Helper()
	selected, err := s.ForResource(id, model)
	if err != nil {
		t.Fatal(err)
	}
	return selected
}

func TestOrchestratorSkillPolicyPerGeneration(t *testing.T) {
	s := u7Resource(t, labSite(t), "adam-orchestrator", "")
	for _, tt := range []struct {
		name                 string
		proposal, contextual bool
		limit                string
		exceptions           int
	}{
		{"U7", false, false, "Do not run tools, load skills,", 0},
		{"T5", true, false, "Do not run any other tool, load skills,", 1},
		{"project", true, true, "Apart from loading a permitted Core skill", 6},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := s.resource
			r.agent.Skills = projectSkillIDs[:]
			r.documentProposal, r.contextualSkills = tt.proposal, tt.contextual
			def := r.content("")
			if !strings.Contains(def, tt.limit) || strings.Count(def, `"effect":"allow"`) != tt.exceptions ||
				strings.Contains(def, `"action":"skill"`) != tt.contextual ||
				strings.Contains(def, `"action":"adam_propose_document"`) != tt.proposal {
				t.Fatal("rendered permission rules and instruction limits disagree")
			}
		})
	}
}

func TestU7ClosedResourceCatalog(t *testing.T) {
	want := []string{"adam-analyst", "adam-reviewer", "adam-orchestrator", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review"}
	ids := AgentResourceIDs()
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v; want %v", ids, want)
	}
	ids[0] = "other"
	if !slices.Equal(AgentResourceIDs(), want) {
		t.Fatal("changing returned IDs changed the catalog")
	}
}

func u7Err(t *testing.T, err error, message string) {
	t.Helper()
	if err == nil || err.Error() != message {
		t.Fatalf("error = %v; want %q", err, message)
	}
}

func TestU7ResourceLifecycle(t *testing.T) {
	for _, tc := range []struct {
		id, rel, mark string
	}{
		{"adam-analyst", "adam-analyst.md", "hipótesis"},
		{"adam-reviewer", "adam-reviewer.md", "directamente"},
		{"adam-evidence-handling", "skills/adam-evidence-handling/SKILL.md", "name: adam-evidence-handling"},
		{"adam-hypothesis-handling", "skills/adam-hypothesis-handling/SKILL.md", "name: adam-hypothesis-handling"},
		{"adam-finding-review", "skills/adam-finding-review/SKILL.md", "name: adam-finding-review"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			base := labSite(t)
			write(t, base.workspace+"/.opencode/agents/user.md", "unmanaged agent")
			write(t, base.workspace+"/.opencode/opencode.json", "{}")
			write(t, base.workspace+"/.opencode/skills/user/SKILL.md", "unmanaged skill")
			s := u7Resource(t, base, tc.id, "")
			before := image(t, base.lab)
			p := preview(t, s, false)
			target := base.workspace + "/.opencode/" + tc.rel
			receipt := base.state + "/" + tc.id + ".json"
			privateRole := !strings.HasPrefix(tc.rel, "skills/")
			if privateRole {
				target = base.state + "/" + tc.rel
				receipt = base.state + "/" + tc.id + ".private.json"
			}
			if !p.Changes() || p.Overview().Present || p.Overview().Managed || p.Overview().Verified {
				t.Fatal(p.Overview())
			}
			for _, want := range []string{tc.id, target, receipt, "host loading not verified"} {
				if !strings.Contains(strings.Join(p.Lines(), "\n"), want) {
					t.Fatalf("missing %q from %v", want, p.Lines())
				}
			}
			u7Err(t, s.Apply(p, false), "cancelled; no changes")
			if !maps.Equal(before, image(t, base.lab)) {
				t.Fatal("preview or cancellation changed fixture")
			}
			if err := s.Apply(p, true); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(target)
			if err != nil || !strings.Contains(string(b), tc.mark) {
				t.Fatalf("not the requested definition: %v, %s", err, b)
			}
			if privateRole {
				assertAbsent(t, publicRolePath(base, tc.id))
				for _, line := range []string{"\nmode: subagent\n", "\npermissions: [{\"action\":\"*\",\"resource\":\"*\",\"effect\":\"deny\"}]\n", "\ndescription: "} {
					if !strings.Contains(string(b), line) {
						t.Fatalf("missing native agent field %q", line)
					}
				}
				if strings.Contains(string(b), "\nmodel:") {
					t.Fatal("invented default model")
				}
			}
			p = preview(t, s, false)
			status := p.Overview()
			if p.Changes() || !status.Present || !status.Managed || !status.Verified ||
				status.ResourceID != tc.id || status.Name == "" || status.Description == "" ||
				!strings.Contains(strings.Join(p.Inspection(), "\n"), "OpenCode loading: not verified") {
				t.Fatal(p.Inspection())
			}
			if privateRole {
				if len(status.Skills) < 2 || !strings.Contains(strings.Join(p.Lines(), "\n"), "Associated skills (separately managed)") {
					t.Fatal(p.Lines())
				}
				status.Skills[0] = "operator"
				if p.Overview().Skills[0] != "adam-evidence-handling" {
					t.Fatal("changing overview altered the plan")
				}
			}
			installed := image(t, base.lab)
			mustApply(t, s, false)
			if !maps.Equal(installed, image(t, base.lab)) {
				t.Fatal("repeat replaced or added resources")
			}
			r := preview(t, s, true)
			if !r.Changes() {
				t.Fatal(r.Lines())
			}
			u7Err(t, s.Apply(r, false), "cancelled; no changes")
			if !maps.Equal(installed, image(t, base.lab)) {
				t.Fatal("cancelled removal changed fixture")
			}
			mustApply(t, s, true)
			if !maps.Equal(before, image(t, base.lab)) || preview(t, s, true).Changes() {
				t.Fatal("removal did not restore the original fixture")
			}
		})
	}
}

func TestU7OrchestratorNativeProjection(t *testing.T) {
	base := labSite(t)
	id, model := "adam-orchestrator", "fixture/namespace/synthetic:free#review"
	s := u7Resource(t, base, id, model)
	mustApply(t, s, false)
	content, gotModel, err := s.Projection()
	if err != nil || gotModel != model {
		t.Fatalf("projection model = %q, %v", gotModel, err)
	}
	for _, line := range []string{"\nmode: primary\n", "\npermissions: [{\"action\":\"*\",\"resource\":\"*\",\"effect\":\"deny\"}]\n", "\nmodel: \"" + model + "\"\n"} {
		if !strings.Contains(content, line) {
			t.Errorf("projection missing %q", line)
		}
	}
	for _, line := range []string{"\nhidden:", "\ndefault_agent:"} {
		if strings.Contains(content, line) {
			t.Errorf("projection unexpectedly contains %q", line)
		}
	}
}

func TestU7ModelIsExplicitAndDoesNotChangePermissions(t *testing.T) {
	const model = "example/fixture-1#review"
	s := labSite(t)
	before := image(t, s.lab)
	for _, tc := range []struct{ id, model, want string }{
		{"../adam-analyst", "", "unknown Adam agent resource"},
		{"adam-engagement-intake", "", "unknown Adam agent resource"},
		{"adam-finding-review", model, "model selection applies only to agents"},
		{"adam-analyst", "example", "expected model in provider/model[#variant] form (up to 128 characters)"},
		{"adam-analyst", " example/fixture", "expected model in provider/model[#variant] form (up to 128 characters)"},
		{"adam-analyst", "example/fixture\npermissions: []", "expected model in provider/model[#variant] form (up to 128 characters)"},
		{"adam-analyst", "example/fixture#bad#variant", "expected model in provider/model[#variant] form (up to 128 characters)"},
		{"adam-analyst", "x/" + strings.Repeat("x", 127), "expected model in provider/model[#variant] form (up to 128 characters)"},
	} {
		_, err := s.ForResource(tc.id, tc.model)
		u7Err(t, err, tc.want)
	}
	u7Resource(t, s, "adam-analyst", "x/"+strings.Repeat("x", 126))
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("selection wrote to disk")
	}
	defaultAgent := u7Resource(t, s, "adam-reviewer", "")
	selectedAgent := u7Resource(t, s, "adam-reviewer", model)
	plan := preview(t, defaultAgent, false)
	u7Err(t, selectedAgent.Apply(plan, true), "plan changed; approval expired. Review a new plan")
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("approval for another model wrote to disk")
	}
	mustApply(t, defaultAgent, false)
	path := s.state + "/adam-reviewer.md"
	plain, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	installed := image(t, s.lab)
	p := preview(t, selectedAgent, false)
	if o := p.Overview(); p.Changes() || !o.Verified || o.RequestedModel != model || o.InstalledModel != "" {
		t.Fatal(p.Lines())
	}
	u7Err(t, selectedAgent.Apply(p, true), "model differs; review removal before installing")
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(plain) || !maps.Equal(installed, image(t, s.lab)) {
		t.Fatal("model conflict changed the installed agent")
	}
	mustApply(t, defaultAgent, true)
	mustApply(t, selectedAgent, false)
	explicit, err := os.ReadFile(path)
	line := "\nmodel: \"" + model + "\"\n"
	if err != nil || !strings.Contains(string(explicit), line) ||
		strings.Replace(string(explicit), line, "\n", 1) != string(plain) {
		t.Fatalf("model changed more than its own field: %v\n%s", err, explicit)
	}
	p = preview(t, defaultAgent, true)
	if o := p.Overview(); !p.Changes() || !o.Verified || o.RequestedModel != "" || o.InstalledModel != model ||
		!strings.Contains(strings.Join(p.Lines(), "\n"), model) {
		t.Fatal(p.Lines())
	}
	mustApply(t, defaultAgent, true)
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("removal without the installed model left files behind")
	}
}

func TestU7ReceiptCannotAuthorizeNoncanonicalBytes(t *testing.T) {
	base := labSite(t)
	s := u7Resource(t, base, "adam-analyst", "test/fixture")
	mustApply(t, s, false)
	path := base.state + "/adam-analyst.md"
	receipt := base.state + "/adam-analyst.private.json"
	installed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	// Substitute bytes that are not in the catalog and make both recorded
	// digests match; that must fail the receipt check, not only the file check.
	const noncanonical = "not a catalog definition"
	oldHash := fmt.Sprintf("%x", sha256.Sum256(installed))
	newHash := fmt.Sprintf("%x", sha256.Sum256([]byte(noncanonical)))
	if strings.Count(string(reg), oldHash) != 2 {
		t.Fatal("fixture must replace both recorded digests")
	}
	write(t, path, noncanonical)
	write(t, receipt, strings.ReplaceAll(string(reg), oldHash, newHash))
	before := image(t, base.lab)
	content, projectedModel, err := s.Projection()
	u7Err(t, err, "unrecognized ownership record; nothing may be changed")
	if content != "" || projectedModel != "" || !maps.Equal(before, image(t, base.lab)) {
		t.Fatal("invalid receipt was projected or changed fixtures")
	}
}

func TestU7RollbackKeepsOtherManagedResources(t *testing.T) {
	base := labSite(t)
	mustApply(t, base, false)
	other := u7Resource(t, base, "adam-evidence-handling", "")
	mustApply(t, other, false)
	for _, path := range []string{base.state + "/adam-reviewer.md", base.state + "/adam-reviewer.private.json"} {
		t.Run(path, func(t *testing.T) {
			s := u7Resource(t, base, "adam-reviewer", "")
			s.writeBytes = func(dest string, f *os.File, b []byte) error {
				if dest == path {
					_, _ = f.Write(b[:2])
					return errors.New("injected short write")
				}
				_, err := f.Write(b)
				return err
			}
			before := image(t, base.lab)
			if err := s.Apply(preview(t, s, false), true); err == nil || !strings.Contains(err.Error(), "injected short write") {
				t.Fatalf("unexpected result: %v", err)
			}
			if !maps.Equal(before, image(t, base.lab)) || !preview(t, base, false).Overview().Verified || !preview(t, other, false).Overview().Verified {
				t.Fatal("rollback changed the existing installations")
			}
		})
	}
}

func TestU7LeavesDefaultU3PlanAndDestinationsUnchanged(t *testing.T) {
	base := labSite(t)
	p := preview(t, base, false)
	agent := u7Resource(t, base, "adam-analyst", "test/fixture")
	u7Err(t, agent.Apply(p, true), "plan changed; approval expired. Review a new plan")
	if !slices.Equal(preview(t, base, false).Lines(), p.Lines()) {
		t.Fatal("selection altered the default site")
	}
	dest := base.workspace + "/.opencode/skills/adam-engagement-intake/SKILL.md"
	receipt := base.home + "/.local/state/adam-ai/adam-engagement-intake.json"
	want := []string{
		"Installation Plan", "Host: OpenCode | Component: Engagement Intake (Skill 1.0)",
		"Workspace: " + base.workspace, "Destination: " + dest, "Ownership record: " + receipt,
		"Absent, not owned", fmt.Sprintf("Expected content SHA-256: %x", sha256.Sum256([]byte(skill))),
		"Conflict: none", "Verify: identity and SHA-256 readback; host loading not verified.",
	}
	if got := p.Lines(); len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		t.Fatalf("default plan changed: %v", got)
	}
	before := image(t, base.lab)
	if err := base.Apply(p, true); err != nil {
		t.Fatal(err)
	}
	state, err := os.ReadFile(receipt)
	if err != nil || strings.Contains(string(state), `"Model"`) {
		t.Fatal("default receipt format changed", err)
	}
	mustApply(t, base, true)
	if !maps.Equal(before, image(t, base.lab)) {
		t.Fatal("default removal changed fixture")
	}
}

func TestU7IdenticalUnownedAndChangedOwnedFilesArePreserved(t *testing.T) {
	base := labSite(t)
	s := u7Resource(t, base, "adam-analyst", "")
	path := base.state + "/adam-analyst.md"
	mustApply(t, s, false)
	canonical, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, s, true)
	write(t, path, string(canonical))
	before := image(t, base.lab)
	p := preview(t, s, false)
	u7Err(t, s.Apply(p, true), "existing file; never adopted")
	if p.Changes() || p.Overview().Managed || !maps.Equal(before, image(t, base.lab)) {
		t.Fatal("adopted an identical unmanaged file")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	mustApply(t, s, false)
	p = preview(t, s, true)
	if err := os.Rename(path, path+".operator"); err != nil {
		t.Fatal(err)
	}
	write(t, path, string(canonical))
	before = image(t, base.lab)
	u7Err(t, s.Apply(p, true), "plan changed; approval expired. Review a new plan")
	fresh := preview(t, s, true)
	u7Err(t, s.Apply(fresh, true), "file changed or replaced; preserved")
	if fresh.Overview().Verified || !maps.Equal(before, image(t, base.lab)) {
		t.Fatal("replaced owned file was treated as owned by matching bytes alone")
	}
}
