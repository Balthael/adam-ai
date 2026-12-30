package intake_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
)

const orchestratorPath = ".opencode/agents/adam-orchestrator.md"

func projectRoot(t *testing.T) string {
	t.Helper()
	// The runner's TMPDIR may itself have a group-writable ancestor.
	root, err := os.MkdirTemp("/tmp", "adam-project-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(root); err != nil {
			t.Error(err)
		}
	})
	return root
}

func projectDir(t *testing.T, root, rel string) string {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func projectAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected absent: %s: %v", path, err)
	}
}

func projectBytes(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type projectEntry struct {
	mode fs.FileMode
	body string
}

func projectSnapshot(t *testing.T, root string) map[string]projectEntry {
	t.Helper()
	out := map[string]projectEntry{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		entry := projectEntry{mode: info.Mode()}
		if info.Mode().IsRegular() {
			entry.body = projectBytes(t, path)
		}
		out[rel] = entry
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func projectWrite(t *testing.T, path, content string) {
	t.Helper()
	projectDir(t, filepath.Dir(path), ".")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func projectSite(t *testing.T, project, home, state string) intake.Site {
	t.Helper()
	s, err := intake.NewProjectSite(project, home, state)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func projectPlan(t *testing.T, s intake.Site, cfg intake.CoreConfig, remove bool) intake.CorePlan {
	t.Helper()
	p, err := s.PreviewCore(cfg, remove)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProjectOwnershipAndIsolation(t *testing.T) {
	root := projectRoot(t)
	home, a, b := projectDir(t, root, "home"), projectDir(t, root, "one"), projectDir(t, root, "two")
	state := root + "/new-state"
	one, two := projectSite(t, a, home, state), projectSite(t, b, home, state)
	cfg := intake.CoreConfig{Common: "fixture/base", Overrides: map[string]string{"Reporting": "fixture/other#high"}}
	p := projectPlan(t, one, cfg, false)
	if err := one.ApplyCore(p, false); err == nil || err.Error() != "cancelled; no changes" {
		t.Fatalf("unexpected cancellation: %v", err)
	}
	projectAbsent(t, state)
	projectAbsent(t, a+"/.opencode")
	if err := one.ApplyCore(p, true); err != nil {
		t.Fatal(err)
	}
	if settled := projectPlan(t, one, cfg, false); !settled.Verified || settled.Changes() {
		t.Fatalf("approved files not verified: %v", settled.Lines)
	}
	if got, err := one.ReadCoreConfig(); err != nil || got.Common != cfg.Common || got.Overrides["Reporting"] != cfg.Overrides["Reporting"] {
		t.Fatalf("wrong persisted preferences: %+v: %v", got, err)
	}
	if _, err := os.Stat(state); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(state + "/adam-ai/projects/*/*")
	if err != nil || len(files) != 28 { // 26 receipts, preferences and the private document binding
		t.Fatalf("unexpected per-project state: %v %v", files, err)
	}
	if p := projectPlan(t, two, intake.CoreConfig{}, true); p.Managed || p.Present || p.Changes() {
		t.Fatal("another project's receipts leaked")
	}
	foreign := b + "/" + orchestratorPath
	projectDir(t, b, ".opencode/agents")
	body := projectBytes(t, a+"/"+orchestratorPath)
	if err := os.WriteFile(foreign, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	p = projectPlan(t, two, cfg, false)
	if !strings.Contains(p.Conflict, "existing file; never adopted") || p.Changes() || two.ApplyCore(p, true) == nil {
		t.Fatalf("byte-identical file was treated as owned: %v", p.Lines)
	}
	if got := projectBytes(t, foreign); got != body {
		t.Fatal("changed a foreign agent")
	}
	// Once the collision is set aside, both installations must retain
	// independent preferences and receipts through withdrawal of the first.
	foreignCopy := b + "/user-agent.md"
	if err := os.Rename(foreign, foreignCopy); err != nil {
		t.Fatal(err)
	}
	if err := two.ApplyCore(projectPlan(t, two, intake.CoreConfig{}, false), true); err != nil {
		t.Fatal(err)
	}
	if got, err := two.ReadCoreConfig(); err != nil || got.Common != "" || len(got.Overrides) != 0 ||
		strings.Contains(projectBytes(t, foreign), "\nmodel:") {
		t.Fatalf("second project did not inherit independently: %+v %v", got, err)
	}
	bBefore := projectSnapshot(t, b)
	if err := one.ApplyCore(projectPlan(t, one, cfg, true), true); err != nil {
		t.Fatal(err)
	}
	projectAbsent(t, a+"/"+orchestratorPath)
	if got := projectBytes(t, foreignCopy); got != body || !maps.Equal(bBefore, projectSnapshot(t, b)) {
		t.Fatal("withdrawal affected another project's files")
	}
	if p := projectPlan(t, two, intake.CoreConfig{}, false); !p.Verified || p.Changes() {
		t.Fatalf("withdrawal affected another project's ownership: %v", p.Lines)
	}
	if st, err := os.Stat(state + "/adam-ai/projects"); err != nil || !st.IsDir() {
		t.Fatalf("state ancestors were claimed: %v", err)
	}
}

func TestProjectRejectsIndividualInstallation(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	s := projectSite(t, project, home, "")
	p, err := s.Preview(false)
	if err == nil {
		err = s.Apply(p, true)
	}
	if err == nil || err.Error() != "project changes require an approved Core plan" {
		t.Fatalf("project did not enforce bundle approval: %v", err)
	}
	projectAbsent(t, home+"/.local")
	projectAbsent(t, project+"/.opencode")
}

func TestProjectDocumentAdapterInCore(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	s := projectSite(t, project, home, "")
	p := projectPlan(t, s, intake.CoreConfig{}, false)
	if err := s.ApplyCore(p, false); err == nil || err.Error() != "cancelled; no changes" {
		t.Fatalf("unexpected cancellation: %v", err)
	}
	const plugin = "/.opencode/plugins/adam-document"
	projectAbsent(t, project+plugin)
	projectAbsent(t, home+"/.local")
	if err := s.ApplyCore(p, true); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"index.ts", "tui.ts", "package.json", "operator.ts"} {
		if projectBytes(t, project+plugin+"/"+file) == "" {
			t.Fatalf("empty adapter entry: %s", file)
		}
	}
	body := projectBytes(t, project+"/"+orchestratorPath)
	permissions := `permissions: [{"action":"*","resource":"*","effect":"deny"},{"action":"adam_propose_document","resource":"proposal","effect":"allow"},{"action":"read","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/*","effect":"ask"},{"action":"edit","resource":"adam-work/resume/*","effect":"deny"}`
	for _, id := range []string{"adam-engagement-intake", "adam-scope-handling", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review", "adam-http-transport-review", "adam-cookie-attribute-review",
		"adam-web-assessment", "adam-web-recon", "adam-web-authentication", "adam-web-token-review", "adam-web-access-control",
		"adam-web-injection", "adam-web-server-side", "adam-web-client-side", "adam-web-business-logic", "adam-web-configuration", "adam-scan-tools"} {
		permissions += `,{"action":"skill","resource":"` + id + `","effect":"allow"}`
	}
	permissions += `,{"action":"adam_start_assessment","resource":"*","effect":"ask"},{"action":"adam_user_engram_*","resource":"*","effect":"ask"},{"action":"adam_user_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_user_playwright_*","resource":"*","effect":"ask"},{"action":"adam_user_burp_*","resource":"*","effect":"ask"},{"action":"adam_user_interactsh_*","resource":"*","effect":"ask"},{"action":"adam_engram_*","resource":"*","effect":"ask"},{"action":"adam_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_playwright_*","resource":"*","effect":"ask"},{"action":"adam_*_browser_run_code_unsafe","resource":"*","effect":"deny"},{"action":"shell","resource":"*","effect":"ask"},{"action":"shell","resource":"sudo *","effect":"deny"}` + "]\n"
	if !strings.Contains(body, permissions) {
		t.Fatal("expected deny-all followed only by the inert proposal, the adam-work ask rules, exact Core skill IDs, the assessment and MCP ask rules the browser code denial and the shell rules")
	}
	if err := s.ApplyCore(projectPlan(t, s, intake.CoreConfig{}, true), true); err != nil {
		t.Fatal(err)
	}
	projectAbsent(t, project+plugin)
}

func TestProjectDocumentPluginDirectoryCollision(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	s := projectSite(t, project, home, "")
	const plugin = ".opencode/plugins/adam-document"
	p := projectPlan(t, s, intake.CoreConfig{}, false)
	projectWrite(t, project+"/"+plugin+"/other.ts", "operator code")
	want := projectSnapshot(t, root)
	if err := s.ApplyCore(p, true); err == nil || !strings.Contains(err.Error(), "approval expired") {
		t.Fatalf("stale approval did not reject plugin directory collision: %v", err)
	}
	p = projectPlan(t, s, intake.CoreConfig{}, false)
	if p.Changes() || !strings.Contains(p.Conflict, "never adopted") || s.ApplyCore(p, true) == nil ||
		!maps.Equal(want, projectSnapshot(t, root)) {
		t.Fatalf("existing plugin directory was not preserved: %s", p.Conflict)
	}
}

func TestProjectRejectsUnsafeDirectoryChains(t *testing.T) {
	for _, kind := range []string{"project ancestor symlink", "state ancestor symlink", "writable project parent", "writable state parent", "writable HOME", "HOME destination", "Git metadata destination", "state inside project"} {
		t.Run(kind, func(t *testing.T) {
			root := projectRoot(t)
			home, parent := projectDir(t, root, "home"), projectDir(t, root, "parent")
			project, state := projectDir(t, parent, "project"), root+"/state"
			link := root + "/alias"
			var blockedPath, area string
			switch kind {
			case "project ancestor symlink", "state ancestor symlink":
				if err := os.Symlink(parent, link); err != nil {
					t.Fatal(err)
				}
				if kind == "project ancestor symlink" {
					project = link + "/project"
				} else {
					state = link + "/state"
				}
			case "writable project parent", "writable state parent":
				if err := os.Chmod(parent, 0777); err != nil {
					t.Fatal(err)
				}
				if kind == "writable state parent" {
					project, state = projectDir(t, root, "other"), parent+"/state"
					blockedPath, area = parent, "state"
				} else {
					blockedPath, area = parent, "workspace"
				}
			case "writable HOME":
				if err := os.Chmod(home, 0775); err != nil {
					t.Fatal(err)
				}
				blockedPath, area = home, "HOME"
			case "HOME destination":
				project = home
			case "Git metadata destination":
				project = projectDir(t, parent, "project/.git/nested")
			case "state inside project":
				state = project + "/state"
			}
			s, err := intake.NewProjectSite(project, home, state)
			if err == nil {
				p, e := s.PreviewCore(intake.CoreConfig{}, false)
				if e == nil && p.Conflict == "" {
					t.Fatalf("unsafe project advertised an approvable plan: %v", p.Lines)
				}
				if area != "" {
					var problem *intake.ProjectDirectoryError
					if !errors.As(e, &problem) || problem.Path != blockedPath || problem.Area != area ||
						problem.Reason != "directory is writable by group or others" || !problem.ReviewPermissions {
						t.Fatalf("wrong recovery target for %s: %#v (%v)", kind, problem, e)
					}
				}
			}
			projectAbsent(t, project+"/.opencode")
			projectAbsent(t, state)
		})
	}
}

func TestProjectParentReplacementExpiresApprovalAndOwnership(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	s := projectSite(t, project, home, "")
	agents := projectDir(t, project, ".opencode/agents")
	p := projectPlan(t, s, intake.CoreConfig{}, false)
	if err := os.Rename(agents, project+"/former"); err != nil {
		t.Fatal(err)
	}
	projectDir(t, project, ".opencode/agents")
	if err := s.ApplyCore(p, true); err == nil || !strings.Contains(err.Error(), "approval expired") {
		t.Fatalf("approved snapshot survived a replaced parent: %v", err)
	}
	projectAbsent(t, project+"/"+orchestratorPath)
	projectAbsent(t, home+"/.local")
	if err := s.ApplyCore(projectPlan(t, s, intake.CoreConfig{}, false), true); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(project+"/.opencode", project+"/moved"); err != nil {
		t.Fatal(err)
	}
	projectDir(t, project, ".opencode/agents")
	p = projectPlan(t, s, intake.CoreConfig{}, true)
	if p.Conflict == "" || p.Changes() {
		t.Fatalf("tried to withdraw receipts from a replaced tree: %v", p.Lines)
	}
	if got := projectBytes(t, project+"/moved/agents/adam-orchestrator.md"); got == "" {
		t.Fatal("missing installed file from preserved tree")
	}
}

func TestProjectOwnedFileReplacementIsPreserved(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	s := projectSite(t, project, home, "")
	cfg := intake.CoreConfig{Common: "fixture/existing"}
	if err := s.ApplyCore(projectPlan(t, s, cfg, false), true); err != nil {
		t.Fatal(err)
	}
	target := project + "/" + orchestratorPath
	original := projectBytes(t, target)
	pending := projectPlan(t, s, cfg, true)
	if err := os.Rename(target, project+"/original.md"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyCore(pending, true); err == nil || !strings.Contains(err.Error(), "approval expired") {
		t.Fatalf("stale approval allowed withdrawal: %v", err)
	}
	p := projectPlan(t, s, cfg, true)
	if p.Changes() || p.Conflict != "adam-orchestrator: file changed or replaced; preserved" {
		t.Fatalf("did not refuse replacement: %v", p.Lines)
	}
	if err := s.ApplyCore(p, true); err == nil || err.Error() != p.Conflict {
		t.Fatalf("unexpected withdrawal result: %v", err)
	}
	if got := projectBytes(t, target); got != original {
		t.Fatal("withdrew or changed the replacement")
	}
	if got := projectBytes(t, project+"/original.md"); got != original {
		t.Fatal("withdrew or changed a foreign path")
	}
	if got, err := s.ReadCoreConfig(); err != nil || got.Common != cfg.Common {
		t.Fatalf("changed a peer resource during rejected withdrawal: %+v, %v", got, err)
	}
}

func TestProjectConfinementAndConservativeWithdrawal(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	for path, content := range map[string]string{
		"home/.config/opencode/opencode.json":    `{"default_agent":"build"}`,
		"home/AGENTS.md":                         "synthetic global instructions",
		"project/AGENTS.md":                      "synthetic project instructions",
		"project/opencode.json":                  `{"default_agent":"plan"}`,
		"project/.opencode/opencode.json":        `{"instructions":["AGENTS.md"]}`,
		"project/.opencode/agents/user.md":       "synthetic foreign agent",
		"project/.opencode/skills/user/SKILL.md": "synthetic foreign skill",
	} {
		projectWrite(t, root+"/"+path, content)
	}
	baseline := projectSnapshot(t, root)
	s := projectSite(t, project, home, "")
	p := projectPlan(t, s, intake.CoreConfig{}, false)
	if err := s.ApplyCore(p, false); err == nil || err.Error() != "cancelled; no changes" || !maps.Equal(baseline, projectSnapshot(t, root)) {
		t.Fatalf("cancelled install changed the tree: %v", err)
	}
	if err := s.ApplyCore(p, true); err != nil {
		t.Fatal(err)
	}
	installed := projectSnapshot(t, root)
	removeExpected := func(path string, mode fs.FileMode) {
		t.Helper()
		if entry, ok := installed[path]; !ok || entry.mode != mode {
			t.Fatalf("expected installed entry %s with mode %s; got %+v", path, mode, entry)
		}
		delete(installed, path)
	}
	const stateRoot = "home/.local/state/adam-ai/projects"
	parents := []string{"home/.local", "home/.local/state", "home/.local/state/adam-ai", stateRoot}
	for _, dir := range parents {
		removeExpected(dir, fs.ModeDir|0700)
	}
	namespaces, err := os.ReadDir(root + "/" + stateRoot)
	if err != nil || len(namespaces) != 1 {
		t.Fatalf("expected one state namespace: %v %v", namespaces, err)
	}
	state := stateRoot + "/" + namespaces[0].Name()
	removeExpected(state, fs.ModeDir|0700)
	removeExpected(state+"/core-preferences.json", 0600)
	removeExpected(state+"/adam-core-routing.json", 0600)
	removeExpected(state+"/adam-orchestrator.json", 0600)
	removeExpected("project/"+orchestratorPath, 0600)
	removeExpected(state+"/document-operator.json", 0600)
	removeExpected("project/.opencode/plugins", fs.ModeDir|0700)
	const adapter = "project/.opencode/plugins/adam-document"
	removeExpected(adapter, fs.ModeDir|0700)
	for id, file := range map[string]string{"package": "package.json", "operator": "operator.ts", "tui": "tui.ts", "server": "index.ts"} {
		removeExpected(state+"/adam-document-"+id+".json", 0600)
		removeExpected(adapter+"/"+file, 0600)
	}
	removeExpected(state+"/adam-document-binding.json", 0600)
	removeExpected(state+"/adam-review-http-evidence.json", 0600)
	removeExpected("project/.opencode/commands", fs.ModeDir|0700)
	removeExpected("project/.opencode/commands/adam-review-http-evidence.md", 0600)
	primary := projectBytes(t, project+"/"+orchestratorPath)
	if strings.Count(primary, "## Working with the operator") != 1 || strings.Count(primary, `"effect":"allow"`) != 19 ||
		!strings.Contains(primary, `{"action":"adam_propose_document","resource":"proposal","effect":"allow"}`) {
		t.Fatal("expected one contract and only the scoped project permissions")
	}
	for _, skill := range []string{"adam-engagement-intake", "adam-scope-handling", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review", "adam-http-transport-review", "adam-cookie-attribute-review",
		"adam-web-assessment", "adam-web-recon", "adam-web-authentication", "adam-web-token-review", "adam-web-access-control",
		"adam-web-injection", "adam-web-server-side", "adam-web-client-side", "adam-web-business-logic", "adam-web-configuration", "adam-scan-tools"} {
		dir := "project/.opencode/skills/" + skill
		removeExpected(dir, fs.ModeDir|0700)
		removeExpected(dir+"/SKILL.md", 0600)
		removeExpected(state+"/"+skill+".json", 0600)
		if !strings.Contains(primary, "`"+skill+"`") {
			t.Fatalf("installed primary agent has no documented procedure for %s", skill)
		}
	}
	if !maps.Equal(installed, baseline) {
		t.Fatal("installation changed entries outside the planned bundle and private state")
	}
	const noteDir = "project/.opencode/skills/adam-evidence-handling"
	projectWrite(t, root+"/"+noteDir+"/notes.md", "operator notes")
	projectWrite(t, root+"/"+adapter+"/notes.txt", "operator plugin notes")
	withdraw := projectPlan(t, s, intake.CoreConfig{}, true)
	if withdraw.Conflict != "" || !withdraw.Changes() {
		t.Fatalf("foreign notes prevented an approvable withdrawal: %q", withdraw.Conflict)
	}
	if err := s.ApplyCore(withdraw, true); err != nil {
		t.Fatal(err)
	}
	for _, dir := range append(parents, noteDir, "project/.opencode/plugins", adapter) {
		baseline[dir] = projectEntry{mode: fs.ModeDir | 0700}
	}
	baseline[noteDir+"/notes.md"] = projectEntry{mode: 0600, body: "operator notes"}
	baseline[adapter+"/notes.txt"] = projectEntry{mode: 0600, body: "operator plugin notes"}
	if !maps.Equal(baseline, projectSnapshot(t, root)) {
		t.Fatal("withdrawal did not preserve exactly the foreign entries and shared ancestors")
	}
	if p := projectPlan(t, s, intake.CoreConfig{}, true); p.Conflict != "" || p.Present || p.Managed || p.Changes() {
		t.Fatal("withdrawal left a managed resource or conflict")
	}
}

func TestProjectApprovalExpiresOnLateFileAndReplay(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	s := projectSite(t, project, home, "")
	finding := project + "/.opencode/skills/adam-finding-review/SKILL.md"
	p := projectPlan(t, s, intake.CoreConfig{}, false)
	projectWrite(t, finding, "late foreign file")
	assertExpired := func(p intake.CorePlan) {
		t.Helper()
		before := projectSnapshot(t, root)
		if err := s.ApplyCore(p, true); err == nil || !strings.Contains(err.Error(), "approval expired") ||
			!maps.Equal(before, projectSnapshot(t, root)) {
			t.Fatalf("stale approval did not fail without changes: %v", err)
		}
	}
	assertExpired(p)
	if err := os.Rename(finding, project+"/foreign.md"); err != nil {
		t.Fatal(err)
	}
	p = projectPlan(t, s, intake.CoreConfig{}, false)
	if err := s.ApplyCore(p, true); err != nil {
		t.Fatal(err)
	}
	assertExpired(p)
}

func TestProjectEditedOwnedFileBlocksWithdrawal(t *testing.T) {
	for _, tt := range []struct{ name, resource, path, edit string }{
		{"skill", "adam-hypothesis-handling", "project/.opencode/skills/adam-hypothesis-handling/SKILL.md", "operator edit"},
		{"scope skill", "adam-scope-handling", "project/.opencode/skills/adam-scope-handling/SKILL.md", "operator edit"},
		{"document adapter", "adam-document-operator", "project/.opencode/plugins/adam-document/operator.ts", "operator edit"},
		{"invalid document binding", "adam-document-binding", "home/.local/state/adam-ai/projects/*/document-operator.json", "{}\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := projectRoot(t)
			home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
			s := projectSite(t, project, home, "")
			if err := s.ApplyCore(projectPlan(t, s, intake.CoreConfig{}, false), true); err != nil {
				t.Fatal(err)
			}
			if _, err := s.VerifiedDocumentBinding(); err != nil {
				t.Fatalf("fresh installation did not verify: %v", err)
			}
			matches, err := filepath.Glob(filepath.Join(root, tt.path))
			if err != nil || len(matches) != 1 {
				t.Fatalf("expected one installed resource, got %d: %v", len(matches), err)
			}
			projectWrite(t, matches[0], tt.edit)
			before := projectSnapshot(t, root)
			if binding, err := s.VerifiedDocumentBinding(); binding != (intake.DocumentBinding{}) ||
				err == nil || err.Error() != "document adapter installation is not verified" {
				t.Fatal("changed installation returned a document binding or an unexpected error")
			}
			want := tt.resource + ": file changed or replaced; preserved"
			p := projectPlan(t, s, intake.CoreConfig{}, true)
			if p.Changes() || p.Verified || p.Conflict != want {
				t.Fatalf("edit did not block withdrawal with %q: %q", want, p.Conflict)
			}
			if err := s.ApplyCore(p, true); err == nil || err.Error() != want {
				t.Fatalf("expected exact refusal %q: %v", want, err)
			}
			if !maps.Equal(before, projectSnapshot(t, root)) {
				t.Fatal("verification or refused withdrawal changed the installation")
			}
		})
	}
}

func TestProjectModelSwitchAndFreshRoundTrip(t *testing.T) {
	root := projectRoot(t)
	home, project := projectDir(t, root, "home"), projectDir(t, root, "project")
	state := projectDir(t, root, "xdg")
	projectWrite(t, project+"/README.md", "operator file")
	baseline := projectSnapshot(t, project)
	s := projectSite(t, project, home, state)
	for _, tt := range []struct {
		cfg   intake.CoreConfig
		model string
	}{
		{intake.CoreConfig{Common: "fixture/base#low"}, "fixture/base#low"},
		{intake.CoreConfig{Common: "fixture/base#low", Overrides: map[string]string{"Orchestration": "fixture/other#high"}}, "fixture/other#high"},
		{intake.CoreConfig{}, ""},
	} {
		if err := s.ApplyCore(projectPlan(t, s, tt.cfg, false), true); err != nil {
			t.Fatal(err)
		}
		body := projectBytes(t, project+"/"+orchestratorPath)
		if tt.model != "" && !strings.Contains(body, "\nmodel: \""+tt.model+"\"\n") || tt.model == "" && strings.Contains(body, "\nmodel:") {
			t.Fatalf("expected declared model %q, found:\n%s", tt.model, body)
		}
		if got, err := s.ReadCoreConfig(); err != nil || got.Common != tt.cfg.Common || !maps.Equal(got.Overrides, tt.cfg.Overrides) {
			t.Fatalf("preferences did not round-trip: %+v %v", got, err)
		}
	}
	if err := s.ApplyCore(projectPlan(t, s, intake.CoreConfig{}, true), true); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(baseline, projectSnapshot(t, project)) {
		t.Fatal("fresh project not restored after model changes and withdrawal")
	}
	if entries, err := os.ReadDir(state + "/adam-ai/projects"); err != nil || len(entries) != 0 {
		t.Fatalf("project ownership records survived withdrawal: %v %v", entries, err)
	}
}

func TestProjectDocumentReferencePolicy(t *testing.T) {
	root := projectRoot(t)
	home, a, b := projectDir(t, root, "home"), projectDir(t, root, "a"), projectDir(t, root, "b")
	state := projectDir(t, root, "state")
	one, two := projectSite(t, a, home, state), projectSite(t, b, home, state)
	for _, site := range []intake.Site{one, two} {
		if err := site.ApplyCore(projectPlan(t, site, intake.CoreConfig{}, false), true); err != nil {
			t.Fatal(err)
		}
	}
	read := func(site intake.Site, on bool) {
		t.Helper()
		got, err := site.ReadDocumentReferences()
		binding, bindErr := site.VerifiedDocumentBinding()
		if err != nil || bindErr != nil || got != on || binding.References != on {
			t.Fatalf("verified policy = %t / %t, want %t (%v / %v)", got, binding.References, on, err, bindErr)
		}
	}
	read(one, false)
	read(two, false)
	files, err := filepath.Glob(state + "/adam-ai/projects/*/document-operator.json")
	if err != nil || len(files) != 2 {
		t.Fatalf("missing binding fixtures: %v", err)
	}
	old := projectSnapshot(t, root)
	on := projectPlan(t, one, intake.CoreConfig{References: intake.ReferencesOn}, false)
	if err := one.ApplyCore(on, false); err == nil || err.Error() != "cancelled; no changes" ||
		!maps.Equal(old, projectSnapshot(t, root)) {
		t.Fatalf("cancelled consent changed state: %v", err)
	}
	if err := one.ApplyCore(on, true); err != nil {
		t.Fatal(err)
	}
	read(one, true)
	read(two, false)
	updated := projectSnapshot(t, root)
	for path, before := range old {
		if !strings.HasSuffix(path, "/document-operator.json") && !strings.HasSuffix(path, "/adam-document-binding.json") &&
			updated[path] != before {
			t.Fatalf("consent update changed unrelated resource %s", path)
		}
	}
	if len(updated) != len(old) {
		t.Fatal("consent update created a new resource")
	}
	off := projectPlan(t, one, intake.CoreConfig{References: intake.ReferencesOff}, false)
	if err := one.ApplyCore(off, true); err != nil {
		t.Fatal(err)
	}
	read(one, false)
	for _, path := range files {
		if bytes := projectBytes(t, path); strings.Contains(bytes, `"References"`) {
			t.Fatal("OFF added a field to the pre-policy binding bytes")
		}
	}
}
