package main

import (
	"errors"
	"fmt"
	"slices"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/native"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

// The lab supplies a fixed host and project, not arbitrary paths or commands.
type agentSetup struct {
	workspace, memory string
	read              func() (routing.Preferences, error)
	review            func(routing.Preferences, bool) (setupPlan, error)
	catalog           func() ([]string, error)
	probe             hostCheck
	cfg               routing.Preferences
	options           []string
	field             string
	cursor, phase     int
}

func label(ref, inherited string) string {
	if ref == "" {
		return inherited
	}
	return ref
}

func (f *setupFlow) coreError(title string, err error) {
	f.show("result", title, err.Error(), "No approval is pending. Inspect the project before retrying.")
}

func (f *setupFlow) openCore(manage bool) {
	a := f.agents
	a.cfg = routing.Preferences{}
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
	if manage {
		f.corePreview(true, true)
		return
	}
	f.show("core-destination", "Start setup  /  Adam-AI Core",
		"Select installation destination", "Host: OpenCode  /  local isolated adapter",
		"Project: "+a.workspace, "This launcher exposes only this host/project pair.",
		"Model policy: "+label(a.cfg.Common, "Host default"),
		"No global configuration will be changed.")
}

func (f *setupFlow) coreHome() {
	a := f.agents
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
	f.show("core-model", "Model configuration  /  "+label(a.field, "Common model"),
		"Catalog: isolated OpenCode. Listed does not mean authenticated or tested.",
		"Variants appear only when reported by this host.", "")
	first := max(0, min(a.cursor-3, len(a.options)-7))
	for i := first; i < min(first+7, len(a.options)); i++ {
		inherited := "Host default"
		if a.field != "" {
			inherited = "Inherit common model"
		}
		prefix := "  "
		if i == a.cursor {
			prefix = "> "
		}
		f.lines = append(f.lines, prefix+label(a.options[i], inherited))
	}
	f.lines = append(f.lines, fmt.Sprintf("%d / %d", a.cursor+1, len(a.options)))
}

func (f *setupFlow) corePreview(remove, manage bool) {
	a := f.agents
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
		case p.managed || p.present:
			state = "Partial or conflicting Core installation."
		}
		f.show("manage", "Manage installation  /  Adam-AI Core", "Project: "+p.workspace, state,
			"Host loading is a separate check.", "Memory: "+a.memory, "t: Native tool diagnostics (passive)")
		if p.conflict != "" {
			f.lines = append(f.lines, "Conflict: "+p.conflict)
		}
		f.advanced = p.lines
		f.plan = p
		return
	}
	f.corePlan(p, remove, false)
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
		title += "  /  Human approval"
	}
	f.show(screen, title, "Adam-AI Core  /  OpenCode", "Project: "+p.workspace,
		action+" project definitions, routing preferences and ownership records.",
		"Shared project: Adam-Orchestrator is the only Adam agent.",
		"Private: Analyst and Reviewer. Only the approved recipient is loaded.",
		"Skills: Engagement Intake, Evidence Handling, Hypothesis Handling, Finding Review.",
		"Memory: "+a.memory+". No new MCP server.",
		"No external connections, model calls or transfers. No usage charge.",
		"No tools or free delegation. Unmanaged resources and host default are preserved.",
		"Backup and rollback apply to owned installation data only.")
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
		f.lines = append(f.lines, "No changes needed.")
	}
	if confirm {
		f.lines = append(f.lines, "Press Y to approve only this plan.")
	}
	f.plan = p
	f.remove = remove
	f.advanced = p.lines
}

func (f *setupFlow) coreKey(key string) bool {
	a := f.agents
	if a == nil || f.expanded {
		return false
	}
	switch f.screen {
	case "core-destination":
		if key != "select" {
			return false
		}
		f.coreHome()
	case "core-start":
		switch key {
		case "m":
			f.picker("")
		case "p":
			f.phases()
		case "select":
			f.corePreview(false, false)
		default:
			return false
		}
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
			if f.screen != "manage" {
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
		if key != "select" || !f.plan.actionable() {
			return false
		}
		f.corePlan(f.plan, f.remove, true)
	case "confirm":
		if key != "y" || !f.plan.actionable() {
			return false
		}
		apply := f.plan.apply
		f.plan = setupPlan{}
		if err := apply(); err != nil {
			f.coreError("Core operation not completed", err)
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
