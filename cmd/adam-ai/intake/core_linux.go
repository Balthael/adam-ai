package intake

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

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

// CoreConfig contains local model preferences. Empty values inherit.
type CoreConfig struct {
	Common    string
	Overrides map[string]string
}

func (c CoreConfig) normalized() (CoreConfig, error) {
	if !validNativeModel(c.Common) {
		return CoreConfig{}, errors.New("invalid common model; expected provider/model[#variant]")
	}
	out := CoreConfig{Common: c.Common}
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
	return routing.Preferences(c).Preferred(phase)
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
		core.OrchestratorID, core.AnalystID, core.ReviewerID, coreRoutingID,
	}
	dependencies := map[model.ComponentID][]model.ComponentID{coreID: required}
	sites := make(map[model.ComponentID]Site, len(required))
	for _, id := range required {
		selected := s
		var err error
		switch id {
		case core.EngagementIntakeID:
			selected.resource, selected.model = engagementIntake(), ""
		case coreRoutingID:
			selected, err = s.coreRouting(cfg)
		default:
			var ref string
			if id == core.OrchestratorID {
				ref = cfg.modelFor(orchestration)
			}
			selected, err = s.ForResource(string(id), ref)
		}
		if err != nil {
			return nil, fmt.Errorf("required Core dependency %s: %w", id, err)
		}
		var deps []model.ComponentID
		for _, skill := range selected.resource.agent.Skills {
			deps = append(deps, model.ComponentID(skill))
		}
		if id == core.OrchestratorID {
			deps = append(deps, coreRoutingID, core.AnalystID, core.ReviewerID)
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
	cfg, err := cfg.normalized()
	if err != nil {
		return CorePlan{}, err
	}
	sites, err := s.coreSites(cfg)
	if err != nil {
		return CorePlan{}, err
	}
	p := CorePlan{Workspace: s.workspace, Verified: len(sites) != 0, config: cfg, remove: remove}
	for _, selected := range sites {
		part, err := coreReceiptConflict(selected.Preview(remove))
		if err != nil {
			return CorePlan{}, err
		}
		o := part.Overview()
		if !remove && o.Verified && !part.withdrawal && !part.migrating && part.preferenceMismatch &&
			(part.resource.localConfig || selected.resource.id == core.OrchestratorID) {
			part.migrating, part.Conflict = true, ""
			part.Status = "Update verified owned " + selected.resource.name
			p.Migrations = append(p.Migrations, part.Status)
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
	p.Lines = p.planLines()
	return p, nil
}

func coreReceiptConflict(part Plan, err error) (Plan, error) {
	if !errors.Is(err, errUnrecognizedReceipt) {
		return part, err
	}
	part.Conflict = "unrecognized ownership record; preserve and review before migrating"
	part.Status = "Ownership not verified"
	file, _, err := inspect(part.sitePaths[1], false, false)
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
		if p.remove && part.resource.localConfig && part.managed != nil {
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
	lines = append(lines, "Common model: "+modelLabel(cfg.Common))
	for _, phase := range corePhases {
		lines = append(lines, phase+": "+modelLabel(cfg.modelFor(phase)))
	}
	lines = append(lines, "Only Orchestration is configured on a role; other phase routes are preferences, not active dispatch.",
		"Verify: all required files and receipts, and no former public role files or receipts; OpenCode loading and model availability are separate checks.")
	if !p.Changes() {
		return append(lines, "No changes.")
	}
	if p.remove {
		return append(lines, "Backup: capture exact bytes of owned files and receipts in memory before withdrawal.",
			"Remove only unchanged owned resources; restore from snapshots if withdrawal or verification fails.")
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
	return s.withLabLock(func() error {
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
