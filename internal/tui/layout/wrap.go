// Package layout contains terminal-independent presentation primitives.
package layout

import (
	"strings"

	"github.com/rivo/uniseg"
)

// OptionLines lays out one row of the classic selector. A zero width means
// unconstrained. Styling stays with the screen so v1 and v2 never need to link.
func OptionLines(label string, focused bool, cursor string, width int, measure func(string) int) []string {
	prefix := "  "
	if focused {
		prefix = cursor
	}
	if width <= 0 {
		return []string{prefix + label}
	}
	return Wrap(prefix+label, width, measure)
}

// Wrap is the classic welcome screen's word and grapheme wrapper. The caller
// supplies its cell-width function; wrapping never queries a terminal.
func Wrap(line string, width int, measure func(string) int) []string {
	if measure(line) <= width {
		return []string{line}
	}
	words := strings.Fields(line)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	var current strings.Builder
	for _, word := range words {
		wordWidth := measure(word)
		currentWidth := measure(current.String())
		if wordWidth > width {
			if currentWidth > 0 {
				lines = append(lines, current.String())
				current.Reset()
			}
			lines = append(lines, hardWrapWord(word, width, measure)...)
			continue
		}
		if currentWidth == 0 {
			current.WriteString(word)
			continue
		}
		if currentWidth+1+wordWidth > width {
			lines = append(lines, current.String())
			current.Reset()
			current.WriteString(word)
			continue
		}
		current.WriteString(" ")
		current.WriteString(word)
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

func hardWrapWord(word string, width int, measure func(string) int) []string {
	var lines []string
	var current strings.Builder
	currentWidth := 0
	graphemes := uniseg.NewGraphemes(word)
	for graphemes.Next() {
		cluster := graphemes.Str()
		clusterWidth := measure(cluster)
		if currentWidth > 0 && currentWidth+clusterWidth > width {
			lines = append(lines, current.String())
			current.Reset()
			currentWidth = 0
		}
		current.WriteString(cluster)
		currentWidth += clusterWidth
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}
