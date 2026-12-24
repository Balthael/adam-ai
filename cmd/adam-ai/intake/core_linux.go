package intake

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/planner"
)

const (
	coreID        model.ComponentID = "adam-core"
	coreRoutingID                   = "adam-core-routing"
	orchestration                   = "Orchestration"
)

var corePhases = routing.Phases()

// ValidModelReference checks native syntax only, not model availability.
func ValidModelReference(ref string) bool { return ref != "" && validNativeModel(ref) }

// CoreConfig contains local model preferences. Empty values inherit.
type CoreConfig struct {
	Common    string
	Overrides map[string]string
	// Document is only populated by the private binding resource, never
	// accepted as a routing preference or an operator input.
	Document *DocumentBinding `json:",omitempty"`
	// This plan input is persisted only in the private document binding.
	References DocumentReferencePolicy `json:"-"`
}

func (c CoreConfig) normalized() (CoreConfig, error) {
	if c.Document != nil {
		return CoreConfig{}, errors.New("document bindings are not routing preferences")
	}
	if !validNativeModel(c.Common) {
		return CoreConfig{}, errors.New("invalid common model; expected provider/model[#variant]")
	}
	out := CoreConfig{Common: c.Common, References: c.References}
	for phase := range c.Overrides {
		if !slices.Contains(corePhases[:], phase) {
			return CoreConfig{}, errors.New("unknown Core phase")
		}
	}
	for _, phase := range corePhases {
		ref := c.Overrides[phase]
		if !validNativeModel(ref) {
			return CoreConfig{}, fmt.Errorf("invalid model for %s; expected provider/model[#variant]", phase)
		}
		if ref != "" {
			if out.Overrides == nil {
				out.Overrides = make(map[string]string)
			}
			out.Overrides[phase] = ref
		}
	}
	return out, nil
}

func (c CoreConfig) document() (string, error) {
	normalized, err := c.normalized()
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(normalized)
	return string(b) + "\n", err
}

func (c CoreConfig) modelFor(phase string) string {
	return (routing.Preferences{Common: c.Common, Overrides: c.Overrides}).Preferred(phase)
}

// CorePlan describes the whole project bundle, including the local preferences
// dependency. Verified covers installed bytes and ownership, not host loading.
type CorePlan struct {
	Workspace, Conflict        string
	Present, Managed, Verified bool
	Lines                      []string
	Migrations                 []string

	config    CoreConfig
	remove    bool
	resources []Plan
	// Keep even absent public roles in the approval snapshot and recheck
	// their absence when verifying the result.
	publicRoles []Plan
	project     bool
	user        bool
	documentKey string
}

func (p CorePlan) Changes() bool {
	if p.Conflict != "" {
		return false
	}
	return slices.ContainsFunc(p.resources, Plan.Changes) || slices.ContainsFunc(p.publicRoles, Plan.Changes)
}

func (s Site) coreRouting(cfg CoreConfig) (Site, error) {
	body, err := cfg.document()
	s.resource = resource{id: coreRoutingID, name: "Core routing preferences", path: "core-preferences.json", body: body, localConfig: true}
	s.config, s.model = cfg, ""
	return s, err
}

func (s Site) coreSites(cfg CoreConfig) ([]Site, error) {
	// The required IDs are independent of catalog enumeration: a missing
	// catalog entry must fail resolution, not shrink the bundle.
	required := []model.ComponentID{
		core.EngagementIntakeID, core.EvidenceHandlingID, core.HypothesisID, core.FindingReviewID,
		core.OrchestratorID,
	}
	if s.production() {
		required = append(required, core.ScopeHandlingID)
	} else {
		required = append(required, core.AnalystID, core.ReviewerID)
	}
	required = append(required, coreRoutingID)
	adapter := map[model.ComponentID]resource{}
	var adapterIDs []model.ComponentID
	if s.production() {
		adapters := httpReviewResources()
		if s.project {
			adapters = append(documentResources(), adapters...)
		}
		for _, r := range adapters {
			id := model.ComponentID(r.id)
			adapterIDs = append(adapterIDs, id)
			adapter[id] = r
		}
	}
	required = append(required, adapterIDs...)
	dependencies := map[model.ComponentID][]model.ComponentID{coreID: required}
	sites := make(map[model.ComponentID]Site, len(required))
	for _, id := range required {
		selected := s
		var err error
		switch id {
		case core.EngagementIntakeID:
			selected.resource, selected.model = engagementIntake(), ""
		case core.ScopeHandlingID:
			selected.resource = resource{id: core.ScopeHandlingID, name: "Scope Handling",
				path: ".opencode/skills/" + core.ScopeHandlingID + "/SKILL.md", body: scopeHandling}
			selected.model = ""
		case coreRoutingID:
			selected, err = s.coreRouting(cfg)
		default:
			if r, ok := adapter[id]; ok {
				selected.resource = r
				break
			}
			var ref string
			if id == core.OrchestratorID {
				ref = cfg.modelFor(orchestration)
			}
			selected, err = s.ForResource(string(id), ref)
			selected.resource.documentProposal = s.project && id == core.OrchestratorID
			if s.production() && id == core.OrchestratorID {
				selected.resource.contextualSkills = true
				selected.resource.mcpTools = true
				selected.resource.workDrafts = selected.resource.documentProposal
				selected.resource.description = reviewDescription
				selected.resource.agent.Objective = reviewObjective
				selected.resource.body = projectReviewBody()
				if s.userRoot != "" {
					selected.resource.body = userReviewInstructions + "\n" + defensiveReview + "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
				}
				selected.resource.agent.Skills = append(slices.Clone(projectSkillIDs[:]), httpTransportID, cookieReviewID)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("required Core dependency %s: %w", id, err)
		}
		if s.userRoot != "" && strings.HasPrefix(selected.resource.path, ".opencode/skills/") {
			// Keep these skills registered by ID without adding their descriptions
			// to every other agent's advertised skill catalog. The flat form
			// has no supporting directory to expose to the model.
			selected.resource.path = ".opencode/skills/" + selected.resource.id + ".md"
			selected.resource.body = strings.Replace(selected.resource.body, "\nmetadata:\n", "\nmetadata:\n  opencode/autoinvoke: false\n", 1)
		}
		if s.userRoot != "" && selected.resource.id == httpReviewID {
			selected.resource.body = strings.Replace(httpReviewCommand, "your project instructions", "your Adam-Orchestrator instructions", 1)
		}
		var deps []model.ComponentID
		for _, skill := range selected.resource.agent.Skills {
			deps = append(deps, model.ComponentID(skill))
		}
		if id == core.OrchestratorID {
			deps = append(deps, coreRoutingID)
			if s.production() {
				for _, component := range adapterIDs {
					if !slices.Contains(deps, component) {
						deps = append(deps, component)
					}
				}
			} else {
				deps = append(deps, core.AnalystID, core.ReviewerID)
			}
		} else if selected.resource.id == documentServerID {
			// Publish the auto-discovered entry after supporting files.
			deps = append(deps, documentBindingID, documentPackageID, documentOperatorID, documentTUIID)
		}
		dependencies[id], sites[id] = deps, selected
	}
	resolved, err := planner.NewResolver(planner.NewGraph(dependencies)).Resolve(model.Selection{Components: []model.ComponentID{coreID}})
	if err != nil {
		return nil, err
	}
	ordered := make([]Site, 0, len(sites))
	for _, id := range resolved.OrderedComponents {
		if id != coreID {
			ordered = append(ordered, sites[id])
		}
	}
	return ordered, nil
}

func (s Site) PreviewCore(cfg CoreConfig, remove bool) (CorePlan, error) {
	if remove {
		// Removal only accepts the previously verified local receipt.
		cfg = CoreConfig{}
	}
	if cfg.References != "" && (!s.project || cfg.References != ReferencesOff && cfg.References != ReferencesOn) {
		return CorePlan{}, errors.New("document references require a project policy")
	}
	cfg, err := cfg.normalized()
	if err != nil {
		return CorePlan{}, err
	}
	sites, err := s.coreSites(cfg)
	if err != nil {
		return CorePlan{}, err
	}
	p := CorePlan{Workspace: s.workspace, Verified: len(sites) != 0, config: cfg, remove: remove, project: s.project, user: s.userRoot != ""}
	if p.user {
		p.Workspace = s.userRoot
	}
	for _, selected := range sites {
		part, err := selected.previewCorePart(remove, cfg.References)
		if err != nil {
			return CorePlan{}, err
		}
		o := part.Overview()
		// U9 never owned a manually installed HTTP shortcut. Retain its
		// snapshot for plan revalidation, but do not count it as a Core file
		// to remove. Existing receipts and incomplete withdrawals fail closed.
		if remove && selected.resource.id == httpReviewID && o.Present && !o.Managed &&
			!part.nodes[selected.receipt()].exists() && !part.withdrawal && part.Conflict == "existing file; never adopted" {
			part.Status, part.Conflict = "Unowned shortcut; preserve", ""
			p.resources = append(p.resources, part)
			continue
		}
		if !remove && o.Verified && !part.withdrawal && !part.migrating && part.preferenceMismatch &&
			(part.resource.localConfig || selected.resource.id == core.OrchestratorID) {
			part.migrating, part.Conflict = true, ""
			part.Status = "Update verified owned " + selected.resource.name
			p.Migrations = append(p.Migrations, part.Status)
		}
		if part.migrating && !part.preferenceMismatch {
			p.Migrations = append(p.Migrations, part.Status)
		}
		if part.document != nil {
			p.documentKey = part.document.Key
		}
		p.observe(part, o.Verified && !part.migrating)
		p.resources = append(p.resources, part)
		if !selected.resource.privateRole {
			continue
		}
		old, err := selected.previewPublicRole()
		if err != nil {
			return CorePlan{}, err
		}
		if old.managed != nil && old.Conflict == "" {
			switch {
			case part.managed != nil:
				old.Conflict = "public and private ownership records coexist; preserve both and review before migrating"
			case !remove && part.Conflict == "":
				p.Migrations = append(p.Migrations, fmt.Sprintf("%s: public %s -> private subagent; former model: %s",
					selected.resource.name, old.resource.nativeMode(), modelLabel(old.managed.Model)))
			}
		}
		p.observe(old, !old.Overview().Present && old.managed == nil)
		p.publicRoles = append(p.publicRoles, old)
	}
	p.checkDocumentCollision(remove)
	if p.user && !remove {
		s.checkUserConflicts(&p)
	}
	p.Lines = p.planLines()
	return p, nil
}

func coreReceiptConflict(part Plan, err error) (Plan, error) {
	if !errors.Is(err, errUnrecognizedReceipt) {
		return part, err
	}
	part.Conflict = "unrecognized ownership record; preserve and review before migrating"
	part.Status = "Ownership not verified"
	file, _, err := inspectPlanned(part.sitePaths[1], false, part.nodes)
	part.nodes[part.sitePaths[1]] = file
	return part, err
}

func (s Site) previewPublicRole() (Plan, error) {
	old := s.publicRole()
	part, err := old.Preview(true)
	if errors.Is(err, errUnrecognizedReceipt) {
		// Only the two shipped formats are candidates for retirement.
		old.resource.legacyPrimary = true
		part, err = old.Preview(true)
	}
	part, err = coreReceiptConflict(part, err)
	if err != nil || part.Conflict != "" || part.managed == nil {
		return part, err
	}
	if !part.Overview().Verified {
		part.Conflict = "public role cannot be verified; preserve it and its ownership record"
	} else {
		part.Status = "Withdraw verified public " + part.resource.nativeMode() + " definition and ownership record; former model: " +
			modelLabel(part.managed.Model)
	}
	return part, nil
}

func (p *CorePlan) observe(part Plan, complete bool) {
	o := part.Overview()
	p.Present = p.Present || o.Present
	p.Managed = p.Managed || o.Managed
	p.Verified = p.Verified && complete && part.Conflict == "" && !part.withdrawal
	if part.Conflict != "" && p.Conflict == "" {
		p.Conflict = part.resource.id + ": " + part.Conflict
	}
}

func (p CorePlan) planLines() []string {
	title := "Installation Plan"
	if p.remove {
		title = "Removal Plan"
	}
	lines := []string{title, "Host: OpenCode | Bundle: Adam-AI Core", "Workspace: " + p.Workspace}
	cfg := p.config
	for _, part := range p.resources {
		lines = append(lines, part.resource.name+": "+part.Status, "  Destination: "+part.sitePaths[1], "  Ownership record: "+part.sitePaths[2])
		if part.Conflict != "" {
			lines = append(lines, "  Conflict: "+part.Conflict)
		}
		if part.document != nil && !p.remove {
			lines = append(lines, "  Approved helper: "+part.document.Executable, "  Helper SHA-256: "+part.document.SHA256,
				"  Document data: "+part.document.Data,
				"  Engram references: "+string(part.document.ReferencePolicy()))
		}
		if p.remove && part.resource.id == coreRoutingID && part.managed != nil {
			cfg = *part.managed.Config
		}
	}
	for _, old := range p.publicRoles {
		if old.managed == nil && old.Conflict == "" {
			continue
		}
		lines = append(lines, old.resource.name+" (previous public layout): "+old.Status,
			"  Destination: "+old.sitePaths[1], "  Ownership record: "+old.sitePaths[2])
		if old.Conflict != "" {
			lines = append(lines, "  Conflict: "+old.Conflict)
		}
	}
	if p.Conflict != "" {
		return append(lines, "No changes allowed.")
	}
	if (p.project || p.user) && !p.remove {
		seen := make(map[string]bool)
		for _, part := range p.resources {
			for _, path := range part.dirs {
				if !part.nodes[path].exists() && !seen[path] {
					lines = append(lines, "Create private directory (0700): "+path)
					seen[path] = true
				}
			}
		}
	}
	if (p.project || p.user) && p.remove {
		seen := make(map[string]bool)
		for _, part := range p.resources {
			if part.managed == nil {
				continue
			}
			for _, path := range slices.Backward(part.dirs) {
				id, owned := part.managed.Directories[path]
				if owned && part.nodes[path].ID == id && !seen[path] {
					lines = append(lines, "Remove directory only if unchanged and empty: "+path)
					seen[path] = true
				}
			}
		}
	}
	lines = append(lines, "Common model: "+modelLabel(cfg.Common))
	for _, phase := range corePhases {
		lines = append(lines, phase+": "+modelLabel(cfg.modelFor(phase)))
	}
	if p.user {
		lines = append(lines, "User installation. Only Adam's agent declares a model and can request its seven documentary skills.",
			"No global instructions, document plugin, Engram access or changes to the host default. Project data stays separate.")
	} else if p.project {
		lines = append(lines, "Orchestration is a declared agent preference, not a session model change. No phase dispatch.",
			"Verify: exact definitions and project ownership records. OpenCode loading and model availability are separate checks.")
		if p.remove {
			lines = append(lines, "Preserve document evidence, receipts and reports.")
		} else {
			lines = append(lines, "OpenCode auto-discovers the server proposal and operator dialog in this project only.",
				"Adam may request a dialog; only the operator can select and confirm one synthetic document.",
				"The local dialog uses the measured helper through pipes; no document execution or model access.")
		}
	} else {
		lines = append(lines, "Only Orchestration is configured on a role; other phase routes are preferences, not active dispatch.",
			"Verify: all required files and receipts, and no former public role files or receipts; OpenCode loading and model availability are separate checks.")
	}
	if !p.Changes() {
		return append(lines, "No changes.")
	}
	if p.remove {
		return append(lines, "Backup: capture exact bytes of owned files and receipts in memory before withdrawal.",
			"Remove only unchanged owned resources; restore from snapshots if withdrawal or verification fails.")
	}
	if p.project {
		return append(lines, "Create absent files and update listed verified preferences. Back up exact owned bytes before updating.",
			"Compensate owned resources on failure. Shared state ancestors are never removed.")
	}
	return append(lines, "Backup: preserve verified dependencies; snapshot exact bytes before updating or withdrawing owned resources.",
		"Create absent resources, update listed owned dependencies, then withdraw any listed public roles; compensate changes on failure.")
}

// ReadCoreConfig returns only the preferences verified against their local
// ownership receipt. A never-installed (or removed) configuration inherits.
func (s Site) ReadCoreConfig() (CoreConfig, error) {
	selected, err := s.coreRouting(CoreConfig{})
	if err != nil {
		return CoreConfig{}, err
	}
	p, err := selected.Preview(true)
	if err != nil {
		return CoreConfig{}, err
	}
	if p.Conflict != "" {
		return CoreConfig{}, errors.New(p.Conflict)
	}
	if p.managed == nil {
		return CoreConfig{}, nil
	}
	if !p.Overview().Verified {
		return CoreConfig{}, errors.New("Core preferences are missing or not verified")
	}
	return p.managed.Config.normalized()
}

func (s Site) ApplyCore(p CorePlan, approved bool) error {
	if !approved {
		return errors.New("cancelled; no changes")
	}
	var dirs map[string]node
	if len(p.resources) != 0 {
		dirs = p.resources[0].nodes
	}
	s.documentKey = p.documentKey
	return s.withSiteLock(dirs, func() error {
		now, err := s.PreviewCore(p.config, p.remove)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(p, now) {
			return errors.New("plan changed; approval expired. Review a new plan")
		}
		if p.Conflict != "" {
			return errors.New(p.Conflict)
		}
		if !now.Changes() {
			return nil
		}
		return s.executeCore(now)
	})
}
