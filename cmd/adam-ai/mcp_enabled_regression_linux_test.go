package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
)

// S3: the last matching rule wins, so an old deny before a broad allow hides nothing.
func TestUserMCPDenyFollowsBroadAllow(t *testing.T) {
	_, doc, _ := mergeUserMCP(t, `{"permissions":[{"action":"adam_user_engram_*","resource":"*","effect":"deny"},{"action":"*","resource":"*","effect":"allow"}]}`, 0)
	rules := doc["permissions"].([]any)
	if last := rules[len(rules)-1].(map[string]any); last["action"] != "adam_user_engram_*" || last["effect"] != "deny" {
		t.Fatalf("enabled without an effective denial: %v", rules)
	}
}

// S1: an unedited registration in opencode.json is enabled even if opencode.jsonc exists.
func TestPriorRegistrationBesideJSONCIsEnabled(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"opencode.json":  `{"mcp":{"servers":{` + priorEngram + `}},"policies":[` + priorEngramPolicy + `]}`,
		"opencode.jsonc": "{}",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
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
	if err := snap.publish(d, []int{0}, "/opt/new-adam"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := filemerge.UnmarshalJSONObject(b)
	if err != nil {
		t.Fatal(err)
	}
	policies, _ := doc["policies"].([]any)
	entry := doc["mcp"].(map[string]any)["servers"].(map[string]any)["adam_user_engram"].(map[string]any)
	if entry["disabled"] != false || containsRule(policies, priorPolicy("adam_user_engram")) {
		t.Fatalf("unedited registration left disabled: %s", b)
	}
}
