package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const fixtureMCPServer = `#!/usr/bin/python3 -IB
import json, runpy, sys
answer = runpy.run_path("/adam-mcp-surface.py")["answer"]
for line in sys.stdin:
    message = json.loads(line)
    if "id" in message:
        print(json.dumps({"jsonrpc": "2.0", "id": message["id"], **answer(message)}), flush=True)
`

// Install the user Core and registrations with the production plan, then let
// a real OpenCode 2.4.3 host load exactly those files. One profile is fresh;
// the other has V1 settings and the disabled registrations of v0.1.6.
func TestNativeUserMCPSurface(t *testing.T) {
	host := os.Getenv("ADAM_TEST_OPENCODE_ELF")
	if host == "" || testing.Short() {
		t.Skip("requires an explicit local OpenCode ELF path and bwrap")
	}
	scripts, err := filepath.Abs("../../scripts")
	if err != nil {
		t.Fatal(err)
	}
	const exe = "/fixture-adam"
	prior := `{"permission":{"bash":"ask"},"mcp":{"servers":{`
	policies := ""
	for i, id := range mcpIDs[:projectMCPs] {
		if i > 0 {
			prior += ","
			policies += ","
		}
		prior += `"` + userID(i) + `":{"type":"local","command":["` + exe + `","--user-mcp","` + id + `"],"disabled":true,"codemode":false}`
		policies += `{"action":"tool.use","resource":"` + userID(i) + `_*:*","effect":"deny"}`
	}
	for name, settings := range map[string]string{"fresh": "", "upgrade": prior + `}},"policies":[` + policies + `]}`} {
		t.Run(name, func(t *testing.T) {
			root := mcpFixtureRoot(t)
			home, cfg, _ := globalMCPFixture(t, root, exe)
			if err := os.Remove(filepath.Join(cfg, "opencode.jsonc")); err != nil {
				t.Fatal(err)
			}
			if settings != "" {
				if err := os.WriteFile(filepath.Join(cfg, "opencode.json"), []byte(settings), 0600); err != nil {
					t.Fatal(err)
				}
			}
			a := ecosystemSetup(func() (string, error) { return "", fs.ErrNotExist }, home, "", "")
			if _, err := a.selectUser(); err != nil {
				t.Fatal(err)
			}
			plan, err := a.review(a.cfg, false)
			if err != nil || !plan.actionable() {
				t.Fatal(plan.conflict, err)
			}
			if err := plan.apply(); err != nil {
				t.Fatal(err)
			}
			t.Log(globalPanelForTest(t, home, exe).apply(t.Context()))
			fixture := filepath.Join(root, "fixture-adam")
			if err := os.WriteFile(fixture, []byte(fixtureMCPServer), 0755); err != nil {
				t.Fatal(err)
			}
			// Scanners that only print their arguments, and one word list.
			tools, lists := filepath.Join(root, "tools"), filepath.Join(root, "seclists")
			for path, body := range map[string]string{
				filepath.Join(tools, "ffuf"): "#!/bin/sh\necho FAKE_SCANNER \"$@\"\n", filepath.Join(tools, "nmap"): "#!/bin/sh\necho FAKE_SCANNER \"$@\"\n",
				filepath.Join(lists, "Discovery", "Web-Content", "common.txt"): "one\ntwo\n",
			} {
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0755); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{"--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
				"--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
				"--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--dir", "/home/test", "--dir", "/workspace", "--chdir", "/workspace",
				"--setenv", "HOME", "/home/test", "--setenv", "PATH", "/tools:/usr/bin:/bin", "--ro-bind", tools, "/tools", "--ro-bind", lists, "/opt/seclists", "--setenv", "LANG", "C.UTF-8", "--setenv", "DO_NOT_TRACK", "1",
				"--ro-bind", host, "/opencode", "--ro-bind", cfg, "/case", "--ro-bind", fixture, exe}
			for _, file := range []string{"adam-mcp-surface.py", "opencode_v2_loopback.py", "test-opencode-v2-host.py"} {
				args = append(args, "--ro-bind", filepath.Join(scripts, file), "/"+file)
			}
			b, err := exec.Command("bwrap", append(args, "/usr/bin/python3", "-IB", "/adam-mcp-surface.py")...).CombinedOutput()
			if err != nil {
				t.Fatalf("isolated native probe: %v\n%s", err, b)
			}
			t.Logf("%s", b)
		})
	}
}
