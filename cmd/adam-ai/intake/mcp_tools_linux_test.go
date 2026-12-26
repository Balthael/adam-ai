package intake

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The exact MCP rules of both production definitions, last in the list.
const mcpAskRules = `,{"action":"adam_user_engram_*","resource":"*","effect":"ask"},{"action":"adam_user_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_user_playwright_*","resource":"*","effect":"ask"},{"action":"adam_user_burp_*","resource":"*","effect":"ask"},{"action":"adam_user_interactsh_*","resource":"*","effect":"ask"},{"action":"adam_engram_*","resource":"*","effect":"ask"},{"action":"adam_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_playwright_*","resource":"*","effect":"ask"},{"action":"adam_*_browser_run_code_unsafe","resource":"*","effect":"deny"}`

// Definitions measured on the v0.1.6-preview.1 and v0.1.6-preview.3 tags must
// be recognized and receive the current MCP rules and wording; withdrawal must
// recognize them too.
func TestReleasedDefinitionsUpgradeToMCPTools(t *testing.T) {
	for _, tc := range []struct {
		mode, model, want string
		mcp               bool
	}{
		{"user", "", "589133fc7fbe59be046ca2dcf25778a0046aba8291ecbb367c51de7ec2b9ee74", false},
		{"user", "fixture/prior#low", "6e6086d3c41ad317f84adc1bf098ff2c21b81bc0b20f19ad80a02ad7f28d525c", false},
		{"project", "", "f04d32f46766301956c0adcf605bb75f4a4d17c4055078b5421537b68894a240", false},
		{"project", "fixture/prior#low", "ebfb4d8b69f1f53e446474c6c37057d977dd10c8cf4e14b887302fd5bfc29c76", false},
		{"user", "", "7adefb6025d22289be78337bfb00beea1aad09b3ef6e7d7b13165b525a175e87", true},
		{"user", "fixture/prior#low", "23105be7db04eacab63c0eda84ed9bcd2c143b54cac0a8c61058c995fd01c54b", true},
		{"project", "", "b7c53d1379aa4adf526a6a7bd5801ce188dc21bacc577ee7c00dfaaca469f956", true},
		{"project", "fixture/prior#low", "d76f56beb0614babce4c69e47ef733e1186c5218e11cc003312a8ee712da7aea", true},
	} {
		for _, remove := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%s/mcp=%v/remove=%v", tc.mode, tc.model, tc.mcp, remove), func(t *testing.T) {
				lab := labSite(t)
				s, err := NewUserSite(lab.home, "", "")
				if tc.mode == "project" {
					s, err = NewProjectSite(lab.workspace, lab.home, "")
				}
				if err != nil {
					t.Fatal(err)
				}
				cfg := CoreConfig{Common: tc.model}
				sites, err := s.coreSites(cfg)
				if err != nil {
					t.Fatal(err)
				}
				var current, released Site
				for _, x := range sites {
					if x.resource.id == "adam-orchestrator" {
						current, released = x, x
					}
				}
				released.resource.mcpTools, released.resource.mcpToolsV0163 = tc.mcp, tc.mcp
				if got := fmt.Sprintf("%x", sha256.Sum256([]byte(released.resource.content(tc.model)))); got != tc.want {
					t.Fatalf("not the released definition: %s", got)
				}
				if err := released.install(preview(t, released, false)); err != nil {
					t.Fatal(err)
				}
				coreApply(t, s, corePreview(t, s, cfg, remove))
				if remove {
					assertAbsent(t, current.target())
					return
				}
				b, err := os.ReadFile(current.target())
				if err != nil || string(b) != current.resource.content(tc.model) {
					t.Fatalf("not upgraded: %v", err)
				}
				header, body, _ := strings.Cut(string(b), "\n---\n")
				if !strings.Contains(header, mcpAskRules+"]") || !strings.Contains(body, "waits for the operator's approval") ||
					!strings.Contains(body, "that request is the confirmation") || strings.Contains(body, "isolated browser") {
					t.Fatal("missing MCP rules or instructions")
				}
				if again := corePreview(t, s, cfg, false); !again.Verified || again.Changes() {
					t.Fatal("upgraded definition requested another change")
				}
			})
		}
	}
}
