package main

import "strings"

// The view never receives a general filesystem writer. Only a reviewed
// plan can produce a single-use confirmation action for this screen.
type setupPlan struct {
	kind                       string
	lines, inspection          []string
	migrations                 []string
	updated, added             []string // files by name
	current                    int      // files that need no change
	workspace, conflict        string
	present, managed, verified bool
	apply                      func() error
}

func (p setupPlan) actionable() bool { return p.apply != nil && p.conflict == "" }

type setupFlow struct {
	wiz         *wizard
	choice      int // focused row on product screens
	hostMissing bool
	mcp         *mcpPanel
	agents      *agentSetup
	review      func(remove bool) (setupPlan, error)
	screen      string
	lines       []string
	plan        setupPlan
	remove      bool
	expanded    bool
	advanced    []string
}

func (f *setupFlow) show(screen string, lines ...string) {
	if f.screen != screen {
		f.choice = 0
	}
	f.screen = screen
	f.lines = lines
	f.plan = setupPlan{}
	f.advanced = nil
	f.expanded = false
}

const component = "Engagement Intake  /  Skill"
const description = "Organize authorization, targets and work windows before an engagement."

func (p setupPlan) state() string {
	switch {
	case p.verified:
		return "File verified"
	case p.managed && !p.present:
		return "Attention: the managed " + p.noun() + " file is missing."
	case p.managed:
		return "Attention: the installed file no longer matches. It will be preserved."
	case p.present:
		return "Unmanaged file present. It will not be adopted or overwritten."
	default:
		return "Not installed"
	}
}

func (p setupPlan) noun() string {
	if p.kind == "agent" {
		return "agent"
	}
	return "skill"
}

func (p setupPlan) notice() string {
	switch p.conflict {
	case "existing file; never adopted":
		return "Conflict: a file already exists for this " + p.noun() + ". Adam will leave it unchanged."
	case "file changed or replaced; preserved":
		return "Conflict: the " + p.noun() + " file was edited or replaced. Adam will preserve it."
	case "review removal of stale ownership first":
		return "Conflict: the managed " + p.noun() + " file is missing. Review its removal in Manage installation."
	}
	if strings.HasPrefix(p.conflict, "preserved withdrawal resource:") {
		return "Conflict: an earlier removal is incomplete. Nothing will be overwritten."
	}
	if p.conflict != "" {
		return "Conflict: " + p.conflict
	}
	return "No conflicts. Existing settings will not be overwritten."
}

func (p setupPlan) change(remove bool) string {
	switch {
	case p.conflict != "":
		return "No changes allowed."
	case remove && p.managed && !p.present:
		return "Clean up this installation entry; the " + p.noun() + " file is already missing."
	case remove && p.managed:
		return "Remove this " + p.noun() + " and its installation entry. Other project files stay."
	case remove:
		return "Nothing managed here to remove."
	case p.managed:
		return "Already installed. No changes needed."
	default:
		return "Add one project " + p.noun() + " and create its local installation record."
	}
}
func (f *setupFlow) open(manage bool) {
	if f.agents != nil {
		f.openCore(manage)
		return
	}
	if manage {
		f.inspect(true)
		return
	}
	f.show("choose", "Select component", "> Engagement Intake  /  Skill  /  OpenCode", "Enter: review details. All other Core components are unavailable.")
}
func (f *setupFlow) inspect(manage bool) {
	p, err := f.review(manage)
	if err != nil {
		f.problem("Inspection unavailable", err)
		return
	}
	title, screen := "Verification result", "verify"
	if manage {
		title, screen = "Manage installation", "manage"
	}
	label := component
	if p.managed {
		label = "Managed: " + label
	}
	f.show(screen, title, "OpenCode  /  Project installation", "Workspace: "+p.workspace, "", label, p.state(), "OpenCode loading: not verified.")
	if p.conflict != "" {
		f.lines = append(f.lines, "", p.notice())
	}
	f.plan = p
	f.advanced = append(append([]string{}, p.inspection...), "", "Plan for this snapshot (not applied):")
	f.advanced = append(f.advanced, p.lines...)
}
func (f *setupFlow) preview(remove bool) {
	p, err := f.review(remove)
	if err != nil {
		f.problem("Plan unavailable", err)
		return
	}
	f.planView(p, remove, false)
}
func (f *setupFlow) problem(title string, err error) {
	f.show("result", title, component, "This workspace could not be checked safely.", "No changes made. See details before retrying.")
	f.advanced = []string{err.Error()}
}
func (f *setupFlow) planView(p setupPlan, remove, confirm bool) {
	title, screen := "Installation Plan", "plan"
	if remove {
		title = "Removal Plan"
	}
	if confirm {
		screen = "confirm"
		if remove {
			title = "Removal confirmation"
		} else {
			title = "Approve installation?"
		}
	}
	f.show(screen, title, "OpenCode  /  Project installation", "Workspace: "+p.workspace, "", component, description, "", p.change(remove), p.notice())
	if !remove && p.conflict == "" {
		f.lines = append(f.lines, "Removable from Manage installation.")
	}
	if !remove {
		f.lines = append(f.lines, "OpenCode loading: not verified.")
	}
	if remove && p.managed && !p.present {
		f.lines = append(f.lines, "Attention: only the remaining installation entry can be removed.")
	}
	if confirm {
		// Leave secondary description and recovery information on the plan
		// and detail screens. Everything here must fit together to approve.
		f.lines = []string{title, component, "OpenCode  /  Project installation", "Workspace: " + p.workspace, p.change(remove), p.notice()}
		if !remove {
			f.lines = append(f.lines, "OpenCode loading: not verified.")
		}
	}
	if confirm {
		f.lines = append(f.lines, "Press Y to approve only the changes shown.")
	}
	f.plan = p
	f.remove = remove
	f.advanced = p.lines
}
func (f *setupFlow) input(key string) {
	key = strings.ToLower(key)
	if f.expanded {
		return
	}
	if f.coreKey(key) {
		return
	}
	if key == "d" && len(f.advanced) > 0 {
		f.expanded = true
		return
	}
	switch {
	case key == "n" && (f.screen == "confirm" || f.screen == "plan"):
		f.show("result", "Cancelled", "Nothing changed.")
	case f.screen == "choose" && key == "select":
		f.show("details", "Skill details", "Engagement Intake / 1.0", "Collect authorization, objectives, allowed targets, exclusions, restrictions, rules and work windows.", "Text only. No tools, credentials, connections or scope enforcement.", "Enter: preview installation plan  |  b: back")
	case f.screen == "details" && key == "select":
		f.preview(false)
	case f.screen == "manage" && key == "r" && f.plan.actionable():
		f.preview(true)
	case f.screen == "plan" && key == "select" && f.plan.actionable():
		f.planView(f.plan, f.remove, true)
	case f.screen == "confirm" && key == "y" && f.plan.actionable():
		p := f.plan
		apply := p.apply
		f.plan = setupPlan{}
		if err := apply(); err != nil {
			failed := "Failed: " + strings.Split(component, "  /  ")[0]
			f.show("result", "Not completed", failed, "Completion not verified. Check the current state before retrying.", "Any partial changes require a fresh plan.")
			if err.Error() == "plan changed; approval expired. Review a new plan" {
				f.lines = []string{"Not completed", failed, "The plan changed. Nothing was applied.", "Review a new plan before trying again."}
			}
			f.advanced = append([]string{err.Error(), "", "Plan before applying:"}, p.lines...)
			return
		}
		if f.remove {
			outcome := "Removed from this project."
			if !p.present {
				outcome = "The " + p.noun() + " was already missing. Its installation entry was removed."
			}
			f.show("result", "Removal complete", component, outcome, "Other project files and settings were preserved.")
		} else {
			f.show("result", "Installation complete", "Installed: "+component, "File verified. Existing settings were preserved.", "OpenCode loading: not verified.")
		}
		f.advanced = append(append([]string{}, f.lines...), "", "Plan approved before applying:")
		f.advanced = append(f.advanced, p.lines...)
	case (f.screen == "result" && len(f.advanced) > 0 || f.screen == "manage" || f.screen == "verify") && key == "v":
		f.inspect(false)
	}
}
func (m menu) names() []string {
	if m.setup.review != nil {
		if m.eng.store != nil {
			return []string{"Start setup", "Environment check", "AI clients", "Security profiles", "About", "Manage installation", "Engagements", "Quit"}
		}
		return []string{"Start setup", "Environment check", "AI clients", "Security profiles", "About", "Manage installation", "Quit"}
	}
	return options[:]
}
func (m menu) contextText() string {
	if m.setup.review == nil {
		return [...]string{
			"Choose components, review them and install Adam with its MCP servers.",
			"Models, project-only installation and other options.",
			"Inspect the installation and manage only resources owned by Adam.",
			"Inspect platform and client detection without changing the project.",
			"Read about Adam and its technical upstream.",
			"Return to your terminal.",
		}[m.cursor]
	}
	if m.eng.store != nil {
		switch m.names()[m.cursor] {
		case "Engagements":
			return "Create a local engagement and check a sample target without running tools."
		case "Quit":
			return "Return to your terminal."
		}
	}
	if m.setup.review != nil {
		switch m.cursor {
		case 0:
			if m.setup.agents != nil {
				return "Set a common model, optionally customize phases, and review Adam-AI Core for this project."
			}
			return "Review one project skill and approve a reversible installation."
		case 5:
			return "Inspect ownership, verify the file or review a removal."
		case 6:
			return "Return to your terminal."
		}
	}
	return contexts[m.cursor]
}
