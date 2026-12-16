package main

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/gentleman-programming/gentle-ai/v5/internal/catalog"
)

var options = [...]string{"Configure ecosystem", "Manage installation", "Advanced diagnostics", "About", "Quit"}

// Zero is the main page; the numbered detail pages have no action callbacks.
type menu struct {
	page, cursor, scroll int
	width, height        int
	observed             observation
	setup                setupFlow
	eng                  engagementFlow
}

func (menu) Init() tea.Cmd { return nil }

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		if visualReview(m.eng.screen) && (v.Width != m.width || v.Height != m.height) {
			m.eng.show(m.eng.screen)
		}
		m.width, m.height = max(1, v.Width), max(1, v.Height)
	case tea.PasteMsg:
		if m.eng.editing() {
			m.eng.appendText(v.Content)
		} else if m.setup.screen == "core-catalog" {
			m.setup.pasteCatalog(v.Content)
			m.scroll = 0
		}
	case tea.KeyPressMsg:
		if m.eng.screen != "" {
			if m.eng.key(v, m.width, m.height) {
				return m, tea.Quit
			}
			if m.eng.screen == "" {
				m.page, m.scroll = 0, 0
			}
			return m, nil
		}
		action := v.String()
		switch {
		case key.Matches(v, keys.quit):
			action = "quit"
		case key.Matches(v, keys.back):
			action = "back"
		case key.Matches(v, keys.up):
			action = "up"
		case key.Matches(v, keys.down):
			action = "down"
		case key.Matches(v, keys.open):
			action = "select"
		}
		if m.input(action) {
			return m, tea.Quit
		}
	}
	if m.page != 0 && m.scroll > 0 {
		rows, room := m.detailRows(m.observed, m.width, m.height)
		m.scroll = min(m.scroll, max(0, len(rows)-room))
	}
	return m, nil
}

func (m menu) View() tea.View {
	var content, title string
	if visualReview(m.eng.screen) {
		content, title = m.eng.frame(m.width, m.height)
	} else {
		content = m.view(m.observed, m.width, m.height)
	}
	v := tea.NewView(content)
	v.WindowTitle = title
	v.AltScreen = true
	return v
}

func (m *menu) input(key string) (quit bool) {
	if (key == "up" || key == "down" || key == "back") && m.setup.coreKey(key) {
		m.scroll = 0
		return false
	}
	switch key {
	case "quit":
		return true
	case "back":
		if m.setup.expanded {
			m.setup.expanded = false
			m.scroll = 0
			return false
		}
		m.page, m.scroll = 0, 0
		m.setup.show("")
	case "up", "down":
		delta := 1
		if key == "up" {
			delta = -1
		}
		if m.page == 0 {
			m.cursor = (m.cursor + delta + len(m.names())) % len(m.names())
		} else {
			m.scroll = max(0, m.scroll+delta)
		}
	default:
		if m.page != 0 {
			if m.setup.screen != "" {
				if m.setup.screen == "confirm" && (key == "y" || key == "Y") && !m.confirmationFits(m.width, m.height) {
					return false
				}
				if !m.setup.expanded && (m.setup.screen == "result" || m.setup.screen == "verify") && key == "select" {
					m.page, m.scroll = 0, 0
					m.setup.show("")
					return false
				}
				m.setup.input(key)
				m.scroll = 0
			}
			return false
		}
		if len(key) == 1 && key[0] >= '1' && int(key[0]-'1') < len(m.names()) {
			m.cursor = int(key[0] - '1')
		} else if key != "select" {
			return false
		}
		if m.cursor == len(m.names())-1 {
			return true
		}
		m.page, m.scroll = m.cursor+1, 0
		switch m.names()[m.cursor] {
		case "Engagements":
			m.eng.list()
		case "Start setup", "Configure ecosystem", "Manage installation":
			if m.setup.agents != nil || m.setup.review != nil {
				m.setup.open(m.names()[m.cursor] == "Manage installation")
			}
		}
	}
	return false
}

// Installation and operations are separate surfaces. Product diagnostics
// observe the environment; they never enter an engagement or dispatch a tool.
func (m menu) detailContent(o observation) []string {
	if m.setup.review != nil {
		return o.details(m.page)
	}
	switch m.page {
	case 1:
		return []string{options[0], "", "Host: OpenCode", o.clientStatus(), "No project installation plan is available. Nothing will be written."}
	case 2:
		return []string{options[1], "", "No project installation has been verified.", "Only files owned by Adam may be changed."}
	case 3:
		return append([]string{options[2], ""}, o.details(2)[2:]...)
	case 4:
		return o.details(5)
	}
	return nil
}

func (o observation) clientStatus() string {
	if o.found {
		return "OpenCode: found in PATH"
	}
	return "OpenCode: not found in PATH"
}

// Translate labels, not profile membership. Unknown entries retain their
// catalogue label; neither interface gets to add components to Core.
func englishLabel(c catalog.Component) string {
	switch c.ID {
	case "scope-permissions":
		return "Scope and permissions"
	case "core-skills":
		return "Core skills"
	case "engram":
		return "Engram memory"
	default:
		return c.Name
	}
}

func (o observation) details(page int) []string {
	switch page {
	case 1, 4:
		title := "Core setup preview"
		if page == 4 {
			title = "Security profiles / Core"
		}
		lines := []string{title, "", "Planned components (not verified as installed):"}
		for _, c := range o.core {
			lines = append(lines, "  - "+englishLabel(c))
		}
		return append(lines, "", "No installation plan is executed. Scope is not enforced.", "Project installation is unavailable outside the isolated test lab.")
	case 2:
		return []string{"Environment check", "", "OS: Linux", "Architecture: " + o.platform.Arch,
			"Distribution: " + o.platform.Distribution, o.clientStatus(), "", "Passive observation only; no programs executed."}
	case 3:
		return []string{"AI clients", "", o.clientStatus(), "", "Version, compatibility and integration are not verified."}
	case 5:
		return []string{"About ADAM-AI", "", "Agentic Pentesting Environment Configurator", "Development build / MIT License",
			"Technical upstream: Gentle AI v5.0.0 (Gentleman Programming).", "", "Scope-first. Evidence-first. Human-controlled.",
			"These are design principles, not operational security controls."}
	}
	return nil
}
