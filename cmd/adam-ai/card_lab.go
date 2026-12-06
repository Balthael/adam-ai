package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

// One active review per lab process, plus an unsubmitted draft. Neither is
// written to the engagement store. Nothing can be imported into a new session.
type cardLab struct {
	sequence       uint64
	draft, request core.CardRequest
	gate           *core.CardReview
	last           core.CardDecision
	checked        time.Time
}

func cardPolicy() core.CardPolicy { return core.CardPolicy{Edition: 1, MaxCards: 2} }

func (f *engagementFlow) startCardEdit() {
	c := f.cards
	c.sequence++
	p := cardPolicy()
	c.draft = core.CardRequest{ID: fmt.Sprintf("request-%d", c.sequence), Task: "task-card",
		Engagement: f.record.ID, Agent: "fixture-reviewer", Target: "app.example", Method: "review",
		Action: "inspect-card", Capability: "inventory-card", Provider: "local-fixture", Limit: 1,
		ScopeID: f.record.ID, ScopeVersion: f.record.Scope.Version, PolicyID: core.CardPolicyID, PolicyVersion: p.Version()}
	f.show("card-edit")
}

// No cached engagement fallback, including on the final confirmation key.
func (f *engagementFlow) readCardRecord() bool {
	if !f.load(f.record.ID) {
		*f.cards = cardLab{sequence: f.cards.sequence}
		return false
	}
	return true
}

func (f *engagementFlow) checkCard(choice string, now time.Time) {
	c := f.cards
	c.last = c.gate.Decide(choice, &f.record, c.request, cardPolicy(), now)
	c.checked = now.UTC()
}

func (f *engagementFlow) cardKey(key string, w, h int) bool {
	c := f.cards
	k := strings.ToLower(key)
	if f.screen == "record" && k == "p" {
		if f.readCardRecord() {
			if c.request.Engagement != f.record.ID {
				*c = cardLab{sequence: c.sequence}
			} else if c.gate != nil {
				f.checkCard("check", f.now())
			}
			f.show("card-status")
		}
		return true
	}
	if !strings.HasPrefix(f.screen, "card-") {
		return false
	}
	switch k {
	case "esc":
		if f.screen == "card-status" {
			f.show("record")
		} else {
			f.show("card-status")
		}
		return true
	case "up", "k", "down", "j":
		top := f.maxScroll(w, h)
		if f.screen == "card-review" {
			top = min(top, f.display.scrollLimit())
		}
		step := 1
		if k == "up" || k == "k" {
			step = -1
		}
		f.scroll = max(0, min(top, f.scroll+step))
		return true
	}
	switch f.screen {
	case "card-status":
		switch k {
		case "c":
			if f.readCardRecord() {
				f.startCardEdit()
			}
		case "s", "r", "d":
			if c.gate != nil && f.readCardRecord() {
				f.checkCard("check", f.now())
				if k == "r" && (c.last.State == "pending" || c.last.State == "valid") {
					f.show("card-review")
				} else if k == "d" {
					f.show("card-details")
				}
			}
		}
	case "card-edit":
		switch k {
		case "l":
			c.draft.Limit = c.draft.Limit%3 + 1
		case "t":
			switch c.draft.Target {
			case "app.example":
				c.draft.Target = "192.0.2.8"
			case "192.0.2.8":
				c.draft.Target = "outside.example"
			default:
				c.draft.Target = "app.example"
			}
		case "r":
			if f.readCardRecord() {
				now := f.now()
				c.request = c.draft
				c.gate = core.OpenCardReview(&f.record, c.request, cardPolicy(), now)
				f.checkCard("check", now)
				f.show("card-status")
				if c.last.State == "pending" {
					f.show("card-review")
				}
			}
		}
	case "card-review":
		if k == "b" && c.last.State == "pending" {
			f.startCardEdit()
			c.draft.Target, c.draft.Limit = c.request.Target, c.request.Limit
			return true
		}
		if (k != "a" && k != "n" && k != "x") || !f.reviewPresented(w, h) || !f.readCardRecord() {
			return true
		}
		choice := map[string]string{"a": "approve", "n": "deny", "x": "revoke"}[k]
		f.checkCard(choice, f.now())
		f.show("card-status")
	}
	return true
}

func cardReason(reason string) string {
	if msg := decisionText[reason]; msg != "" {
		return msg
	}
	msg := map[string]string{
		"human_review_required": "Human approval required.",
		"policy_satisfied":      "Policy satisfied for this synthetic request only.",
		"human_denied":          "The reviewer denied this request.", "human_revoked": "The reviewer revoked approval.",
		"approval_expired": "The approval window has ended.", "binding_changed": "The reviewed request or rules changed.",
		"limit_denied": "The requested limit exceeds the card policy.", "permission_denied": "No matching permission.",
		"unknown_agent": "Unknown declared agent.", "unknown_capability": "Unknown synthetic capability.",
		"stale_scope": "Scope identity or version changed.", "stale_policy": "Policy identity or version changed.",
		"invalid_request": "The request is incomplete or ambiguous.", "clock_changed": "The clock moved backwards.",
	}[reason]
	if msg == "" {
		return "No matching decision. No permission granted."
	}
	return msg
}

func (f engagementFlow) cardContent() (string, []string, string) {
	c := f.cards
	r := c.request
	if f.screen == "card-edit" {
		r = c.draft
	}
	rows := []string{"Request: " + r.ID + " / " + r.Task, "Engagement: " + f.record.Name + " / " + r.Engagement,
		"Declared agent: " + r.Agent + " (not authenticated)", "Target: " + r.Target,
		"Action: " + r.Action + " / method: " + r.Method, "Capability: " + r.Capability + " / provider: " + r.Provider,
		fmt.Sprintf("Limit: %d card(s); policy maximum: %d.", r.Limit, cardPolicy().MaxCards),
		"Synthetic labels only. No installed tool, host permission or execution."}
	switch f.screen {
	case "card-edit":
		return "Create card request", append(rows, "Submit replaces the session's last request. Esc keeps it."), "T Target   L Limit   R Submit   Esc Cancel"
	case "card-details":
		return "Request details", append(rows, "Scope owner: "+r.ScopeID, "Scope version: "+r.ScopeVersion,
			"Policy: "+r.PolicyID, "Policy version: "+r.PolicyVersion, "Subject digest: "+c.last.SubjectDigest,
			"Approval digest: "+c.last.ApprovalDigest), "↑↓ Scroll   Esc Back"
	case "card-review":
		rows = append(rows, "Policy: "+r.PolicyID+" (edition 1)", "Expires: "+displayTime(c.last.Expires),
			"Scope and agent policy match. Human decision applies only to this request and task.")
		rows = append(rows, describe(f.record)...)
		if c.last.State == "valid" {
			return "Revoke card approval", append(rows, "Revocation ends this session approval."), "↑↓ Read   Esc Cancel"
		}
		return "Review card request", rows, "↑↓ Read   B Edit   Esc Cancel"
	default:
		if c.gate == nil {
			return "Permission review", []string{"Engagement: " + f.record.Name, "No request in this session.",
				"Review a synthetic inventory card. No host permission or execution."}, "C Create   Esc Back"
		}
		summary := []string{"Last checked: " + displayTime(c.checked), "State: " + c.last.State + " · " + cardReason(c.last.Reason),
			"Scope: " + c.last.ScopeReason, fmt.Sprintf("Agent policy matched: %t", c.last.PolicyMatched)}
		if !c.last.Expires.IsZero() {
			summary = append(summary, "Expires: "+displayTime(c.last.Expires))
		}
		if !c.last.ApprovedAt.IsZero() {
			summary = append(summary, "Approved: "+displayTime(c.last.ApprovedAt))
		}
		return "Permission review", append(summary, rows...), "S Check   R Review   D View details   C Create   Esc Back"
	}
}
