package intake

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The exact MCP rules of both production definitions: only ask, and last.
const mcpAskRules = `,{"action":"adam_user_engram_*","resource":"*","effect":"ask"},{"action":"adam_user_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_user_playwright_*","resource":"*","effect":"ask"},{"action":"adam_user_burp_*","resource":"*","effect":"ask"},{"action":"adam_user_interactsh_*","resource":"*","effect":"ask"},{"action":"adam_engram_*","resource":"*","effect":"ask"},{"action":"adam_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_playwright_*","resource":"*","effect":"ask"}`

// Definitions measured on the v0.1.6-preview.1 tag must be recognized and
// receive the MCP rules; withdrawal must recognize them too.
func TestV0161DefinitionsUpgradeToMCPTools(t *testing.T) {
	for _, tc := range []struct{ mode, model, want string }{
		{"user", "", "589133fc7fbe59be046ca2dcf25778a0046aba8291ecbb367c51de7ec2b9ee74"},
		{"user", "fixture/prior#low", "6e6086d3c41ad317f84adc1bf098ff2c21b81bc0b20f19ad80a02ad7f28d525c"},
		{"project", "", "f04d32f46766301956c0adcf605bb75f4a4d17c4055078b5421537b68894a240"},
		{"project", "fixture/prior#low", "ebfb4d8b69f1f53e446474c6c37057d977dd10c8cf4e14b887302fd5bfc29c76"},
	} {
		for _, remove := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%s/remove=%v", tc.mode, tc.model, remove), func(t *testing.T) {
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
				released.resource.mcpTools = false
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
				if !strings.Contains(header, mcpAskRules+"]") || !strings.Contains(body, "waits for the operator's approval") {
					t.Fatal("missing MCP rules or instructions")
				}
				if again := corePreview(t, s, cfg, false); !again.Verified || again.Changes() {
					t.Fatal("upgraded definition requested another change")
				}
			})
		}
	}
}
