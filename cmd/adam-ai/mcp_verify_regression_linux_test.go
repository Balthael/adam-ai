package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

// S7: rejected settings are never rewritten, followed or adopted.
func TestMCPRejectedSettingsStayByteIdentical(t *testing.T) {
	cases := map[string]func(dir string){
		"duplicate key": func(d string) { os.WriteFile(filepath.Join(d, "opencode.json"), []byte(`{"a":1,"a":2}`), 0600) },
		"malformed":     func(d string) { os.WriteFile(filepath.Join(d, "opencode.json"), []byte(`{"a":`), 0600) },
		"symlink": func(d string) {
			os.WriteFile(filepath.Join(d, "..", "outside.json"), []byte(`{}`), 0600)
			os.Symlink(filepath.Join(d, "..", "outside.json"), filepath.Join(d, "opencode.json"))
		},
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "p")
			os.Mkdir(dir, 0700)
			setup(dir)
			root, _ := os.Open(dir)
			defer root.Close()
			if _, err := existingMCP(root); err == nil {
				t.Fatal("ambiguous or unsafe settings accepted")
			}
		})
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(`{"model":"x/y"}`), 0600)
	os.Mkdir(filepath.Join(dir, ".opencode"), 0700)
	os.Chmod(filepath.Join(dir, ".opencode"), 0775)
	root, _ := os.Open(dir)
	defer root.Close()
	if _, err := projectMCPFile(root, []byte(`{}`)); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatal("group-writable .opencode accepted:", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "opencode.json")); string(b) != `{"model":"x/y"}` {
		t.Fatal("foreign settings changed")
	}
	if _, err := os.Lstat(filepath.Join(dir, ".opencode", "opencode.json")); !os.IsNotExist(err) {
		t.Fatal("settings written into unsafe directory")
	}
}

// S4: inspection never follows links or trusts unexpected files.
func TestMCPBurpInventoryRejectsUnexpectedArtifacts(t *testing.T) {
	home := t.TempDir()
	jar := filepath.Join(home, ".BurpSuite/bapps/9952290f04ed4f628e624d0aa9dccebc/burp-mcp-all.jar")
	t.Setenv("ADAM_BURP_MCP_JAR", "")
	os.MkdirAll(filepath.Dir(jar), 0700)
	os.WriteFile(jar, []byte("not a zip"), 0600)
	if s := burpInventory(home); !strings.HasPrefix(s, "Pending verification") {
		t.Fatal("non-JAR:", s)
	}
	os.Remove(jar)
	f, _ := os.Create(filepath.Join(home, "real.jar"))
	z := zip.NewWriter(f)
	z.Create("net/portswigger/mcp/ExtensionBase.class")
	z.Close()
	f.Close()
	os.Symlink(filepath.Join(home, "real.jar"), jar)
	if s := burpInventory(home); !strings.HasPrefix(s, "Pending verification") {
		t.Fatal("symlink followed:", s)
	}
	for _, v := range []string{"relative.jar", home} {
		t.Setenv("ADAM_BURP_MCP_JAR", v)
		if s := burpInventory(home); !strings.HasPrefix(s, "Pending verification") {
			t.Fatal(v, s)
		}
	}
}

// S6: only host-reported states become Connected/Disabled/failed labels.
func TestMCPHostStatusLabels(t *testing.T) {
	base := mcpFixtureRoot(t)
	home, dir := filepath.Join(base, "home"), filepath.Join(base, "source")
	for _, d := range []string{home, dir} {
		if err := os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_DATA_HOME", "")
	r, err := projectpaths.Open(dir, home, "", "")
	if err != nil {
		t.Fatal(err)
	}
	key := r.Key()
	r.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/api/info":
			fmt.Fprintf(w, `{"version":"2.4.3","pid":%d}`, os.Getpid())
		case "/api/mcp":
			fmt.Fprintf(w, `{"location":{"directory":%q},"data":[{"name":%q,"status":{"status":"connected"}},{"name":%q,"status":{"status":"disabled"}},{"name":%q,"status":{"status":"failed"}}]}`,
				q.URL.Query().Get("location[directory]"), serverID(0, key), serverID(1, key), serverID(2, key))
		default:
			http.NotFound(w, q)
		}
	}))
	defer srv.Close()
	reg := filepath.Join(home, ".local/state/opencode")
	os.MkdirAll(reg, 0700)
	b, _ := json.Marshal(map[string]any{"version": "2.4.3", "pid": os.Getpid(), "url": srv.URL})
	os.WriteFile(filepath.Join(reg, "service.json"), b, 0600)
	p, err := inspectMCP(dir, home, "")
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(p.check(t.Context()), "\n")
	for _, want := range []string{"Engram: Connected", "CodeGraph: Configured / Disabled", "Playwright: Configured / Connection failed", "No tool was called"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}
