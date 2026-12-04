package adampreview_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Drive the compiled product, not a view model or an alternative CLI.
func TestApprovedSetupPTY(t *testing.T) {
	lab := t.TempDir()
	if err := os.Chmod(lab, 0700); err != nil {
		t.Fatal(err)
	}
	home, workspace := lab+"/home", lab+"/workspace"
	for _, d := range []string{home, workspace} {
		if e := os.Mkdir(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	bin := filepath.Join(t.TempDir(), "adam-ai")
	cmd := exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-o", bin, ".")
	cmd.Dir = ".."
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off")
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("build: %v: %s", e, b)
	}
	master, slave := openPTY(t)
	if e := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 48, Col: 96}); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, bin)
	process.Dir = workspace
	process.Env = []string{"PATH=/unavailable", "TERM=xterm-256color", "HOME=" + home, "ADAM_AI_LAB=" + lab}
	process.Stdin, process.Stdout, process.Stderr = slave, slave, slave
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if e := process.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if process.ProcessState == nil {
			cancel()
			_ = process.Wait()
		}
	}()
	step := func(key, want string) {
		t.Helper()
		if _, e := master.WriteString(key); e != nil {
			t.Fatal(e)
		}
		readScreen(t, master, want)
	}
	target := workspace + "/.opencode/skills/adam-engagement-intake/SKILL.md"
	absent := func(path string) {
		t.Helper()
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatalf("unexpected resource %s: %v", path, e)
		}
	}
	readScreen(t, master, "Manage installation")
	step("1", "Select component")
	step("\r", "No tools, credentials")
	step("\r", "Installation Plan")
	step("d", "Expected content SHA-256")
	absent(target)
	step("b", "View details")
	step("\r", "Approve installation?")
	step("n", "Cancelled")
	absent(workspace + "/.opencode")
	absent(home + "/.local")
	// Inspect the exact plan, then change a relevant directory. Returning
	// from details must not silently replan and accept the stale approval.
	step("b", "Start setup")
	step("1", "Select component")
	step("\r", "No tools, credentials")
	step("\r", "Installation Plan")
	step("d", "Expected content SHA-256")
	if e := os.Mkdir(workspace+"/.opencode", 0700); e != nil {
		t.Fatal(e)
	}
	step("b", "View details")
	step("\r", "Approve installation?")
	step("y", "The plan changed.")
	absent(target)
	absent(home + "/.local")
	step("b", "Start setup")
	step("1", "Select component")
	step("\r", "No tools, credentials")
	step("\r", "Installation Plan")
	step("\r", "Approve installation?")
	absent(target)
	resize := func(width, height uint16, want string) {
		t.Helper()
		if e := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: width, Row: height}); e != nil {
			t.Fatal(e)
		}
		readScreen(t, master, want)
	}
	resize(40, 10, "Resize to confirm")
	step("yd", "Advanced details")
	absent(target)
	step("b", "Resize to confirm")
	resize(96, 48, "Approve installation?")
	step("y", "Installation complete")
	if b, e := os.ReadFile(target); e != nil || !strings.Contains(string(b), "name: Engagement Intake") {
		t.Fatal("missing installed skill", e)
	}
	step("v", "Verification result")
	step("b", "Start setup")
	step("6", "File verified")
	step("r", "Removal Plan")
	step("\r", "Press Y to approve only the changes shown.")
	step("d", "Expected content SHA-256")
	step("b", "Press Y to approve only the changes shown.")
	step("n", "Cancelled")
	if b, e := os.ReadFile(target); e != nil || !strings.Contains(string(b), "name: Engagement Intake") {
		t.Fatal("cancelled removal changed installed skill", e)
	}
	step("b", "Start setup")
	step("6", "File verified")
	step("r", "Removal Plan")
	step("\r", "Press Y to approve only the changes shown.")
	// The renderer can keep the "Removal " prefix across the transition.
	step("y", "Other project files and settings were preserved.")
	absent(target)
	step("b", "Start setup")
	step("1", "Select component")
	step("\r", "No tools, credentials")
	step("\r", "Installation Plan")
	step("\r", "Approve installation?")
	step("y", "Installation complete")
	step("b", "Start setup")
	step("6", "File verified")
	if e := os.WriteFile(target, []byte("operator edit"), 0600); e != nil {
		t.Fatal(e)
	}
	step("r", "Conflict: the skill file was edited")
	step("\ryd", "Advanced details")
	if got, e := os.ReadFile(target); e != nil || string(got) != "operator edit" {
		t.Fatalf("conflict overwrote edit: %q %v", got, e)
	}
	step("q", "\x1b[?1049l")
	if e := process.Wait(); e != nil {
		t.Fatal(e)
	}
}
