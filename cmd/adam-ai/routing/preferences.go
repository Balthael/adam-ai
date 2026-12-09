// Package routing describes preferences, never an execution capability.
package routing

import (
	"fmt"
	"slices"
)

func Phases() []string {
	return []string{"Orchestration", "Reconnaissance", "Enumeration", "Vulnerability Analysis",
		"Exploitation", "Post-Exploitation", "Validation & Review", "Reporting"}
}

func Reserved(phase string) bool { return phase == "Exploitation" || phase == "Post-Exploitation" }

type Preferences struct {
	Common    string
	Overrides map[string]string
}

// Preferred is used to display or persist intent. Only Resolve verifies it.
func (p Preferences) Preferred(phase string) string {
	if ref := p.Overrides[phase]; ref != "" {
		return ref
	}
	return p.Common
}

// Resolve returns "" only for host inheritance. Explicit references must
// match the current catalog, including the variant; never downgrade them.
func (p Preferences) Resolve(phase string, catalog []string) (string, error) {
	if !slices.Contains(Phases(), phase) {
		return "", fmt.Errorf("unknown phase %q", phase)
	}
	ref := p.Preferred(phase)
	if ref != "" && !slices.Contains(catalog, ref) {
		return "", fmt.Errorf("%s: selected model or variant is no longer advertised", phase)
	}
	return ref, nil
}

func (p Preferences) Validate(catalog []string) error {
	if p.Common != "" && !slices.Contains(catalog, p.Common) {
		return fmt.Errorf("common model or variant is no longer advertised")
	}
	for phase := range p.Overrides {
		if _, err := p.Resolve(phase, catalog); err != nil {
			return err
		}
	}
	return nil
}
