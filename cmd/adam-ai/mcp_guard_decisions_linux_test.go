package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The plugin answers prompts for the operator, so each case that must keep
// asking matters as much as the ones that must not.
func TestOneApprovalCoversOnlyTheAssessment(t *testing.T) {
	node, err := exec.LookPath("node")
	if err == nil {
		err = exec.Command(node, "--experimental-strip-types", "-e", "0").Run()
	}
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("CI must run these decisions: node 22.6 or later is missing")
		}
		t.Skip("requires node 22.6 or later to run the plugin's TypeScript")
	}
	cases, err := os.ReadFile("testdata/mcp_guard_cases.ts")
	if err != nil {
		t.Fatal(err)
	}
	// The cases read the plugin's own functions, so both share one module.
	body := strings.Replace(mcpGuard, "export default {", "const plugin = {", 1)
	if body == mcpGuard {
		t.Fatal("the plugin no longer exports an object")
	}
	// Word lists come from system directories; the cases bring their own.
	const system = `const share = ["/usr/share", "/opt"]`
	if !strings.Contains(body, system) {
		t.Fatal("the plugin no longer names the word list directories")
	}
	lists, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	body = strings.Replace(body, system, fmt.Sprintf("const share = [%q]", lists), 1)
	file := filepath.Join(t.TempDir(), "guard.mts")
	if err := os.WriteFile(file, append([]byte(body), cases...), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "--experimental-strip-types", "--no-warnings", file)
	skill, err := filepath.Abs("intake/skills/adam-scan-tools/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "ADAM_SCAN_SKILL="+skill)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}
