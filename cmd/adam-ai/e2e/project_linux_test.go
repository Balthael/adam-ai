package adampreview_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

func TestProjectSetupPTY(t *testing.T) {
	// Only the project fixture needs ancestors acceptable to the installer.
	// The runner's TMPDIR can have a group-writable ancestor.
	root, err := os.MkdirTemp("/tmp", "adam-project-pty-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(root); err != nil {
			t.Error(err)
		}
	})
	project, home := root+"/ordinary-project", root+"/home"
	for _, dir := range []string{project + "/.opencode", home} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	unmanaged := map[string]string{
		"AGENTS.md": "Operator instructions", "opencode.jsonc": `{"default_agent":"plan"}`,
		".opencode/opencode.json": `{"model":"fixture/unchanged"}`, "notes.md": "Synthetic evidence",
	}
	for path, body := range unmanaged {
		if err := os.WriteFile(filepath.Join(project, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// The first destination has a writable ancestor even though its leaf is
	// private. The second already exists as a private copy using the same HOME.
	shared := root + "/shared"
	rejected := shared + "/ordinary-project"
	if err := os.MkdirAll(rejected, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shared, 0775); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rejected+"/notes.md", []byte(unmanaged["notes.md"]), 0600); err != nil {
		t.Fatal(err)
	}
	bin := buildProjectConfigurator(t)
	// An already-running V2 service, never a CLI or real operator profile.
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, ok := r.BasicAuth(); !ok || user != "opencode" || pass != "fixture-only" || r.Method != "GET" {
			http.Error(w, "unauthorized", 401)
			return
		}
		switch r.URL.Path {
		case "/api/info":
			fmt.Fprintf(w, `{"version":"2.4.3","pid":%d}`, os.Getpid())
		case "/api/model":
			if r.URL.Query().Get("location[directory]") != project {
				http.Error(w, "wrong location", 400)
				return
			}
			fmt.Fprintf(w, `{"location":{"directory":%q},"data":[{"id":"demo","providerID":"fixture","modelID":"upstream","enabled":true,"capabilities":{"tools":false},"variants":[{"id":"high"}]}]}`, project)
		default:
			http.NotFound(w, r)
		}
	}))
	defer service.Close()
	regDir := filepath.Join(home, ".local/state/opencode")
	writeRegistration := func() {
		t.Helper()
		if err := os.MkdirAll(regDir, 0700); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(map[string]any{"version": "2.4.3", "pid": os.Getpid(), "url": service.URL, "password": "fixture-only"})
		if err := os.WriteFile(filepath.Join(regDir, "service.json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	env := []string{"PATH=/unavailable", "HOME=" + home, "TERM=xterm-256color"}
	launch := func(dir string, cols, rows uint16) (func(string, string) string, func()) {
		t.Helper()
		return launchProjectConfigurator(t, bin, dir, env, cols, rows)
	}
	absent := func(path string) {
		t.Helper()
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("expected absent: %s: %v", path, err)
		}
	}
	target := project + "/.opencode/agents/adam-orchestrator.md"
	blocked, waitBlocked := launch(rejected, 80, 24)
	blocked("", "Advanced setup")
	blocked("2", "Select compatible host")
	blocked("\r", "Advanced: install or manage")
	blocked("p", "To choose a different project")
	message := ansi.Strip(blocked("\r", "No sudo is needed."))
	for _, want := range []string{shared, "Unsafe workspace path", "directory is writable by group or others",
		"Quit Adam, cd to that copy, then run adam-ai again.", "Only if the reported directory is exclusively yours"} {
		if !strings.Contains(message, want) {
			t.Fatalf("blocked destination did not show %q at 80×24: %q", want, message)
		}
	}
	blocked("q", "\x1b[?1049l")
	waitBlocked()
	absent(home + "/.local")
	untouched := func() {
		t.Helper()
		entries, err := os.ReadDir(rejected)
		if err != nil || len(entries) != 1 || entries[0].Name() != "notes.md" {
			t.Fatalf("rejected project changed: %v %v", entries, err)
		}
		for dir, want := range map[string]os.FileMode{shared: 0775, rejected: 0700} {
			if st, err := os.Stat(dir); err != nil || st.Mode().Perm() != want {
				t.Fatalf("permissions changed at %s: %v %v", dir, st, err)
			}
		}
		if b, err := os.ReadFile(rejected + "/notes.md"); err != nil || string(b) != unmanaged["notes.md"] {
			t.Fatalf("rejected project content changed: %q %v", b, err)
		}
	}
	untouched()
	step, wait := launch(project, 96, 50)
	open := func(action string) {
		t.Helper()
		step(action, "Select compatible host")
		step("\r", "Advanced: install or manage")
		step("p", "To choose a different project")
	}
	step("", "Advanced setup")
	open("2")
	step("\r", "Common model:")
	step("\r", "Installation Plan")
	step("\r", "Human approval")
	absent(target)
	absent(home + "/.local")
	step("n", "Nothing changed.")
	absent(target)
	absent(home + "/.local")
	step("b", "Advanced setup")
	open("2")
	step("\r", "Common model:")
	step("m", "Catalog unavailable")
	step("\x1b", "Phase overrides:")
	writeRegistration()
	step("m", "fixture/demo#high")
	step("\x1b[B\r", "model: fixture/demo")
	step("p", "Phase preferences")
	step("\r", "fixture/demo#high")
	step("high", "high")
	step("\r", "Orchestration  /  fixture/demo#high")
	step("b", "Phase overrides:")
	step("\r", "Installation Plan")
	step("\r", "Human approval")
	step("y", "Installation complete")
	payload, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(payload), `model: "fixture/demo#high"`) ||
		!strings.Contains(string(payload), `{"action":"*","resource":"*","effect":"deny"}`) {
		t.Fatalf("missing preference or deny-all in installed agent: %v\n%s", err, payload)
	}
	for _, id := range []string{"engagement-intake", "scope-handling", "evidence-handling", "hypothesis-handling", "finding-review"} {
		if _, err := os.Stat(project + "/.opencode/skills/adam-" + id + "/SKILL.md"); err != nil {
			t.Fatal(err)
		}
	}
	absent(project + "/.opencode/agents/adam-analyst.md")
	absent(project + "/.opencode/agents/adam-reviewer.md")
	checkChangedProjectHelper(t, bin, project, home)
	for _, setting := range []struct{ before, after, decision, result string }{
		{"OFF", "ON", "n", "Nothing changed."},
		{"OFF", "ON", "y", "Installation complete"},
		{"ON", "OFF", "y", "Installation complete"},
	} {
		step("b", "Advanced setup")
		open("2")
		step("\r", "Engram references: "+setting.before)
		step("e", setting.after[len(setting.after)-1:])
		step("\r", "Installation Plan")
		step("\r", "Human approval")
		step(setting.decision, setting.result)
		if got, err := os.ReadFile(target); err != nil || string(got) != string(payload) {
			t.Fatalf("changing reference consent altered the agent: %v", err)
		}
		absent(home + "/.local/share")
	}
	step("b", "Advanced setup")
	open("3")
	step("\r", "All required managed files verified.")
	step("r", "Removal Plan")
	step("\r", "Human approval")
	step("n", "Nothing changed.")
	if got, err := os.ReadFile(target); err != nil || string(got) != string(payload) {
		t.Fatalf("cancelled withdrawal changed the installed definition: %v", err)
	}
	step("b", "Advanced setup")
	open("3")
	step("\r", "All required managed files verified.")
	step("r", "Removal Plan")
	step("\r", "Human approval")
	step("y", "Removal complete")
	absent(target)
	for path, want := range unmanaged {
		got, err := os.ReadFile(filepath.Join(project, path))
		if err != nil || string(got) != want {
			t.Fatalf("changed foreign file %s: %v: %q", path, err, got)
		}
	}
	step("q", "\x1b[?1049l")
	wait()
	untouched()
}

func buildProjectConfigurator(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "adam-ai")
	build := exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-o", bin, ".")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	return bin
}

func launchProjectConfigurator(t *testing.T, bin, dir string, env []string, cols, rows uint16) (func(string, string) string, func()) {
	t.Helper()
	master, slave := openPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	process := exec.CommandContext(ctx, bin)
	process.Dir, process.Env = dir, env
	process.Stdin, process.Stdout, process.Stderr = slave, slave, slave
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if process.ProcessState == nil {
			cancel()
			_ = process.Wait()
		}
	})
	wait := func() {
		t.Helper()
		if err := process.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	step := func(key, want string) string {
		t.Helper()
		if key != "" {
			if _, err := master.WriteString(key); err != nil {
				t.Fatal(err)
			}
		}
		return readScreen(t, master, want)
	}
	return step, wait
}

func checkChangedProjectHelper(t *testing.T, bin, project, home string) {
	t.Helper()
	identical, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "adam-copy")
	if err := os.WriteFile(moved, identical, 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, moved, "--document-helper")
	cmd.Dir, cmd.Env = project, []string{"HOME=" + home}
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(in, "initialize-demo\n")
	_ = in.Close()
	output, readErr := io.ReadAll(out)
	err = cmd.Wait()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || readErr != nil || len(output) != 0 {
		t.Fatalf("unapproved helper image was not refused: exit=%v read=%v response=%q", err, readErr, output)
	}
	if entries, err := filepath.Glob(home + "/.local/state/adam-ai/projects/*/engagements"); err != nil || len(entries) != 0 {
		t.Fatalf("a helper copy changed state: %v %v", entries, err)
	}
}

// The guided installation in the built binary, with arrows and Enter only, on
// an 80×24 terminal and directories created with umask 0002. Only Burp is
// selected, so nothing is downloaded.
func TestGuidedInstallationPTY(t *testing.T) {
	root, err := os.MkdirTemp("/tmp", "adam-guided-pty-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	home := root + "/home"
	project := home + "/engagement"
	config := home + "/.config/opencode"
	for _, dir := range []string{home, project, home + "/.config", config} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	mode := os.FileMode(0775)
	if !projectpaths.PrivateGroup() {
		mode = 0755 // Adam never offers to change a group that others share.
	}
	for _, dir := range []string{project, config} {
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	const own = `{"model":"fixture/keep"}`
	if err := os.WriteFile(config+"/opencode.json", []byte(own), 0600); err != nil {
		t.Fatal(err)
	}
	bin := buildProjectConfigurator(t)
	const up, enter = "\x1b[A", "\r"
	step, wait := launchProjectConfigurator(t, bin, project, []string{"PATH=/unavailable", "HOME=" + home, "TERM=xterm-256color"}, 80, 24)
	step("", "Quit")
	step(enter, "Select components")
	// From Continue up: the archive, Daybreak, the browser route, Interactsh, Burp, Playwright, CodeGraph, Engram.
	step(up+enter, "[x] Add the evidence archive")
	step(up+up+up+enter, "[ ] Interactsh")
	step(up+up+enter, "[ ] Playwright")
	step(up+enter, "[ ] CodeGraph")
	step(up+enter, "[ ] Engram")
	next := strings.Repeat("\x1b[B", 8) + enter
	if mode == 0775 {
		step(next, "Fix folder permissions")
		next = enter
	}
	step(next, "Review and confirm")
	if _, err := os.Lstat(config + "/agents"); !os.IsNotExist(err) {
		t.Fatal("installed before the plan was confirmed")
	}
	step(enter, "Done!")
	step(enter, "\x1b[?1049l")
	wait()
	raw, err := os.ReadFile(config + "/opencode.json")
	if err != nil || !strings.Contains(string(raw), "adam_user_burp") || !strings.Contains(string(raw), "fixture/keep") || strings.Contains(string(raw), "adam_user_engram") {
		t.Fatal(err, string(raw))
	}
	for _, path := range []string{config + "/agents/adam-orchestrator.md", config + "/plugins/adam-mcp-guard.ts", project + "/.opencode/agents/adam-orchestrator.md"} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}
