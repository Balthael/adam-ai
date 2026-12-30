package intake

import (
	"embed"
	"slices"
)

// webSkills holds one procedure per file, loaded by the agent only when its
// question arises. They grant no tool: each call still asks the operator.
//
//go:embed skills/adam-web-*/SKILL.md skills/adam-scan-tools/SKILL.md
var webSkills embed.FS

// webInstructions closed the contract of v0.1.6-preview.5 and .6. It is kept to
// recognize and upgrade those definitions. Do not edit it.
//
//go:embed project_core/web-assessment.md
var webInstructions string

var webSkillNames = [...]struct{ id, name string }{
	{"adam-web-assessment", "Web Assessment"},
	{"adam-web-recon", "Web Recon"},
	{"adam-web-authentication", "Web Authentication"},
	{"adam-web-token-review", "Web Token Review"},
	{"adam-web-access-control", "Web Access Control"},
	{"adam-web-injection", "Web Injection"},
	{"adam-web-server-side", "Web Server Side"},
	{"adam-web-client-side", "Web Client Side"},
	{"adam-web-business-logic", "Web Business Logic"},
	{"adam-web-configuration", "Web Configuration"},
	{scanToolsID, "Scan Tools"},
}

const scanToolsID = "adam-scan-tools"

func webSkillResources() []resource {
	var out []resource
	for _, skill := range webSkillNames {
		path := "skills/" + skill.id + "/SKILL.md"
		body, err := webSkills.ReadFile(path)
		if err != nil {
			panic(err) // required build asset, not a runtime option
		}
		out = append(out, resource{id: skill.id, name: skill.name, path: ".opencode/" + path, body: string(body)})
	}
	return out
}

// documentarySkillIDs are the ones every release before the web skills had.
func documentarySkillIDs() []string {
	return append(slices.Clone(projectSkillIDs[:]), httpTransportID, cookieReviewID)
}

func productionSkillIDs() []string {
	ids := documentarySkillIDs()
	for _, skill := range webSkillNames {
		ids = append(ids, skill.id)
	}
	return ids
}

// releasedSkillIDs are the ones of v0.1.6-preview.5 to .10.
func releasedSkillIDs() []string {
	return slices.DeleteFunc(productionSkillIDs(), func(id string) bool { return id == scanToolsID })
}

// userReviewBody is the user contract up to v0.1.6-preview.4.
func userReviewBody() string {
	return userReviewInstructions + "\n" + defensiveReview + "\n" + httpReviewInstructions + "\n" + httpRetestInstructions
}
