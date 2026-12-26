package adampreview_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

// Both endpoints are real terminals. The parent retains the slave to inspect
// termios after the process exits; it never repairs the state on its behalf.
func testTerminal(t *testing.T, tracer, binary, home, path string) {
	t.Helper()
	for _, tc := range []struct {
		name, arg, want string
		width, height   uint16
		found           bool
	}{
		{"wide", "", "enter select", 90, 28, true},
		{"compact", "", "enter select", 32, 12, false},
		{"explicit preview", "preview", "Core previsto", 80, 24, true},
		{"explicit version", "--version", strings.TrimSuffix(releaseVersion(t, repoRoot(t)), "\n") + "\r\n", 80, 24, false},
		{"explicit help", "--help", "adam-ai --help", 80, 24, false},
		{"unknown", "install", "argumentos no admitidos", 80, 24, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			master, slave := openPTY(t)
			sfd := int(slave.Fd())
			if err := unix.IoctlSetWinsize(sfd, unix.TIOCSWINSZ, &unix.Winsize{Row: tc.height, Col: tc.width}); err != nil {
				t.Fatal(err)
			}
			before, err := unix.IoctlGetTermios(sfd, unix.TCGETS)
			if err != nil {
				t.Fatal(err)
			}
			binDir := path
			if !tc.found {
				binDir = t.TempDir()
			}
			prefix := filepath.Join(t.TempDir(), "trace")
			args := []string{"-ff", "-qq", "-y", "-s", "4096", "-o", prefix, "-e", "trace=%file,%network,%process,ioctl,fchmod,fchown,ftruncate", "--", binary}
			if tc.arg != "" {
				args = append(args, tc.arg)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, tracer, args...)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "PATH=" + binDir, "TERM=xterm-256color", "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "GENTLE_AI_HOME=" + filepath.Join(home, ".gentle-ai"), "GITHUB_TOKEN=fixture-only"}
			cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
			cmd.Env = append(cmd.Env, "TMUX=/nonexistent/fixture,1,0")
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
			cmd.Cancel = func() error { return unix.Kill(-cmd.Process.Pid, unix.SIGKILL) }
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					_ = cmd.Cancel()
					_ = cmd.Wait()
				}
			}()
			readUntil := func(want string) string { t.Helper(); return readScreen(t, master, want) }
			send := func(key string) {
				t.Helper()
				if _, err := master.WriteString(key); err != nil {
					t.Fatal(err)
				}
			}
			first := readUntil(tc.want)
			if tc.arg == "" {
				if !strings.Contains(first, "ADAM-AI") || !strings.Contains(first, "CONFIGURATOR") {
					t.Fatal(first)
				}
				if tc.name == "wide" {
					for _, want := range []string{"Agentic Pentesting Environment Configurator", "Scope-first", "Evidence-first", "Human-controlled", "Start installation", "Advanced setup", "Manage installation", "Advanced diagnostics", "About", "Quit"} {
						if !strings.Contains(first, want) {
							t.Errorf("missing %q on main screen: %q", want, first)
						}
					}
					send("2")
					readUntil("Host: OpenCode")
					send("b")
					readUntil("Start installation")
					// A function key's parameter is not a numeric selection.
					send("\x1b[2~\x1bOB")
					readUntil("> 3")
					send("\x1b[1;5A")
					readUntil("> 2")
					send("\x1b[B")
					readUntil("> 3")
					send("\r")
					readUntil("owned")
					send("\x1b")
					readUntil("Start installation")
					send("4")
					readUntil("Architecture:")
					send("b")
					readUntil("Start installation")
					send("5")
					readUntil("Gentle AI v5.0.0")
					send("b")
					readUntil("> 5. About") // Tea redraws changed cells, not a full text frame.
					if err := unix.IoctlSetWinsize(sfd, unix.TIOCSWINSZ, &unix.Winsize{Row: 12, Col: 32}); err != nil {
						t.Fatal(err)
					}
					resized := readUntil("↑↓ move")
					if !strings.Contains(ansi.Strip(resized), "CONFIGURATOR") {
						t.Fatalf("no compact frame after resize: %q", resized)
					}
				}
				send("4")
				want := "OpenCode: not found in PATH"
				if tc.found {
					want = "OpenCode: found in PATH"
				}
				readUntil(want)
				send("b")
				readUntil("Start installation")
				if tc.found {
					send("6")
				} else {
					send("\x03")
				}
				readUntil("\x1b[?1049l")
			} else if strings.Contains(first, "\x1b") {
				t.Fatalf("static command wrote controls: %q", first)
			}
			waitErr := cmd.Wait()
			wantCode := 0
			if tc.name == "unknown" {
				wantCode = 2
			}
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != wantCode {
				t.Fatalf("want exit %d: %v", wantCode, waitErr)
			}
			after, err := unix.IoctlGetTermios(sfd, unix.TCGETS)
			if err != nil || *before != *after {
				t.Fatalf("terminal state not restored: %v", err)
			}
			checkTrace(t, prefix, binary, home, filepath.Join(binDir, "opencode"), tc.arg == "" || tc.arg == "preview")
			if tc.arg != "" {
				files, err := filepath.Glob(prefix + ".*")
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range files {
					b, err := os.ReadFile(f)
					if err != nil {
						t.Fatal(err)
					}
					if bytes.Contains(b, []byte("TCSETS")) || bytes.Contains(b, []byte("TCGETS")) {
						t.Fatalf("static command inspected or altered terminal mode: %s", f)
					}
				}
			}
		})
	}
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			master, slave := openPTY(t)
			state := func() unix.Termios {
				t.Helper()
				v, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
				if err != nil {
					t.Fatal(err)
				}
				return *v
			}
			before := state()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "PATH=" + path, "TERM=xterm-256color"}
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
			readScreen(t, master, "enter select")
			if before == state() {
				t.Fatal("signal probe did not enter raw mode")
			}
			if err := cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			readScreen(t, master, "\x1b[?1049l")
			if err := cmd.Wait(); err != nil || state() != before {
				t.Fatalf("signal exit or terminal restoration failed: %v", err)
			}
		})
	}
}

// Same Linux PTY allocation as the classic configurator's physical TUI tests.
func openPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = master.Close() })
	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = slave.Close() })
	return master, slave
}

func readScreen(t *testing.T, master *os.File, want string) string {
	t.Helper()
	var b bytes.Buffer
	var buf [4096]byte
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		ready, err := unix.Poll([]unix.PollFd{{Fd: int32(master.Fd()), Events: unix.POLLIN}}, 100)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if ready == 0 {
			continue
		}
		n, err := master.Read(buf[:])
		if err != nil {
			t.Fatal(err)
		}
		b.Write(buf[:n])
		if strings.Contains(b.String(), want) || strings.Contains(ansi.Strip(b.String()), want) {
			return b.String()
		}
	}
	t.Fatalf("did not see %q; terminal output %q", want, b.String())
	return ""
}
