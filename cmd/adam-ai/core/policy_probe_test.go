package core

import (
	"testing"
	"time"
)

func TestProbeS3S4S5Matrix(t *testing.T) {
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	mk := func(inc, exc []string, mut func(*Engagement)) Engagement {
		sc, err := NewScope(inc, exc)
		if err != nil {
			t.Fatal(err)
		}
		w := Window{now.Add(-time.Hour), now.Add(time.Hour)}
		e := Engagement{ID: "p", Name: "P", Client: "C", Objectives: "O", Authorization: "declared", Reference: "R", Status: "approved", Window: w, Scope: sc,
			Rules: Rules{Allowed: []string{"review"}, Prohibited: []string{}, Restrictions: []string{}, Limits: []string{}, Approvals: []string{}, Work: w}, Created: now, Updated: now}
		if mut != nil {
			mut(&e)
		}
		return e
	}
	for _, tc := range []struct {
		name     string
		inc, exc []string
		mut      func(*Engagement)
		target   string
		method   string
		want     string
	}{
		{"cidr exclusion beats exact ip include", []string{"192.0.2.5"}, []string{"192.0.2.0/28"}, nil, "192.0.2.5", "review", "excluded"},
		{"ipv6 noncanonical request matches exclusion", []string{"2001:db8::/64"}, []string{"2001:db8::f"}, nil, "2001:DB8:0::F", "review", "excluded"},
		{"domain exclusion exact case", []string{"app.example"}, []string{"APP.example"}, nil, "app.EXAMPLE", "review", "excluded"},
		{"subdomain not implied", []string{"app.example"}, nil, nil, "x.app.example", "review", "outside_scope"},
		{"cidr request refused", []string{"192.0.2.0/24"}, nil, nil, "192.0.2.0/24", "review", "invalid_target"},
		{"limit cannot be evaluated", []string{"app.example"}, nil, func(e *Engagement) { e.Rules.Limits = []string{"10 rps"} }, "app.example", "review", "unresolved_conditions"},
		{"approval pending", []string{"app.example"}, nil, func(e *Engagement) { e.Rules.Approvals = []string{"client"} }, "app.example", "review", "pending_approval"},
		{"stale version", []string{"app.example"}, nil, func(e *Engagement) { e.Scope.Include = append(e.Scope.Include, Target{"domain", "zzz.example"}) }, "app.example", "review", "invalid_engagement"},
		{"prohibited wins", []string{"app.example"}, nil, func(e *Engagement) { e.Rules.Prohibited = []string{"review"} }, "app.example", "review", "method_prohibited"},
		{"in scope only", []string{"app.example"}, nil, nil, "app.example", "review", "scope_match"},
	} {
		e := mk(tc.inc, tc.exc, tc.mut)
		d := Evaluate(&e, Request{EngagementID: "p", Target: tc.target, Method: tc.method}, now)
		if d.Reason != tc.want || (d.Result == "in_scope_only") != (tc.want == "scope_match") {
			t.Errorf("%s: %+v", tc.name, d)
		}
	}
	a, _ := NewScope([]string{"b.example", "a.example"}, []string{"192.0.2.1"})
	b, _ := NewScope([]string{"a.example", "b.example"}, []string{"192.0.2.1"})
	c, _ := NewScope([]string{"a.example", "b.example"}, []string{"192.0.2.2"})
	if a.Version != b.Version || a.Version == c.Version {
		t.Fatal("scope version not content-derived")
	}
}
