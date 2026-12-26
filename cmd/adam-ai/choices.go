package main

import (
	"strconv"
	"strings"

	lg "charm.land/lipgloss/v2"
	"github.com/gentleman-programming/gentle-ai/v5/internal/tui/layout"
)

// A choice is one focusable row. Product screens offer only these, moved with
// the arrows and opened with Enter. The laboratory keeps its direct keys.
type choice struct{ label, action string }

const (
	moreAction   = "more"
	toggleAction = "toggle:"
)

func (f *setupFlow) product() bool {
	return f.review == nil && f.agents != nil && f.agents.selectProject != nil && f.screen != ""
}

func checkbox(on bool) string {
	if on {
		return "[x] "
	}
	return "[ ] "
}

// choices derives rows from the same action list the laboratory shows as keys,
// so both surfaces keep one definition of what each screen can do.
func (f *setupFlow) choices() []choice {
	if !f.product() || f.expanded {
		return nil
	}
	if strings.HasPrefix(f.screen, "wiz-") {
		return f.wizardChoices()
	}
	var out []choice
	switch f.screen {
	case "core-phases", "core-model", "mcp-busy":
		return nil // Lists with their own cursor, and work in progress.
	case "mcp-list":
		for i, row := range f.mcp.rows {
			out = append(out, choice{checkbox(row.selected) + integrationNames[i] + " — " + row.state, toggleAction + strconv.Itoa(i)})
		}
		return append(out, choice{"Continue", "select"}, choice{"Check connection status", "v"}, choice{"Back", "back"})
	}
	for _, a := range f.actions() {
		k, label, _ := strings.Cut(a, " ")
		switch k {
		case "↑↓":
			continue
		case "Enter":
			k = "select"
		case "Esc":
			k = "back"
		default:
			k = strings.ToLower(k)
		}
		out = append(out, choice{label, k})
	}
	if f.screen == "confirm" {
		if f.remove {
			out[0], out[2] = out[2], out[0] // Cancel is the default when removing.
		} else {
			out[0].label = "Install"
		}
	}
	return out
}

// readFirst lists the screens with a choice that approves changes. It becomes
// available only after the whole text has been on screen.
func (f *setupFlow) readFirst() bool {
	switch f.screen {
	case "confirm", "mcp-plan", "wiz-review", "wiz-permissions":
		return true
	}
	return false
}

func (m menu) choices() []choice {
	out := m.setup.choices()
	if len(out) == 0 || !m.unread(out) {
		return out
	}
	more := choice{"Show more", moreAction}
	if m.setup.readFirst() {
		kept := []choice{more}
		for _, c := range out {
			if c.action != "y" && c.action != "wiz-install" && c.action != "wiz-fix" {
				kept = append(kept, c)
			}
		}
		return kept
	}
	if m.setup.screen == "wiz-select" {
		return append(out, more) // Last: Continue keeps the focus.
	}
	return append([]choice{more}, out...)
}

func (m menu) unread(base []choice) bool {
	rows, room := m.bodyRows(m.width, m.height, m.choiceFooter(base, m.width, m.height))
	return m.scroll < len(rows)-room
}

func (m menu) choiceFooter(list []choice, w, h int) string {
	cursor := min(max(0, m.setup.choice), max(0, len(list)-1))
	var rows []string
	first := 0
	for i, c := range list {
		style, prefix := text, "  "
		if i == cursor {
			style, prefix, first = focus, "▸ ", len(rows)
		}
		for n, line := range layout.Wrap(c.label, max(1, w-2), lg.Width) {
			if n > 0 {
				prefix = "  "
			}
			rows = append(rows, style.Render(prefix+line))
		}
	}
	if room := max(1, h-4); len(rows) > room {
		start := min(first, len(rows)-room)
		rows = rows[start : start+room]
	}
	help := "↑↓ move • enter select • esc back"
	if len(list) == 0 {
		help = "↑↓ scroll • esc back"
	}
	if lg.Width(help) > w {
		help = "↑↓ enter esc"
	}
	return strings.Join(append(rows, subtle.Render(help)), "\n")
}

func (m menu) footer(w, h int) string {
	f := m.setup
	if !f.product() || f.screen == "core-phases" || f.screen == "core-model" {
		return f.footer(w)
	}
	if f.screen == "mcp-busy" || f.screen == "wiz-install" {
		return subtle.Render("Please wait…")
	}
	return m.choiceFooter(m.choices(), w, h)
}

// choiceKey handles navigation on product screens. It reports the action to
// run, or handled when the key only moved the cursor or the text.
func (m *menu) choiceKey(key string) (action string, handled bool) {
	if !m.setup.product() {
		return "", false
	}
	if m.setup.expanded {
		if key == "select" {
			return "back", false
		}
		return "", false
	}
	list := m.choices()
	if len(list) == 0 {
		return "", false
	}
	m.setup.choice = min(max(0, m.setup.choice), len(list)-1)
	_, room := m.setupRows(m.width, m.height)
	switch key {
	case "up", "down":
		delta := 1
		if key == "up" {
			delta = -1
		}
		m.setup.choice = (m.setup.choice + delta + len(list)) % len(list)
		return "", true
	case "pgdown":
		m.scroll += room
		return "", true
	case "pgup":
		m.scroll = max(0, m.scroll-room)
		return "", true
	case "select", "space", " ":
		c := list[m.setup.choice]
		if n, ok := strings.CutPrefix(c.action, toggleAction); ok {
			i, _ := strconv.Atoi(n)
			m.setup.toggle(i)
			return "", true
		}
		if key != "select" {
			return "", true
		}
		if c.action == moreAction {
			m.scroll += room
			if m.setup.screen != "wiz-select" {
				m.setup.choice = 0
			}
			return "", true
		}
		return c.action, false
	}
	return "", false
}

func (f *setupFlow) toggle(i int) {
	if f.screen == "mcp-list" {
		f.mcp.rows[i].selected = !f.mcp.rows[i].selected
		return
	}
	f.wiz.items[i].on = !f.wiz.items[i].on
}
