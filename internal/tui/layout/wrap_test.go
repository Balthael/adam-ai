package layout

import (
	"slices"
	"testing"

	"github.com/rivo/uniseg"
)

func TestWrapPreservesCellsAndGraphemes(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
		want  []string
	}{
		{"a  b", 4, []string{"a  b"}},
		{"a 汉字 b", 4, []string{"a", "汉字", "b"}},
		{"e\u0301e\u0301e\u0301", 2, []string{"e\u0301e\u0301", "e\u0301"}},
		{"x 👩‍💻👩‍💻", 2, []string{"x", "👩‍💻", "👩‍💻"}},
		{"a\u00a0b", 1, []string{"a", "b"}},
	} {
		if got := Wrap(tc.text, tc.width, uniseg.StringWidth); !slices.Equal(got, tc.want) {
			t.Errorf("Wrap(%q, %d) = %q, want %q", tc.text, tc.width, got, tc.want)
		}
	}
}
