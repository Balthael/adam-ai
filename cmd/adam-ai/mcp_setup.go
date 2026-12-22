package main

import (
	"context"
	"strings"
)

var integrationNames = []string{"Engram", "CodeGraph", "Playwright", "Burp Suite MCP", "Interactsh"}

type mcpRow struct {
	selected bool
	state    string
}

type mcpPanel struct {
	directory string
	rows      []mcpRow
	cursor    int
	apply     func(context.Context) []string
	check     func(context.Context) []string
	work      func(context.Context) []string
}

func (f *setupFlow) mcpList() {
	p := f.mcp
	f.show("mcp-list", "Project MCP integrations", "Project: "+p.directory,
		"Selection is not a connection or permission. Space toggles the focused item.")
	for i, row := range p.rows {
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
			f.openCore(false)
			return true
		case "v":
			p.work = p.check
			f.show("mcp-busy", "Checking status in the running OpenCode service…")
			return true
		case "select":
			var names []string
			for i, r := range p.rows {
				if r.selected {
					names = append(names, integrationNames[i])
				}
			}
			f.show("mcp-plan", "Review project MCP plan", "Project: "+p.directory, "Selected: "+strings.Join(names, ", "),
				"Download selected pinned vendor packages into private project storage. No sudo or package scripts.",
				"CodeGraph indexes this project in isolation. Playwright has no external network or project files.",
				"Add disabled native OpenCode entries; never replace existing settings. No connection or tool grant.",
				"Burp: inspect only. Interactsh: pending. Missing dependencies do not block other items.")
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
			f.show("mcp-busy", "Preparing project integrations…")
			return true
		case "back", "n":
			f.mcpList()
			return true
		}
	case "mcp-result":
		if key == "select" || key == "back" {
			f.openCore(false)
			return true
		}
	case "mcp-busy":
		return true
	}
	return false
}
