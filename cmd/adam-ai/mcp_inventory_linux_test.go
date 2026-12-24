package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPInventoryAliasesStayPassive(t *testing.T) {
	const body = `{"model":"KEEP_MODEL","mcp":{"burp-legacy":{"type":"remote","url":"SECRET_URL","enabled":false},"evil\u001b[31m":{"type":"remote","url":"SECRET"},"servers":{"burp-local":{"type":"remote","url":"SECRET_URL","disabled":true},"interactsh":{"type":"local","command":["SECRET_COMMAND"]}}}}`
	base := mcpFixtureRoot(t)
	home, ws := filepath.Join(base, "home"), filepath.Join(base, "work")
	config := filepath.Join(home, ".config", "opencode")
	for _, path := range []string{config, ws} {
		if e := os.MkdirAll(path, 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(path, "opencode.jsonc"), []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("XDG_DATA_HOME", "")
	global := globalPanelForTest(t, home, "/usr/bin/adam-test")
	local, e := inspectMCP(ws, home, "")
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []*mcpPanel{global, local} {
		f := setupFlow{mcp: p}
		f.mcpList()
		view := strings.Join(f.lines, "\n")
		if !strings.Contains(view, "burp-legacy: Registered / Disabled") || !strings.Contains(view, "burp-local: Registered / Disabled") || !strings.Contains(view, "interactsh: Registered; connection not checked") || strings.Contains(view, "SECRET") || strings.Contains(view, "KEEP_MODEL") || strings.Contains(view, "\x1b") || strings.Contains(view, ": Connected") {
			t.Fatal(view)
		}
	}
	for _, path := range []string{config, ws} {
		if b, e := os.ReadFile(filepath.Join(path, "opencode.jsonc")); e != nil || string(b) != body {
			t.Fatal("settings changed")
		}
	}
}

func TestMCPInventoryHostAliasStates(t *testing.T) {
	base := mcpFixtureRoot(t)
	home := filepath.Join(base, "home")
	ws := filepath.Join(home, "clone")
	service := filepath.Join(home, ".local/state/opencode")
	for _, dir := range []string{ws, service} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_DATA_HOME", "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/info":
			fmt.Fprintf(w, `{"version":"2.4.3","pid":%d}`, os.Getpid())
		case r.Method == "GET" && r.URL.Path == "/api/mcp" && r.URL.Query().Get("location[directory]") == ws:
			fmt.Fprintf(w, `{"location":{"directory":%q},"data":[{"name":"burp-local","status":{"status":"disabled"}},{"name":"other","status":{"status":"connected"}},{"name":"masked\nid","status":{"status":"connected"}}]}`, ws)
		default:
			t.Errorf("unexpected host request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	reg, err := json.Marshal(map[string]any{"pid": os.Getpid(), "url": srv.URL, "version": "2.4.3"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(service, "service.json"), reg, 0600); err != nil {
		t.Fatal(err)
	}
	view := strings.Join(checkMCPStatus(t.Context(), home, "", ws, projectMCPs, userID), "\n")
	if !strings.Contains(view, "burp-local: Configured / Disabled") || !strings.Contains(view, "other: Connected") || strings.Contains(view, "masked") {
		t.Fatal(view)
	}
}
