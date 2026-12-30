package intake

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The one approval of an assessment, which the plugin asks and applies.
const startRule = `,{"action":"adam_start_assessment","resource":"*","effect":"ask"}`

// Every command asks, except sudo, which is the operator's.
const shellRules = `,{"action":"shell","resource":"*","effect":"ask"},{"action":"shell","resource":"sudo *","effect":"deny"}`

// The exact MCP rules of both production definitions, last in the list.
const mcpAskRules = `,{"action":"adam_user_engram_*","resource":"*","effect":"ask"},{"action":"adam_user_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_user_playwright_*","resource":"*","effect":"ask"},{"action":"adam_user_burp_*","resource":"*","effect":"ask"},{"action":"adam_user_interactsh_*","resource":"*","effect":"ask"},{"action":"adam_engram_*","resource":"*","effect":"ask"},{"action":"adam_codegraph_*","resource":"*","effect":"ask"},{"action":"adam_playwright_*","resource":"*","effect":"ask"},{"action":"adam_*_browser_run_code_unsafe","resource":"*","effect":"deny"}`

// Definitions measured on the v0.1.6-preview.1, .3, .4, .5 and .7 tags must be
// recognized and receive the current MCP rules, wording and web skills; withdrawal must
// recognize them too.
func TestReleasedDefinitionsUpgradeToMCPTools(t *testing.T) {
	for _, tc := range []struct {
		mode, model, want string
		mcp               string
	}{
		{"user", "", "589133fc7fbe59be046ca2dcf25778a0046aba8291ecbb367c51de7ec2b9ee74", ""},
		{"user", "fixture/prior#low", "6e6086d3c41ad317f84adc1bf098ff2c21b81bc0b20f19ad80a02ad7f28d525c", ""},
		{"project", "", "f04d32f46766301956c0adcf605bb75f4a4d17c4055078b5421537b68894a240", ""},
		{"project", "fixture/prior#low", "ebfb4d8b69f1f53e446474c6c37057d977dd10c8cf4e14b887302fd5bfc29c76", ""},
		{"user", "", "7adefb6025d22289be78337bfb00beea1aad09b3ef6e7d7b13165b525a175e87", "preview.3"},
		{"user", "fixture/prior#low", "23105be7db04eacab63c0eda84ed9bcd2c143b54cac0a8c61058c995fd01c54b", "preview.3"},
		{"project", "", "b7c53d1379aa4adf526a6a7bd5801ce188dc21bacc577ee7c00dfaaca469f956", "preview.3"},
		{"project", "fixture/prior#low", "d76f56beb0614babce4c69e47ef733e1186c5218e11cc003312a8ee712da7aea", "preview.3"},
		{"user", "", "6f4861ec5ecec16f67cd8db1384ab2abba964af2151ed116a4bfceb5aa6394e1", "preview.4"},
		{"user", "fixture/prior#low", "f938ce83db73f313e93baccc0d8bbeba210ca2260b492596a8900a27d88fa673", "preview.4"},
		{"project", "", "4bf1633759225ffe95c0b8e6ce4946572f5bf552b87968d0581be091f84c38a2", "preview.4"},
		{"project", "fixture/prior#low", "a40f0cff95b21f2398a04f019be1c12b6a4b2d0f2fb9637cbc6f06a53e0e207c", "preview.4"},
		// v0.1.6-preview.6 installs the same definitions.
		{"user", "", "96fb67c8c54f13f3d3c5646ff77d4170e76525ed385a1a9654ab0f40ceaadefc", "preview.5"},
		{"user", "fixture/prior#low", "b88a37c4490ea013e67d08fdcb392b030622d9ad767ad53d8e376c94a151ca33", "preview.5"},
		{"project", "", "6f78a03d282feeaade8b635c89e1405404a7b50a6976ec2d6d3d23a5aeff8ebd", "preview.5"},
		{"project", "fixture/prior#low", "919fb7c5bb977ea2c224e071edb151f05120e09f8df380b4811007315385fe52", "preview.5"},
		{"user", "", "7936af3316d221d60dc3a9955895a466cf9b1805bbd9a0ab83d5d98e1f6355ff", "preview.7"},
		{"user", "fixture/prior#low", "ef0d69cd7ac708e253a48179af4d3a452702537d376b0d367cf00a1da31cafd5", "preview.7"},
		{"project", "", "c02d6d2f88ac2330baaf4a1d2137c1262e1933f3a011d02a5ed08ce1160b2acf", "preview.7"},
		{"project", "fixture/prior#low", "be9e26a162c1b6a581cb9b8c86354a7a72439d11205568f4912f7040de0506fc", "preview.7"},
		// v0.1.6-preview.9 and .10 install the same definitions.
		{"user", "", "3e5eab76c289bd839f9bf3ce31b55f73c40dd057f1fcfe675b34f21ecb02b0ae", "preview.8"},
		{"user", "fixture/prior#low", "8d11fdf85fa6a08033623eddbff0548899fbc21264a4fb6cbc2c127bef77d230", "preview.8"},
		{"project", "", "d48b56ce420add4583a9db9593e03ecefcfb271ff4017250b676ea1f4fe3f8d2", "preview.8"},
		{"project", "fixture/prior#low", "295a6ba4f2674034f75579b9e12b5372c56e4f58027a79d06825697f9829efe1", "preview.8"},
	} {
		for _, remove := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%s/mcp=%s/remove=%v", tc.mode, tc.model, tc.mcp, remove), func(t *testing.T) {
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
				var current Site
				for _, x := range sites {
					if x.resource.id == "adam-orchestrator" {
						current = x
					}
				}
				released := u7Resource(t, s, "adam-orchestrator", tc.model)
				r := &released.resource
				r.contextualSkills = true
				r.description, r.agent.Objective = reviewDescription, reviewObjective
				r.mcp = map[string]mcpRules{"preview.3": mcp0162, "preview.4": mcp0164, "preview.5": mcp0164}[tc.mcp]
				r.agent.Skills, r.body = documentarySkillIDs(), userReviewBody()
				if tc.mode == "project" {
					r.documentProposal, r.workDrafts, r.body = true, drafts0161, projectReviewBody()
				}
				if tc.mcp == "preview.5" {
					r.agent.Skills, r.body = releasedSkillIDs(), r.body+"\n"+webInstructions
				}
				if tc.mcp == "preview.7" {
					r.useContract0167()
				}
				if tc.mcp == "preview.8" {
					r.useContract0170()
				}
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
				if !strings.Contains(header, startRule+mcpAskRules+shellRules+"]") || !strings.Contains(body, "waits for the operator's approval") ||
					!strings.Contains(body, "that request is the confirmation") || !strings.Contains(body, "`adam-web-assessment`") || strings.Contains(body, "isolated browser") {
					t.Fatal("missing MCP rules or instructions")
				}
				if again := corePreview(t, s, cfg, false); !again.Verified || again.Changes() {
					t.Fatal("upgraded definition requested another change")
				}
			})
		}
	}
}
