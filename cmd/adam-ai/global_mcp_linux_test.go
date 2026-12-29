package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

func TestGlobalMCPDefaultPlan(t *testing.T) {
	root := mcpFixtureRoot(t)
	home := filepath.Join(root, "home")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", "")
	a := ecosystemSetup(func() (string, error) { t.Fatal("global preview consulted project cwd"); return "", nil }, home, "", "")
	f := setupFlow{agents: a}
	f.openCore(false)
	for _, k := range []string{"select", "select", "select"} {
		f.coreKey(k)
	}
	if f.screen != "plan" {
		t.Fatal(f.screen, f.lines)
	}
	report := strings.Join(f.lines, "\n")
	for _, want := range []string{"Engram", "CodeGraph", "Playwright", "Burp", "Interactsh", "register them enabled", "Other agents are denied"} {
		if !strings.Contains(report, want) {
			t.Fatalf("global plan missing %s:\n%s", want, report)
		}
	}
	if _, e := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(e) {
		t.Fatal("preview wrote user config")
	}
}

func TestGlobalMCPVerifiedCoreDoesNotRequireReinstall(t *testing.T) {
	var installs int
	f := setupFlow{agents: &agentSetup{userScope: true}, screen: "plan"}
	f.plan = setupPlan{verified: true}
	f.mcp = &mcpPanel{global: true, rows: []mcpRow{{selected: true}}, apply: func(context.Context) []string { installs++; return nil }}
	f.coreKey("select")
	if f.screen != "confirm" {
		t.Fatal("MCP-only plan cannot be confirmed:", f.screen)
	}
	f.coreKey("y")
	if f.screen != "mcp-busy" || f.mcp.work == nil {
		t.Fatal("no work scheduled")
	}
	f.mcp.work(t.Context())
	if installs != 1 {
		t.Fatal(installs)
	}
}

// Exercise only the new install scope. Pinned distributions were verified
// separately; here a pre-provisioned test store makes any download a failure.
func globalMCPFixture(t *testing.T, root, exe string) (string, string, *mcpPanel) {
	t.Helper()
	home := filepath.Join(root, "home")
	config := filepath.Join(home, ".config", "opencode")
	data := filepath.Join(home, ".local", "share")
	for _, d := range []string{home, config} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for i, name := range bundleNames {
		if i == burpMCP {
			continue
		}
		pkg := filepath.Join(data, "adam-ai", "mcp-tools", name)
		bin := filepath.Join(pkg, bundleExecutables[i])
		if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
			t.Fatal(err)
		}
		body := "#!/bin/sh\nexit 1\n"
		if i == 1 {
			body = "#!/bin/sh\ncase \"$1\" in init|sync) cat /work/label > /work/.codegraph/codegraph.db;; *) exit 1;; esac\n"
		}
		if err := os.WriteFile(bin, []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, ".adam-version"), []byte(mcpPackages[i][0].digest), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(config, "opencode.jsonc"), []byte("{ // retain user settings\n\"model\":\"demo/keep\",\"agents\":{},\"mcp\":{\"servers\":{\"foreign\":{\"type\":\"local\",\"disabled\":true,\"command\":[\"false\"]}}},\"policies\":[{\"action\":\"tool.use\",\"resource\":\"old:*\",\"effect\":\"deny\"}]}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return home, config, globalPanelForTest(t, home, exe)
}

func globalPanelForTest(t *testing.T, home, exe string) *mcpPanel {
	t.Helper()
	t.Setenv("ADAM_BURP_MCP_JAR", filepath.Join(home, "missing.jar"))
	p, err := inspectUserMCP(home, "", "", "", exe, func() (string, error) { return "", errors.New("no active project") }, func(context.Context, mcpArchive) (io.ReadCloser, error) {
		t.Fatal("unexpected download")
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUserMCPSettingsPreserveProfile(t *testing.T) {
	root := mcpFixtureRoot(t)
	exe := "/opt/fixture-adam"
	home, config, p := globalMCPFixture(t, root, exe)
	path := filepath.Join(config, "opencode.jsonc")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, append(before, ' '), 0600); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(p.apply(t.Context()), "\n"); !strings.Contains(out, "changed; reopen") {
		t.Fatal(out)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, append(before, ' ')) {
		t.Fatal("concurrent edit replaced")
	}
	p = globalPanelForTest(t, home, exe)
	out := p.apply(t.Context())
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"// retain user settings", `"model":"demo/keep"`, `"agents":{}`, `"foreign"`, `"old:*"`} {
		if !bytes.Contains(raw, []byte(s)) {
			t.Fatal("missing", s, string(raw), out)
		}
	}
	var doc struct {
		MCP                   struct{ Servers map[string]json.RawMessage }
		Policies, Permissions []map[string]string
	}
	if err := json.Unmarshal(bytes.Replace(raw, []byte("// retain user settings"), nil, 1), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.MCP.Servers) != 6 || len(doc.Policies) != 1 || len(doc.Permissions) != 5 {
		t.Fatal("unexpected registration/policy count", out)
	}
	for i, id := range mcpIDs {
		want := `{"codemode":false,"command":["` + exe + `","--user-mcp","` + id + `"],"disabled":false,"type":"local"}`
		if id == "codegraph" {
			want = strings.Replace(want, `,"type"`, `,"timeout":{"startup":120000},"type"`, 1)
		}
		if i == burpMCP {
			want = `{"codemode":false,"disabled":false,"oauth":false,"type":"remote","url":"http://127.0.0.1:9876/mcp"}`
		}
		var got bytes.Buffer
		if err := json.Compact(&got, doc.MCP.Servers[userID(i)]); err != nil || got.String() != want {
			t.Fatalf("registration %s: %s %v", id, &got, err)
		}
		if !maps.Equal(doc.Permissions[i], map[string]string{"action": userID(i) + "_*", "resource": "*", "effect": "deny"}) {
			t.Fatal(doc.Permissions[i])
		}
	}
	globalPanelForTest(t, home, exe).apply(t.Context())
	if b, _ := os.ReadFile(path); !bytes.Equal(b, raw) {
		t.Fatal("reapply changed settings")
	}
	if _, e := os.Stat(filepath.Join(home, ".local/share/adam-ai/projects")); !os.IsNotExist(e) {
		t.Fatal("global installation created project state")
	}
}

func TestUserMCPBindsActiveProject(t *testing.T) {
	root := mcpFixtureRoot(t)
	home, _, _ := globalMCPFixture(t, root, "/opt/fixture-adam")
	var stores, registration []string
	var folder string
	t.Cleanup(func() { runRegistration = (*exec.Cmd).Run })
	runRegistration = func(cmd *exec.Cmd) error {
		b, err := io.ReadAll(cmd.Stdin)
		registration, folder = cmd.Args, string(b)
		return errors.Join(err, errors.New("a failed registration does not stop the server"))
	}
	for _, n := range []string{"a", "b", "a"} {
		ws := filepath.Join(root, n)
		if err := os.MkdirAll(ws, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(ws, "label"), []byte(n), 0600); err != nil {
			t.Fatal(err)
		}
		for i := range 3 {
			seen := false
			err := startUserMCP(i, ws, home, "", "", func(path string, args, env []string) error {
				seen = true
				if path != "/usr/bin/bwrap" || len(env) != 0 || !slices.Contains(args, "--unshare-all") {
					t.Fatal(path, args, env)
				}
				switch i {
				case 0:
					store := args[slices.Index(args, "--bind")+1]
					stores = append(stores, store)
					if filepath.Base(store) != "memory" || !slices.Contains(args, "adam-"+filepath.Base(filepath.Dir(filepath.Dir(store)))) {
						t.Fatal(store, args)
					}
					if !slices.Contains(args, "--tools=mem_save,mem_search,mem_get_observation,mem_context,mem_session_summary,mem_update,mem_judge") {
						t.Fatal("incomplete memory tools:", args)
					}
					// The folder was registered in its own store before the server started.
					if !slices.Contains(registration, store) || !slices.Equal(registration[len(registration)-3:], []string{"/engram", "import", "/dev/stdin"}) ||
						!strings.Contains(folder, `"project":"adam-`+filepath.Base(filepath.Dir(filepath.Dir(store)))+`"`) {
						t.Fatal("folder not registered:", registration, folder)
					}
				case 1:
					if args[slices.Index(args, "--overlay-src")+1] != ws {
						t.Fatal(args)
					}
					index := args[slices.Index(args, "--bind")+1]
					b, e := os.ReadFile(filepath.Join(index, "codegraph.db"))
					if e != nil || string(b) != n || filepath.Dir(index) != filepath.Dir(stores[len(stores)-1]) {
						t.Fatal(index, string(b), e)
					}
				case 2:
					if slices.Contains(args, ws) || !slices.Contains(args, "--isolated") {
						t.Fatal(args)
					}
				}
				return nil
			})
			if err != nil || !seen {
				t.Fatal(n, mcpIDs[i], err)
			}
		}
	}
	if stores[0] == stores[1] || stores[0] != stores[2] {
		t.Fatal(stores)
	}
	if err := startUserMCP(0, home, home, "", "", func(string, []string, []string) error { t.Fatal("launched from unsafe root"); return nil }); err == nil {
		t.Fatal("HOME accepted as project")
	}
}

// Optional export for the real-host test. Fixtures contain no vendor tools,
// and the host check must never connect them or run model inference.
func TestExportUserMCPFixture(t *testing.T) {
	root := os.Getenv("ADAM_TEST_USER_MCP_ROOT")
	if root == "" {
		t.Skip("isolated host test only")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	testApprovedGlobalInstall(t, root, os.Getenv("ADAM_TEST_USER_MCP_EXE"))
}

func TestGlobalMCPUpgradePreservesCore(t *testing.T) {
	testApprovedGlobalInstall(t, mcpFixtureRoot(t), "/opt/fixture-adam")
}

func testApprovedGlobalInstall(t *testing.T, root, exe string) {
	home, cfg, p := globalMCPFixture(t, root, exe)
	a := ecosystemSetup(func() (string, error) { t.Fatal("unexpected project setup"); return "", nil }, home, "", "")
	if _, e := a.selectUser(); e != nil {
		t.Fatal(e)
	}
	a.detected = []string{"test/keep", "test/phase"}
	preferences := routing.Preferences{Common: a.detected[0], Overrides: map[string]string{"Enumeration": a.detected[1]}}
	plan, e := a.review(preferences, false)
	if e != nil || !plan.actionable() {
		t.Fatal(plan.conflict, e)
	}
	if e := plan.apply(); e != nil {
		t.Fatal(e)
	}
	readDefs := func() map[string]string {
		defs := map[string]string{}
		for _, sub := range []string{"agents", "skills", "commands"} {
			e := filepath.Walk(filepath.Join(cfg, sub), func(path string, st os.FileInfo, e error) error {
				if e != nil {
					return e
				}
				if st.Mode().IsRegular() {
					b, e := os.ReadFile(path)
					if e != nil {
						return e
					}
					defs[path] = string(b)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
		}
		return defs
	}
	before := readDefs()
	a.openUserMCP = func() (*mcpPanel, error) { return p, nil }
	f := setupFlow{agents: a}
	f.openCore(false)
	for _, k := range []string{"select", "select", "select", "select", "y"} {
		f.coreKey(k)
	}
	if f.screen != "mcp-busy" || p.work == nil {
		t.Fatal(f.screen, f.lines)
	}
	out := strings.Join(p.work(t.Context()), "\n")
	if !strings.Contains(out, "New registrations are enabled") {
		t.Fatal(out)
	}
	got, e := a.read()
	if e != nil || got.Common != preferences.Common || !maps.Equal(got.Overrides, preferences.Overrides) || !maps.Equal(before, readDefs()) {
		t.Fatal("existing Core changed", got, e)
	}
}
