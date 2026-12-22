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

func projectReviewBody() string {
	return projectReviewIntro + "\n" + projectInstructions + "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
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
