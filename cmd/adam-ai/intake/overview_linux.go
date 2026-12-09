package intake

import "slices"

// Overview is a read-only projection of the same snapshot as Lines and Apply.
// No filesystem access or second preview is needed to switch presentations.
type Overview struct {
	Workspace                  string
	Present, Managed, Verified bool

	ResourceID, Name, Description string
	Skills                        []string

	// Empty means no explicit model; InstalledModel applies only when Managed.
	RequestedModel, InstalledModel string
}

func (p Plan) Overview() Overview {
	file := p.nodes[p.sitePaths[1]]
	out := Overview{Workspace: p.sitePaths[0], Present: file.exists(), Managed: p.managed != nil,
		Verified: p.managed != nil && file == p.managed.File}
	if p.resource.id != id {
		out.ResourceID, out.Name, out.Description = p.resource.id, p.resource.name, p.resource.description
		out.Skills, out.RequestedModel = slices.Clone(p.resource.agent.Skills), p.model
		if p.managed != nil {
			out.InstalledModel = p.managed.Model
		}
	}
	return out
}
