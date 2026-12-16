package intake

import (
	"os"
	"strings"
	"testing"
)

func TestProjectSkillContract(t *testing.T) {
	b, err := os.ReadFile("skills/adam-engagement-intake/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"name: Engagement Intake", "description:", "authorization", "objectives", "targets", "exclusions", "restrictions", "rules of engagement", "work windows", "pending", "stop operational actions", "credentials"} {
		if !strings.Contains(strings.ToLower(string(b)), strings.ToLower(field)) {
			t.Errorf("missing %q", field)
		}
	}
	// These are requirements on the shipped instructions, not a test of model behavior.
	for _, rule := range []string{
		"not a requirement", "Do not invent deliverables, restrictions",
		"pending stop conditions", "Do not infer dates or approval",
		"Ask only for the clarification", "do not expand ranges or infer related assets",
	} {
		if !strings.Contains(string(b), rule) {
			t.Errorf("intake instructions missing %q", rule)
		}
	}
}
