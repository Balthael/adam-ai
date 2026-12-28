package main

import (
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const testCookie = "0123456789abcdef"

// isolateDisplays keeps the tests away from the real desktop.
func isolateDisplays(t *testing.T) {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "adam-x11-") // Short: socket paths are limited.
	if err != nil {
		t.Fatal(err)
	}
	old := x11Sockets
	x11Sockets = dir
	t.Cleanup(func() { x11Sockets = old; _ = os.RemoveAll(dir) })
	for _, name := range []string{"DISPLAY", "XAUTHORITY", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, "")
	}
}

// fakeDisplay answers the X11 connection setup and accepts only one cookie. An
// empty cookie stands for a server without access control.
func fakeDisplay(t *testing.T, number, cookie string) {
	t.Helper()
	serveDisplay(t, number, cookie, cookie != "")
}

func serveDisplay(t *testing.T, number, cookie string, control bool) {
	t.Helper()
	l, err := net.Listen("unix", filepath.Join(x11Sockets, "X"+number))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			head := make([]byte, 12)
			if _, err := io.ReadFull(c, head); err == nil {
				round := func(n uint16) int { return (int(n) + 3) / 4 * 4 }
				name, size := binary.LittleEndian.Uint16(head[6:]), binary.LittleEndian.Uint16(head[8:])
				rest := make([]byte, round(name)+round(size))
				_, _ = io.ReadFull(c, rest)
				answer := byte(0)
				if !control || string(rest[round(name):round(name)+int(size)]) == cookie {
					answer = 1
				}
				_, _ = c.Write([]byte{answer, 0, 11, 0, 0, 0, 2, 0, 1, 2, 3, 4, 5, 6, 7, 8})
				if _, err := io.ReadFull(c, head[:4]); err == nil && head[0] == 110 {
					hosts := make([]byte, 32)
					hosts[0] = 1
					if control {
						hosts[1] = 1
					}
					_, _ = c.Write(hosts)
				}
			}
			c.Close()
		}
	}()
}

func authorityEntry(family uint16, host, number, cookie string) (b []byte) {
	b = binary.BigEndian.AppendUint16(b, family)
	for _, f := range []string{host, number, "MIT-MAGIC-COOKIE-1", cookie} {
		b = append(binary.BigEndian.AppendUint16(b, uint16(len(f))), f...)
	}
	return
}

func TestBrowserIsVisibleAndConfined(t *testing.T) {
	isolateDisplays(t)
	home := t.TempDir()
	host, _ := os.Hostname()
	authority := filepath.Join(home, "authority")
	entries := append(authorityEntry(256, "another-host", "64973", "wrong"), authorityEntry(256, host, "1", "wrong")...)
	if err := os.WriteFile(authority, append(entries, authorityEntry(256, host, "64973", testCookie)...), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "link")
	if err := os.Symlink(authority, link); err != nil {
		t.Fatal(err)
	}
	fakeDisplay(t, "64973", testCookie)
	t.Setenv("DISPLAY", ":64973")
	for _, path := range []string{authority, link} {
		t.Setenv("XAUTHORITY", path)
		visible := browserCommand("/pkg", desktopArguments(home), "")
		text := strings.Join(visible, " ")
		for _, want := range []string{"--share-net", "--clearenv", "--isolated", "/etc/resolv.conf", "--setenv DISPLAY :64973", "--ro-bind " + authority + " /tmp/.Xauthority", "slowMo"} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q in %s", want, text)
			}
		}
		if slices.Contains(visible, "--headless") {
			t.Error("no window with a desktop available")
		}
		for i, arg := range visible { // Nothing writable from the host, and no HOME.
			if arg == "--bind" || (strings.HasSuffix(arg, "bind") && visible[i+1] == home) {
				t.Fatal("host directory exposed:", visible[i:i+3])
			}
		}
	}
}

// Without a display that accepts the connection, the browser still works,
// without a window.
func TestBrowserFallsBackToNoWindow(t *testing.T) {
	isolateDisplays(t)
	home := t.TempDir()
	headless := func(why string) {
		t.Helper()
		if cmd := browserCommand("/pkg", desktopArguments(home), ""); !slices.Contains(cmd, "--headless") || strings.Contains(strings.Join(cmd, " "), "X11-unix") {
			t.Errorf("%s: %v", why, cmd)
		}
	}
	t.Setenv("XAUTHORITY", "")
	for _, bad := range []string{"", "host:0", ":x", ":64974", ":1/../../etc", ":0 --bind / /"} {
		t.Setenv("DISPLAY", bad)
		headless("DISPLAY=" + bad)
	}
	fakeDisplay(t, "64975", testCookie)
	t.Setenv("DISPLAY", ":64975")
	headless("no authority file")
	for name, body := range map[string][]byte{"wrong cookie": authorityEntry(65535, "", "", "fedcba9876543210"), "damaged file": {1, 0, 0, 9, 1}} {
		path := filepath.Join(home, strings.ReplaceAll(name, " ", "-"))
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("XAUTHORITY", path)
		headless(name)
	}
	stale := filepath.Join(x11Sockets, "X64976")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: stale, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	l.SetUnlinkOnClose(false)
	l.Close()
	t.Cleanup(func() { os.Remove(stale) })
	t.Setenv("DISPLAY", ":64976")
	headless("stale socket")
	// A display that needs no cookie, such as one that trusts the local user.
	fakeDisplay(t, "64977", "")
	t.Setenv("DISPLAY", ":64977")
	t.Setenv("XAUTHORITY", "")
	if slices.Contains(browserCommand("/pkg", desktopArguments(home), ""), "--headless") {
		t.Error("no window on a display that accepts the connection")
	}
}

// Over SSH there is no DISPLAY: the browser opens on the local desktop of this
// account, and never on one whose cookie the account does not hold.
func TestBrowserFindsTheLocalDesktopFromARemoteShell(t *testing.T) {
	isolateDisplays(t)
	home, runtime := t.TempDir(), t.TempDir()
	fakeDisplay(t, "1", "") // Open to anyone, perhaps another user's.
	fakeDisplay(t, "3", testCookie)
	if args := desktopArguments(home); args != nil {
		t.Fatal("used a display without a cookie of its own:", args)
	}
	host, _ := os.Hostname()
	cookie := authorityEntry(256, host, "3", testCookie)
	check := func(path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, cookie, 0600); err != nil {
			t.Fatal(err)
		}
		for _, display := range []string{"", "localhost:10.0", ":9"} {
			t.Setenv("DISPLAY", display)
			text := strings.Join(desktopArguments(home), " ")
			if !strings.Contains(text, "--setenv DISPLAY :3") || !strings.Contains(text, "--ro-bind "+path+" ") {
				t.Errorf("DISPLAY=%q, cookie in %s: %s", display, path, text)
			}
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	check(filepath.Join(home, ".Xauthority"))
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	for _, name := range []string{"gdm/Xauthority", ".mutter-Xwaylandauth.ABC", "xauth_XYZ"} {
		check(filepath.Join(runtime, name))
	}
}

// The registered server really starts the browser with the user's settings.
func TestUserPlaywrightStartsTheVisibleBrowser(t *testing.T) {
	isolateDisplays(t)
	root := mcpFixtureRoot(t)
	home, _, _ := globalMCPFixture(t, root, "/opt/fixture-adam")
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	var command []string
	capture := func(_ string, args, _ []string) error { command = args; return nil }
	if err := startUserMCP(playwrightMCP, project, home, "", "", capture); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(command, "--share-net") || !slices.Contains(command, "--headless") {
		t.Fatal("without a desktop:", command)
	}
	fakeDisplay(t, "5", testCookie)
	if err := os.WriteFile(filepath.Join(home, ".Xauthority"), authorityEntry(65535, "", "", testCookie), 0600); err != nil {
		t.Fatal(err)
	}
	if err := startUserMCP(playwrightMCP, project, home, "", "", capture); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(command, "--headless") || !strings.Contains(strings.Join(command, " "), "--setenv DISPLAY :5") {
		t.Fatal("with a desktop:", command)
	}
}

// A stale cookie entry must not lead to a display open to anyone, a link or an
// impostor, and silent servers must not delay the start.
func TestFoundDisplaysMustBeTheAccountsOwn(t *testing.T) {
	isolateDisplays(t)
	home := t.TempDir()
	own := func(number string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(home, ".Xauthority"), authorityEntry(65535, "", number, testCookie), 0600); err != nil {
			t.Fatal(err)
		}
	}
	serveDisplay(t, "2", testCookie, false)
	own("2")
	if args := desktopArguments(home); args != nil {
		t.Fatal("used a display without access control:", args)
	}
	fakeDisplay(t, "5", testCookie)
	if err := os.Symlink("X5", filepath.Join(x11Sockets, "X6")); err != nil {
		t.Fatal(err)
	}
	own("6")
	if args := desktopArguments(home); args != nil {
		t.Fatal("followed a link:", args)
	}
	own("5")
	if desktopArguments(home) == nil {
		t.Fatal("refused the account's own display")
	}
	t.Setenv("DISPLAY", ":5") // The requested display wins over a lower one.
	fakeDisplay(t, "4", testCookie)
	own("")
	t.Setenv("XAUTHORITY", filepath.Join(home, "missing"))
	if text := strings.Join(desktopArguments(home), " "); !strings.Contains(text, "--setenv DISPLAY :5") {
		t.Fatal("ignored DISPLAY:", text)
	}

	isolateDisplays(t)
	for n := range 20 {
		l, err := net.Listen("unix", filepath.Join(x11Sockets, "X"+strconv.Itoa(n)))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
	}
	start := time.Now()
	if desktopArguments(home) != nil || time.Since(start) > displaySearch+time.Second {
		t.Fatal("silent servers delayed the start:", time.Since(start))
	}
}
