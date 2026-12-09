package main

import (
	"fmt"
	"strings"

	lg "charm.land/lipgloss/v2"
	"github.com/gentleman-programming/gentle-ai/v5/internal/tui/layout"
)

var decisionText = map[string]string{
	"scope_match": "In scope only. No execution is authorized.",
	"excluded":    "An explicit exclusion applies.", "outside_scope": "Outside the declared scope.",
	"method_prohibited": "The requested method is prohibited.", "method_unknown": "The method is not explicitly allowed.",
	"invalid_target": "Enter one exact domain or IP address, not a network or expression.", "invalid_method": "Enter a single method identifier.",
	"draft": "This engagement is still a draft.", "authorization_missing": "Authorization was not declared.",
	"outside_window": "Outside the engagement window.", "outside_work_window": "Outside the permitted work window.",
	"unresolved_conditions": "A restriction or declared limit cannot be verified offline.", "pending_approval": "A required approval is outstanding.",
	"invalid_engagement": "The engagement data is invalid.", "missing_engagement": "The requested engagement does not exist.",
}

func (f engagementFlow) content() (header string, body []string, actions string, selected int) {
	selected = -1
	if strings.HasPrefix(f.screen, "ev-") && f.evidence != nil {
		return f.evidenceContent()
	}
	if strings.HasPrefix(f.screen, "card-") && f.cards != nil {
		header, body, actions = f.cardContent()
		return
	}
	switch f.screen {
	case "list":
		header = "Saved engagements"
		actions = "C Create   Enter Open   ↑↓ Select   Esc Back"
		body = []string{"Private lab records. No tools or network access.", ""}
		for i, s := range f.items {
			if i == f.index {
				selected = len(body)
			}
			body = append(body, s.Name+"  /  "+s.Client+"  ·  "+s.Status)
		}
		if len(f.items) == 0 {
			if f.notice != "" {
				body = append(body, "No verified records available.")
			} else {
				body = append(body, "No saved engagements. Create a synthetic example to get started.")
			}
		}
	case "form":
		header = "Create engagement"
		actions = "↑↓ Select   Enter Edit   D More fields   R Review   Esc Cancel"
		body = []string{"Synthetic starter · Edit any field. Use references, never credentials.", ""}
		for i := 0; i < f.count(); i++ {
			if i == f.index {
				selected = len(body)
			}
			v := f.form.fields[i]
			if v == "" {
				v = "—"
			}
			body = append(body, fieldNames[i]+": "+v)
		}
	case "edit", "target", "method":
		header = "Edit field"
		prompt := fieldNames[f.index%fieldCount]
		desc := "Use comma-separated entries for lists. Empty optional lists mean none."
		if f.screen == "target" {
			header = "Evaluate target"
			prompt = "One IP or exact domain"
			desc = "Offline check. No DNS, connections or execution."
		}
		if f.screen == "method" {
			header = "Requested method"
			prompt = "Method identifier"
			desc = "Allowed: " + values(f.record.Rules.Allowed)
		}
		body = []string{desc, "", prompt, "> " + f.input + "▏"}
		selected = 3
		actions = "Enter Accept   Ctrl+U Clear   Esc Cancel"
	case "review":
		header = "Review before saving"
		body = describe(f.record)
		body = append(body, "ID: "+f.record.ID)
		body = append(body, "", "Y saves a draft without declaring authorization.", "A declares authorization and approves this record only.", "A reference is not legal proof. Neither choice permits execution.")
		actions = "↑↓ Read   B Edit   Esc Cancel"
	case "record", "details":
		header = "Review engagement"
		body = []string{f.record.Name + "  /  " + f.record.Client, "Status: " + f.record.Status + "   Authorization: " + f.record.Authorization, "Objective: " + f.record.Objectives,
			"Scope: " + targets(f.record.Scope.Include), "Exclude: " + targets(f.record.Scope.Exclude), "Allowed: " + values(f.record.Rules.Allowed), "", "No execution authority. Details show the complete rules."}
		actions = "E Evaluate   D Details   ↑↓ Scroll   Esc List"
		if f.cards != nil {
			actions = "P Permissions   " + actions
		}
		if f.evidence != nil {
			actions = "V Evidence   " + actions
		}
		if f.screen == "details" {
			header = "Scope and rules"
			body = describe(f.record)
			body = append(body, "", "Status: "+f.record.Status+"   Authorization: "+f.record.Authorization, "ID: "+f.record.ID, "Scope version: "+f.record.Scope.Version, "Created: "+displayTime(f.record.Created), "Updated: "+displayTime(f.record.Updated))
			actions = "↑↓ Scroll   Esc Back"
		}
	case "decision":
		header = "Scope evaluation"
		if f.result.Result == "denied" {
			header = "Evaluation denied"
		}
		reason := decisionText[f.result.Reason]
		if reason == "" {
			reason = "Unknown decision. No execution is permitted."
		}
		body = []string{reason, "", "Target: " + f.result.Target, "Method: " + f.input, "Conditions: " + values(f.result.Conditions), "Pending approval: " + values(f.result.Pending), "", "This check cannot authorize an action or control host tools."}
		actions = "E Evaluate another   ↑↓ Scroll   Esc Back"
	case "error":
		header = "Engagement unavailable"
		actions = "Esc Back"
	}
	return
}
func (f engagementFlow) layout(w, h int) (header string, rows []string, room, sel int, footer string) {
	if f.screen == "save-error" || f.screen == "error" {
		w = max(1, w)
		label, detail := f.saveTitle, f.saveAction+"\n"+f.saveDetail
		if f.screen == "error" {
			label, detail = "Read failed", f.notice
		}
		heading := layout.Wrap(label, w, lg.Width)
		for _, line := range strings.Split(detail, "\n") {
			rows = append(rows, layout.Wrap(line, w, lg.Width)...)
		}
		if len(heading) >= h {
			rows = append(heading, rows...)
			heading = nil
		}
		room = max(1, h-len(heading))
		hint := layout.Wrap("↑↓ Read · Esc", w, lg.Width)
		if len(hint) < room {
			footer = strings.Join(hint, "\n")
			room -= len(hint)
		} else {
			// Keep the consequence visible and the last detail reachable even
			// when there is no room for a permanent navigation hint.
			rows = append(rows, hint...)
		}
		return strings.Join(heading, "\n"), rows, room, -1, footer
	}
	header, lines, actions, selection := f.content()
	w = max(1, min(96, w))
	width := w
	rich := richView(w, h)
	if rich {
		width -= 4
	}
	footer = strings.Join(layout.Wrap(actions, w, lg.Width), "\n")
	room = max(1, h-2-lg.Height(footer))
	if rich {
		room = max(1, room-4)
	}
	sel = -1
	for i, line := range lines {
		style := text
		if i == selection {
			sel = len(rows)
			style = focus
		}
		if f.screen == "decision" && i == 0 {
			style = positive
			if f.result.Result == "denied" {
				style = blocked
			}
		}
		for _, row := range layout.Wrap(line, width, lg.Width) {
			rows = append(rows, style.Render(row))
		}
	}
	return
}
func (f engagementFlow) maxScroll(w, h int) int {
	_, rows, room, _, _ := f.layout(w, h)
	return max(0, len(rows)-room)
}
func (f engagementFlow) view(w, h int) string {
	body, _ := f.frame(w, h)
	return body
}

const reviewHint = "Read remaining details to approve."

func (f engagementFlow) reviewPage(w, h int, rows []string, room int) reviewPage {
	first := min(f.scroll, max(0, len(rows)-room))
	return reviewPage{strings.Join(rows, "\n"), w, h, first, min(len(rows), first+room), len(rows)}
}

func (f engagementFlow) reviewPresented(w, h int) bool {
	if w < 35 || h < 9 {
		return false
	}
	_, rows, room, _, _ := f.layout(w, h)
	return f.display.allowed(f.reviewPage(w, h, rows, room))
}

func (f engagementFlow) frame(w, h int) (string, string) {
	terminalWidth := w
	w = min(w, 96)
	header, rows, room, sel, footer := f.layout(w, h)
	if f.screen == "save-error" || f.screen == "error" {
		start := min(f.scroll, max(0, len(rows)-room))
		body := strings.Join(rows[start:min(len(rows), start+room)], "\n")
		if header != "" {
			body = warning.Render(header) + "\n" + body
		}
		if footer != "" {
			body += "\n" + subtle.Render(footer)
		}
		return body, ""
	}
	if w < 35 || h < 9 {
		if f.screen == "list" && f.notice != "" {
			return warning.Render(strings.Join(layout.Wrap(f.notice, max(1, w), lg.Width), "\n")), ""
		}
		return warning.MaxWidth(max(1, w)).Render("Resize to review engagement · Esc back"), ""
	}
	start := min(f.scroll, max(0, len(rows)-room))
	if sel >= 0 {
		start = min(max(0, sel-room+1), max(0, len(rows)-room))
	}
	body := strings.Join(rows[start:min(len(rows), start+room)], "\n")
	info := "Offline · No execution"
	windowTitle := ""
	if visualReview(f.screen) {
		p := f.reviewPage(terminalWidth, h, rows, room)
		var offer bool
		windowTitle, offer = f.display.propose(p)
		info = reviewHint
		if f.screen == "ev-role-review" {
			info = "Read the entire selection before confirming."
			if offer {
				info = "Y Deliver without running a model"
			}
		} else if f.screen == "ev-review" {
			info = "Read all import details before confirming."
			if offer {
				info = "Y Import copy"
			}
		} else if f.screen == "card-review" {
			info = "Read all request details before deciding."
			if offer {
				info = "A Approve · N Deny"
				if f.cards.last.State == "valid" {
					info = "X Revoke"
				}
			}
		} else if offer {
			info = "A Approve & save · Y Save draft"
			if f.record.Reference == "" {
				info = "Y Save draft · Reference needed"
			}
		}
	} else if f.notice != "" {
		info = f.notice
	} else if len(rows) > room {
		info = fmt.Sprintf("Rows %d–%d of %d", start+1, min(len(rows), start+room), len(rows))
	}
	sep := "\n"
	if richView(w, h) {
		body = panel.Width(w).Render(body)
		sep = "\n\n"
	}
	return title.Render("ADAM-AI") + " / " + title.MaxWidth(max(1, w-10)).Render(header) + sep + body + sep + warning.MaxWidth(w).MaxHeight(1).Render(info) + "\n" + subtle.Render(footer), windowTitle
}
