package core

import (
	"strings"
	"testing"
	"time"
)

var instant = time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)

func fixture(t *testing.T) Engagement {
	t.Helper()
	sc, err := NewScope([]string{"192.0.2.0/24", "2001:db8::/64", "app.example", "198.51.100.7"}, []string{"192.0.2.8", "2001:db8::f"})
	if err != nil {
		t.Fatal(err)
	}
	w := Window{instant.Add(-time.Hour), instant.Add(time.Hour)}
	return Engagement{ID: "demo", Name: "Demo", Client: "Lab", Objectives: "Review inventory", Authorization: "declared", Reference: "LAB-1", Status: "approved", Window: w, Scope: sc, Rules: Rules{Allowed: []string{"review", "inventory"}, Prohibited: []string{"inventory"}, Restrictions: []string{}, Limits: []string{}, Approvals: []string{}, Work: w}, Created: instant, Updated: instant}
}

func TestEvaluate(t *testing.T) {
	for _, tc := range []struct {
		name, target, method, reason string
		change                       func(*Engagement)
	}{
		{"CIDR member", "192.0.2.9", "review", "scope_match", nil},
		{"exact IP", "198.51.100.7", "review", "scope_match", nil},
		{"CIDR outside", "198.51.100.8", "review", "outside_scope", nil},
		{"IPv6", "2001:db8::1", "review", "scope_match", nil},
		{"excluded IPv6", "2001:db8::f", "review", "excluded", nil},
		{"exact domain", "APP.example", "review", "scope_match", nil},
		{"subdomain", "x.app.example", "review", "outside_scope", nil},
		{"excluded IPv4", "192.0.2.8", "review", "excluded", nil},
		{"prohibition overrides allow", "app.example", "inventory", "method_prohibited", nil},
		{"unknown method", "app.example", "other", "method_unknown", nil},
		{"two targets", "app.example,192.0.2.2", "review", "invalid_target", nil},
		{"network as single target", "192.0.2.0/24", "review", "invalid_target", nil},
		{"absent method", "app.example", "", "invalid_method", nil},
		{"draft", "app.example", "review", "draft", func(e *Engagement) { e.Status = "draft" }},
		{"absent declaration", "app.example", "review", "authorization_missing", func(e *Engagement) { e.Authorization = "absent"; e.Reference = "" }},
		{"missing reference", "app.example", "review", "invalid_engagement", func(e *Engagement) { e.Reference = "" }},
		{"inverted window", "app.example", "review", "invalid_engagement", func(e *Engagement) { e.Window.End = e.Window.Start }},
		{"not started", "app.example", "review", "outside_window", func(e *Engagement) { e.Window = Window{instant.Add(time.Hour), instant.Add(2 * time.Hour)} }},
		{"expired at boundary", "app.example", "review", "outside_window", func(e *Engagement) { e.Window.End = instant }},
		{"work window", "app.example", "review", "outside_work_window", func(e *Engagement) { e.Rules.Work.Start = instant.Add(time.Minute) }},
		{"restriction", "app.example", "review", "unresolved_conditions", func(e *Engagement) { e.Rules.Restrictions = []string{"Only with supervisor"} }},
		{"limit", "app.example", "review", "unresolved_conditions", func(e *Engagement) { e.Rules.Limits = []string{"At most once"} }},
		{"pending approval", "app.example", "review", "pending_approval", func(e *Engagement) { e.Rules.Approvals = []string{"Client signoff"} }},
		{"missing prohibitions", "app.example", "review", "invalid_engagement", func(e *Engagement) { e.Rules.Prohibited = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := fixture(t)
			if tc.change != nil {
				tc.change(&e)
			}
			d := Evaluate(&e, Request{e.ID, tc.target, tc.method}, instant)
			if d.Reason != tc.reason || d.ScopeVersion != e.Scope.Version || d.Target == "" || (d.Result == "in_scope_only") != (tc.reason == "scope_match") || (tc.reason != "scope_match" && d.Result != "denied") {
				t.Fatalf("%+v", d)
			}
			if tc.reason == "unresolved_conditions" && len(d.Conditions) == 0 || tc.reason == "pending_approval" && len(d.Pending) == 0 {
				t.Fatalf("missing context: %+v", d)
			}
		})
	}
	e := fixture(t)
	r := Request{e.ID, "app.example", "review"}
	if Evaluate(nil, r, instant).Reason != "missing_engagement" || Evaluate(&e, Request{"other", r.Target, r.Method}, instant).Result != "denied" || Evaluate(&e, r, time.Time{}).Result != "denied" {
		t.Fatal("invalid context accepted")
	}
}

func TestScopeIdentityAndSyntax(t *testing.T) {
	if _, err := ParseTarget("*.app.example"); err == nil || !strings.Contains(err.Error(), "wildcard") {
		t.Fatal("wildcard syntax not explained")
	}
	e := fixture(t)
	for _, bad := range []string{"*.example", "https://app.example", "192.0.2.1-192.0.2.9", "192.0.2.1/24", "01.2.3.4", "999.1.2.3", "fe80::1%eth0", "::ffff:192.0.2.1", "app.example:80", "app.example other.example"} {
		if _, err := NewScope([]string{"app.example"}, []string{bad}); err == nil {
			t.Errorf("invalid exclusion accepted: %q", bad)
		}
	}
	sc, err := NewScope([]string{"app.example"}, []string{})
	if err != nil || sc.Version == e.Scope.Version {
		t.Fatal("scope identity did not change")
	}
	e.Scope.Include = sc.Include
	if d := Evaluate(&e, Request{"demo", "app.example", "review"}, instant); d.Result != "denied" {
		t.Fatal("stale version accepted")
	}
	e = fixture(t)
	e.Name = "name\x1b[2J"
	if e.Validate() == nil {
		t.Fatal("accepted terminal control")
	}
	e = fixture(t)
	e.Name = strings.Repeat("a", 1025)
	if e.Validate() == nil {
		t.Fatal("accepted oversized text")
	}
}

func TestScopeRevisionAndAddressBoundaries(t *testing.T) {
	e := fixture(t)
	for _, tc := range []struct {
		includes, excludes []string
		target, reason     string
	}{
		{[]string{"app.example"}, nil, "192.0.2.9", "outside_scope"},
		{[]string{"192.0.2.0/24"}, []string{"192.0.2.0/25"}, "192.0.2.9", "excluded"},
		{[]string{"app.example"}, []string{"app.example"}, "app.example", "excluded"},
		{[]string{"2001:db8::1"}, nil, "2001:0db8::1", "scope_match"},
	} {
		sc, err := NewScope(tc.includes, tc.excludes)
		if err != nil {
			t.Fatal(err)
		}
		if sc.Version == e.Scope.Version {
			t.Fatal("scope change did not change revision")
		}
		e.Scope = sc
		d := Evaluate(&e, Request{e.ID, tc.target, "review"}, instant)
		if d.Reason != tc.reason || d.ScopeVersion != sc.Version {
			t.Fatal(d)
		}
	}
}
