package main

import (
	"slices"
	"strings"
	"testing"
)

const projectModel = `{"providerID":"fixture","id":"alias","modelID":"upstream","enabled":true,"capabilities":{"tools":false},"variants":[{"id":"high"}]}`

func TestProjectCatalogSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name, payload, wantError string
		want                     []string
	}{
		{"only enabled references, not display names", `{"data":[` +
			strings.Replace(projectModel, `"id":"alias"`, `"name":"\u001b]52;ignored","id":"alias"`, 1) + `,` +
			strings.ReplaceAll(strings.ReplaceAll(projectModel, "true", "false"), "alias", "disabled") + `]}`, "", []string{"fixture/alias", "fixture/alias#high"}},
		{"invalid schema", `{"data":[{"id":"not-enough"}]}`, "invalid OpenCode V2 model metadata; nothing imported", nil},
		{"invalid enabled flag", `{"data":[` + strings.Replace(projectModel, `"enabled":true`, `"enabled":"true"`, 1) + `]}`, errCatalog.Error(), nil},
		{"control character", `{"data":[` + strings.ReplaceAll(projectModel, `"alias"`, `"alias\u001b"`) + `]}`, "unsafe model identifier; nothing imported", nil},
		{"unsafe variant", `{"data":[` + strings.ReplaceAll(projectModel, `"high"`, `"high\nforged"`) + `]}`, "unsafe variant identifier; nothing imported", nil},
		{"ambiguous model", `{"data":[` + projectModel + `,` + projectModel + `]}`, "duplicate model identifier; nothing imported", nil},
		{"no enabled models", `{"data":[]}`, "", nil},
		{"oversized", strings.Repeat(" ", maxCatalogBytes+1), errCatalog.Error(), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var snapshot modelSnapshot
			err := boundedJSON(strings.NewReader(tc.payload), maxCatalogBytes, &snapshot)
			var got []string
			if err == nil {
				got, err = snapshot.references()
			}
			if err == nil && tc.wantError != "" || err != nil && err.Error() != tc.wantError || !slices.Equal(tc.want, got) {
				t.Fatalf("references=%q, error=%v; want %q, %q", got, err, tc.want, tc.wantError)
			}
		})
	}
}
