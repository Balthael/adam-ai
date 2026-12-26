package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// browserPace slows each action, in milliseconds, so that a person can follow
// it on screen.
const browserPace = `{"browser":{"launchOptions":{"slowMo":300}}}`

var localDisplay = regexp.MustCompile(`^:([0-9]{1,5})(\.[0-9]{1,3})?$`)

// desktopArguments exposes the operator's local X display, which Wayland
// desktops also offer. It returns nil when there is none: the browser then
// runs without a window.
func desktopArguments(home string) []string {
	m := localDisplay.FindStringSubmatch(os.Getenv("DISPLAY"))
	if m == nil {
		return nil
	}
	socket := "/tmp/.X11-unix/X" + m[1]
	args := []string{"--ro-bind", socket, socket, "--setenv", "DISPLAY", m[0]}
	authority := os.Getenv("XAUTHORITY")
	if authority == "" {
		authority = filepath.Join(home, ".Xauthority")
	}
	var cookies []byte
	if real, err := filepath.EvalSymlinks(authority); err == nil && filepath.IsAbs(authority) {
		if st, err := os.Stat(real); err == nil && st.Mode().IsRegular() && st.Size() < 1<<20 {
			if cookies, err = os.ReadFile(real); err == nil {
				args = append(args, "--ro-bind", real, "/tmp/.Xauthority", "--setenv", "XAUTHORITY", "/tmp/.Xauthority")
			}
		}
	}
	// A stale socket or a wrong cookie would stop the browser from starting.
	if !displayAccepts(socket, m[1], cookies) {
		return nil
	}
	return args
}

// displayAccepts performs only the X11 connection setup, with the cookie that
// the browser would choose, and disconnects.
func displayAccepts(socket, number string, authority []byte) bool {
	c, err := net.DialTimeout("unix", socket, 2*time.Second)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	name, data := displayCookie(authority, number)
	pad := func(b []byte) []byte { return append(b, make([]byte, (4-len(b)%4)%4)...) }
	hello := []byte{'l', 0, 11, 0, 0, 0, byte(len(name)), 0, byte(len(data)), 0, 0, 0}
	hello = append(append(hello, pad([]byte(name))...), pad([]byte(data))...)
	if _, err := c.Write(hello); err != nil {
		return false
	}
	reply := make([]byte, 1)
	_, err = io.ReadFull(c, reply)
	return err == nil && reply[0] == 1
}

// displayCookie follows libXau: the first entry for this host or any host,
// and this display or any display.
func displayCookie(b []byte, number string) (name, data string) {
	host, _ := os.Hostname()
	for len(b) >= 2 {
		family := int(b[0])<<8 | int(b[1])
		b = b[2:]
		var field [4]string
		for i := range field {
			if len(b) < 2 {
				return "", ""
			}
			n := int(b[0])<<8 | int(b[1])
			if len(b) < 2+n {
				return "", ""
			}
			field[i], b = string(b[2:2+n]), b[2+n:]
		}
		const local, wild = 256, 65535
		if (family == wild || family == local && field[0] == host) && (field[1] == "" || field[1] == number) &&
			field[2] == "MIT-MAGIC-COOKIE-1" && len(field[3]) < 256 {
			return field[2], field[3]
		}
	}
	return "", ""
}

// browserCommand runs the user's browser with network access and, given a
// desktop, a visible window. It mounts no project, profile or HOME, and the
// browser profile lives in memory. --share-net also exposes loopback services
// and abstract Unix sockets.
func browserCommand(pkg string, desktop []string) []string {
	cmd := []string{"/usr/bin/bwrap", "--unshare-all", "--share-net", "--die-with-parent", "--new-session", "--clearenv",
		"--setenv", "PATH", "/usr/bin", "--setenv", "HOME", "/tmp", "--tmpfs", "/tmp", "--dev", "/dev", "--proc", "/proc",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/bin", "/bin",
		"--ro-bind-try", "/etc/resolv.conf", "/etc/resolv.conf", "--ro-bind-try", "/etc/hosts", "/etc/hosts",
		"--ro-bind-try", "/etc/fonts", "/etc/fonts", "--ro-bind", pkg, "/tool", "--dir", "/work", "--chdir", "/work"}
	cmd = append(cmd, desktop...)
	cmd = append(cmd, "/bin/sh", "-c", `printf %s "$0" >/tmp/browser.json && exec "$@"`, browserPace,
		"/tool/bin/node", "/tool/node_modules/@playwright/mcp/cli.js",
		"--browser", "firefox", "--isolated", "--executable-path", "/tool/browser/firefox", "--config", "/tmp/browser.json")
	if len(desktop) == 0 {
		cmd = append(cmd, "--headless")
	}
	return cmd
}
