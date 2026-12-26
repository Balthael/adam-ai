package main

import (
	"fmt"
	"strings"

	bubblehelp "charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	lg "charm.land/lipgloss/v2"
	"github.com/gentleman-programming/gentle-ai/v5/internal/tui/layout"
)

// A compact ASCII wordmark; unlike the focus marker it is optional chrome.
const wordmark = `   /\   ___    /\   |\  /|
  /__\ |   \  /__\  | \/ |
 /    \|___/ /    \ |    |`

var (
	title    = lg.NewStyle().Bold(true).Foreground(lg.Color("#64DEE8"))
	text     = lg.NewStyle().Foreground(lg.Color("#E2E8EE"))
	subtle   = lg.NewStyle().Foreground(lg.Color("#A6B5C2"))
	focus    = lg.NewStyle().Bold(true).Background(lg.Color("#194750")).Foreground(lg.Color("#EAFBFC"))
	positive = lg.NewStyle().Foreground(lg.Color("#80D9A7"))
	warning  = lg.NewStyle().Foreground(lg.Color("#F0CA82"))
	blocked  = lg.NewStyle().Bold(true).Foreground(lg.Color("#FF9E99"))
	panel    = lg.NewStyle().Border(lg.RoundedBorder()).BorderForeground(lg.Color("#477881")).Padding(0, 1)
)

func binding(desc, label string, sequence ...string) key.Binding {
	return key.NewBinding(key.WithKeys(sequence...), key.WithHelp(label, desc))
}

var keys = struct{ up, down, open, back, quit key.Binding }{
	binding("up", "↑/k", "up", "k", "ctrl+up"), binding("down", "↓/j", "down", "j", "ctrl+down"),
	binding("open", "enter", "enter"), binding("back", "esc", "esc", "b", "backspace"), binding("quit", "q", "q", "ctrl+c", "ctrl+d"),
}

var contexts = [...]string{
	"Inspect the planned Core profile. Nothing will be installed.",
	"View the platform observed on this machine.",
	"Distinguish PATH detection from client compatibility.",
	"Explore the intended components of Core.",
	"Read about this development build and its origins.",
	"Return to your terminal without making changes.",
}

func (m menu) context(o observation, w int) string {
	info := []string{title.Render("02 / CONTEXT"), "", text.Bold(true).Render(m.names()[m.cursor]), text.Width(w).Render(m.contextText()), ""}
	if m.setup.review == nil {
		switch m.cursor {
		case 0:
			info = append(info, text.Render(o.clientStatus()))
		case 3:
			info = append(info, text.Render("Architecture: "+o.platform.Arch), text.Render("Distribution: "+o.platform.Distribution), text.Render(o.clientStatus()))
		}
		return strings.Join(info, "\n")
	}
	switch m.cursor {
	case 0, 3:
		info = append(info, warning.Render("Planned / not verified"), text.Render(fmt.Sprintf("Core: %d components", len(o.core))))
	case 1:
		info = append(info, text.Render("Architecture: "+o.platform.Arch), text.Render("Distribution: "+o.platform.Distribution))
	case 2:
		status := warning
		if o.found {
			status = positive
		}
		info = append(info, status.Render(o.clientStatus()), warning.Render("Compatibility not verified"))
	case 4:
		info = append(info, subtle.Render("Development build / MIT"))
	case 5:
		if m.setup.review == nil {
			info = append(info, subtle.Render("Read-only session"))
		}
	}
	return strings.Join(info, "\n")
}

func (m menu) hints(w int) string {
	if m.setup.review != nil {
		return hints(w, m.page != 0)
	}
	full, short := "↑↓ move • enter select", "↑↓ enter"
	if m.page != 0 {
		full, short = "↑↓ scroll • esc back", "↑↓ esc"
	}
	if lg.Width(full) > w {
		full = short
	}
	return subtle.Render(full)
}

func hints(w int, detail bool) string {
	if w < 53 {
		if detail {
			if w < 19 {
				return subtle.Render("j/k b back q quit")
			}
			return subtle.Render("j/k scroll b back q")
		}
		return subtle.Render("j/k Enter b q")
	}
	h := bubblehelp.New()
	h.SetWidth(w)
	h.Styles.ShortKey = title
	h.Styles.ShortDesc = subtle
	action := keys.open
	if detail {
		action = keys.back
	}
	return h.ShortHelpView([]key.Binding{keys.up, keys.down, action, keys.quit})
}

func (m menu) navRows(w int) (rows []string, selected int) {
	for i, name := range m.names() {
		style := text
		if i == m.cursor {
			selected = len(rows)
			style = focus
		}
		for _, line := range layout.OptionLines(fmt.Sprintf("%d. %s", i+1, name), i == m.cursor, "> ", w, lg.Width) {
			rows = append(rows, style.Width(w).Render(line))
		}
	}
	return rows, selected
}

func richView(w, h int) bool { return w >= 76 && h >= 20 }

// Account for the header, help line and, on large screens, the border and
// blank separators. Navigation and rendering must use the same scroll limit.
func (m menu) detailRows(o observation, w, h int) ([]string, int) {
	if m.setup.screen != "" {
		return m.setupRows(w, h)
	}
	w = max(1, min(w, 96))
	room := max(1, h-2)
	if richView(w, h) {
		w -= 4
		room = h - 9
	}
	var rows []string
	lines := m.detailContent(o)
	for i, line := range lines {
		s := text
		switch {
		case i == 0:
			s = title
		case line == o.clientStatus():
			s = warning
			if o.found {
				s = positive
			}
		case strings.Contains(line, "not verified"):
			s = warning
		}
		for _, row := range layout.Wrap(line, w, lg.Width) {
			rows = append(rows, s.Render(row))
		}
	}
	return rows, room
}

func (m menu) view(o observation, w, h int) string {
	w, h = max(1, min(w, 96)), max(1, h)
	// Material recovery notices have a scrollable layout even below the
	// menu's minimum dimensions. Never replace them with the resize prompt.
	if m.eng.screen == "save-error" || m.eng.screen == "error" {
		return m.eng.view(w, h)
	}
	if w < 17 || h < 4 {
		return blocked.MaxWidth(w).MaxHeight(1).Render("Resize or quit")
	}
	if m.eng.screen != "" {
		return m.eng.view(w, h)
	}
	if m.page != 0 && m.setup.screen != "" {
		return m.setupView(w, h)
	}
	rich := richView(w, h)
	label := "CONFIGURATOR"
	largeLabel := "ECOSYSTEM CONFIGURATOR"
	if w < 23 {
		label = "SETUP"
	}
	if m.setup.review != nil {
		label = "TEST LAB"
		largeLabel = "LOCAL TEST LAB"
	}
	header := title.Render("ADAM-AI") + " | " + warning.Render(label)
	if rich {
		identity := title.Render("ADAM-AI") + "  /  " + warning.Render(largeLabel) + "\n" + text.Render("Agentic Pentesting Environment Configurator") + "\n" + subtle.Render("Scope-first / Evidence-first / Human-controlled")
		header = lg.JoinHorizontal(lg.Top, title.Render(wordmark), "  ", identity) + "\n" + subtle.Render("Linux / "+o.platform.Arch+" / "+o.platform.Distribution)
	}
	var body string
	if m.page == 0 && rich {
		const left = 31
		right := w - left - 2
		rows, _ := m.navRows(left - 4)
		body = lg.JoinHorizontal(lg.Top, panel.Width(left).Render(title.Render("01 / NAVIGATION")+"\n\n"+strings.Join(rows, "\n")), "  ", panel.Width(right).Render(m.context(o, right-4)))
	} else if m.page == 0 {
		if h >= 12 && w >= 28 {
			header += "\n" + subtle.Render("Linux / "+o.platform.Arch) + "\n" + text.MaxWidth(w).MaxHeight(1).Render(m.contextText())
		}
		rows, selected := m.navRows(w)
		room := max(1, h-lg.Height(header)-1)
		start := min(selected, max(0, len(rows)-room))
		body = strings.Join(rows[start:min(len(rows), start+room)], "\n")
	} else {
		lines, room := m.detailRows(o, w, h)
		body = strings.Join(lines[m.scroll:min(len(lines), m.scroll+room)], "\n")
		if rich {
			body = panel.Width(w).Render(body)
		}
	}
	sep := "\n"
	if rich {
		sep = "\n\n"
	}
	return strings.Join([]string{header, body, m.hints(w)}, sep)
}
