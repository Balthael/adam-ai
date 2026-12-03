package catalog

// AdamCorePreview is descriptive only. It does not enroll components in the
// upstream installer, dependency graph, or any host's configuration.
func AdamCorePreview() []Component {
	return []Component{
		{ID: "engagement-intake", Name: "Engagement Intake"},
		{ID: "scope-permissions", Name: "Scope y permisos"},
		{ID: "analyst", Name: "Analyst"},
		{ID: "reviewer", Name: "Reviewer"},
		{ID: "core-skills", Name: "Skills Core"},
		{ID: "engram", Name: "Memoria Engram"},
		{ID: "evidence-review", Name: "Evidence Review"},
	}
}
