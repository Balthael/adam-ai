package core

import (
	"testing"
	"time"
)

func cardCase(t *testing.T) (Engagement, CardRequest, CardPolicy) {
	t.Helper()
	e := fixture(t)
	p := CardPolicy{Edition: 1, MaxCards: 2}
	r := CardRequest{ID: "request-one", Task: "task-one", Engagement: e.ID, Agent: "fixture-reviewer",
		Target: "app.example", Method: "review", Action: "inspect-card", Capability: "inventory-card",
		Provider: "local-fixture", Limit: 1, ScopeID: e.ID, ScopeVersion: e.Scope.Version,
		PolicyID: CardPolicyID, PolicyVersion: p.Version()}
	return e, r, p
}

func TestCardReviewDeniesByDefault(t *testing.T) {
	for _, c := range []struct {
		reason string
		change func(*Engagement, *CardRequest)
	}{
		{"outside_scope", func(_ *Engagement, r *CardRequest) { r.Target = "outside.example" }},
		{"excluded", func(_ *Engagement, r *CardRequest) { r.Target = "192.0.2.8" }},
		{"method_prohibited", func(_ *Engagement, r *CardRequest) { r.Method = "inventory" }},
		{"unknown_agent", func(_ *Engagement, r *CardRequest) { r.Agent = "fixture-guest" }},
		{"unknown_capability", func(_ *Engagement, r *CardRequest) { r.Capability = "other-card" }},
		{"permission_denied", func(_ *Engagement, r *CardRequest) { r.Action = "change-card" }},
		{"permission_denied", func(_ *Engagement, r *CardRequest) { r.Provider = "other" }},
		{"permission_denied", func(_ *Engagement, r *CardRequest) { r.Target = "192.0.2.11" }},
		{"limit_denied", func(_ *Engagement, r *CardRequest) { r.Limit = 0 }},
		{"authorization_missing", func(e *Engagement, _ *CardRequest) { e.Authorization = "absent" }},
		{"outside_window", func(e *Engagement, _ *CardRequest) { e.Window.End = instant }},
		{"unresolved_conditions", func(e *Engagement, _ *CardRequest) { e.Rules.Limits = []string{"unknown restriction"} }},
		{"pending_approval", func(e *Engagement, _ *CardRequest) { e.Rules.Approvals = []string{"untyped signoff"} }},
		{"invalid_request", func(_ *Engagement, r *CardRequest) { r.Task = "" }},
		{"invalid_target", func(_ *Engagement, r *CardRequest) { r.Target = "app.example,other.example" }},
		{"stale_scope", func(_ *Engagement, r *CardRequest) { r.ScopeID = "other" }},
		{"stale_policy", func(_ *Engagement, r *CardRequest) { r.PolicyID = "other" }},
	} {
		t.Run(c.reason, func(t *testing.T) {
			e, r, p := cardCase(t)
			c.change(&e, &r)
			meeting := OpenCardReview(&e, r, p, instant)
			for _, action := range []string{"check", "approve", "check"} {
				d := meeting.Decide(action, &e, r, p, instant)
				if d.State != "denied" || d.Reason != c.reason || d.ApprovalDigest != "" {
					t.Fatalf("%s: %+v", action, d)
				}
			}
		})
	}
}

func TestCardReviewTransitions(t *testing.T) {
	e, r, p := cardCase(t)
	now := instant
	g := OpenCardReview(&e, r, p, now)
	call := func(action string) CardDecision { return g.Decide(action, &e, r, p, now) }
	if d := call("check"); d.State != "pending" || d.ScopeReason != "scope_match" || !d.PolicyMatched || d.Reason != "human_review_required" || d.SubjectDigest == "" {
		t.Fatal(d)
	}
	now = now.Add(time.Second)
	valid := call("approve")
	if valid.State != "valid" || valid.Reason != "policy_satisfied" || !valid.ApprovedAt.Equal(now) || valid.ApprovalDigest == "" || !valid.Expires.Equal(instant.Add(5*time.Minute)) {
		t.Fatal(valid)
	}
	if d := call("check"); d != valid {
		t.Fatal(d)
	}
	if d := call("revoke"); d.State != "revoked" {
		t.Fatal(d)
	}
	if d := call("approve"); d.State != "revoked" {
		t.Fatal(d)
	}
	g = OpenCardReview(&e, r, p, now)
	if d := call("check"); d.State != "pending" || d.ApprovalDigest != "" {
		t.Fatal("new session inherited approval", d)
	}
	if d := call("deny"); d.State != "denied" || d.Reason != "human_denied" {
		t.Fatal(d)
	}
	if d := call("approve"); d.State != "denied" {
		t.Fatal(d)
	}
	e.Rules.Work.End = now.Add(time.Minute)
	g = OpenCardReview(&e, r, p, now)
	if d := call("approve"); !d.Expires.Equal(e.Rules.Work.End) {
		t.Fatal(d)
	}
	now = e.Rules.Work.End
	if d := call("check"); d.State == "valid" || d.ScopeReason != "outside_work_window" {
		t.Fatal(d)
	}
}

func TestCardReviewExpiryCannotRewind(t *testing.T) {
	e, r, p := cardCase(t)
	g := OpenCardReview(&e, r, p, instant)
	d := g.Decide("approve", &e, r, p, instant)
	if d.State != "valid" {
		t.Fatal(d)
	}
	for _, now := range []time.Time{d.Expires, d.Expires.Add(-time.Second)} {
		if v := g.Decide("check", &e, r, p, now); v.State != "expired" || v.ApprovalDigest != "" {
			t.Fatal(v)
		}
	}
}

func TestCardReviewBindsEveryMaterialField(t *testing.T) {
	for name, edit := range map[string]func(*Engagement, *CardRequest, *CardPolicy){
		"request": func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.ID = "request-two" },
		"task":    func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Task = "task-two" },
		"engagement": func(e *Engagement, r *CardRequest, _ *CardPolicy) {
			e.ID = "other"
			r.Engagement = e.ID
			r.ScopeID = e.ID
		},
		"target":     func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Target = "192.0.2.9" },
		"agent":      func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Agent = "other" },
		"method":     func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Method = "inventory" },
		"action":     func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Action = "change-card" },
		"capability": func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Capability = "other" },
		"provider":   func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Provider = "other" },
		"limit":      func(_ *Engagement, r *CardRequest, _ *CardPolicy) { r.Limit = 2 },
		"scope": func(e *Engagement, r *CardRequest, _ *CardPolicy) {
			e.Scope, _ = NewScope([]string{"app.example", "other.example"}, nil)
			r.ScopeVersion = e.Scope.Version
		},
		"policy":                  func(_ *Engagement, r *CardRequest, p *CardPolicy) { p.MaxCards = 3; r.PolicyVersion = p.Version() },
		"approval reference":      func(e *Engagement, _ *CardRequest, _ *CardPolicy) { e.Reference = "REVISED" },
		"withdrawn authorization": func(e *Engagement, _ *CardRequest, _ *CardPolicy) { e.Authorization = "absent" },
		"new exclusion": func(e *Engagement, r *CardRequest, _ *CardPolicy) {
			e.Scope, _ = NewScope([]string{"app.example"}, []string{"app.example"})
			r.ScopeVersion = e.Scope.Version
		},
	} {
		t.Run(name, func(t *testing.T) {
			e, r, p := cardCase(t)
			g := OpenCardReview(&e, r, p, instant)
			if g.Decide("approve", &e, r, p, instant).State != "valid" {
				t.Fatal("fixture not approved")
			}
			edit(&e, &r, &p)
			if d := g.Decide("check", &e, r, p, instant); d.State == "valid" || d.ApprovalDigest != "" {
				t.Fatal(d)
			}
			e, r, p = cardCase(t)
			if d := g.Decide("approve", &e, r, p, instant); d.State == "valid" {
				t.Fatal("restoring old bytes revived approval", d)
			}
		})
	}
}
