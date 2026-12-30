package main

import (
	"context"
	"strings"
)

var integrationNames = []string{"Engram", "CodeGraph", "Playwright", "Burp Suite MCP", "Interactsh"}

type mcpRow struct {
	selected bool
	ready    bool // nothing to download
	state    string
}

type mcpPanel struct {
	global    bool
	directory string
	rows      []mcpRow
	aliases   []string
	cursor    int
	apply     func(context.Context) []string
	check     func(context.Context) []string
	work      func(context.Context) []string

	step    func(i int, state, detail string)        // optional progress
	load    func(i int, part float64, detail string) // the same inside a download
	guard   string                                   // what is planned, then done, with the plugin
	refused string                                   // why the plugin could not be installed
	refresh func() error                             // updates only the plugin
	changed bool                                     // something was installed, registered or set
	updated bool                                     // something of an earlier version was replaced
	failed  string                                   // why nothing was registered
	missing string                                   // host dependency the operator must install
	kept    []string                                 // registrations left as they were
	proxy   *bool                                    // send Playwright through Burp; nil keeps the saved choice
}

func (p *mcpPanel) selectedNames() []string {
	var out []string
	for i, r := range p.rows {
		if r.selected {
			out = append(out, integrationNames[i])
		}
	}
	return out
}

func (f *setupFlow) hasUserMCP() bool {
	return f.agents != nil && f.agents.userScope && !f.remove && f.mcp != nil && f.mcp.global && len(f.mcp.selectedNames()) != 0 && f.plan.conflict == ""
}

func (f *setupFlow) mcpList() {
	p := f.mcp
	f.show("mcp-list", "Project MCP integrations", "Project: "+p.directory,
		"Selected servers connect when OpenCode starts. Space toggles the focused item.")
	if p.global {
		f.lines[0] = "User MCP integrations"
		f.lines[1] = "User: " + p.directory
	}
	if f.product() {
		f.lines[2] = "Selected servers connect when OpenCode starts. Enter turns one on or off."
	}
	for i, row := range p.rows {
		if f.product() {
			break // The rows are choices there.
		}
		mark := "[ ]"
		if row.selected {
			mark = "[x]"
		}
		cursor := "  "
		if i == p.cursor {
			cursor = "> "
		}
		f.lines = append(f.lines, cursor+mark+" "+integrationNames[i]+" — "+row.state)
	}
	if len(p.aliases) != 0 {
		f.lines = append(f.lines, "Native registration IDs in inspected settings (names do not verify the vendor):")
		f.lines = append(f.lines, p.aliases...)
	}
}

func (f *setupFlow) mcpKey(key string) bool {
	switch f.screen {
	case "mcp-list":
		p := f.mcp
		switch key {
		case "up":
			p.cursor = (p.cursor + len(p.rows) - 1) % len(p.rows)
		case "down":
			p.cursor = (p.cursor + 1) % len(p.rows)
		case "space", " ":
			p.rows[p.cursor].selected = !p.rows[p.cursor].selected
		case "back":
			if p.global {
				if f.agents.manageProject {
					f.corePreview(true, true)
				} else {
					f.coreHome()
				}
			} else {
				f.openCore(false)
			}
			return true
		case "v":
			p.work = p.check
			f.show("mcp-busy", "Checking status in the running OpenCode service…")
			return true
		case "select":
			if p.global && !f.agents.manageProject {
				f.corePreview(false, false)
				return true
			}
			names := p.selectedNames()
			f.show("mcp-plan", "Review project MCP plan", "Project: "+p.directory, "Selected: "+strings.Join(names, ", "),
				"Download selected pinned vendor packages into private project storage. No sudo or package scripts.",
				"CodeGraph indexes this project in isolation. Playwright has no external network or project files.",
				"Register enabled native OpenCode entries; never replace edited settings.",
				"Every agent is denied their tools except Adam, which asks you per call. Missing dependencies do not block other items.")
			if p.global {
				f.lines[0] = "Review user MCP plan"
				f.lines[1] = "User: " + p.directory
				f.lines[3] = "Download selected pinned packages once per user. Keep working data private per project."
				f.lines[4] = "CodeGraph indexes each project in isolation. Playwright opens a visible browser with network access."
				f.lines = append(f.lines, "Interactsh: community server with internet access and public oast.* hosts unless you set INTERACTSH_SERVER.",
					"Burp: registers "+burpEndpoint+"; install the extension inside Burp.")
			}
			return true
		default:
			return false
		}
		f.mcpList()
		return true
	case "mcp-plan":
		switch key {
		case "y":
			f.mcp.work = f.mcp.apply
			message := "Preparing project integrations…"
			if f.mcp.global {
				message = "Preparing user integrations…"
			}
			f.show("mcp-busy", message)
			return true
		case "back", "n":
			f.mcpList()
			return true
		}
	case "mcp-result":
		if key == "select" || key == "back" {
			if f.mcp.global {
				f.mcp = nil
				if f.agents.manageProject {
					f.corePreview(true, true)
				} else {
					f.coreHome()
				}
			} else {
				f.openCore(false)
			}
			return true
		}
	case "mcp-busy":
		return true
	}
	return false
}
