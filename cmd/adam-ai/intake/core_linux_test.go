package intake

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

var coreNativePaths = []string{
	"agents/adam-orchestrator.md",
	"skills/adam-engagement-intake/SKILL.md", "skills/adam-evidence-handling/SKILL.md",
	"skills/adam-hypothesis-handling/SKILL.md", "skills/adam-finding-review/SKILL.md",
}

var internalRoles = []string{"adam-analyst", "adam-reviewer"}

func publicRolePath(s Site, id string) string {
	return s.workspace + "/.opencode/agents/" + id + ".md"
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected no resource at %s: %v", path, err)
	}
}

// Install fixtures using the previous public layout, receipt name and role
// document rather than deriving any old path from the current layout.
func installPublicRole(t *testing.T, s Site, id, model string, primary bool) Site {
	t.Helper()
	old := u7Resource(t, s, id, model)
	r := old.resource
	old.resource = resource{
		id: id, path: ".opencode/agents/" + id + ".md", name: r.name,
		description: r.description, body: r.body, agent: r.agent, legacyPrimary: primary,
	}
	mustApply(t, old, false)
	if !preview(t, old, true).Overview().Verified {
		t.Fatal("legacy fixture is not a verified installation")
	}
	return old
}

func corePreview(t *testing.T, s Site, c CoreConfig, remove bool) CorePlan {
	t.Helper()
	p, err := s.PreviewCore(c, remove)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func coreApply(t *testing.T, s Site, p CorePlan) {
	t.Helper()
	if err := s.ApplyCore(p, true); err != nil {
		t.Fatal(err)
	}
}

// Seed real files and receipts without depending on a git checkout or
// maintaining a second installation pipeline in the tests.
func fourSkillProject(t *testing.T, model string, proposal bool) (Site, Site, string) {
	t.Helper()
	lab := labSite(t)
	s, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	old := u7Resource(t, s, "adam-orchestrator", model)
	old.resource.documentProposal = proposal
	for _, prior := range []Site{s, u7Resource(t, s, "adam-evidence-handling", ""),
		u7Resource(t, s, "adam-hypothesis-handling", ""), u7Resource(t, s, "adam-finding-review", ""), old} {
		if err := prior.install(preview(t, prior, false)); err != nil {
			t.Fatal(err)
		}
	}
	return s, old, lab.lab
}

func TestProjectFourSkillInstallation(t *testing.T) {
	const model = "fixture/prior#low"
	for _, tc := range []struct {
		name             string
		proposal, remove bool
	}{
		{"update proposal generation", true, false},
		{"withdraw proposal generation", true, true},
		{"update pre-proposal generation", false, false},
		{"withdraw pre-proposal generation", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, old, root := fourSkillProject(t, model, tc.proposal)
			foreign := s.workspace + "/.opencode/skills/operator-notes/SKILL.md"
			write(t, foreign, "operator's own skill")
			foreignBefore := image(t, root)[foreign]
			previous := old.resource.content(model)
			checkBody := func(want string) {
				t.Helper()
				b, err := os.ReadFile(old.target())
				if err != nil || string(b) != want {
					t.Fatalf("unexpected primary definition: %v", err)
				}
			}
			scope := s.workspace + "/.opencode/skills/adam-scope-handling/SKILL.md"
			p := corePreview(t, s, CoreConfig{Common: model}, tc.remove)
			if err := s.ApplyCore(p, false); err == nil {
				t.Fatal("accepted a cancelled change")
			}
			checkBody(previous)
			assertAbsent(t, scope)
			coreApply(t, s, p)
			if !tc.remove {
				checkBody(oldWithProjectContract(model, old))
				if b, err := os.ReadFile(scope); err != nil || string(b) != scopeHandling {
					t.Fatalf("missing owned fifth skill: %v", err)
				}
				if again := corePreview(t, s, CoreConfig{Common: model}, false); !again.Verified || again.Changes() {
					t.Fatal("updating the same installation again requested a change")
				}
				coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
			}
			assertAbsent(t, old.target())
			assertAbsent(t, old.receipt())
			assertAbsent(t, scope)
			if image(t, root)[foreign] != foreignBefore {
				t.Fatal("changed an unrelated operator skill")
			}
		})
	}
}

func TestProjectFourSkillConflictsPreserveTree(t *testing.T) {
	for _, generation := range []string{"pre-proposal", "proposal"} {
		for _, change := range []string{"primary edited", "primary replaced", "skill edited", "foreign fifth skill"} {
			t.Run(generation+"/"+change, func(t *testing.T) {
				s, old, root := fourSkillProject(t, "", generation == "proposal")
				switch change {
				case "primary edited":
					write(t, old.target(), "operator edit")
				case "primary replaced":
					write(t, old.target()+".replacement", old.resource.content(""))
					if err := os.Rename(old.target()+".replacement", old.target()); err != nil {
						t.Fatal(err)
					}
				case "skill edited":
					write(t, s.target(), "operator edit")
				case "foreign fifth skill":
					write(t, s.workspace+"/.opencode/skills/adam-scope-handling/SKILL.md", scopeHandling)
				}
				before := image(t, root)
				for _, remove := range []bool{false, true} {
					p := corePreview(t, s, CoreConfig{}, remove)
					if p.Conflict == "" || p.Changes() || s.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, root)) {
						t.Fatalf("did not preserve the conflicting installation (remove=%v)", remove)
					}
				}
			})
		}
	}
}

func oldWithProjectContract(model string, s Site) string {
	s.resource.documentProposal = true
	s.resource.useCurrentContract()
	s.resource.agent.Skills = append([]string{"adam-engagement-intake", "adam-scope-handling", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review", httpTransportID, cookieReviewID}, testWebSkillIDs...)
	return s.resource.content(model)
}

func TestProjectFiveSkillPolicyUpgradeAndWithdrawal(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run(fmt.Sprintf("remove=%v", remove), func(t *testing.T) {
			const model = "fixture/prior#low"
			lab := labSite(t)
			s, err := NewProjectSite(lab.workspace, lab.home, "")
			if err != nil {
				t.Fatal(err)
			}
			old := u7Resource(t, s, "adam-orchestrator", model)
			old.resource.documentProposal = true
			old.resource.body += "\n" + previousProjectInstructions
			// Digest of the default-model primary from the actual T5 installation.
			if fmt.Sprintf("%x", sha256.Sum256([]byte(old.resource.content("")))) != "b40db138785c9ab852c0b80ab87ea02f1a4b3bb95596a5fbac20d056396a728f" {
				t.Fatal("fixture no longer reproduces the previous installed generation")
			}
			if err := old.install(preview(t, old, false)); err != nil {
				t.Fatal(err)
			}
			p := corePreview(t, s, CoreConfig{Common: model}, remove)
			if p.Conflict != "" || !p.Changes() {
				t.Fatal(p.Lines)
			}
			coreApply(t, s, p)
			if !remove {
				b, err := os.ReadFile(old.target())
				if err != nil || !strings.Contains(string(b), `model: "fixture/prior#low"`) ||
					strings.Count(string(b), `"action":"skill"`) != 18 {
					t.Fatalf("updated generation missing model or skill rules: %v", err)
				}
				coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
			}
			assertAbsent(t, old.target())
		})
	}
}

func TestCoreApprovedLifecycle(t *testing.T) {
	s := labSite(t)
	write(t, s.workspace+"/.opencode/agents/user.md", "operator bytes")
	write(t, s.workspace+"/.opencode/opencode.json", `{"default_agent":"user"}`)
	write(t, s.state+"/operator-state", "operator bytes")
	write(t, s.state+"/engagements/selected", "synthetic engagement")
	write(t, s.state+"/evidence/selected", "synthetic primary artifact")
	write(t, s.home+"/.local/share/engram/store", "synthetic unrelated state")
	before := image(t, s.lab)
	empty, err := s.ReadCoreConfig()
	if err != nil || empty.Common != "" || len(empty.Overrides) != 0 {
		t.Fatalf("absent config = %+v, %v", empty, err)
	}
	cfg := CoreConfig{Common: "fixture/common:free", Overrides: map[string]string{
		"Orchestration": "fixture/namespace/orchestrate:free#high", "Reconnaissance": "fixture/recon",
		"Enumeration": "fixture/enum", "Vulnerability Analysis": "fixture/analysis",
		"Exploitation": "fixture/reserved", "Post-Exploitation": "fixture/also-reserved",
		"Validation & Review": "fixture/review", "Reporting": "fixture/report",
	}}
	p := corePreview(t, s, cfg, false)
	if p.Workspace != s.workspace || p.Present || p.Managed || p.Verified || !p.Changes() || p.Conflict != "" {
		t.Fatal(p.Lines)
	}
	u7Err(t, s.ApplyCore(p, false), "cancelled; no changes")
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("planning or cancelling changed the lab")
	}
	coreApply(t, s, p)
	assertAbsent(t, s.workspace+"/.opencode/skills/adam-scope-handling")
	got, err := s.ReadCoreConfig()
	if err != nil || got.Common != cfg.Common || !maps.Equal(got.Overrides, cfg.Overrides) {
		t.Fatalf("readback = %+v, %v", got, err)
	}
	got.Overrides["Orchestration"] = "fixture/not-persisted"
	for _, rel := range coreNativePaths {
		b, err := os.ReadFile(s.workspace + "/.opencode/" + rel)
		if err != nil || len(b) == 0 {
			t.Fatalf("missing %s: %v", rel, err)
		}
		if strings.HasPrefix(rel, "agents/") {
			if strings.Contains(string(b), "## Working with the operator") {
				t.Fatal("project-only instructions were installed in the historical lab")
			}
			if !strings.Contains(string(b), "\npermissions: [{\"action\":\"*\",\"resource\":\"*\",\"effect\":\"deny\"}]\n") {
				t.Fatalf("missing deny-all in %s", rel)
			}
			if !strings.Contains(string(b), `model: "fixture/namespace/orchestrate:free#high"`) {
				t.Fatal("Orchestration override not configured")
			}
			if strings.Contains(string(b), "fixture/reserved") {
				t.Fatalf("reserved phase route escaped into %s", rel)
			}
		}
	}
	p = corePreview(t, s, cfg, false)
	if !p.Present || !p.Managed || !p.Verified || p.Changes() || p.Conflict != "" {
		t.Fatal(p.Lines)
	}
	installed := image(t, s.lab)
	coreApply(t, s, p)
	changed := cfg
	changed.Overrides = maps.Clone(cfg.Overrides)
	changed.Overrides["Reporting"] = "fixture/different"
	update := corePreview(t, s, changed, false)
	if update.Conflict != "" || !update.Changes() || update.Verified || s.ApplyCore(update, false) == nil || !maps.Equal(installed, image(t, s.lab)) {
		t.Fatal("preference change needs a separate reviewed update", update.Lines)
	}
	coreApply(t, s, update)
	got, err = s.ReadCoreConfig()
	if err != nil || got.Overrides["Reporting"] != "fixture/different" {
		t.Fatal("preference update was not verified", err)
	}
	installed = image(t, s.lab)
	p = corePreview(t, s, CoreConfig{}, true)
	if !p.Present || !p.Managed || !p.Verified || !p.Changes() || !strings.Contains(strings.Join(p.Lines, "\n"), "Backup:") {
		t.Fatal(p.Lines)
	}
	u7Err(t, s.ApplyCore(p, false), "cancelled; no changes")
	if !maps.Equal(installed, image(t, s.lab)) {
		t.Fatal("repeat, config conflict or cancelled removal changed lab")
	}
	coreApply(t, s, p)
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("removal did not restore the original fixture")
	}
	empty, err = s.ReadCoreConfig()
	if err != nil || empty.Common != "" || len(empty.Overrides) != 0 {
		t.Fatalf("removed config = %+v, %v", empty, err)
	}
}

func TestCoreKeepsInternalRolesOutOfProject(t *testing.T) {
	s := labSite(t)
	cfg := CoreConfig{Common: "fixture/common", Overrides: map[string]string{"Vulnerability Analysis": "fixture/analysis"}}
	before := image(t, s.lab)
	coreApply(t, s, corePreview(t, s, cfg, false))
	for _, id := range internalRoles {
		assertAbsent(t, publicRolePath(s, id))
		assertAbsent(t, s.state+"/"+id+".json")
		selected := u7Resource(t, s, id, "")
		content, model, err := selected.Projection()
		path := s.state + "/" + id + ".md"
		if data, readErr := os.ReadFile(path); readErr != nil || string(data) != content {
			t.Errorf("projection does not match private definition at %s: %v", path, readErr)
		}
		if err != nil || model != "" || !strings.Contains(content, "\nmode: subagent\n") ||
			!strings.Contains(content, "\npermissions: [{\"action\":\"*\",\"resource\":\"*\",\"effect\":\"deny\"}]\n") ||
			strings.Contains(content, "\nmodel:") {
			t.Errorf("unexpected private projection for %s: model=%q, err=%v", id, model, err)
		}
		for _, private := range []string{path, s.state + "/" + id + ".private.json"} {
			if stat, err := os.Stat(private); err != nil || stat.Mode().Perm() != 0600 {
				t.Errorf("expected owner-only mode at %s: %v, %v", private, stat, err)
			}
		}
	}
	if p := corePreview(t, s, cfg, false); !p.Verified || p.Changes() || p.Conflict != "" {
		t.Fatal(p.Lines)
	}
	coreApply(t, s, corePreview(t, s, cfg, true))
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("withdrawal did not restore the lab before the private install")
	}
}

func TestCoreIncompleteWhenDependencyIsMissing(t *testing.T) {
	for _, rel := range append(append([]string{}, coreNativePaths...), "adam-analyst.md", "adam-reviewer.md", "core-preferences.json") {
		t.Run(rel, func(t *testing.T) {
			s := labSite(t)
			cfg := CoreConfig{Common: "fixture/common", Overrides: map[string]string{"Orchestration": ""}}
			coreApply(t, s, corePreview(t, s, cfg, false))
			orchestrator, _, err := u7Resource(t, s, "adam-orchestrator", "").Projection()
			if err != nil || !strings.Contains(orchestrator, `model: "fixture/common"`) {
				t.Fatalf("empty phase did not inherit common model: %v", err)
			}
			path := s.workspace + "/.opencode/" + rel
			if !strings.Contains(rel, "/") {
				path = s.state + "/" + rel
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			p := corePreview(t, s, cfg, false)
			if !p.Present || !p.Managed || p.Verified || p.Changes() || p.Conflict == "" {
				t.Fatal(p.Lines)
			}
			coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
			coreApply(t, s, corePreview(t, s, cfg, false))
			if p = corePreview(t, s, cfg, false); !p.Verified || p.Conflict != "" {
				t.Fatal(p.Lines)
			}
		})
	}
}

func TestCoreRejectsForeignAndChangedFiles(t *testing.T) {
	s := labSite(t)
	cfg := CoreConfig{}
	initial := corePreview(t, s, cfg, false)
	coreApply(t, s, initial)
	owned := corePreview(t, s, cfg, true)
	path := s.state + "/adam-analyst.md"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, "changed by operator")
	before := image(t, s.lab)
	u7Err(t, s.ApplyCore(owned, true), "plan changed; approval expired. Review a new plan")
	fresh := corePreview(t, s, cfg, true)
	if fresh.Conflict == "" || fresh.Verified || fresh.Changes() || s.ApplyCore(fresh, true) == nil ||
		!maps.Equal(before, image(t, s.lab)) {
		t.Fatal("changed owned resource was not preserved", fresh.Lines)
	}

	other := labSite(t)
	foreign := publicRolePath(other, "adam-analyst")
	write(t, foreign, string(data))
	before = image(t, other.lab)
	for _, remove := range []bool{false, true} {
		p := corePreview(t, other, cfg, remove)
		if p.Conflict == "" || !p.Present || p.Managed || p.Verified || p.Changes() ||
			other.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, other.lab)) {
			t.Fatal("adopted identical foreign resource", p.Lines)
		}
	}
}

func TestCoreMigratesOnlyApprovedOwnedPublicRoles(t *testing.T) {
	for _, generation := range []string{"primary", "subagent"} {
		t.Run(generation, func(t *testing.T) {
			s := labSite(t)
			write(t, s.workspace+"/opencode.json", `{"default_agent":"user"}`)
			clean := image(t, s.lab)
			for _, id := range internalRoles {
				installPublicRole(t, s, id, "fixture/old", generation == "primary")
			}
			orch := u7Resource(t, s, "adam-orchestrator", "")
			mustApply(t, orch, false)
			before := image(t, s.lab)
			p := corePreview(t, s, CoreConfig{}, false)
			// The former public files are withdrawn, so they count as a change too.
			if updated, _, _ := p.Files(); !slices.Contains(updated, "Adam Analyst (former public file)") || !slices.Contains(updated, "Adam Reviewer (former public file)") {
				t.Errorf("a withdrawn file is not named: %v", updated)
			}
			if p.Conflict != "" || p.Verified || !p.Present || !p.Managed || !p.Changes() || len(p.Migrations) != 2 {
				t.Fatal("no migration plan", p.Lines)
			}
			for _, id := range internalRoles {
				for _, want := range []string{publicRolePath(s, id), s.state + "/" + id + ".md", "public " + generation, "fixture/old"} {
					if !strings.Contains(strings.Join(p.Lines, "\n"), want) {
						t.Errorf("migration plan omitted %q: %s", want, p.Lines)
					}
				}
			}
			u7Err(t, s.ApplyCore(p, false), "cancelled; no changes")
			if !maps.Equal(before, image(t, s.lab)) {
				t.Fatal("changed prior roles before approval")
			}
			coreApply(t, s, p)
			for _, id := range internalRoles {
				assertAbsent(t, publicRolePath(s, id))
				assertAbsent(t, s.state+"/"+id+".json")
				content, model, err := u7Resource(t, s, id, "").Projection()
				if err != nil || model != "" || !strings.Contains(content, "\nmode: subagent\n") {
					t.Fatalf("private replacement not verified: %v", err)
				}
			}
			after := image(t, s.lab)
			for path, value := range before {
				if strings.HasSuffix(path, "adam-orchestrator.md") || strings.HasSuffix(path, "adam-orchestrator.json") ||
					strings.HasSuffix(path, "opencode.json") {
					if after[path] != value {
						t.Errorf("migration changed preserved resource %s", path)
					}
				}
			}
			if p := corePreview(t, s, CoreConfig{}, false); !p.Verified || p.Changes() || p.Conflict != "" || len(p.Migrations) != 0 {
				t.Fatal("migrated Core not verified", p.Lines)
			}
			coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
			if !maps.Equal(clean, image(t, s.lab)) {
				t.Fatal("withdrawal left former managed resources behind")
			}
		})
	}
}

func TestCoreBlocksUnverifiablePublicRetirementAndPrivateCollision(t *testing.T) {
	for _, problem := range []string{"private foreign", "private receipt", "two owned generations", "changed public bytes", "bad public receipt", "missing public file"} {
		t.Run(problem, func(t *testing.T) {
			s := labSite(t)
			const id = "adam-analyst"
			installPublicRole(t, s, id, "", false)
			approved := corePreview(t, s, CoreConfig{}, false)
			switch problem {
			case "private foreign":
				write(t, s.state+"/"+id+".md", "operator bytes")
			case "private receipt":
				write(t, s.state+"/"+id+".private.json", "{}")
			case "two owned generations":
				mustApply(t, u7Resource(t, s, id, ""), false)
			case "changed public bytes":
				write(t, publicRolePath(s, id), "operator bytes")
			case "bad public receipt":
				write(t, s.state+"/"+id+".json", "{}")
			case "missing public file":
				if err := os.Remove(publicRolePath(s, id)); err != nil {
					t.Fatal(err)
				}
			}
			before := image(t, s.lab)
			u7Err(t, s.ApplyCore(approved, true), "plan changed; approval expired. Review a new plan")
			for _, remove := range []bool{false, true} {
				p := corePreview(t, s, CoreConfig{}, remove)
				if p.Conflict == "" || p.Verified || p.Changes() || s.ApplyCore(p, true) == nil ||
					!maps.Equal(before, image(t, s.lab)) {
					t.Fatal("unverified role or collision was not preserved", p.Lines)
				}
			}
		})
	}
}

func TestCoreCanWithdrawBothOwnedPublicGenerationsWithoutInstallingPrivateRoles(t *testing.T) {
	s := labSite(t)
	before := image(t, s.lab)
	installPublicRole(t, s, "adam-analyst", "", true)
	installPublicRole(t, s, "adam-reviewer", "", false)
	installed := image(t, s.lab)
	p := corePreview(t, s, CoreConfig{}, true)
	if p.Verified || !p.Present || !p.Managed || !p.Changes() || p.Conflict != "" || len(p.Migrations) != 0 {
		t.Fatal(p.Lines)
	}
	u7Err(t, s.ApplyCore(p, false), "cancelled; no changes")
	if !maps.Equal(installed, image(t, s.lab)) {
		t.Fatal("unapproved withdrawal changed the lab")
	}
	coreApply(t, s, p)
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("withdrawal left resources from an earlier generation")
	}
}

func TestCoreMigrationCompensatesFailureDuringPrivateInstallAndPublicRetirement(t *testing.T) {
	s := labSite(t)
	analyst := installPublicRole(t, s, "adam-analyst", "fixture/legacy#high", true)
	reviewer := installPublicRole(t, s, "adam-reviewer", "fixture/candidate", false)
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	receiptWithoutFile := func(path string) map[string]json.RawMessage {
		t.Helper()
		var out map[string]json.RawMessage
		if err := json.Unmarshal([]byte(read(path)), &out); err != nil {
			t.Fatal(err)
		}
		delete(out, "File")
		return out
	}
	analystReceipt := receiptWithoutFile(analyst.receipt())
	reviewerReceipt := read(reviewer.receipt())
	injected := errors.New("injected migration failure")
	before := image(t, s.lab)
	s.writeBytes = func(path string, f *os.File, b []byte) error {
		if path == s.state+"/adam-reviewer.private.json" {
			_, _ = f.Write(b[:2])
			return injected
		}
		_, err := f.Write(b)
		return err
	}
	if err := s.ApplyCore(corePreview(t, s, CoreConfig{}, false), true); !errors.Is(err, injected) ||
		!maps.Equal(before, image(t, s.lab)) {
		t.Fatalf("private install failure changed original bytes or receipts: %v", err)
	}
	s.writeBytes = nil
	s.beforeCoreWithdraw = func(path string) error {
		if path == publicRolePath(s, "adam-reviewer") {
			// The earlier withdrawal finished, so the rollback has to restore
			// both its exact document and a receipt that verifies the new inode.
			assertAbsent(t, publicRolePath(s, "adam-analyst"))
			return injected
		}
		return nil
	}
	if err := s.ApplyCore(corePreview(t, s, CoreConfig{}, false), true); !errors.Is(err, injected) {
		t.Fatalf("withdrawal result: %v", err)
	}
	s.beforeCoreWithdraw = nil
	for _, old := range []Site{analyst, reviewer} {
		content, model, err := old.Projection()
		if err != nil || model != old.model || content != old.resource.content(old.model) {
			t.Errorf("original definition or ownership was not restored: %q, %v", model, err)
		}
	}
	after := image(t, s.lab)
	sameReceiptField := func(a, b json.RawMessage) bool { return string(a) == string(b) }
	for _, path := range []string{analyst.target(), analyst.receipt(), reviewer.receipt()} {
		delete(after, path)
		delete(before, path)
	}
	if !maps.Equal(before, after) || read(reviewer.receipt()) != reviewerReceipt ||
		!maps.EqualFunc(analystReceipt, receiptWithoutFile(analyst.receipt()), sameReceiptField) {
		t.Fatal("compensation changed original state beyond the restored file and receipt identities")
	}
	coreApply(t, s, corePreview(t, s, CoreConfig{}, false))
}

func TestCoreFinalVerificationPreservesPublicFileAppearingDuringMigration(t *testing.T) {
	s := labSite(t)
	analyst := installPublicRole(t, s, "adam-analyst", "", true)
	foreign := publicRolePath(s, "adam-reviewer")
	s.beforeCoreWithdraw = func(path string) error {
		if path == analyst.target() {
			write(t, foreign, "operator bytes")
		}
		return nil
	}
	err := s.ApplyCore(corePreview(t, s, CoreConfig{}, false), true)
	if err == nil || !strings.Contains(err.Error(), "adam-reviewer: existing file; never adopted") {
		t.Fatalf("expected final verification to block the new public file: %v", err)
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != "operator bytes" {
		t.Fatalf("foreign definition not preserved: %v", err)
	}
	if !preview(t, analyst, true).Overview().Verified {
		t.Fatal("original analyst definition and receipt did not recover")
	}
	for _, id := range internalRoles {
		assertAbsent(t, s.state+"/"+id+".md")
		assertAbsent(t, s.state+"/"+id+".private.json")
	}
}

func TestCoreWithholdsVerificationOnWithdrawalResidue(t *testing.T) {
	for _, residue := range []string{
		"/workspace/.opencode/agents/adam-orchestrator.md.adam-withdraw",
		"/workspace/.opencode/agents/adam-analyst.md.adam-withdraw",
		"/home/.local/state/adam-ai/adam-reviewer.json.adam-withdraw",
		"/workspace/.opencode/agents/adam-reviewer.md",
	} {
		t.Run(residue, func(t *testing.T) {
			s := labSite(t)
			cfg := CoreConfig{}
			coreApply(t, s, corePreview(t, s, cfg, false))
			write(t, s.lab+residue, "operator bytes")
			before := image(t, s.lab)
			for _, remove := range []bool{false, true} {
				p := corePreview(t, s, cfg, remove)
				if !p.Present || !p.Managed || p.Verified || p.Changes() || p.Conflict == "" ||
					s.ApplyCore(p, true) == nil || !maps.Equal(before, image(t, s.lab)) {
					t.Fatal("unexpected public resource was overlooked", p.Lines)
				}
			}
		})
	}
}

func TestCoreRejectsInvalidRoutingBeforeMutation(t *testing.T) {
	s := labSite(t)
	before := image(t, s.lab)
	for _, cfg := range []CoreConfig{
		{Common: "vendor/model\npermissions: []"},
		{Common: `vendor/model"`, Overrides: map[string]string{"Enumeration": "fixture/okay"}},
		{Overrides: map[string]string{"Recon": "fixture/model"}},
		{Overrides: map[string]string{"Reconnaissance": "fixture/model#two#variants"}},
	} {
		if _, err := s.PreviewCore(cfg, false); err == nil || !maps.Equal(before, image(t, s.lab)) {
			t.Fatalf("accepted or wrote invalid route %+v: %v", cfg, err)
		}
	}
}

func TestCoreCompensatesInstallAndWithdrawal(t *testing.T) {
	s := labSite(t)
	// A verified U3 install predates Core; a failed Core run must not remove it.
	mustApply(t, s, false)
	before := image(t, s.lab)
	cfg := CoreConfig{Common: "fixture/common", Overrides: map[string]string{"Reporting": "fixture/report"}}
	injected := errors.New("synthetic step failure")
	for _, receipt := range []string{"adam-hypothesis-handling.json", "adam-orchestrator.json"} {
		s.writeBytes = func(path string, f *os.File, b []byte) error {
			if strings.HasSuffix(path, "/"+receipt) {
				_, _ = f.Write(b[:2])
				return injected
			}
			_, err := f.Write(b)
			return err
		}
		p := corePreview(t, s, cfg, false)
		if err := s.ApplyCore(p, true); !errors.Is(err, injected) || !maps.Equal(before, image(t, s.lab)) {
			t.Fatalf("install step %s was not compensated: %v", receipt, err)
		}
	}
	s.writeBytes = nil
	coreApply(t, s, corePreview(t, s, cfg, false))
	s.beforeCoreWithdraw = func(path string) error {
		if strings.HasSuffix(path, "/adam-analyst.md") {
			return injected
		}
		return nil
	}
	if err := s.ApplyCore(corePreview(t, s, cfg, true), true); !errors.Is(err, injected) {
		t.Fatalf("unexpected withdrawal result: %v", err)
	}
	s.beforeCoreWithdraw = nil
	if p := corePreview(t, s, cfg, false); p.Conflict != "" || !p.Verified || p.Changes() {
		t.Fatal("withdrawal did not restore a verified bundle from backups", p.Lines)
	}
	got, err := s.ReadCoreConfig()
	if err != nil || got.Common != cfg.Common || !maps.Equal(got.Overrides, cfg.Overrides) {
		t.Fatalf("compensation changed preferences: %+v, %v", got, err)
	}
	coreApply(t, s, corePreview(t, s, cfg, true))
	if p := corePreview(t, s, CoreConfig{}, true); p.Present || p.Managed || p.Verified || p.Changes() {
		t.Fatal("retry did not finish removal", p.Lines)
	}
}
