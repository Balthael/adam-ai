package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/native"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

type agentSetup struct {
	fresh             func() *agentSetup // independent destination state for the guided installation
	permissions       func(project bool, approved []string) ([]string, error)
	openMCP           func() (*mcpPanel, error)
	openUserMCP       func() (*mcpPanel, error)
	openPlugin        func() (*mcpPanel, error)
	browserProxy      func() (string, bool, error) // saved Playwright route
	mcpNotice         string
	workspace, memory string
	home              string
	read              func() (routing.Preferences, error)
	review            func(routing.Preferences, bool) (setupPlan, error)
	catalog           func() ([]string, error)
	probe             hostCheck
	cfg               routing.Preferences
	options           []string
	field             string
	cursor, phase     int
	selectProject     func() (string, error)
	selectUser        func() (string, error)
	userScope         bool
	discover          func(context.Context, string) ([]string, error)
	request           *catalogRequest
	query, status     string
	projectRecovery   func(error) []string
	detected          []string // last successful snapshot for plan validation
	pickerModels      []string // only fresh options for this open picker
	manageProject     bool
	readReferences    func() (bool, error)
	references        bool
}

func (a *agentSetup) referenceStatus() string {
	if a.references {
		return "ON"
	}
	return "OFF"
}

func label(ref, inherited string) string {
	if ref == "" {
		return inherited
	}
	return ref
}

func (f *setupFlow) coreError(title string, err error) {
	if recovery := f.agents.projectRecovery; recovery != nil {
		if lines := recovery(err); len(lines) != 0 {
			f.show("result", append([]string{title}, lines...)...)
			return
		}
	}
	f.show("result", title, err.Error(), "No approval is pending. Inspect the project before retrying.")
}

func (f *setupFlow) openCore(manage bool) {
	f.mcp = nil
	f.agents.mcpNotice = ""
	a := f.agents
	if a.selectProject != nil {
		a.detected = nil
		a.read, a.review = nil, nil
		a.manageProject = manage
		a.userScope = false
		f.show("core-host", "Adam-AI Core", "Select compatible host", "Host: OpenCode  /  V2 definitions",
			"Only owned resources can be changed. Adam will not start OpenCode.",
			"Use OpenCode V2 to load the definitions; no client or provider is installed.")
		return
	}
	f.readCore(manage)
	if f.screen == "result" || manage {
		return
	}
	f.show("core-destination", "Start setup  /  Adam-AI Core",
		"Select installation destination", "Host: OpenCode  /  local isolated adapter",
		"Project: "+a.workspace, "This launcher exposes only this host/project pair.",
		"Model policy: "+label(a.cfg.Common, "Host default"),
		"No global configuration will be changed.")
}

func (f *setupFlow) readCore(manage bool) {
	a := f.agents
	a.cfg = routing.Preferences{}
	a.references = false
	if a.read != nil {
		cfg, err := a.read()
		if err != nil && !manage {
			f.coreError("Core configuration unavailable", err)
			return
		}
		if err == nil {
			a.cfg = cfg
		}
	}
	if !manage && a.readReferences != nil {
		var err error
		a.references, err = a.readReferences()
		if err != nil {
			f.coreError("Project reference policy unavailable", err)
			return
		}
	}
	if manage {
		f.corePreview(true, true)
	}
}

func (f *setupFlow) coreHome() {
	a := f.agents
	if a.selectProject != nil {
		location, references := "Project: "+a.workspace, "Engram references: "+a.referenceStatus()
		if a.userScope {
			location, references = "User: "+a.workspace, "User MCP: Engram, CodeGraph, Playwright, Burp, Interactsh (enabled; only Adam, asking per call)."
		}
		f.show("core-start", "Advanced setup  /  Adam-AI Core", "Host: OpenCode V2  /  "+location,
			"Common model: "+label(a.cfg.Common, "Host default"),
			fmt.Sprintf("Phase overrides: %d  /  other phases inherit", len(a.cfg.Overrides)),
			references,
			"Open a model selector to search the running local OpenCode catalog.",
			"Orchestration sets the agent preference; other phases do not dispatch work.")
		return
	}
	f.show("core-start", "Start setup  /  Adam-AI Core", "Host: OpenCode  /  Isolated Linux laboratory",
		"Project: "+a.workspace, "Shared project: Adam-Orchestrator", "",
		"Common model: "+label(a.cfg.Common, "Host default"),
		fmt.Sprintf("Phase overrides: %d  /  other phases inherit", len(a.cfg.Overrides)),
		"", "Core resolves its own dependencies. No separate component selection.",
		"Installation does not allow tool use, evidence transfer or model costs.")
}

func (f *setupFlow) phases() {
	a := f.agents
	f.show("core-phases", "Model configuration  /  Phase preferences", "Routing is independent of domain. No phase grants permissions.", "")
	for i, phase := range routing.Phases() {
		prefix := "  "
		if i == a.phase {
			prefix = "> "
		}
		s := prefix + phase + "  /  " + label(a.cfg.Overrides[phase], "Inherit common")
		if routing.Reserved(phase) {
			s += "  [reserved, no execution]"
		}
		f.lines = append(f.lines, s)
	}
}

func (f *setupFlow) picker(field string) {
	a := f.agents
	if a.discover != nil {
		ctx, cancel := context.WithCancel(context.Background())
		dir := a.workspace
		if a.userScope {
			dir = ""
		}
		a.request = &catalogRequest{ctx: ctx, cancel: cancel, directory: dir}
		a.field, a.query, a.status = field, "", "Detecting models in the running local OpenCode service…"
		a.pickerModels = nil
		f.filterModels()
		return
	}
	if a.catalog == nil {
		f.coreError("Model catalog unavailable", errors.New("No verified OpenCode integration. No model was substituted."))
		return
	}
	refs, err := a.catalog()
	if err != nil {
		f.coreError("Model catalog unavailable", err)
		return
	}
	a.field = field
	a.options = append([]string{""}, refs...)
	current := a.cfg.Common
	if field != "" {
		current = a.cfg.Overrides[field]
	}
	a.cursor = max(0, slices.Index(a.options, current))
	f.modelOptions()
}

func (f *setupFlow) modelOptions() {
	a := f.agents
	source := "Catalog: isolated OpenCode. Listed does not mean authenticated or tested."
	variants := "Variants appear only when reported by this host."
	f.show("core-model", "Model configuration  /  "+label(a.field, "Common model"), source, variants, "")
	if a.discover != nil {
		f.show("core-model", "Model preference  /  "+label(a.field, "Common model"), a.status,
			"Configured: "+label(a.selectedModel(), a.inheritance()), "Search: "+a.query)
		if a.query != "" && len(a.options) == 1 && len(a.pickerModels) > 0 {
			f.lines = append(f.lines, "No matching models.")
		}
	}
	first := max(0, min(a.cursor-3, len(a.options)-7))
	for i := first; i < min(first+7, len(a.options)); i++ {
		prefix := "  "
		if i == a.cursor {
			prefix = "> "
		}
		f.lines = append(f.lines, prefix+label(a.options[i], a.inheritance()))
	}
	f.lines = append(f.lines, fmt.Sprintf("%d / %d", a.cursor+1, len(a.options)))
}

func (a *agentSetup) selectedModel() string {
	if a.field != "" {
		return a.cfg.Overrides[a.field]
	}
	return a.cfg.Common
}

func (a *agentSetup) inheritance() string {
	if a.field != "" {
		return "Inherit common model"
	}
	return "Host default"
}

func (f *setupFlow) filterModels() {
	a := f.agents
	a.options = []string{""}
	q := strings.ToLower(a.query)
	for _, ref := range a.pickerModels {
		if strings.Contains(strings.ToLower(ref), q) {
			a.options = append(a.options, ref)
		}
	}
	a.cursor = max(0, slices.Index(a.options, a.selectedModel()))
	if q != "" && len(a.options) > 1 {
		a.cursor = 1
	}
	f.modelOptions()
}

func (f *setupFlow) corePreview(remove, manage bool) {
	a := f.agents
	if a.review == nil {
		return
	}
	p, err := a.review(a.cfg, remove)
	if err != nil {
		f.coreError("Core plan unavailable", err)
		return
	}
	if manage {
		state := "No managed Core installation."
		switch {
		case p.verified:
			state = "All required managed files verified."
		case p.managed || p.present || (a.selectProject != nil && p.conflict != ""):
			state = "Partial or conflicting Core installation."
		}
		f.show("manage", "Manage installation  /  Adam-AI Core", "Project: "+p.workspace, state,
			"Host loading is a separate check.")
		if a.userScope {
			f.lines[1] = "User: " + p.workspace
		}
		if a.selectProject == nil {
			f.lines = append(f.lines, "Memory: "+a.memory, "t: Native tool diagnostics (passive)")
		}
		if p.conflict != "" {
			f.lines = append(f.lines, "Conflict: "+p.conflict)
		}
		f.advanced = p.lines
		f.plan = p
		return
	}
	if a.userScope && !remove && a.openUserMCP != nil && (f.mcp == nil || !f.mcp.global) {
		panel, err := a.openUserMCP()
		if err != nil {
			a.mcpNotice = "User MCP unavailable: " + err.Error() + ". Core is a separate operation."
		} else {
			a.mcpNotice = ""
			f.mcp = panel
		}
	}
	f.corePlan(p, remove, false)
}

func (f *setupFlow) loadUserMCP() bool {
	p, err := f.agents.openUserMCP()
	if err != nil {
		f.coreError("User MCP settings unavailable", err)
		return false
	}
	f.mcp = p
	f.agents.mcpNotice = ""
	return true
}

func (f *setupFlow) corePlan(p setupPlan, remove, confirm bool) {
	a := f.agents
	title := "Installation Plan"
	action := "Install or reconcile"
	if remove {
		title = "Removal Plan"
		action = "Remove owned"
	}
	screen := "plan"
	if confirm {
		screen = "confirm"
		if a.selectProject == nil {
			title += "  /  Human approval"
		} else {
			title = "Human approval  /  " + title
		}
	}
	private := "Private: Analyst and Reviewer. Only the approved recipient is loaded."
	memory := "Memory: " + a.memory + ". No new MCP server."
	skills := "Skills: Engagement Intake, Evidence Handling, Hypothesis Handling, Finding Review."
	access := "No tools or free delegation. Unmanaged resources and host default are preserved."
	network := "No external connections, model calls or transfers. No usage charge."
	if a.selectProject != nil {
		private = "Internal roles are not installed or dispatched."
		skills = "Core skills: Engagement Intake, Scope Handling, Evidence Handling, Hypothesis Handling, Finding Review. Ten web testing skills and Scan Tools."
		access = "Tools: native skill (five Core + two HTTP + ten web IDs + Scan Tools only); inert document proposals; your terminal, asking before each command except its scanners inside an assessment you approve. No delegation."
		memory = "Engram references: " + a.referenceStatus() + " for future confirmations only."
		if remove {
			memory = "Engram reference access stops. Stored references stay in place."
			access = "Removal grants no tools or delegation."
		}
	}
	scope, shared := "Project", "Shared project: Adam-Orchestrator is the only Adam agent."
	if a.userScope {
		scope = "User"
		shared = "Available across projects: Adam-Orchestrator (not the default agent)."
		memory = "Project documents and Engram references are not accessed."
		access = "Core keeps its documentary skills and current permissions. No operational tool grants."
		if !remove && f.mcp != nil && f.mcp.global {
			network = "Core runs offline. Missing selected MCP packages are downloaded from pinned public vendor URLs."
		}
	}
	f.show(screen, title, "Adam-AI Core  /  OpenCode", scope+": "+p.workspace,
		action+" definitions, routing preferences and ownership records.",
		shared,
		private,
		skills,
		memory,
		network,
		access)
	if a.selectProject != nil {
		f.lines = append(f.lines, "HTTP Evidence Review: transport policy, cookie attributes and before/after comparison.",
			"Natural-language requests or /adam-review-http-evidence. No live HTTP requests.",
			"Unmanaged resources and host default are preserved.")
	}
	f.lines = append(f.lines, "Backup and rollback apply to owned installation data only.")
	if !remove {
		f.lines = append(f.lines, p.migrations...)
		f.lines = append(f.lines, "Common model: "+label(a.cfg.Common, "Host default"))
		for _, phase := range routing.Phases() {
			if ref := a.cfg.Overrides[phase]; ref != "" {
				f.lines = append(f.lines, phase+": "+ref)
			}
		}
		f.lines = append(f.lines, "Phase routing: preference only; autonomous dispatch blocked.")
	} else {
		f.lines = append(f.lines, "Evidence, engagements and Engram data stay in place.")
	}
	if p.conflict != "" {
		f.lines = append(f.lines, "Conflict: "+p.conflict)
	} else if !p.actionable() {
		if a.userScope && !remove && f.mcp != nil && f.mcp.global {
			f.lines = append(f.lines, "Core: no changes needed.")
		} else {
			f.lines = append(f.lines, "No changes needed.")
		}
	}
	if confirm {
		approve := "Press Y to approve only this plan."
		if f.product() {
			approve = "Choose Install or Confirm to approve only this plan."
		}
		f.lines = append(f.lines, approve)
	}
	f.plan = p
	f.remove = remove
	if a.userScope && !remove && a.mcpNotice != "" {
		f.lines = append(f.lines, a.mcpNotice)
	}
	if a.userScope && !remove && f.mcp != nil && f.mcp.global {
		f.lines = append(f.lines, "User MCP selection: "+strings.Join(f.mcp.selectedNames(), ", "),
			"Install selected pinned packages once; register them enabled, with a guard plugin. Other agents are denied; Adam asks per call.",
			"OpenCode connects them at startup: project memory and index open per project; Interactsh uses the network.")
		for i, row := range f.mcp.rows {
			if row.selected {
				f.lines = append(f.lines, integrationNames[i]+": "+row.state)
			}
		}
	}
	f.advanced = p.lines
}

func (f *setupFlow) coreKey(key string) bool {
	a := f.agents
	if a == nil || f.expanded {
		return false
	}
	if f.wizardKey(key) || f.mcpKey(key) {
		return true
	}
	switch f.screen {
	case "core-host":
		if key == "t" && !a.manageProject && a.openMCP != nil {
			p, err := a.openMCP()
			if err != nil {
				f.coreError("Project integrations unavailable", err)
				return true
			}
			f.mcp = p
			f.mcpList()
			return true
		}
		if key != "select" {
			return false
		}
		if a.selectUser != nil {
			f.show("core-scope", "Adam-AI Core", "Select installation destination",
				"Global (current user): make Adam available across projects.",
				"Advanced: install or manage Core in the current project only.")
			return true
		}
		f.projectDestination()
	case "core-scope":
		switch key {
		case "select":
			path, err := a.selectUser()
			if err != nil {
				f.coreError("User destination unavailable", err)
				return true
			}
			a.workspace, a.userScope = path, true
			f.readCore(a.manageProject)
			if !a.manageProject && f.screen != "result" {
				f.coreHome()
			}
		case "p":
			f.projectDestination()
		default:
			return false
		}
	case "core-destination":
		if key != "select" {
			return false
		}
		if a.selectProject != nil {
			f.readCore(a.manageProject)
			if a.manageProject || f.screen == "result" {
				return true
			}
		}
		f.coreHome()
	case "core-start":
		switch key {
		case "t":
			if !a.userScope || a.openUserMCP == nil {
				return false
			}
			if (f.mcp != nil && f.mcp.global) || f.loadUserMCP() {
				f.mcpList()
			}
		case "i":
			if a.selectProject == nil {
				return false
			}
			f.show("burp-preparation", "Burp Suite MCP  /  Preparation guide",
				"Adam registers PortSwigger's extension endpoint for the user: "+burpEndpoint+". Core needs no Burp installation.",
				"Install it in Burp (Community or Professional): Extensions > BApp Store > MCP Server > Install.",
				"Then open Burp's MCP tab and check Enabled. Keep the default host and port, or edit the registered URL.",
				"Open Burp before OpenCode, or reconnect adam_user_burp from /mcps.",
				"Each call asks you in OpenCode. Burp asks again before sending requests or reading history; keep that on.",
				"Burp Professional also ships a built-in MCP with a token per agent; Adam does not configure it.",
				"Work now: ask Adam about HttpOnly with a redacted Set-Cookie field, or HSTS with the scheme and selected header.",
				"Upstream: PortSwigger/mcp-server on GitHub. This guide does not test the connection.")
		case "e":
			if a.selectProject == nil || a.userScope {
				return false
			}
			a.references = !a.references
			f.coreHome()
		case "m":
			f.picker("")
		case "p":
			f.phases()
		case "select":
			f.corePreview(false, false)
		default:
			return false
		}
	case "burp-preparation":
		if key != "back" {
			return false
		}
		f.coreHome()
	case "core-phases":
		n := len(routing.Phases())
		switch key {
		case "up":
			a.phase = (a.phase + n - 1) % n
			f.phases()
		case "down":
			a.phase = (a.phase + 1) % n
			f.phases()
		case "select":
			f.picker(routing.Phases()[a.phase])
		case "back":
			f.coreHome()
		default:
			return false
		}
	case "core-model":
		n := len(a.options)
		switch key {
		case "up":
			a.cursor = (a.cursor + n - 1) % n
			f.modelOptions()
		case "down":
			a.cursor = (a.cursor + 1) % n
			f.modelOptions()
		case "select":
			a.cancelCatalog()
			ref := a.options[a.cursor]
			if a.field == "" {
				a.cfg.Common = ref
				f.coreHome()
			} else {
				if a.cfg.Overrides == nil {
					a.cfg.Overrides = map[string]string{}
				}
				if ref == "" {
					delete(a.cfg.Overrides, a.field)
				} else {
					a.cfg.Overrides[a.field] = ref
				}
				f.phases()
			}
		case "back":
			a.cancelCatalog()
			if a.field == "" {
				f.coreHome()
			} else {
				f.phases()
			}
		default:
			return false
		}
	case "manage", "verify", "result":
		switch key {
		case "t":
			if f.screen == "manage" && a.userScope && a.openUserMCP != nil {
				if f.loadUserMCP() {
					f.mcpList()
				}
				return true
			}
			if f.screen != "manage" || a.selectProject != nil {
				return false
			}
			f.show("verify", native.Diagnostics()...)
		case "r":
			if f.screen == "manage" && f.plan.actionable() {
				f.corePreview(true, false)
			} else {
				return false
			}
		case "v":
			f.corePreview(true, true)
		case "h":
			if a.selectProject != nil {
				return false
			}
			if a.probe == nil {
				f.coreError("Native check unavailable", errors.New("No private host verifier."))
				break
			}
			var lines []string
			for _, id := range []string{"adam-orchestrator", "adam-analyst", "adam-reviewer"} {
				v, err := a.probe(id, nil)
				if err != nil {
					f.coreError("Native check not verified", err)
					return true
				}
				lines = append(lines, id+": "+v)
			}
			f.show("verify", append([]string{"Native verification  /  isolated projection"}, lines...)...)
		default:
			return false
		}
	case "plan":
		if key != "select" || (!f.plan.actionable() && !f.hasUserMCP()) {
			return false
		}
		f.corePlan(f.plan, f.remove, true)
	case "confirm":
		if key != "y" || (!f.plan.actionable() && !f.hasUserMCP()) {
			return false
		}
		apply := f.plan.apply
		userMCP := f.hasUserMCP()
		f.plan = setupPlan{}
		if apply != nil {
			if err := apply(); err != nil {
				f.coreError("Core operation not completed", err)
				return true
			}
		}
		if userMCP {
			f.mcp.work = f.mcp.apply
			f.show("mcp-busy", "Core verified. Preparing user MCP registrations…")
			return true
		}
		if f.remove {
			f.show("result", "Removal complete", "Owned Core installation removed. Engagements, Evidence and memory preserved.")
		} else {
			f.show("result", "Installation complete", "Required files verified. Host loading is a separate check.",
				"Select Adam-Orchestrator in OpenCode. Host default unchanged.", "Configured preferences do not authorize inference.")
		}
	default:
		return false
	}
	return true
}

func (f *setupFlow) projectDestination() {
	a := f.agents
	path, err := a.selectProject()
	if err != nil {
		f.coreError("Project destination unavailable", err)
		return
	}
	a.workspace, a.userScope = path, false
	f.show("core-destination", "Adam-AI Core", "Select installation destination",
		"Project: "+path, "To choose a different project, run Adam from that directory.",
		"No global configuration will be changed.")
}

func (a *agentSetup) cancelCatalog() {
	if a.request != nil {
		a.request.cancel()
		a.request = nil
	}
}
