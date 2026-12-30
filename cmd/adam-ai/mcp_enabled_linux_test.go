package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
)

func mergeUserMCP(t *testing.T, body string, ids ...int) (userSettings, map[string]any, []byte) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	snap, err := readUserSettings(d)
	if err != nil {
		t.Fatal(err)
	}
	_, b, err := snap.merge(ids, "/opt/new-adam")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := filemerge.UnmarshalJSONObject(b)
	if err != nil {
		t.Fatal(err)
	}
	return snap, doc, b
}

const priorEngram = `"adam_user_engram":{"type":"local","command":["/opt/adam","--user-mcp","engram"],"disabled":true,"codemode":false}`
const priorEngramPolicy = `{"action":"tool.use","resource":"adam_user_engram_*:*","effect":"deny"}`

// The registration written by v0.1.3 to v0.1.6-preview.1 is enabled and its
// hard denial replaced. The operator's own server and policy stay.
func TestPriorUserMCPRegistrationIsEnabled(t *testing.T) {
	snap, doc, _ := mergeUserMCP(t, `{"model":"demo/keep","mcp":{"servers":{"mine":{"type":"local","command":["false"]},`+priorEngram+`}},
"policies":[{"action":"tool.use","resource":"old:*","effect":"deny"},`+priorEngramPolicy+`],"permissions":[{"action":"shell","resource":"*","effect":"ask"}]}`, 0)
	if !snap.migrates(0) {
		t.Fatal("prior registration not recognized")
	}
	servers := doc["mcp"].(map[string]any)["servers"].(map[string]any)
	engram := servers["adam_user_engram"].(map[string]any)
	if engram["disabled"] != false || fmt.Sprint(engram["command"]) != "[/opt/new-adam --user-mcp engram]" || servers["mine"] == nil {
		t.Fatal(servers)
	}
	if got := fmt.Sprint(doc["policies"]); got != "[map[action:tool.use effect:deny resource:old:*]]" {
		t.Fatal(got)
	}
	if got := fmt.Sprint(doc["permissions"]); got != "[map[action:shell effect:ask resource:*] map[action:adam_user_engram_* effect:deny resource:*]]" {
		t.Fatal(got)
	}
}

func TestEditedUserMCPRegistrationIsPreserved(t *testing.T) {
	for name, body := range map[string]string{
		"disabled by the operator after the update": `{"mcp":{"servers":{` + priorEngram + `}},"permissions":[{"action":"adam_user_engram_*","resource":"*","effect":"deny"}]}`,
		"extra field":   `{"mcp":{"servers":{` + strings.Replace(priorEngram, `"codemode":false`, `"codemode":false,"timeout":{"startup":9}`, 1) + `}},"policies":[` + priorEngramPolicy + `]}`,
		"other command": `{"mcp":{"servers":{` + strings.Replace(priorEngram, "--user-mcp", "--mine", 1) + `}},"policies":[` + priorEngramPolicy + `]}`,
	} {
		t.Run(name, func(t *testing.T) {
			snap, _, b := mergeUserMCP(t, body, 0)
			if snap.migrates(0) || b != nil {
				t.Fatalf("changed an edited registration: %s", b)
			}
		})
	}
}

// Interactsh has network access, so nothing private may be mounted, and an
// operator token travels only in the environment.
func TestInteractshSandbox(t *testing.T) {
	home, _, _ := globalMCPFixture(t, mcpFixtureRoot(t), "/opt/fixture-adam")
	t.Setenv("INTERACTSH_TOKEN", "fixture-token")
	t.Setenv("INTERACTSH_SERVER", "")
	t.Setenv("UNRELATED_SECRET", "x")
	launched := false
	// HOME is not a valid project; this server does not need one.
	err := startUserMCP(interactshMCP, home, home, "", "", func(path string, args, env []string) error {
		launched = true
		joined := strings.Join(args, " ")
		for i, a := range args {
			if (a == "--bind" || a == "--ro-bind") && strings.HasPrefix(args[i+1], home) && args[i+2] != "/tool" {
				t.Errorf("mounts %s", args[i+1])
			}
		}
		if path != "/usr/bin/bwrap" || !slices.Contains(args, "--unshare-all") || slices.Contains(args, "--bind") || strings.Contains(joined, "fixture-token") {
			t.Error(args)
		}
		if !slices.Equal(env, []string{"INTERACTSH_TOKEN=fixture-token"}) {
			t.Error(env)
		}
		return nil
	})
	if err != nil || !launched {
		t.Fatal(err)
	}
}

func TestBurpIsNeverLaunchedAsAProcess(t *testing.T) {
	var out bytes.Buffer
	if code := runUserMCP("burp", &out); code != 2 {
		t.Fatal(code, out.String())
	}
}

func TestPinnedPythonArchives(t *testing.T) {
	var tgz, whl bytes.Buffer
	g := gzip.NewWriter(&tgz)
	w := tar.NewWriter(g)
	for _, h := range []tar.Header{{Name: "python/bin/python3.12", Mode: 0755, Size: 1, Typeflag: tar.TypeReg},
		{Name: "python/bin/python3", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink}} {
		if err := w.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			_, _ = w.Write([]byte("x"))
		}
	}
	_ = w.Close()
	_ = g.Close()
	z := zip.NewWriter(&whl)
	f, _ := z.Create("pkg/__init__.py")
	_, _ = f.Write([]byte("y"))
	_ = z.Close()
	fetch := func(b []byte) fetchArchive {
		return func(context.Context, mcpArchive) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b)), nil }
	}
	root := t.TempDir()
	py := mcpArchive{"https://x/p.tar.gz", fmt.Sprintf("%x", sha256.Sum256(tgz.Bytes())), "python/", "", "", true}
	if err := unpackMCP(t.Context(), root, py, fetch(tgz.Bytes())); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(root, "bin/python3")); !os.IsNotExist(err) {
		t.Fatal("created a link from the archive")
	}
	if err := unpackMCP(t.Context(), root, mcpArchive{"https://x/p.whl", fmt.Sprintf("%x", sha256.Sum256(whl.Bytes())), "", "", interactshSite, false}, fetch(whl.Bytes())); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(root, interactshSite, "pkg/__init__.py")); err != nil || string(b) != "y" {
		t.Fatal(string(b), err)
	}
	py.skipLinks = false
	if err := unpackMCP(t.Context(), t.TempDir(), py, fetch(tgz.Bytes())); err == nil {
		t.Fatal("unexpected link accepted")
	}
}

// Nothing is enabled unless the guard is in place, and a foreign file with
// that name is never replaced.
func TestServersNeedTheGuardPlugin(t *testing.T) {
	home, config, p := globalMCPFixture(t, mcpFixtureRoot(t), "/opt/fixture-adam")
	guard := filepath.Join(config, "plugins", mcpGuardFile)
	if err := os.Mkdir(filepath.Dir(guard), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(guard, []byte("// mine"), 0600); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(config, "opencode.jsonc")
	before, _ := os.ReadFile(settings)
	if out := strings.Join(p.apply(t.Context()), "\n"); !strings.Contains(out, "Not registered: plugins/") {
		t.Fatal(out)
	}
	after, _ := os.ReadFile(settings)
	if b, _ := os.ReadFile(guard); string(b) != "// mine" || !bytes.Equal(before, after) {
		t.Fatal("changed a foreign plugin or enabled servers without the guard")
	}
	if err := os.Remove(guard); err != nil {
		t.Fatal(err)
	}
	// The plugins of earlier releases are upgraded: their exact bytes only.
	for _, version := range []string{"7", "9", "10", "11", ""} { // The last run finds its own file.
		if version != "" {
			released, err := os.ReadFile("testdata/adam-mcp-guard-v0.1.6-preview." + version + ".ts")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(guard, released, 0600); err != nil {
				t.Fatal(err)
			}
		}
		out := strings.Join(globalPanelForTest(t, home, "/opt/fixture-adam").apply(t.Context()), "\n")
		if strings.Contains(out, "Not registered") {
			t.Fatal(out)
		}
	}
	if b, err := os.ReadFile(guard); err != nil || string(b) != mcpGuard {
		t.Fatal(err)
	}
}
