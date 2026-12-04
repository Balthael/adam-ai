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
}
