package core

import (
	"slices"
	"testing"
)

func TestU7PortableAnalysisRoles(t *testing.T) {
	roles := AgentSpecs()
	if len(roles) != 3 {
		t.Fatalf("roles = %v", roles)
	}
	for i, want := range []struct {
		id, role string
		skills   []string
		caps     []AgentCapability
	}{
		{"adam-analyst", "Adam Analyst", []string{"adam-evidence-handling", "adam-hypothesis-handling"}, []AgentCapability{AnalyzeEvidence, DraftHypotheses}},
		{"adam-reviewer", "Adam Reviewer", []string{"adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review"}, []AgentCapability{ReviewEvidence, RecommendReview}},
		{"adam-orchestrator", "Adam-Orchestrator", []string{"adam-engagement-intake", "adam-evidence-handling"}, nil},
	} {
		got := roles[i]
		if got.ID != want.id || got.Role != want.role || got.Primary != (want.id == "adam-orchestrator") || got.Permissions != DenyAllAgentTools ||
			!slices.Equal(got.Skills, want.skills) || !slices.Equal(got.Capabilities, want.caps) ||
			got.Objective == "" || got.Context == "" || got.Evidence == "" || got.Memory == "" {
			t.Errorf("unexpected role: %+v", got)
		}
	}
	roles[0].Skills[0] = "other"
	roles[0].Capabilities[0] = "other"
	analyst := AgentSpecs()[0]
	if analyst.Skills[0] != EvidenceHandlingID || analyst.Capabilities[0] != AnalyzeEvidence {
		t.Fatal("changing returned metadata changed the catalog")
	}
}
