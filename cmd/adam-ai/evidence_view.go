package main

import (
	"fmt"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

var evidenceFields = [...]string{"Workspace file", "Artifact type", "Declared origin", "Target (optional)", "Task reference (optional)", "Tool or provider (optional)"}

func integrityLabel(s core.IntegrityState) string {
	switch s {
	case "intact":
		return "Intact · size and SHA-256 match"
	case "modified":
		return "Modified · stored bytes no longer match"
	case "missing":
		return "Missing · managed artifact absent"
	case "invalid_metadata":
		return "Invalid metadata · no trustworthy comparison"
	default:
		return "Unverifiable · cannot safely check the stored copy"
	}
}

func declaredValue(s string) string {
	if s == "" {
		return "Not declared"
	}
	return s
}

func (f engagementFlow) evidenceContent() (header string, rows []string, actions string, selected int) {
	a := f.evidence
	selected = -1
	switch f.screen {
	case "ev-list":
		header, actions = "Evidence", "I Import artifact   Enter Open   ↑↓ Select   Esc Engagement"
		rows = []string{f.record.Name, "Manual artifacts only. Verify a copy by opening it.", ""}
		if len(a.items) == 0 {
			rows = append(rows, "No evidence registered.")
		} else {
			rows = append(rows, fmt.Sprintf("%d of %d", a.at+1, len(a.items)))
			selected = len(rows) + a.at%evidencePage
			rows = append(rows, a.names...)
		}
	case "ev-form":
		header, actions = "Import artifact", "↑↓ Select   Enter Edit   R Review   Esc Cancel"
		rows = []string{"Copy one local file from the lab workspace. Up to 4 MiB.", "The original stays in place. Do not enter secrets.", ""}
		selected = len(rows) + a.field
		for i, label := range evidenceFields {
			rows = append(rows, label+": "+declaredValue(a.form[i]))
		}
	case "ev-input":
		header, actions = "Edit import field", "Enter Accept   Ctrl+U Clear   Esc Cancel"
		rows = []string{evidenceFields[a.field], "Plain text, not commands. File paths are relative to the workspace.", "> " + f.input + "▏"}
		selected = len(rows) - 1
	case "ev-review":
		header, actions = "Review manual import", "↑↓ Read   B Edit   Esc Cancel"
		rows = []string{"Copy from workspace: " + a.form[0], "Engagement: " + f.record.Name, fmt.Sprintf("Bytes to copy: %d", a.plan.subject.Size)}
		for i := 1; i < len(a.form); i++ {
			rows = append(rows, evidenceFields[i]+": "+declaredValue(a.form[i]))
		}
		rows = append(rows, "Recorded locally: name, ID, location, import time, size and SHA-256.",
			"The copy is separate from the original. No tool ran; provenance is a declaration.",
			"No memory reference or permission is created by importing.")
	case "ev-status", "ev-details":
		header, actions = "Evidence status", "V Verify integrity   D View details   M Memory status   Esc List"
		rows = []string{integrityLabel(a.state), "Engagement: " + f.record.Name}
		if a.row.ID != "" {
			rows = append(rows, "Name: "+a.row.Name, "Type: "+a.row.Declared.Kind, "Declared origin: "+a.row.Declared.Provenance)
		}
		rows = append(rows, "Integrity is not proof of origin. No tool execution or approval.")
		if f.screen == "ev-status" && a.roles != nil {
			rows = append(rows, "A Adam Analyst   R Adam Reviewer · select one for offline delivery")
		}
		if f.screen == "ev-details" {
			header, actions = "Evidence details", "↑↓ Read   Esc Back"
			rows = append(rows, "Evidence ID: "+a.id, "Engagement ID: "+f.record.ID)
			if a.row.ID != "" {
				rows = append(rows, "Managed copy: "+a.row.ManagedPath, "Recorded SHA-256: "+a.row.SHA256,
					fmt.Sprintf("Recorded bytes: %d", a.row.Size), "Imported: "+displayTime(a.row.ImportedAt),
					"Declared target: "+declaredValue(a.row.Declared.Target), "Declared task: "+declaredValue(a.row.Declared.Task),
					"Declared provider: "+declaredValue(a.row.Declared.Provider))
			}
		}
	case "ev-role-review":
		header, actions = "Review agent input", "↑↓ Read   Esc Cancel"
		r := a.roles.plan.Review()
		rows = []string{"Role: " + string(r.Selection.Role), "Engagement: " + r.Selection.EngagementID,
			"Phase: " + a.roles.reviewed.phase + "  /  Model preference: " + label(a.roles.reviewed.ref, "Host default"),
			"Evidence: " + r.Selection.EvidenceID, "SHA-256: " + r.Selection.SHA256,
			"Scope " + r.Policy.ScopeVersion + ": " + r.Policy.Target + " / " + r.Policy.Method,
			"Only the selected synthetic bytes enter a temporary native inbox. No access to stores.",
			"The host is destroyed after readback. No model, tool execution or finding validation."}
	case "ev-role-result":
		header, actions = "Agent input status", "Esc Evidence"
		rows = []string{a.message}
	case "ev-memory":
		header, actions = "Memory status", "R Retrieve reference   Esc Back"
		rows = []string{a.message, "Only a synthetic description, engagement ID, evidence ID and digest are eligible.",
			"No artifact path, file content or approval is sent. Engram records its private lab working directory.",
			"A reference cannot open evidence from another engagement."}
		if a.state == "intact" && a.memory != nil {
			actions = "S Register reference   " + actions
		}
	case "ev-error":
		header, actions = "Evidence unavailable", "Esc Evidence list"
		rows = []string{a.message}
		if a.id != "" {
			actions = "D View details   " + actions
		}
	}
	return
}
