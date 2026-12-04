package intake

// Overview is a read-only projection of the same snapshot as Lines and Apply.
// No filesystem access or second preview is needed to switch presentations.
type Overview struct {
	Workspace                  string
	Present, Managed, Verified bool
}

func (p Plan) Overview() Overview {
	file := p.nodes[p.sitePaths[1]]
	return Overview{Workspace: p.sitePaths[0], Present: file.exists(), Managed: p.managed != nil,
		Verified: p.managed != nil && file == p.managed.File}
}
