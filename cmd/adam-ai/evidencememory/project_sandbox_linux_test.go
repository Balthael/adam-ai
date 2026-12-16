package evidencememory

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

// Inspect only the synthetic child's own view. The native e2e tests
// separately exercise Engram, including real publication and readback.
func TestProjectSandboxView(t *testing.T) {
	if os.Getenv("ADAM_TEST_NATIVE_REFERENCES") != "1" {
		t.Skip("opt in with ADAM_TEST_NATIVE_REFERENCES=1 and the local sandbox")
	}
	if _, err := os.Lstat(projectEngram); !os.IsNotExist(err) {
		t.Fatal("the synthetic sandbox view requires the private HOME supply path")
	}
	base := t.TempDir()
	home, workspace, data, state := base+"/home", base+"/project", base+"/data", base+"/state"
	probe := home + "/.local/lib/adam-ai/engram"
	for _, dir := range []string{filepath.Dir(probe), workspace, data, state} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-mod=readonly", "-o", probe, "./testdata/sandboxview")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build synthetic sandbox view: %s: %v", out, err)
	}
	if err := os.Chmod(probe, 0500); err != nil {
		t.Fatal(err)
	}
	roots, err := projectpaths.Open(workspace, home, data, state)
	if err != nil {
		t.Fatal(err)
	}
	defer roots.Close()
	s, err := ForProject(roots).open("demo", true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	marker := filepath.Join(data, "adam-ai/projects", roots.Key(), namespace, "demo/data", "fixture")
	if err := os.WriteFile(marker, []byte("sandbox fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), commandTimeout)
	defer cancel()
	cmd, err := s.command(ctx, "export", "/proc/self/fd/0")
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("observe synthetic sandbox: %v", err)
	}
	var checks map[string]bool
	if len(out) > 1024 || json.Unmarshal(out, &checks) != nil {
		t.Fatal("invalid synthetic sandbox report")
	}
	want := []string{"arguments", "environment", "root", "descriptors", "loopback_only", "unprivileged", "readonly_binary", "data"}
	if len(checks) != len(want) {
		t.Fatal("incomplete synthetic sandbox report")
	}
	for _, check := range want {
		if !checks[check] {
			t.Errorf("sandbox invariant failed: %s", check)
		}
	}
}
