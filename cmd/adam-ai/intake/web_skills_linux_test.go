package intake

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Literal, so that a skill cannot disappear or be granted unnoticed.
var testWebSkillIDs = []string{"adam-web-assessment", "adam-web-recon", "adam-web-authentication", "adam-web-token-review",
	"adam-web-access-control", "adam-web-injection", "adam-web-server-side", "adam-web-client-side", "adam-web-business-logic", "adam-web-configuration", "adam-scan-tools"}

// Tools measured on the pinned Playwright and Interactsh servers and read from
// PortSwigger's extension source. A procedure must not name anything else.
var knownTools = strings.Fields(`browser_navigate browser_snapshot browser_network_requests browser_network_request
	browser_evaluate browser_tabs browser_click browser_type browser_fill_form browser_console_messages browser_find
	send_http1_request send_http2_request create_repeater_tab send_to_intruder get_proxy_http_history_regex`)

func TestWebSkillsFollowTheContract(t *testing.T) {
	files, err := fs.Glob(webSkills, "skills/*/SKILL.md")
	if err != nil || len(files) != len(testWebSkillIDs) || len(webSkillNames) != len(files) {
		t.Fatal(files, err)
	}
	tool := regexp.MustCompile("`((?:browser|send|create|get|set)_[a-z0-9_]+)`")
	skill := regexp.MustCompile("`(adam-[a-z-]+)`")
	description := regexp.MustCompile(`(?m)^description: "(Trigger: [^"\n]+)"$`)
	for _, r := range webSkillResources() {
		if !slices.Contains(testWebSkillIDs, r.id) || !strings.Contains(r.body, "\nname: "+r.id+"\n") {
			t.Errorf("unexpected skill %s", r.id)
		}
		if d := description.FindStringSubmatch(r.body); d == nil || len(d[1]) > 250 {
			t.Errorf("%s: description missing, unquoted or too long", r.id)
		}
		if len(r.body) > 4000 { // About 1000 tokens: the limit of the style guide.
			t.Errorf("%s: %d bytes; split it instead of growing it", r.id, len(r.body))
		}
		at := 0
		for _, section := range []string{"## Activation Contract", "## Hard Rules", "## Decision Gates", "## Execution Steps", "## Output Contract"} {
			n := strings.Index(r.body[at:], section)
			if n < 0 {
				t.Fatalf("%s: missing or misplaced %s", r.id, section)
			}
			at += n
		}
		for _, m := range tool.FindAllStringSubmatch(r.body, -1) {
			if !slices.Contains(knownTools, m[1]) {
				t.Errorf("%s names an unknown tool: %s", r.id, m[1])
			}
		}
		for _, m := range skill.FindAllStringSubmatch(r.body, -1) {
			if !slices.Contains(productionSkillIDs(), m[1]) {
				t.Errorf("%s routes to an unknown skill: %s", r.id, m[1])
			}
		}
	}
	lead, _ := webSkills.ReadFile("skills/adam-web-assessment/SKILL.md")
	for _, id := range testWebSkillIDs {
		if !strings.Contains(operatorContract, "`"+id+"`") || id != "adam-web-assessment" && !strings.Contains(string(lead), "`"+id+"`") {
			t.Errorf("no route to %s", id)
		}
	}
	for _, limit := range []string{"needs one explicit yes", "denial of service", "data that is not your test record", "**Prove** (another person's data", "Never call the site secure"} {
		if !strings.Contains(string(lead), limit) {
			t.Errorf("the lead procedure lost a limit: %s", limit)
		}
	}
}

func TestWebSkillsInstallAndWithdraw(t *testing.T) {
	for _, mode := range []string{"user", "project"} {
		t.Run(mode, func(t *testing.T) {
			lab := labSite(t)
			s, err := NewUserSite(lab.home, "", "")
			root, file := filepath.Join(lab.home, ".config/opencode/skills"), func(id string) string { return id + ".md" }
			if mode == "project" {
				s, err = NewProjectSite(lab.workspace, lab.home, "")
				root, file = filepath.Join(lab.workspace, ".opencode/skills"), func(id string) string { return id + "/SKILL.md" }
			}
			if err != nil {
				t.Fatal(err)
			}
			coreApply(t, s, corePreview(t, s, CoreConfig{}, false))
			for _, id := range testWebSkillIDs {
				b, err := os.ReadFile(filepath.Join(root, file(id)))
				if err != nil || !strings.Contains(string(b), "name: "+id) {
					t.Fatal(id, err)
				}
			}
			coreApply(t, s, corePreview(t, s, CoreConfig{}, true))
			for _, id := range testWebSkillIDs {
				assertAbsent(t, filepath.Join(root, file(id)))
			}
		})
	}
}

// A skill of the operator with the same ID blocks the plan and is preserved.
func TestForeignWebSkillIsPreserved(t *testing.T) {
	for mode, file := range map[string]string{"user": ".md", "user directory": "/SKILL.md", "project": "/SKILL.md"} {
		t.Run(mode, func(t *testing.T) {
			lab := labSite(t)
			s, err := NewUserSite(lab.home, "", "")
			root := filepath.Join(lab.home, ".config/opencode/skills")
			if mode == "project" {
				s, err = NewProjectSite(lab.workspace, lab.home, "")
				root = filepath.Join(lab.workspace, ".opencode/skills")
			}
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "adam-web-injection"+file)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			write(t, path, "mine")
			p := corePreview(t, s, CoreConfig{}, false)
			if p.Conflict == "" || s.ApplyCore(p, true) == nil {
				t.Fatal("no conflict with the operator's skill")
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != "mine" {
				t.Fatal("operator's skill changed", err)
			}
		})
	}
}
