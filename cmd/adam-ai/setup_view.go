package main

import (
	"strings"

	lg "charm.land/lipgloss/v2"
	"github.com/gentleman-programming/gentle-ai/v5/internal/tui/layout"
)

// These are direct keyboard actions, not another selection cursor. Enter on
// the plan only opens confirmation; it is deliberately absent on confirmation.
func (f setupFlow) actions() []string {
	if f.expanded {
		return []string{"Esc Back", "↑↓ Scroll"}
	}
	switch f.screen {
	case "core-host":
		if f.agents != nil && f.agents.openMCP != nil && !f.agents.manageProject {
			return []string{"Enter Use OpenCode", "T Project MCP integrations", "Esc Cancel"}
		}
		return []string{"Enter Use OpenCode", "Esc Cancel"}
	case "mcp-list":
		return []string{"↑↓ Choose", "Space Toggle", "Enter Review plan", "V Check host status", "Esc Back"}
	case "mcp-plan":
		return []string{"Y Install selected", "Esc Cancel"}
	case "mcp-busy":
		return nil
	case "mcp-result":
		return []string{"Enter Finish", "↑↓ Scroll"}
	case "core-scope":
		return []string{"Enter Global (current user)", "P Project (advanced)", "Esc Cancel"}
	case "core-destination":
		return []string{"Enter Use this destination", "Esc Cancel"}
	case "core-start":
		if f.agents.userScope {
			return []string{"Enter Review plan", "T User MCP integrations", "M Common model", "P Phase preferences", "Esc Back"}
		}
		if f.agents.selectProject != nil {
			return []string{"Enter Review plan", "M Common model", "P Phase preferences", "E Toggle Engram", "I Burp MCP guide", "Esc Back"}
		}
		return []string{"Enter Review plan", "M Common model", "P Phase preferences", "Esc Back"}
	case "burp-preparation":
		return []string{"Esc Back"}
	case "core-phases", "core-model":
		if f.screen == "core-model" && f.agents.discover != nil {
			return []string{"Type Search", "↑↓ Choose", "Enter Select", "Esc Back"}
		}
		return []string{"↑↓ Choose", "Enter Select", "Esc Back"}
	case "choose":
		return []string{"Enter Select", "Esc Back"}
	case "details":
		return []string{"Enter Show plan", "Esc Back"}
	case "plan":
		a := []string{}
		if f.plan.actionable() || f.hasUserMCP() {
			label := "Enter Install"
			if f.remove {
				label = "Enter Remove"
			}
			a = append(a, label)
		}
		return append(a, "D View details", "N Cancel")
	case "confirm":
		return []string{"Y Confirm", "D View details", "N Cancel"}
	case "manage":
		a := []string{"V Verify"}
		if f.agents != nil && f.agents.userScope && f.agents.openUserMCP != nil {
			a = append(a, "T User MCP integrations")
		}
		if f.plan.actionable() {
			a = append(a, "R Remove")
		}
		return append(a, "D View details", "Esc Back")
	case "verify":
		return []string{"Enter Finish", "D View details", "V Verify again"}
	default:
		a := []string{"Enter Finish"}
		if len(f.advanced) > 0 {
			a = append(a, "D View details", "V Verify")
		}
		return a
	}
}
func (f setupFlow) footer(width int) string {
	var rows []string
	line := ""
	actions := f.actions()
	if f.agents != nil && f.agents.selectProject == nil && (f.screen == "manage" || f.screen == "verify" || f.screen == "result") {
		actions = append(actions, "H Check isolated host")
	}
	for i, a := range actions {
		k, label, _ := strings.Cut(a, " ")
		style := text
		if i == 0 {
			style = focus.Bold(true)
		}
		buttonText := "[" + k + "] " + label
		if width < 30 {
			if label == "View details" {
				label = "Details"
			}
			buttonText = k + " " + label
		}
		button := style.Render(buttonText)
		if line != "" && lg.Width(line)+2+lg.Width(button) > width {
			rows = append(rows, line)
			line = ""
		}
		if line != "" {
			line += "  "
		}
		line += button
	}
	return strings.Join(append(rows, line), "\n")
}
func (m menu) setupRows(width, height int) ([]string, int) {
	return m.bodyRows(width, height, m.footer(max(1, min(width, 96)), height))
}

func (m menu) bodyRows(width, height int, footer string) ([]string, int) {
	width = max(1, min(width, 96))
	room := height - 1 - lg.Height(footer)
	if height < 6 {
		room++
	} // omit the brand line, not the actions
	if richView(width, height) {
		width -= 4
		room -= 4
	}
	lines := m.setup.lines
	if m.setup.expanded {
		lines = append([]string{"Advanced details", ""}, m.setup.advanced...)
	}
	var rows []string
	for i, line := range lines {
		s := text
		switch {
		case i == 0:
			s = title
		case strings.Contains(line, "Engagement Intake  /  Skill"):
			s = text.Bold(true)
		case strings.HasPrefix(line, "✓") || strings.HasPrefix(line, "█"):
			s = positive
		case strings.HasPrefix(line, "✗"):
			s = blocked
		case line == "Next steps":
			s = title
		case line == "Conflict: none":
			s = positive
		case strings.HasPrefix(line, "Conflict:") || strings.HasPrefix(line, "Failed:"):
			s = blocked
		case strings.HasPrefix(line, "Attention:") || strings.Contains(line, "not verified"):
			s = warning
		case strings.HasPrefix(line, "File verified") || strings.HasPrefix(line, "No conflicts"):
			s = positive
		case strings.HasPrefix(line, "Workspace:") || strings.HasPrefix(line, "OpenCode  /"):
			s = subtle
		}
		for _, r := range layout.Wrap(line, width, lg.Width) {
			rows = append(rows, s.Render(r))
		}
	}
	return rows, max(1, room)
}

// Use the same wrapped rows and footer as the real view, not a nominal
// minimum terminal size. Long workspace names must fit as well.
func (m menu) confirmationFits(w, h int) bool {
	if w < 17 || h < 4 || m.setup.expanded || m.setup.plan.conflict != "" {
		return false
	}
	rows, room := m.setupRows(w, h)
	return len(rows) <= room
}

// confirmationSeen lets a product plan be read in parts: it is approvable once
// its last row has been on screen. The laboratory still requires one frame.
func (m menu) confirmationSeen() bool {
	if !m.setup.product() {
		return m.confirmationFits(m.width, m.height)
	}
	return m.width >= 17 && m.height >= 4 && !m.setup.expanded && m.setup.plan.conflict == "" && !m.unread(m.setup.choices())
}

func (m menu) setupView(w, h int) string {
	if !m.setup.product() && m.setup.screen == "confirm" && !m.setup.expanded && !m.confirmationFits(w, h) {
		return warning.Render("Resize to confirm") + "\n" + strings.Join(layout.Wrap("D Details  N Cancel", w, lg.Width), "\n")
	}
	header := title.Render("ADAM-AI") + "  /  " + subtle.Render("PROJECT SETUP")
	if w < 30 {
		header = title.Render("ADAM-AI / SETUP")
	}
	if strings.HasPrefix(m.setup.screen, "wiz-") {
		header = title.Render("ADAM-AI") + "  /  " + subtle.Render("INSTALLATION")
		if w >= 60 {
			header += subtle.Render("  " + release)
		}
	}
	footer := m.footer(w, h)
	rows, room := m.setupRows(w, h)
	if len(rows) > room && !m.setup.expanded && h >= 6 {
		hint := subtle.Render("↑↓ Scroll")
		if m.setup.product() {
			hint = subtle.Render("PgUp/PgDn Scroll")
		}
		if lg.Width(header)+2+lg.Width(hint) <= w {
			header += "  " + hint
		} else {
			header = hint
		}
	}
	start := min(m.scroll, max(0, len(rows)-room))
	if m.activePicker() || m.setup.screen == "mcp-list" {
		for i, row := range rows {
			if strings.Contains(row, "> ") {
				start = max(0, i-room+1)
				break
			}
		}
	}
	body := strings.Join(rows[start:min(len(rows), start+room)], "\n")
	if h < 6 {
		return body + "\n" + footer
	}
	sep := "\n"
	if richView(w, h) {
		body = panel.Width(w).Render(body)
		sep = "\n\n"
	}
	return strings.Join([]string{header, body, footer}, sep)
}
