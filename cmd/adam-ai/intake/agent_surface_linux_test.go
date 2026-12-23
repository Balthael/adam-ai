package intake

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Render the shipping agent, without installing anything. A disposable
// OpenCode process sends its actual tool schemas to a loopback test double.
// This is a host contract test, not an inference or report-quality test.
func TestNativeOrchestratorSurface(t *testing.T) {
	if testing.Short() {
		t.Skip("runs an isolated native host")
	}
	host, engram := os.Getenv("ADAM_TEST_OPENCODE_ELF"), os.Getenv("ADAM_TEST_ENGRAM_ELF")
	if host == "" || engram == "" {
		t.Skip("requires explicit local OpenCode and Engram ELF paths and bwrap")
	}
	scratch := t.TempDir()
	site, err := NewUserSite(scratch, "", "")
	if err != nil {
		t.Fatal(err)
	}
	sites, err := site.coreSites(CoreConfig{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sites {
		p := s.resource.path
		if p != publicAgentPath("adam-orchestrator") && !strings.HasPrefix(p, ".opencode/skills/") {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(s.target()), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.target(), []byte(s.resource.content(s.model)), 0600); err != nil {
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
		"--dir", "/workspace", "--chdir", "/workspace", "--dir", "/memory",
		"--setenv", "HOME", "/home/test", "--setenv", "PATH", "/usr/bin:/bin",
		"--setenv", "LANG", "C.UTF-8", "--setenv", "DO_NOT_TRACK", "1",
		"--ro-bind", host, "/opencode", "--ro-bind", engram, "/engram",
		"--ro-bind", site.UserConfigRoot(), "/case"}
	// Use already available packages. Never provision packages, read an
	// installed user profile or mount a project/data directory for this check.
	cg, pw := os.Getenv("ADAM_TEST_CODEGRAPH_BUNDLE"), os.Getenv("ADAM_TEST_PLAYWRIGHT_MODULES")
	if (cg == "") != (pw == "") {
		t.Fatal("set both optional package directories to exercise all three registrations")
	}
	if cg != "" {
		args = append(args, "--ro-bind", cg, "/tools/codegraph", "--ro-bind", pw, "/tools/browser/node_modules")
	}
	for _, file := range []string{"adam-agent-surface.py", "opencode_v2_loopback.py", "test-opencode-v2-host.py"} {
		args = append(args, "--ro-bind", filepath.Join(scripts, file), "/"+file)
	}
	cmd := exec.Command("bwrap", append(args, "/usr/bin/python3", "-IB", "/adam-agent-surface.py")...)
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated native probe: %v\n%s", err, b)
	}
	t.Logf("%s", b)
}
