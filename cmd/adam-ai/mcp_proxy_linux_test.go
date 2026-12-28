package main

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBrowserProxyChoice(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, browserProxyFile)
	want := func(address string, chosen bool) {
		t.Helper()
		if a, c, err := readBrowserProxy(dir); err != nil || a != address || c != chosen {
			t.Fatalf("got %q, %v, %v; want %q, %v", a, c, err, address, chosen)
		}
	}
	save := func(through bool) {
		t.Helper()
		if err := saveBrowserProxy(dir, through); err != nil {
			t.Fatal(err)
		}
	}
	want("", false)
	save(true)
	want("127.0.0.1:8080", true)
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0600 {
		t.Fatal(st, err)
	}
	save(false)
	want("", true)
	// Another port written by the operator survives a later installation.
	if err := os.WriteFile(path, []byte("127.0.0.1:8081\n"), 0600); err != nil {
		t.Fatal(err)
	}
	save(true)
	want("127.0.0.1:8081", true)
	for _, bad := range []string{"", "yes", "8080", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:99999", "192.168.1.5:8080", "burp.example:8080",
		"http://127.0.0.1:8080", "127.0.0.1:8080 --config /x", "[::1]:8080"} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if a, _, err := readBrowserProxy(dir); err == nil {
			t.Errorf("accepted %q as %q", bad, a)
		}
	}
	save(true) // An approved installation repairs it.
	want("127.0.0.1:8080", true)
	// A link is neither read nor written through.
	other := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(other, []byte("direct\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, path); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readBrowserProxy(dir); err == nil {
		t.Error("followed a link")
	}
	save(true)
	want("127.0.0.1:8080", true)
	if b, _ := os.ReadFile(other); string(b) != "direct\n" {
		t.Error("wrote through a link")
	}
}

func TestProxyListens(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	if !proxyListens(address) {
		t.Error("missed a listener")
	}
	l.Close()
	if proxyListens(address) {
		t.Error("reported a closed port")
	}
}

// The registered browser follows the choice, and never starts without Burp
// when the choice cannot be read.
func TestUserPlaywrightFollowsTheBrowserRoute(t *testing.T) {
	isolateDisplays(t)
	root := mcpFixtureRoot(t)
	home, _, _ := globalMCPFixture(t, root, "/opt/fixture-adam")
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".local/share/adam-ai/mcp-tools", browserProxyFile)
	for _, tt := range []struct {
		name, choice, proxy string
		fails               bool
	}{
		{name: "never chosen"}, {name: "direct", choice: "direct\n"},
		{name: "Burp", choice: "127.0.0.1:8080\n", proxy: "http://127.0.0.1:8080"},
		{name: "another port", choice: "127.0.0.1:8081", proxy: "http://127.0.0.1:8081"},
		{name: "damaged", choice: "10.0.0.1:8080", fails: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.choice != "" {
				if err := os.WriteFile(path, []byte(tt.choice), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var command []string
			err := startUserMCP(playwrightMCP, project, home, "", "", func(_ string, args, _ []string) error { command = args; return nil })
			if tt.fails {
				if err == nil || command != nil || !strings.Contains(err.Error(), browserProxyFile) {
					t.Fatal("started with a damaged choice:", err, command)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			i := slices.Index(command, "--proxy-server")
			if (i >= 0) != (tt.proxy != "") || slices.Contains(command, "--ignore-https-errors") != (tt.proxy != "") {
				t.Fatal("unexpected route:", command)
			}
			if i >= 0 && command[i+1] != tt.proxy {
				t.Fatal("unexpected proxy:", command[i+1])
			}
		})
	}
}

func TestGuidedInstallRoutesTheBrowserThroughBurp(t *testing.T) {
	const option = "Send Playwright through Burp"
	x := newWizardFixture(t, 0)
	path := filepath.Join(x.home, ".local/share/adam-ai/mcp-tools", browserProxyFile)
	route := func(want string) {
		t.Helper()
		if b, err := os.ReadFile(path); err != nil || string(b) != want {
			t.Fatalf("route %q, %v; want %q", b, err, want)
		}
	}
	review := func(want string) {
		t.Helper()
		if !slices.ContainsFunc(x.m.setup.lines, func(line string) bool { return strings.Contains(line, want) }) {
			t.Fatalf("missing %q in %q", want, x.m.setup.lines)
		}
	}
	again := func() {
		t.Helper()
		x.want("Done!")
		x.choose("Main menu")
		x.choose("Start installation")
	}
	x.enter()
	x.want("[x] " + option)
	x.choose("Continue")
	review("goes through Burp at 127.0.0.1:8080")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("written before approval", err)
	}
	x.approve()
	route("127.0.0.1:8080\n")
	// The servers are already registered: only the choice changes.
	again()
	x.choose(option)
	x.choose("Continue")
	review("connects directly")
	x.approve()
	route("direct\n")
	again()
	x.want("[ ] " + option)
	x.choose(option)
	x.choose("Continue")
	x.approve()
	route("127.0.0.1:8080\n")
	// Without Burp there is nothing to go through.
	again()
	x.choose("Burp Suite MCP")
	x.choose("Continue")
	review("connects directly")
	x.approve()
	route("direct\n")
	// Without Playwright the saved choice stays, and the review says so.
	again()
	x.choose(option)
	x.choose("Playwright — ")
	x.choose("Continue")
	review("stays as it was")
	x.approve()
	route("direct\n")
	// The same with no server at all.
	again()
	x.choose(option)
	for _, name := range integrationNames {
		x.choose("[x] " + name + " — ")
	}
	x.choose("Continue")
	review("MCP servers: none")
	review("stays as it was")
	x.approve()
	x.want("Done!")
	route("direct\n")
}

// Folders that the group can write hide the earlier choice until they are
// fixed. It must come back then, not be replaced by the default.
func TestGuidedInstallKeepsTheRouteAfterFixingPermissions(t *testing.T) {
	if !soleGroupMember(t) {
		t.Skip("this account shares its group")
	}
	x := newWizardFixture(t, 0)
	share := filepath.Join(x.home, ".local/share")
	path := filepath.Join(share, "adam-ai/mcp-tools", browserProxyFile)
	if err := os.WriteFile(path, []byte("direct\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(share, 0775); err != nil {
		t.Fatal(err)
	}
	x.enter()
	x.want("[x] Send Playwright through Burp")
	x.choose("Continue")
	x.choose("Fix")
	if !slices.ContainsFunc(x.m.setup.lines, func(line string) bool { return strings.Contains(line, "connects directly") }) {
		t.Fatalf("the earlier choice was lost: %q", x.m.setup.lines)
	}
	x.approve()
	x.want("Done!")
	if b, err := os.ReadFile(path); err != nil || string(b) != "direct\n" {
		t.Fatalf("route %q, %v", b, err)
	}
}
