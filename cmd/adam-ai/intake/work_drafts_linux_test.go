package intake

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// The v0.1.6-preview definition (digests measured on that tag) named only
// `write` and `edit`. It must upgrade to the wording that also names `patch`
// and the exact engagement draft types.
func TestV016DefinitionUpgradesToFileToolWording(t *testing.T) {
	for model, want := range map[string]string{
		"":                  "bf580f30c6720d03a41d149196041792f95f522a2404683e284d6e9186e3d5cd",
		"fixture/prior#low": "937bf4afb28ffa3ec7fd4e2b311db37dd6ff0ea67b4e856d82941e32e278ecd3",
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
			released.resource.workDrafts, released.resource.workDraftsV016 = true, true
			if got := fmt.Sprintf("%x", sha256.Sum256([]byte(released.resource.content(model)))); got != want {
				t.Fatalf("not the v0.1.6-preview definition: %s", got)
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
				t.Fatalf("not upgraded: %v", err)
			}
			for _, want := range []string{"`patch`", "`Objectives` and `Reference` (single strings", "show the drafts in the conversation", adamWorkRules} {
				if !strings.Contains(string(got), want) {
					t.Fatalf("missing %q", want)
				}
			}
			if again := corePreview(t, s, cfg, false); !again.Verified || again.Changes() {
				t.Fatal("upgraded definition requested another change")
			}
		})
	}
}

// Render the shipping project Adam-Orchestrator into an isolated OpenCode 2.4.3
// host and check the adam-work boundary for generic and GPT model IDs. The
// loopback provider scripts the calls; this is a host contract test only.
func TestNativeWorkDraftSurface(t *testing.T) {
	if testing.Short() {
		t.Skip("runs an isolated native host")
	}
	host := os.Getenv("ADAM_TEST_OPENCODE_ELF")
	if host == "" {
		t.Skip("requires an explicit local OpenCode ELF path and bwrap")
	}
	lab := labSite(t)
	s, err := NewProjectSite(lab.workspace, lab.home, "")
	if err != nil {
		t.Fatal(err)
	}
	sites, err := s.coreSites(CoreConfig{})
	if err != nil {
		t.Fatal(err)
	}
	caseDir := t.TempDir()
	for _, x := range sites {
		p := x.resource.path
		if !strings.HasPrefix(p, ".opencode/agents/adam-orchestrator") && !strings.HasPrefix(p, ".opencode/skills/") {
			continue
		}
		dst := filepath.Join(caseDir, p)
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(x.resource.content(x.model)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	scripts, err := filepath.Abs("../../../scripts")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin",
		"--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--dir", "/home/test",
		"--dir", "/workspace", "--chdir", "/workspace",
		"--setenv", "HOME", "/home/test", "--setenv", "PATH", "/usr/bin:/bin",
		"--setenv", "LANG", "C.UTF-8", "--setenv", "DO_NOT_TRACK", "1",
		"--ro-bind", host, "/opencode", "--ro-bind", caseDir, "/case"}
	for _, file := range []string{"adam-work-surface.py", "opencode_v2_loopback.py", "test-opencode-v2-host.py"} {
		args = append(args, "--ro-bind", filepath.Join(scripts, file), "/"+file)
	}
	b, err := exec.Command("bwrap", append(args, "/usr/bin/python3", "-IB", "/adam-work-surface.py")...).CombinedOutput()
	if err != nil {
		t.Fatalf("isolated native probe: %v\n%s", err, b)
	}
	t.Logf("%s", b)
}
