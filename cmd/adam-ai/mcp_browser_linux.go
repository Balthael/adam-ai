package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"

	"golang.org/x/sys/unix"
)

// browserPace slows each action, in milliseconds, so that a person can follow
// it on screen.
const browserPace = `{"browser":{"launchOptions":{"slowMo":300}}}`

var (
	localDisplay = regexp.MustCompile(`^:([0-9]{1,5})(\.[0-9]{1,3})?$`)
	displayFile  = regexp.MustCompile(`^X([0-9]{1,5})$`)
	x11Sockets   = "/tmp/.X11-unix" // replaced by tests
)

// desktopArguments exposes the operator's local X display, which Wayland
// desktops also offer. DISPLAY comes first. A remote shell has none, so Adam
// then looks for a local desktop whose cookie this account holds. It returns
// nil when there is no usable display: the browser runs without a window.
func desktopArguments(home string) []string {
	until := time.Now().Add(displaySearch)
	authorities := []string{filepath.Join(home, ".Xauthority")}
	if a := os.Getenv("XAUTHORITY"); a != "" {
		authorities = slices.Insert(authorities, 0, a)
	}
	var numbers []int
	if m := localDisplay.FindStringSubmatch(os.Getenv("DISPLAY")); m != nil {
		if args := displayArguments(m[1], m[0], authorities[0], false, until); args != nil {
			return args
		}
		n, _ := strconv.Atoi(m[1])
		numbers = append(numbers, n) // Its cookie may be in another file.
	}
	if dir := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(dir) {
		// Where GDM, GNOME and KDE keep the cookie of a graphical session.
		for _, pattern := range []string{"gdm/Xauthority", ".mutter-Xwaylandauth.*", "xauth_*"} {
			found, _ := filepath.Glob(filepath.Join(dir, pattern))
			authorities = append(authorities, found...)
		}
	}
	entries, _ := os.ReadDir(x11Sockets)
	var others []int
	for _, entry := range entries {
		if m := displayFile.FindStringSubmatch(entry.Name()); m != nil {
			n, _ := strconv.Atoi(m[1])
			others = append(others, n)
		}
	}
	slices.Sort(others)
	for _, n := range append(numbers, others...) {
		for _, authority := range authorities {
			if args := displayArguments(strconv.Itoa(n), ":"+strconv.Itoa(n), authority, true, until); args != nil {
				return args
			}
		}
	}
	return nil
}

// displayArguments checks one display with one authority file. A stale socket
// or a wrong cookie would stop the browser from starting. A display that Adam
// found by itself could be someone else's, so found adds stricter checks.
func displayArguments(number, display, authority string, found bool, until time.Time) []string {
	socket := filepath.Join(x11Sockets, "X"+number)
	args := []string{"--ro-bind", socket, "/tmp/.X11-unix/X" + number, "--setenv", "DISPLAY", display}
	var cookies []byte
	if real, err := filepath.EvalSymlinks(authority); err == nil && filepath.IsAbs(authority) {
		if st, err := os.Stat(real); err == nil && st.Mode().IsRegular() && st.Size() < 1<<20 {
			if cookies, err = os.ReadFile(real); err == nil {
				args = append(args, "--ro-bind", real, "/tmp/.Xauthority", "--setenv", "XAUTHORITY", "/tmp/.Xauthority")
			}
		}
	}
	name, cookie := displayCookie(cookies, number)
	if found && name == "" || !displayAccepts(socket, name, cookie, found, until) {
		return nil
	}
	return args
}

// displaySearch limits the whole search: servers must start promptly.
const displaySearch = 3 * time.Second

// displayAccepts performs the X11 connection setup with the cookie that the
// browser would choose. For a found display it also requires a real socket
// served by root or by this account, with access control turned on.
func displayAccepts(socket, name, cookie string, found bool, until time.Time) bool {
	st, err := os.Lstat(socket)
	if err != nil || found && st.Mode().Type() != os.ModeSocket {
		return false
	}
	c, server := dialDisplay(socket, until)
	if c == nil {
		return false
	}
	defer c.Close()
	if found && server.Uid != 0 && server.Uid != uint32(os.Geteuid()) {
		return false
	}
	// X clients try the abstract socket first: it must be the same server.
	if a, abstract := dialDisplay("@"+socket, until); a != nil {
		a.Close()
		if abstract.Pid != server.Pid {
			return false
		}
	}
	pad := func(b []byte) []byte { return append(b, make([]byte, (4-len(b)%4)%4)...) }
	hello := []byte{'l', 0, 11, 0, 0, 0, byte(len(name)), 0, byte(len(cookie)), 0, 0, 0}
	hello = append(append(hello, pad([]byte(name))...), pad([]byte(cookie))...)
	if _, err := c.Write(hello); err != nil {
		return false
	}
	head := make([]byte, 8)
	if _, err := io.ReadFull(c, head); err != nil || head[0] != 1 {
		return false
	}
	if !found {
		return true
	}
	if _, err := io.CopyN(io.Discard, c, 4*(int64(head[6])|int64(head[7])<<8)); err != nil {
		return false
	}
	const listHosts = 110
	if _, err := c.Write([]byte{listHosts, 0, 1, 0}); err != nil {
		return false
	}
	reply := make([]byte, 32)
	_, err = io.ReadFull(c, reply)
	return err == nil && reply[0] == 1 && reply[1] == 1 // 0: open to anyone.
}

func dialDisplay(socket string, until time.Time) (net.Conn, unix.Ucred) {
	limit := time.Now().Add(time.Second)
	if until.Before(limit) {
		limit = until
	}
	d := net.Dialer{Deadline: limit}
	c, err := d.Dial("unix", socket)
	if err != nil {
		return nil, unix.Ucred{}
	}
	_ = c.SetDeadline(limit)
	raw, err := c.(*net.UnixConn).SyscallConn()
	var peer *unix.Ucred
	if err == nil {
		_ = raw.Control(func(fd uintptr) { peer, err = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) })
	}
	if err != nil || peer == nil {
		c.Close()
		return nil, unix.Ucred{}
	}
	return c, *peer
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
//
// With a proxy, every page goes through it and its certificates are accepted:
// Burp signs each HTTPS site with its own authority. The proxy is on this
// machine, so checking the real certificate is then up to Burp.
func browserCommand(pkg string, desktop []string, proxy string) []string {
	cmd := []string{"/usr/bin/bwrap", "--unshare-all", "--share-net", "--die-with-parent", "--new-session", "--clearenv",
		"--setenv", "PATH", "/usr/bin", "--setenv", "HOME", "/tmp", "--tmpfs", "/tmp", "--dev", "/dev", "--proc", "/proc",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/bin", "/bin",
		"--ro-bind-try", "/etc/resolv.conf", "/etc/resolv.conf", "--ro-bind-try", "/etc/hosts", "/etc/hosts",
		"--ro-bind-try", "/etc/fonts", "/etc/fonts", "--ro-bind", pkg, "/tool", "--dir", "/work", "--chdir", "/work"}
	cmd = append(cmd, desktop...)
	cmd = append(cmd, "/bin/sh", "-c", `printf %s "$0" >/tmp/browser.json && exec "$@"`, browserPace,
		"/tool/bin/node", "/tool/node_modules/@playwright/mcp/cli.js",
		"--browser", "firefox", "--isolated", "--executable-path", "/tool/browser/firefox", "--config", "/tmp/browser.json")
	if proxy != "" {
		cmd = append(cmd, "--proxy-server", "http://"+proxy, "--ignore-https-errors")
	}
	if len(desktop) == 0 {
		cmd = append(cmd, "--headless")
	}
	return cmd
}
