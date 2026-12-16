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
		{"invalid enabled flag", `{"data":[` + strings.Replace(projectModel, `"enabled":true`, `"enabled":"true"`, 1) + `]}`, "invalid OpenCode V2 model metadata; nothing imported", nil},
		{"control character", `{"data":[` + strings.ReplaceAll(projectModel, `"alias"`, `"alias\u001b"`) + `]}`, "unsafe model identifier; nothing imported", nil},
		{"unsafe variant", `{"data":[` + strings.ReplaceAll(projectModel, `"high"`, `"high\nforged"`) + `]}`, "unsafe variant identifier; nothing imported", nil},
		{"ambiguous model", `{"data":[` + projectModel + `,` + projectModel + `]}`, "duplicate model identifier; nothing imported", nil},
		{"no enabled models", `{"data":[]}`, "metadata contains no enabled models; choose inheritance or import a new response", nil},
		{"oversized", strings.Repeat(" ", maxImportedCatalog+1), "paste an OpenCode V2 model response of at most 1 MiB", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := importProjectCatalog(tc.payload)
			if err == nil && tc.wantError != "" || err != nil && err.Error() != tc.wantError || !slices.Equal(tc.want, got) {
				t.Fatalf("references=%q, error=%v; want %q, %q", got, err, tc.want, tc.wantError)
			}
		})
	}
}
