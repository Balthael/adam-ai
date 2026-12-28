package main

import (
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
	file := filepath.Join(t.TempDir(), "guard.mts")
	if err := os.WriteFile(file, append([]byte(body), cases...), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "--experimental-strip-types", "--no-warnings", file)
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir())
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}
