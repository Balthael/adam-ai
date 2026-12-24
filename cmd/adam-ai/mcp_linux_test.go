package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMCPPreservesBothSettingsLayers(t *testing.T) {
	dir := t.TempDir()
	root, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	foreign := []byte("{ // personal\n \"model\": \"fixture/model\", \"mcp\": {},\n}\n")
	if err := os.WriteFile(filepath.Join(dir, "opencode.jsonc"), foreign, 0600); err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"mcp":{"servers":{}}}`)
	for range 2 {
		where, err := projectMCPFile(root, want)
		if err != nil || where != ".opencode/opencode.json" {
			t.Fatal(where, err)
		}
	}
	if _, err := projectMCPFile(root, []byte(`{"other":1}`)); err == nil {
		t.Fatal("occupied layers overwritten")
	}
	for path, w := range map[string]string{"opencode.jsonc": string(foreign), ".opencode/opencode.json": string(want)} {
		b, e := os.ReadFile(filepath.Join(dir, path))
		if e != nil || string(b) != w {
			t.Fatal(path, e)
		}
	}
}

func TestMCPBurpInventoryIsPassive(t *testing.T) {
	p := filepath.Join(t.TempDir(), "fixture.jar")
	t.Setenv("ADAM_BURP_MCP_JAR", p)
	if !strings.HasPrefix(burpInventory("/missing"), "Not installed") {
		t.Fatal("missing extension reported as installed")
	}
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	_, err = w.Create("net/portswigger/mcp/ExtensionBase.class")
	if err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if !strings.HasPrefix(burpInventory("/missing"), "Installed:") {
		t.Fatal("identified artifact not detected")
	}
}

func TestMCPChooserDoesNotInstallOnSelection(t *testing.T) {
	var applied bool
	p := &mcpPanel{rows: make([]mcpRow, 5), apply: func(context.Context) []string { applied = true; return nil }}
	for i := range p.rows {
		p.rows[i].selected = true
	}
	f := setupFlow{agents: &agentSetup{openMCP: func() (*mcpPanel, error) { return p, nil }}, screen: "core-host"}
	for _, key := range []string{"t", "down", " ", "select", "n"} {
		f.coreKey(key)
	}
	if f.screen != "mcp-list" || p.rows[1].selected || !p.rows[0].selected || applied || p.work != nil {
		t.Fatal("selection or cancellation changed installation state")
	}
}

// Opt-in: run in a disposable namespace with six pinned vendor archives
// and the real OpenCode ELF. This is not a mocked MCP server.
func TestMCPRealProject(t *testing.T) {
	cache := os.Getenv("ADAM_MCP_ARCHIVES")
	if cache == "" {
		t.Skip("requires pinned vendor archives in an isolated fixture")
	}
	base := mcpFixtureRoot(t)
	home, ws := filepath.Join(base, "home"), filepath.Join(base, "source")
	for _, d := range []string{home, ws} {
		if err := os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(ws, "example.js"), []byte("export function fixtureGreeting() { return 'hello' }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("ADAM_BURP_MCP_JAR", filepath.Join(home, "absent.jar"))
	files := map[string]string{}
	flat := []string{"engram.tgz", "codegraph.tgz", "node.tgz", "pw-mcp.tgz", "pw.tgz", "pw-core.tgz", "firefox.zip"}
	for _, pkg := range mcpPackages {
		for _, a := range pkg {
			if len(flat) == 0 {
				break // Interactsh is a user registration, not a project one.
			}
			files[a.digest] = flat[0]
			flat = flat[1:]
		}
	}
	fetch := func(_ context.Context, a mcpArchive) (io.ReadCloser, error) {
		return os.Open(filepath.Join(cache, files[a.digest]))
	}
	p, err := inspectMCPWith(ws, home, "", fetch)
	if err != nil {
		t.Fatal(err)
	}
	res := p.apply(t.Context())
	t.Log(res)
	content, err := os.ReadFile(filepath.Join(ws, "opencode.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		MCP         struct{ Servers map[string]localMCP }
		Permissions []map[string]string
	}
	if err := json.Unmarshal(content, &cfg); err != nil || len(cfg.MCP.Servers) != 3 || len(cfg.Permissions) != 3 {
		t.Fatalf("expected three configured and denied entries: %v %v", res, err)
	}
	for k, e := range cfg.MCP.Servers {
		if e.Disabled || e.CodeMode {
			t.Fatalf("not enabled: %s", k)
		}
	}
	second := filepath.Join(base, "second")
	if err := os.Mkdir(second, 0700); err != nil {
		t.Fatal(err)
	}
	q, err := inspectMCPWith(second, home, "", func(ctx context.Context, a mcpArchive) (io.ReadCloser, error) {
		if a == mcpPackages[1][0] {
			return nil, os.ErrNotExist
		}
		return fetch(ctx, a)
	})
	if err != nil {
		t.Fatal(err)
	}
	q.rows[2].selected = false
	secondReport := strings.Join(q.apply(t.Context()), "\n")
	if !strings.Contains(secondReport, "Engram: installed") || !strings.Contains(secondReport, "CodeGraph: not configured") {
		t.Fatal(secondReport)
	}
	cmd := exec.CommandContext(t.Context(), "/usr/bin/python3", "-IB", os.Getenv("ADAM_MCP_CHECK"), ws, os.Getenv("ADAM_MCP_HOST"), second)
	cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin", "LANG=C.UTF-8", "TMPDIR=" + base}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("real integration: %v\n%s", err, out)
	}
	t.Log(string(out))
}

func TestMCPProjectSelection(t *testing.T) {
	base := mcpFixtureRoot(t)
	home, dir := filepath.Join(base, "home"), filepath.Join(base, "source")
	for _, p := range []string{home, dir} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	m, err := inspectMCP(dir, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.rows) != 5 || !m.rows[4].selected || !strings.Contains(m.rows[4].state, "once per user") {
		t.Fatalf("inventory: %+v", m.rows)
	}
	for _, r := range m.rows {
		if !r.selected {
			t.Fatal("initial inventory not selected")
		}
	}
	for i := range m.rows {
		m.rows[i].selected = i >= 3
	}
	report := m.apply(context.Background())
	if len(report) == 0 {
		t.Fatal("no result")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("passive inventory wrote to project: %v %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(home, ".local")); !os.IsNotExist(err) {
		t.Fatalf("passive inventory wrote to HOME: %v", err)
	}
}

func mcpFixtureRoot(t *testing.T) string {
	t.Helper()
	base, err := os.MkdirTemp(os.TempDir(), "adam-project-mcp-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(base) })
	return base
}

func TestMCPNativeEntriesAreEnabledAndIsolated(t *testing.T) {
	for i := range 3 {
		e := nativeMCP(i, "/source", "/private", "project-key")
		args := e.Command
		if e.Disabled || e.Type != "local" || len(args) < 2 || args[0] != "/usr/bin/bwrap" || !slices.Contains(args, "--unshare-all") || !slices.Contains(args, "--clearenv") {
			t.Fatalf("unsafe entry %d: %+v", i, e)
		}
		if (i == 1) != slices.Contains(args, "/source") {
			t.Fatalf("unexpected source mount %d: %v", i, args)
		}
		if i == 2 && (slices.Contains(args, "--no-sandbox") || !slices.Contains(args, "--isolated")) {
			t.Fatal(args)
		}
	}
}
