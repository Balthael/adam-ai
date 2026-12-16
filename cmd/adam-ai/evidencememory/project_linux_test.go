package evidencememory

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestProjectDiscoveryRequiresCanonicalScopedExport(t *testing.T) {
	first := newReference("demo", evidenceID, digest)
	second := newReference("demo", otherEvidence, digest)
	obs := func(ref reference) observation {
		return observation{Project: ref.project(), Title: ref.title(), Content: ref.content()}
	}
	wrong := obs(second)
	wrong.Content = strings.TrimSuffix(wrong.Content, "}") + `,"path":"/fixture"}`
	for _, tt := range []struct {
		name, prompts string
		observations  []observation
		want          int
	}{
		{"two references without an input evidence ID", "null", []observation{obs(first), obs(second)}, 2},
		{"duplicate tuple", "[]", []observation{obs(first), obs(first)}, 0},
		{"wrong engagement", "[]", []observation{obs(first), obs(newReference("other", otherEvidence, digest))}, 0},
		{"noncanonical observation", "null", []observation{obs(first), wrong}, 0},
		{"nonempty prompts", `[{"content":"synthetic"}]`, []observation{obs(first)}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{
				"version": "0.2.0", "observations": tt.observations, "prompts": json.RawMessage(tt.prompts),
			})
			if err != nil {
				t.Fatal(err)
			}
			got, err := readReferences(raw, "demo")
			if tt.want == 0 {
				if got != nil || err != errReadback {
					t.Fatalf("discovery returned a partial result: %v, %v", got, err)
				}
			} else if _, present := got[second]; len(got) != tt.want || err != nil || !present {
				t.Fatalf("discovery did not return both tuples: %v, %v", got, err)
			}
		})
	}
}
