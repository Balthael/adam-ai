package adampreview_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Inspect the exact bwrap boundary even on CI hosts without nested namespaces.
// The caller supplies a binary so only the final runtime invocation is captured.
func TestLaunchersChooseProfileDespiteEnvironment(t *testing.T) {
	for _, tc := range []struct{ script, inherited, want string }{{"adam-u3-lab.sh", "1", "0"}, {"adam-u4-lab.sh", "0", "1"}, {"adam-u5-lab.sh", "0", "1"}, {"adam-u6-lab.sh", "0", "1"}, {"adam-u7-lab.sh", "0", "1"}} {
		t.Run(tc.script, func(t *testing.T) {
			d := t.TempDir()
			trace := filepath.Join(d, "args")
			if err := os.WriteFile(d+"/bwrap", []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$TRACE\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			script, err := filepath.Abs("../../../scripts/" + tc.script)
			if err != nil {
				t.Fatal(err)
			}
			_, tty := openPTY(t)
			cmd := exec.Command("/bin/sh", script, "/bin/true")
			cmd.Env = []string{"PATH=" + d + ":/usr/bin:/bin", "HOME=" + d, "TMPDIR=" + d, "TRACE=" + trace, "TERM=xterm", "ADAM_AI_U4_LAB=" + tc.inherited, "ADAM_AI_U5_LAB=1", "ADAM_AI_U7_LAB=1", "ADAM_AI_LAB=/foreign", "XDG_STATE_HOME=/foreign", "XDG_CONFIG_HOME=/foreign", "OPENCODE_CONFIG_DIR=/foreign"}
			cmd.Stdin = tty
			cmd.Stdout = tty
			if err := cmd.Run(); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(trace)
			if err != nil {
				t.Fatal(err)
			}
			args := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
			i := slices.Index(args, "--clearenv")
			if i < 0 {
				t.Fatal("missing clean runtime environment")
			}
			env := map[string]string{}
			for j := i + 1; j < len(args) && args[j] == "--setenv"; j += 3 {
				env[args[j+1]] = args[j+2]
			}
			root := env["ADAM_AI_LAB"]
			u7 := tc.script == "adam-u7-lab.sh"
			if (env["ADAM_AI_U7_LAB"] == "1") != u7 {
				t.Fatalf("wrong agent profile: %v", env)
			}
			u6 := tc.script == "adam-u6-lab.sh" || u7
			if (env["ADAM_AI_U5_LAB"] == "1") != (tc.script == "adam-u5-lab.sh" || u6) {
				t.Fatalf("wrong permissions profile: %v", env)
			}
			if (env["ADAM_AI_U6_LAB"] == "1") != u6 || (u6 && env["XDG_DATA_HOME"] != root+"/home/.local/share") {
				t.Fatalf("wrong evidence profile: %v", env)
			}
			if env["ADAM_AI_U4_LAB"] != tc.want || !strings.HasPrefix(root, "/tmp/adam-") || env["HOME"] != root+"/home" || env["XDG_STATE_HOME"] != root+"/home/.local/state" || strings.Contains(string(b), "/foreign") {
				t.Fatalf("unsafe launcher boundary: %v", env)
			}
		})
	}
}
