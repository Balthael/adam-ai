package main

import (
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testCookie = "0123456789abcdef"

// fakeDisplay answers the X11 connection setup and accepts only one cookie.
func fakeDisplay(t *testing.T, number, cookie string) {
	t.Helper()
	socket := "/tmp/.X11-unix/X" + number
	if err := os.MkdirAll(filepath.Dir(socket), 01777); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Skip("cannot create a test display:", err)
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
				if string(rest[round(name):round(name)+int(size)]) == cookie {
					answer = 1
				}
				_, _ = c.Write([]byte{answer})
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
		visible := browserCommand("/pkg", desktopArguments(home))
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
	home := t.TempDir()
	headless := func(why string) {
		t.Helper()
		if cmd := browserCommand("/pkg", desktopArguments(home)); !slices.Contains(cmd, "--headless") || strings.Contains(strings.Join(cmd, " "), "X11-unix") {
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
	stale := "/tmp/.X11-unix/X64976"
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
	if slices.Contains(browserCommand("/pkg", desktopArguments(home)), "--headless") {
		t.Error("no window on a display that accepts the connection")
	}
}
