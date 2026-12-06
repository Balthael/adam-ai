package main

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

const (
	nameField = iota
	clientField
	objectiveField
	refField
	includeField
	excludeField
	allowField
	denyField
	startField
	endField
	restrictField
	limitField
	approvalField
	workStartField
	workEndField
	fieldCount
)

var fieldNames = [fieldCount]string{"Name", "Client", "Objective", "Authorization reference", "Include", "Exclude", "Allowed methods", "Prohibited methods", "Start (UTC)", "End (UTC)", "Restrictions", "Declared limits", "Pending approvals", "Work starts", "Work ends"}

type engagementForm struct {
	id     string
	fields [fieldCount]string
}

func sampleForm(now time.Time) engagementForm {
	return engagementForm{"lab-" + strings.ToLower(rand.Text()), [fieldCount]string{
		nameField: "Inventory review", clientField: "Example Lab", objectiveField: "Review synthetic inventory",
		refField: "DEMO-ONLY", includeField: "app.example, 192.0.2.0/24", excludeField: "192.0.2.8", allowField: "review",
		startField: now.UTC().Truncate(time.Minute).Format(time.RFC3339), endField: now.UTC().Add(time.Hour).Truncate(time.Minute).Format(time.RFC3339),
	}}
}
func splitEntries(raw string) []string {
	if raw == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	for i, v := range parts {
		parts[i] = strings.TrimSpace(v)
	}
	return parts
}

func displayTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func (f engagementForm) build(now time.Time) (core.Engagement, error) {
	v := f.fields
	sc, err := core.NewScope(splitEntries(v[includeField]), splitEntries(v[excludeField]))
	if err != nil {
		return core.Engagement{}, err
	}
	var dates [4]time.Time
	for i, field := range []int{startField, endField, workStartField, workEndField} {
		if i >= 2 && v[field] == "" {
			dates[i] = dates[i-2]
			continue
		}
		t, err := core.ParseTimestamp(v[field])
		if err != nil {
			return core.Engagement{}, fmt.Errorf("%s: %w", fieldNames[field], err)
		}
		dates[i] = t
	}
	e := core.Engagement{ID: f.id, Name: v[nameField], Client: v[clientField], Objectives: v[objectiveField], Reference: v[refField], Authorization: "absent", Status: "draft",
		Window: core.Window{Start: dates[0], End: dates[1]}, Created: now.UTC(), Updated: now.UTC(), Scope: sc,
		Rules: core.Rules{Allowed: splitEntries(v[allowField]), Prohibited: splitEntries(v[denyField]), Restrictions: splitEntries(v[restrictField]), Limits: splitEntries(v[limitField]), Approvals: splitEntries(v[approvalField]), Work: core.Window{Start: dates[2], End: dates[3]}}}
	return e, e.Validate()
}
func targets(v []core.Target) string {
	out := make([]string, len(v))
	for i, t := range v {
		out[i] = t.Value
	}
	return values(out)
}
func values(v []string) string {
	if len(v) == 0 {
		return "(none)"
	}
	return strings.Join(v, ", ")
}
func describe(e core.Engagement) []string {
	window := func(w core.Window) string {
		return displayTime(w.Start) + " to " + displayTime(w.End)
	}
	ref := e.Reference
	if ref == "" {
		ref = "(none)"
	}
	return []string{e.Name + "  /  " + e.Client, "Objective: " + e.Objectives, "Reference: " + ref,
		"Include: " + targets(e.Scope.Include), "Exclude: " + targets(e.Scope.Exclude), "Allowed methods: " + values(e.Rules.Allowed),
		"Prohibited methods: " + values(e.Rules.Prohibited), "Engagement: " + window(e.Window), "Work: " + window(e.Rules.Work),
		"Restrictions: " + values(e.Rules.Restrictions), "Limits: " + values(e.Rules.Limits), "Pending approvals: " + values(e.Rules.Approvals)}
}
