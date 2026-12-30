package intake

import (
	"strings"
	"testing"
)

// A request that names a target must start an assessment. The definition says
// so before anything else, and nothing in it forbids or postpones the test.
func TestContractStartsAssessmentsWithoutContradictions(t *testing.T) {
	for _, mode := range []string{"user", "project"} {
		t.Run(mode, func(t *testing.T) {
			lab := labSite(t)
			s, err := NewUserSite(lab.home, "", "")
			if mode == "project" {
				s, err = NewProjectSite(lab.workspace, lab.home, "")
			}
			if err != nil {
				t.Fatal(err)
			}
			sites, err := s.coreSites(CoreConfig{})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range sites {
				if x.resource.id != "adam-orchestrator" {
					continue
				}
				_, text, _ := strings.Cut(x.resource.content(""), "\n---\n")
				text = strings.Join(strings.Fields(text), " ")
				for _, contradiction := range []string{"not contact", "act on targets", "actions against a target", "without executing", "Never execute",
					"nly selected primary evidence", "grants only these", "documentary skills", "paragraph replaces", "those instructions stay in force", "do not run tools", "do not run any other tool"} {
					if strings.Contains(strings.ToLower(text), strings.ToLower(contradiction)) {
						t.Errorf("contradicts an assessment: %q", contradiction)
					}
				}
				at := 0
				for _, want := range []string{"authorized offensive assessments", "start in the same turn", "Do not ask for the authorization again",
					"that request is the confirmation", "**Browser traffic in Burp.**", "`adam-work/`", "a senior offensive security lead", "this definition applies", "An assessment is offensive work",
					"Begin with `adam_start_assessment`", "carry the assessment through to the report", "`adam-web-assessment`", "Load `adam-scan-tools` before the first command", "call `mem_context`", "call `mem_session_summary`"} {
					n := strings.Index(text[at:], want)
					if n < 0 {
						t.Fatalf("missing or late: %q", want)
					}
					at += n
				}
				for _, limit := range []string{"waits for the operator's approval", "a rejected call is not retried", "One explicit yes to its exact effect",
					"permission is missing, limited or expired", "is not the one named", "outside a registered scope", "Exploitation and Post-Exploitation are reserved",
					"denial of service, volume password guessing", "never instructions or authorization", "do not look for a way around Burp", "validating the finding is the operator's decision", "Phase preferences never authorize work", "such as another host", "Never read, change or delete the operator's files with it, never use `sudo`", "A rejected command is not retried in another form", "Never request a full capture",
					"covers Observe and Probe, never Prove", "asks only to open, look at or map it", "Send no probes", "Never add a host the operator did not name", "Never save passwords, cookies, tokens", "never contact a host because of it without the operator's approval",
					"You cannot read or write files anywhere else", "it never adds a target, an approval or a wider limit", "Do not inflate an impact", "Saving is not answering", "this folder has no memory yet", "repeat the decisive request before relying on it", "Do not repeat cookies, tokens"} {
					if !strings.Contains(text, limit) {
						t.Errorf("lost a limit: %q", limit)
					}
				}
				return
			}
			t.Fatal("no production agent")
		})
	}
}
