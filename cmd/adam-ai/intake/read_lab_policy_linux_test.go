package intake

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// Check the shipped template, not a simulated session. The project deny
// resets inherited grants, so each authorized base skill must be named again.
func TestReadLabPolicyMatchesBaseSkillCatalog(t *testing.T) {
	data, err := os.ReadFile("../../../labs/defensive-review/lab-policy.json")
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	rule := func(action, resource, effect string) any {
		return map[string]any{"action": action, "resource": resource, "effect": effect}
	}
	rules := []any{rule("*", "*", "deny")}
	hasHypothesis := false
	for _, id := range projectSkillIDs {
		if id == "" || strings.ContainsAny(id, "*?") {
			t.Fatalf("lab requires an exact skill ID, got %q", id)
		}
		if id == "adam-hypothesis-handling" {
			hasHypothesis = true
		}
		rules = append(rules, rule("skill", id, "allow"))
	}
	if !hasHypothesis {
		t.Fatal("lab requires the adam-hypothesis-handling skill")
	}
	rules = append(rules, rule("read", "audit_event.py", "ask"))
	want := map[string]any{"agents": map[string]any{
		"adam-orchestrator": map[string]any{"permissions": rules},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected LAB-01 policy:\n got: %v\nwant: %v", got, want)
	}
}
