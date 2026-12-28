package intake

import _ "embed"

const (
	httpReviewID    = "adam-review-http-evidence"
	httpTransportID = "adam-http-transport-review"
	cookieReviewID  = "adam-cookie-attribute-review"
)

//go:embed commands/adam-review-http-evidence.md
var httpReviewCommand string

//go:embed project_core/http-evidence.md
var httpReviewInstructions string

//go:embed project_core/orchestrator.md
var projectReviewIntro string

//go:embed legacy/http-evidence-u10.md
var previousHTTPReview string

//go:embed legacy/user-orchestrator-preview-1.md
var previousUserIntro string

//go:embed legacy/project-orchestrator-preview-1.md
var previousProjectIntro string

//go:embed project_core/defensive-review.md
var defensiveReview string

// reviewObjective, reviewDescription and projectReviewBody belong to the
// contracts up to v0.1.6-preview.6, kept to recognize and upgrade them.
const reviewObjective = "Plan the engagement, inspect selected evidence within scope, and draft a report. Never execute the reviewed code."
const reviewDescription = "Plan scoped reviews and explain what the selected evidence supports."

func projectReviewBody() string {
	return projectReviewIntro + "\n" + projectInstructions + "\n" + defensiveReview + "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
}

//go:embed project_core/http-retest.md
var httpRetestInstructions string

//go:embed skills/adam-http-transport-review/SKILL.md
var httpTransportReview string

//go:embed skills/adam-cookie-attribute-review/SKILL.md
var cookieAttributeReview string

// Project-only native resources: the command is a second entry to the same
// procedure, not a separate agent or an executable capability.
func httpReviewResources() []resource {
	return []resource{
		{id: httpReviewID, name: "HTTP Evidence Review shortcut", path: ".opencode/commands/" + httpReviewID + ".md", body: httpReviewCommand},
		{id: httpTransportID, name: "HTTP Transport Review", path: ".opencode/skills/" + httpTransportID + "/SKILL.md", body: httpTransportReview},
		{id: cookieReviewID, name: "Cookie Attribute Review", path: ".opencode/skills/" + cookieReviewID + "/SKILL.md", body: cookieAttributeReview},
	}
}
