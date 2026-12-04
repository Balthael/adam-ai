package adampreview_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// A pipe test alone misses pre-main probes that acquire the controlling
// terminal through stdout, even when stdin is /dev/null. No terminal emulator
// answers escape sequences here; Z belongs to the next foreground command.
func testStaticRedirects(t *testing.T, binary, home, path string) {
	env := []string{"HOME=" + home, "PATH=" + path, "TERM=xterm-256color", "TMUX=/nonexistent/fixture,1,0"}
	for _, arg := range []string{"--help", "--version", "preview", ""} {
		var args []string
		if arg != "" {
			args = []string{arg}
		}
		ref := exec.CommandContext(t.Context(), binary, args...)
		ref.Dir, ref.Env = home, env
		want, err := ref.Output()
		if err != nil || len(want) == 0 || bytes.ContainsRune(want, '\x1b') {
			t.Fatalf("%q pipe reference: %q, %v", args, want, err)
		}
		if arg == "--help" && !bytes.Contains(want, []byte("Solo observa la plataforma\ny busca OpenCode en PATH; no ejecuta el cliente ni instala componentes.")) {
			t.Fatalf("help lost the passive observation guarantee: %q", want)
		}
		for _, fds := range []string{"tty-out", "tty-in", "both"} {
			if arg == "" && fds == "both" {
				continue // This is the interactive path, exercised by testTerminal.
			}
			t.Run("silent/"+arg+"/"+fds, func(t *testing.T) {
				master, slave := openPTY(t)
				fd := int(slave.Fd())
				before, err := unix.IoctlGetTermios(fd, unix.TCGETS)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := master.WriteString("Z"); err != nil {
					t.Fatal(err)
				}
				if echo := readScreen(t, master, "Z"); echo != "Z" {
					t.Fatalf("unexpected pre-launch echo: %q", echo)
				}
				// The known bad import stalls for five seconds. Allow two seconds
				// for process scheduling without treating millisecond jitter as a failure.
				ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, binary, args...)
				cmd.Dir, cmd.Env = home, env
				var out, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &out, &stderr
				ctty := 0
				if fds != "tty-out" {
					cmd.Stdin = slave
				}
				if fds != "tty-in" {
					cmd.Stdout, ctty = slave, 1
				}
				cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: ctty}
				start := time.Now()
				if err := cmd.Run(); err != nil {
					t.Fatalf("silent foreground PTY: %v (%s)", err, &stderr)
				}
				t.Logf("startup and exit: %v", time.Since(start))
				if fds != "tty-in" {
					b := readPTYOutput(t, master)
					out.Write(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
				} else if data := readPTYOutput(t, master); len(data) != 0 {
					t.Fatalf("static route wrote to controlling terminal: %q", data)
				}
				if !bytes.Equal(out.Bytes(), want) || stderr.Len() != 0 {
					t.Fatalf("different from pipe: stdout=%q stderr=%q", &out, &stderr)
				}
				after, err := unix.IoctlGetTermios(fd, unix.TCGETS)
				if err != nil || *after != *before {
					t.Fatalf("static route changed termios: %v", err)
				}
				peek := *before
				peek.Lflag &^= unix.ICANON | unix.ECHO
				peek.Cc[unix.VMIN], peek.Cc[unix.VTIME] = 0, 0
				if err := unix.IoctlSetTermios(fd, unix.TCSETS, &peek); err != nil {
					t.Fatal(err)
				}
				var buf [16]byte
				n, err := unix.Read(fd, buf[:])
				if err != nil || n != 1 || buf[0] != 'Z' {
					t.Fatalf("pending Z was not preserved: n=%d err=%v", n, err)
				}
			})
		}
	}
}

func readPTYOutput(t *testing.T, master *os.File) []byte {
	t.Helper()
	fd := int(master.Fd())
	if err := unix.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	var buf [4096]byte
	var out []byte
	for {
		n, err := unix.Read(fd, buf[:])
		if errors.Is(err, unix.EAGAIN) {
			return out
		}
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			return out
		}
		out = append(out, buf[:n]...)
	}
}
