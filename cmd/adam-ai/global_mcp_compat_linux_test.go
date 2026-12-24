package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
)

func TestUserMCPMergeKeepsLegacyAndJSONCSettings(t *testing.T) {
	tests := []struct {
		name, file, body, comment string
		keep                      func(t *testing.T, doc, mcp map[string]any)
	}{
		{"v1 mcp map and permission", "opencode.json",
			`{"model":"demo/keep","permission":{"bash":"ask"},"mcp":{"legacy":{"type":"local","command":["false"],"enabled":false}}}`, "",
			func(t *testing.T, doc, mcp map[string]any) {
				p, ok := doc["permission"].(map[string]any)
				if !ok || p["bash"] != "ask" {
					t.Fatal("v1 permission changed:", doc["permission"])
				}
				if _, ok := mcp["legacy"]; !ok {
					t.Fatal("legacy mcp entry lost")
				}
			}},
		{"jsonc trailing commas", "opencode.jsonc",
			"{\n  // trailing comma\n  \"model\": \"demo/keep\",\n  \"mcp\": {\"servers\": {\"foreign\": {\"type\": \"local\", \"command\": [\"false\"], \"disabled\": true,},},},\n}\n",
			"// trailing comma",
			func(t *testing.T, doc, mcp map[string]any) {
				if _, ok := mcp["servers"].(map[string]any)["foreign"]; !ok {
					t.Fatal("foreign registration lost")
				}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.body), 0600); err != nil {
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
			_, b, err := snap.merge([]int{0, 1, 2, 3, 4}, "/opt/fixture-adam")
			if err != nil || b == nil {
				t.Fatal("merge:", err)
			}
			if tt.comment != "" && !strings.Contains(string(b), tt.comment) {
				t.Fatal("comment lost")
			}
			doc, err := filemerge.UnmarshalJSONObject(b)
			if err != nil {
				t.Fatal(err)
			}
			if doc["model"] != "demo/keep" {
				t.Fatal("model changed:", doc["model"])
			}
			mcp := doc["mcp"].(map[string]any)
			servers := mcp["servers"].(map[string]any)
			for i := range mcpIDs {
				e, ok := servers[userID(i)].(map[string]any)
				if !ok || e["disabled"] != false {
					t.Fatal("missing enabled registration", userID(i))
				}
			}
			tt.keep(t, doc, mcp)
		})
	}
}
