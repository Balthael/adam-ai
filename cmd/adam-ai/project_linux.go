package main

import (
	"errors"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

func projectSetup(cwd func() (string, error), home, state string) *agentSetup {
	a := &agentSetup{projectRecovery: projectDirectoryRecovery, discover: activeCatalog(home, state)}
	a.selectProject = func() (string, error) {
		path, err := cwd()
		if err != nil {
			return "", errors.New("current directory is unavailable; start Adam from the intended project")
		}
		site, err := intake.NewProjectSite(path, home, state)
		if err != nil {
			return "", err
		}
		site = site.WithDocumentData(os.Getenv("XDG_DATA_HOME"))
		a.read = func() (routing.Preferences, error) {
			cfg, err := site.ReadCoreConfig()
			return routing.Preferences{Common: cfg.Common, Overrides: cfg.Overrides}, err
		}
		a.readReferences = site.ReadDocumentReferences
		a.review = coreReview(site, func(cfg routing.Preferences) error {
			if err := cfg.Validate(a.detected); err != nil {
				old, oldErr := site.ReadCoreConfig()
				on, policyErr := site.ReadDocumentReferences()
				if oldErr == nil && policyErr == nil && on != a.references &&
					old.Common == cfg.Common && maps.Equal(old.Overrides, cfg.Overrides) {
					return nil // A policy-only update does not select a model.
				}
				return errors.New("explicit models must match the detected OpenCode catalog; reopen the model selector or choose inheritance")
			}
			return nil
		}, func() intake.DocumentReferencePolicy { return intake.DocumentReferencePolicy(a.referenceStatus()) })
		return path, nil
	}
	return a
}

// Product setup resolves cwd only when the operator selects the advanced
// project destination. Both scopes retain the same plan approval boundary.
func ecosystemSetup(cwd func() (string, error), home, config, state string) *agentSetup {
	a := projectSetup(cwd, home, state)
	a.openUserMCP = func() (*mcpPanel, error) {
		site, e := intake.NewUserSite(home, config, state)
		if e != nil {
			return nil, e
		}
		exe, e := site.TrustedExecutable()
		if e != nil {
			return nil, e
		}
		return inspectUserMCP(home, config, os.Getenv("XDG_DATA_HOME"), state, exe, cwd, publicArchive)
	}
	a.openMCP = func() (*mcpPanel, error) {
		dir, err := cwd()
		if err != nil {
			return nil, err
		}
		return inspectMCP(dir, home, state)
	}
	a.selectUser = func() (string, error) {
		site, err := intake.NewUserSite(home, config, state)
		if err != nil {
			return "", err
		}
		a.read = func() (routing.Preferences, error) {
			cfg, err := site.ReadCoreConfig()
			return routing.Preferences{Common: cfg.Common, Overrides: cfg.Overrides}, err
		}
		a.readReferences = nil
		a.review = coreReview(site, func(cfg routing.Preferences) error {
			if old, err := a.read(); err == nil && cfg.Common == old.Common && maps.Equal(cfg.Overrides, old.Overrides) {
				return nil
			}
			return cfg.Validate(a.detected)
		}, nil)
		return site.UserConfigRoot(), nil
	}
	return a
}

func projectDirectoryRecovery(err error) []string {
	var dir *intake.ProjectDirectoryError
	if !errors.As(err, &dir) {
		return nil
	}
	lines := []string{"Unsafe " + dir.Area + " path: " + dir.Path, "Cause: " + dir.Reason + "."}
	switch dir.Area {
	case "user configuration":
		lines = append(lines, "Review the reported user configuration path and its parents.",
			"Changing projects cannot repair a user configuration path.")
	case "HOME":
		lines = append(lines, "Changing projects alone will not fix HOME.",
			"Quit Adam and relaunch with a private HOME under trusted ancestors.")
	case "state", "workspace and state":
		lines = append(lines, "Quit Adam. Use a private XDG_STATE_HOME outside the project,",
			"under trusted ancestors, then run adam-ai again.")
		if dir.Area == "workspace and state" {
			lines = append(lines, "The project also needs a private copy under trusted ancestors.")
		}
	default:
		lines = append(lines, "Use another private copy of the project under trusted ancestors.",
			"Quit Adam, cd to that copy, then run adam-ai again.")
	}
	if dir.ReviewPermissions {
		lines = append(lines, "Only if the reported directory is exclusively yours:",
			"review and restrict its permissions before retrying.",
			"Changing only the final directory will not fix an unsafe ancestor.")
	}
	return append(lines, "Adam does not copy the project or change directory permissions.", "No sudo is needed.")
}

const maxCatalogBytes = 8 << 20

type modelSnapshot struct {
	Location struct{ Directory string }
	Data     []struct {
		ID, ProviderID, ModelID string
		Enabled                 *bool
		Capabilities            struct{ Tools *bool }
		Variants                []struct{ ID string }
	}
}

func (snapshot modelSnapshot) references() ([]string, error) {
	invalid := errors.New("invalid OpenCode V2 model metadata; nothing imported")
	if snapshot.Data == nil {
		return nil, invalid
	}
	var refs []string
	seen := make(map[string]bool, len(snapshot.Data))
	for _, model := range snapshot.Data {
		if model.ProviderID == "" || model.ID == "" || model.ModelID == "" || model.Enabled == nil || model.Capabilities.Tools == nil {
			return nil, invalid
		}
		ref := model.ProviderID + "/" + model.ID
		if strings.ContainsAny(model.ProviderID, "/#") || strings.Contains(model.ID, "#") || !intake.ValidModelReference(ref) {
			return nil, errors.New("unsafe model identifier; nothing imported")
		}
		if seen[ref] {
			return nil, errors.New("duplicate model identifier; nothing imported")
		}
		seen[ref] = true
		if !*model.Enabled {
			continue
		}
		refs = append(refs, ref)
		for _, variant := range model.Variants {
			full := ref + "#" + variant.ID
			if !intake.ValidModelReference(full) {
				return nil, errors.New("unsafe variant identifier; nothing imported")
			}
			refs = append(refs, full)
		}
	}
	if len(refs) == 0 {
		return nil, nil
	}
	slices.Sort(refs)
	return slices.Compact(refs), nil
}
