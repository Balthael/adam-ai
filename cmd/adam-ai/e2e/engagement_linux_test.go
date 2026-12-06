package adampreview_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestEngagementLabPTY(t *testing.T) {
	lab := t.TempDir()
	if err := os.Chmod(lab, 0700); err != nil {
		t.Fatal(err)
	}
	home, work := lab+"/home", lab+"/workspace"
	for _, p := range []string{home, work} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(t.TempDir(), "adam-ai")
	build := exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-o", bin, ".")
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	master, slave := openPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 48, Col: 100}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = work
	cmd.Env = []string{"HOME=" + home, "ADAM_AI_LAB=" + lab, "ADAM_AI_U4_LAB=1", "TERM=xterm-256color", "PATH=/none"}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	}()
	step := func(key, want string) {
		t.Helper()
		if _, err := master.WriteString(key); err != nil {
			t.Fatal(err)
		}
		readScreen(t, master, want)
	}
	readScreen(t, master, "Engagements")
	step("7", "No saved engagements")
	step("c", "Create engagement")
	step("\r", "Edit field")
	step("\x15Synthetic revised\r", "Synthetic revised")
	step("r", "Review before saving")
	step("\x1b", "No saved engagements")
	if _, err := os.Stat(home + "/.local"); !os.IsNotExist(err) {
		t.Fatal("cancelled form touched state")
	}
	step("c", "Create engagement")
	step("r", "Review before saving")
	step("a", "Engagement saved")
	step("d", "Scope version")
	step("\x1b", "Review engagement")
	step("e", "Evaluate target")
	step("\x1b[200~app.example\x1b[201~\r", "Requested method")
	step("review\r", "In scope only")
	step("e", "Evaluate target")
	step("other.example\r", "Requested method")
	step("review\r", "Outside the declared scope")
	step("\x1b", "Review engagement")
	step("\x1b", "Saved engagements")
	items, err := os.ReadDir(home + "/.local/state/adam-ai/engagements")
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	step("\r", "Review engagement")
	step("\x1b", "Saved engagements")
	step("\x1b", "Start setup")
	if _, err := master.WriteString("q"); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}
