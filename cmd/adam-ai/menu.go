package main

import (
	"context"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/internal/catalog"
)

var options = [...]string{"Start installation", "Advanced setup", "Manage installation", "Advanced diagnostics", "About", "Quit"}

// Zero is the main page; the numbered detail pages have no action callbacks.
type menu struct {
	page, cursor, scroll int
	width, height        int
	observed             observation
	setup                setupFlow
	eng                  engagementFlow
}

func (menu) Init() tea.Cmd { return nil }

type catalogRequest struct {
	ctx       context.Context
	cancel    context.CancelFunc
	directory string
	started   bool
}

type catalogResult struct {
	request *catalogRequest
	refs    []string
	err     error
}

type mcpResult struct {
	panel *mcpPanel
	lines []string
}

func (m *menu) activePicker() bool {
	return m.setup.screen == "core-model" && m.setup.agents != nil && m.setup.agents.discover != nil
}

func (m *menu) searchModels(text string) {
	a := m.setup.agents
	for _, r := range text {
		if len(a.query) >= 120 {
			break
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) || strings.ContainsRune(" -_/.#:+", r) {
			a.query += string(r)
		}
	}
	m.setup.filterModels()
}

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case wizardTick:
		if m.setup.screen != "wiz-install" || v.w != m.setup.wiz {
			return m, nil
		}
		m.setup.wizardProgress()
		if m.setup.screen == "wiz-install" {
			return m, v.w.next()
		}
	case mcpResult:
		if m.setup.screen == "mcp-busy" && v.panel == m.setup.mcp {
			m.setup.show("mcp-result", v.lines...)
		}
	case catalogResult:
		if !m.activePicker() || m.setup.agents.request != v.request {
			return m, nil // a cancelled or superseded picker
		}
		a := m.setup.agents
		a.cancelCatalog()
		if v.err == nil {
			a.detected, a.pickerModels = v.refs, v.refs
		}
		switch {
		case v.err != nil:
			a.status = "Catalog unavailable. Keep inheritance or reopen to retry."
		case len(v.refs) == 0:
			a.status = "No models reported yet. Keep inheritance or reopen to retry."
		default:
			scope := "selected project"
			if a.userScope {
				scope = "service default location"
			}
			a.status = "OpenCode: " + scope + ". Listed models are not proof of access."
		}
		m.setup.filterModels()
	case tea.WindowSizeMsg:
		if visualReview(m.eng.screen) && (v.Width != m.width || v.Height != m.height) {
			m.eng.show(m.eng.screen)
		}
		if m.setup.product() && m.setup.readFirst() && (v.Width != m.width || v.Height != m.height) {
			m.scroll = 0 // Rows moved: read the plan again before approving it.
		}
		m.width, m.height = max(1, v.Width), max(1, v.Height)
	case tea.PasteMsg:
		if m.eng.editing() {
			m.eng.appendText(v.Content)
		} else if m.activePicker() {
			m.searchModels(v.Content)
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
		if m.activePicker() {
			a := m.setup.agents
			switch {
			case action == "backspace":
				q := []rune(a.query)
				if len(q) > 0 {
					a.query = string(q[:len(q)-1])
				}
				m.setup.filterModels()
				return m, nil
			case action == "ctrl+u":
				a.query = ""
				m.setup.filterModels()
				return m, nil
			case v.Text != "":
				m.searchModels(v.Text) // q, b, j, k and digits are search input here
				return m, nil
			}
		}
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
		if m.setup.screen == "wiz-install" && action == "quit" {
			m.setup.wiz.stop()
			return m, nil
		}
		if m.page != 0 {
			chosen, handled := m.choiceKey(action)
			if handled {
				m.clampScroll()
				return m, nil
			}
			if chosen != "" {
				action = chosen
			}
		}
		if m.input(action) {
			if m.setup.agents != nil {
				m.setup.agents.cancelCatalog()
			}
			return m, tea.Quit
		}
	}
	if w := m.setup.wiz; m.setup.screen == "wiz-install" && !w.started {
		m.setup.wizardProgress()
		return m, w.begin()
	}
	if p := m.setup.mcp; m.setup.screen == "mcp-busy" && p != nil && p.work != nil {
		run := p.work
		p.work = nil
		return m, func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), wizardLimit)
			defer cancel()
			return mcpResult{p, run(ctx)}
		}
	}
	if m.activePicker() {
		a := m.setup.agents
		if req := a.request; req != nil && !req.started {
			req.started = true
			discover := a.discover
			return m, func() tea.Msg {
				refs, err := discover(req.ctx, req.directory)
				return catalogResult{req, refs, err}
			}
		}
	}
	m.clampScroll()
	return m, nil
}

func (m *menu) clampScroll() {
	if m.page != 0 && m.scroll > 0 {
		rows, room := m.detailRows(m.observed, m.width, m.height)
		m.scroll = min(m.scroll, max(0, len(rows)-room))
	}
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
	case "wiz-home":
		m.page, m.scroll = 0, 0
		m.setup.show("")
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
				if (m.setup.screen == "confirm" || m.setup.product() && m.setup.readFirst()) && (key == "y" || key == "Y") && !m.confirmationSeen() {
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
		case "Start installation":
			m.setup.hostMissing = !m.observed.found
			if m.setup.agents != nil && m.setup.agents.fresh != nil {
				m.setup.wizardStart()
			}
		case "Start setup", "Advanced setup", "Manage installation":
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
		return []string{options[1], "", "Host: OpenCode", "No configurable installation is available. Nothing will be written."}
	case 3:
		return []string{options[2], "", "No project installation has been verified.", "Only files owned by Adam may be changed."}
	case 4:
		return append([]string{options[3], ""}, o.details(2)[2:]...)
	case 5:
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
