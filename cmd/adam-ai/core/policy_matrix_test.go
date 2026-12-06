package core

import (
	"strings"
	"testing"
	"time"
)

var probeNow = time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)

func probeEngagement(t *testing.T, include, exclude []string) Engagement {
	t.Helper()
	sc, err := NewScope(include, exclude)
	if err != nil {
		t.Fatalf("scope %v/%v: %v", include, exclude, err)
	}
	w := Window{probeNow.Add(-time.Hour), probeNow.Add(time.Hour)}
	return Engagement{ID: "probe", Name: "Probe", Client: "Lab", Objectives: "Synthetic", Authorization: "declared", Reference: "SYN-1", Status: "approved",
		Window: w, Scope: sc, Created: probeNow, Updated: probeNow,
		Rules: Rules{Allowed: []string{"review"}, Prohibited: []string{}, Restrictions: []string{}, Limits: []string{}, Approvals: []string{}, Work: w}}
}

func TestVerifyProbeExclusionPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name             string
		include, exclude []string
		target, reason   string
	}{
		{"excluded CIDR over included IP", []string{"192.0.2.8"}, []string{"192.0.2.0/24"}, "192.0.2.8", "excluded"},
		{"excluded IP inside included CIDR", []string{"192.0.2.0/24"}, []string{"192.0.2.8"}, "192.0.2.8", "excluded"},
		{"same IP in both lists", []string{"192.0.2.8"}, []string{"192.0.2.8"}, "192.0.2.8", "excluded"},
		{"same domain in both lists", []string{"app.example"}, []string{"APP.example"}, "app.example", "excluded"},
		{"excluded v6 subnet over v6 network", []string{"2001:db8::/32"}, []string{"2001:db8:1::/48"}, "2001:db8:1::5", "excluded"},
		{"neighbour of exclusion stays in scope", []string{"192.0.2.0/24"}, []string{"192.0.2.8"}, "192.0.2.9", "scope_match"},
		{"domain never matches CIDR", []string{"192.0.2.0/24"}, nil, "app.example", "outside_scope"},
		{"subdomain not implied", []string{"app.example"}, nil, "a.app.example", "outside_scope"},
		{"parent not implied", []string{"a.app.example"}, nil, "app.example", "outside_scope"},
		{"v4 target vs v6 network", []string{"::/0"}, nil, "192.0.2.1", "outside_scope"},
		{"v6 target vs v4 network", []string{"0.0.0.0/0"}, nil, "2001:db8::1", "outside_scope"},
		{"mapped v6 cannot bypass v4 exclusion", []string{"0.0.0.0/0", "::/0"}, []string{"192.0.2.8"}, "::ffff:192.0.2.8", "invalid_target"},
		{"mapped hex form", []string{"::/0"}, []string{"192.0.2.8"}, "::ffff:c000:208", "invalid_target"},
		{"v6 uppercase canonicalised", []string{"2001:db8::1"}, nil, "2001:DB8:0:0::1", "scope_match"},
		{"v6 canonical exclusion catches long form", []string{"2001:db8::/64"}, []string{"2001:0db8::1"}, "2001:db8:0:0:0:0:0:1", "excluded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := probeEngagement(t, tc.include, tc.exclude)
			d := Evaluate(&e, Request{"probe", tc.target, "review"}, probeNow)
			if d.Reason != tc.reason {
				t.Fatalf("got %+v want %s", d, tc.reason)
			}
			if (d.Result == "in_scope_only") != (tc.reason == "scope_match") || d.Result != "in_scope_only" && d.Result != "denied" {
				t.Fatalf("result %q", d.Result)
			}
		})
	}
}

func TestVerifyProbeRejectedTargets(t *testing.T) {
	for _, raw := range []string{"", " ", "192.0.2.1 ", " 192.0.2.1", "192.0.2.010", "0300.0.2.1", "3221225985", "0x7f.1", "app.example.", ".app.example",
		"*.app.example", "192.0.2.1-192.0.2.5", "192.0.2.1/24", "192.0.2.0/33", "fe80::1%eth0", "[2001:db8::1]", "app.example:443", "http://app.example",
		"app.example/path", "localhost", "ápp.example", "app_x.example", "-app.example", "app-.example", "a..example", "app.example,other.example",
		"app.example\n", "::ffff:192.0.2.0/120", strings.Repeat("a", 64) + ".example", strings.Repeat("a.", 127) + "ex", "app.123"} {
		if _, err := NewScope([]string{raw}, nil); err == nil && raw != "192.0.2.0/24" {
			t.Errorf("NewScope accepted %q", raw)
		}
		e := probeEngagement(t, []string{"0.0.0.0/0", "::/0", "app.example"}, nil)
		if d := Evaluate(&e, Request{"probe", raw, "review"}, probeNow); d.Result != "denied" {
			t.Errorf("Evaluate %q => %+v", raw, d)
		}
	}
}

func TestVerifyProbeScopeVersionAndTamper(t *testing.T) {
	a, _ := NewScope([]string{"app.example", "192.0.2.0/24"}, nil)
	b, _ := NewScope([]string{"192.0.2.0/24", "APP.example"}, nil)
	c, _ := NewScope([]string{"app.example", "192.0.2.0/24"}, []string{"192.0.2.8"})
	d, _ := NewScope([]string{"app.example", "192.0.2.0/25"}, nil)
	if a.Version != b.Version || a.Version == c.Version || a.Version == d.Version || !strings.HasPrefix(a.Version, "v1:") {
		t.Fatalf("versions a=%s b=%s c=%s d=%s", a.Version, b.Version, c.Version, d.Version)
	}
	for _, dup := range [][2][]string{{{"app.example", "APP.EXAMPLE"}, nil}, {{"2001:db8::1", "2001:0db8::1"}, nil}, {{"app.example"}, {"192.0.2.8", "192.0.2.8"}}} {
		if _, err := NewScope(dup[0], dup[1]); err == nil {
			t.Errorf("duplicate accepted %v", dup)
		}
	}
	if _, err := NewScope(nil, nil); err == nil {
		t.Error("empty inclusion accepted")
	}
	if _, err := NewScope([]string{"app.example", ""}, nil); err == nil {
		t.Error("empty entry accepted")
	}
	tamper := []func(*Engagement){
		func(e *Engagement) { e.Scope.Include = append(e.Scope.Include, Target{"ip", "203.0.113.9"}) },
		func(e *Engagement) { e.Scope.Exclude = nil },
		func(e *Engagement) { e.Scope.Exclude = []Target{} },
		func(e *Engagement) { e.Scope.Include[0].Kind = "domain" },
		func(e *Engagement) { e.Scope.Include[0].Value = "192.0.2.1/24" },
		func(e *Engagement) { e.Scope.Version = "" },
		func(e *Engagement) { e.Scope.Include[0], e.Scope.Include[1] = e.Scope.Include[1], e.Scope.Include[0] },
		func(e *Engagement) {
			e.Scope.Include = append(e.Scope.Include, Target{"domain", "zzz.example"})
			e.Scope.Version = e.Scope.identity() + "x"
		},
	}
	for i, f := range tamper {
		e := probeEngagement(t, []string{"192.0.2.0/24", "app.example"}, []string{"192.0.2.8"})
		f(&e)
		if r := Evaluate(&e, Request{"probe", "app.example", "review"}, probeNow); r.Result != "denied" || r.Reason != "invalid_engagement" {
			t.Errorf("tamper %d => %+v", i, r)
		}
	}
}

func TestVerifyProbeIncompleteAndAmbiguous(t *testing.T) {
	cases := map[string]struct {
		change func(*Engagement, *Request, *time.Time)
		want   string
	}{
		"nil-safe id mismatch":    {func(e *Engagement, r *Request, _ *time.Time) { r.EngagementID = "other" }, "missing_engagement"},
		"empty id both":           {func(e *Engagement, r *Request, _ *time.Time) { e.ID = ""; r.EngagementID = "" }, "invalid_engagement"},
		"status case":             {func(e *Engagement, _ *Request, _ *time.Time) { e.Status = "Approved" }, "invalid_engagement"},
		"unknown status":          {func(e *Engagement, _ *Request, _ *time.Time) { e.Status = "active" }, "invalid_engagement"},
		"auth unknown":            {func(e *Engagement, _ *Request, _ *time.Time) { e.Authorization = "yes" }, "invalid_engagement"},
		"ref whitespace":          {func(e *Engagement, _ *Request, _ *time.Time) { e.Reference = " SYN" }, "invalid_engagement"},
		"zero now":                {func(_ *Engagement, _ *Request, n *time.Time) { *n = time.Time{} }, "outside_window"},
		"zero window":             {func(e *Engagement, _ *Request, _ *time.Time) { e.Window = Window{} }, "invalid_engagement"},
		"zero work window":        {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Work = Window{} }, "invalid_engagement"},
		"window start inclusive":  {func(e *Engagement, _ *Request, n *time.Time) { *n = e.Window.Start }, "scope_match"},
		"window end exclusive":    {func(e *Engagement, _ *Request, n *time.Time) { *n = e.Window.End }, "outside_window"},
		"other zone same instant": {func(_ *Engagement, _ *Request, n *time.Time) { *n = n.In(time.FixedZone("X", -5*3600)) }, "scope_match"},
		"zero created":            {func(e *Engagement, _ *Request, _ *time.Time) { e.Created = time.Time{} }, "invalid_engagement"},
		"updated before created":  {func(e *Engagement, _ *Request, _ *time.Time) { e.Updated = e.Created.Add(-time.Second) }, "invalid_engagement"},
		"nil allowed":             {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Allowed = nil }, "invalid_engagement"},
		"nil restrictions":        {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Restrictions = nil }, "invalid_engagement"},
		"nil approvals":           {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Approvals = nil }, "invalid_engagement"},
		"uppercase allowed id":    {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Allowed = []string{"Review"} }, "invalid_engagement"},
		"allowed and prohibited":  {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Prohibited = []string{"review"} }, "method_prohibited"},
		"method case":             {func(_ *Engagement, r *Request, _ *time.Time) { r.Method = "REVIEW" }, "invalid_method"},
		"method spaces":           {func(_ *Engagement, r *Request, _ *time.Time) { r.Method = "review " }, "invalid_method"},
		"two methods":             {func(_ *Engagement, r *Request, _ *time.Time) { r.Method = "review,scan" }, "invalid_method"},
		"empty restriction entry": {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Restrictions = []string{""} }, "invalid_engagement"},
		"restriction + excluded": {func(e *Engagement, r *Request, _ *time.Time) {
			e.Rules.Restrictions = []string{"x"}
			r.Target = "192.0.2.8"
		}, "excluded"},
		"limits only": {func(e *Engagement, _ *Request, _ *time.Time) { e.Rules.Limits = []string{"1/day"} }, "unresolved_conditions"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := probeEngagement(t, []string{"192.0.2.0/24", "app.example"}, []string{"192.0.2.8"})
			r := Request{"probe", "app.example", "review"}
			n := probeNow
			tc.change(&e, &r, &n)
			d := Evaluate(&e, r, n)
			if d.Reason != tc.want || (d.Result == "in_scope_only") != (tc.want == "scope_match") {
				t.Fatalf("got %+v want %s", d, tc.want)
			}
		})
	}
	if d := Evaluate(nil, Request{}, probeNow); d.Result != "denied" || d.Reason != "missing_engagement" {
		t.Fatalf("nil engagement %+v", d)
	}
}

func TestVerifyProbeDecisionDoesNotAliasEngagement(t *testing.T) {
	e := probeEngagement(t, []string{"app.example"}, nil)
	e.Rules.Restrictions = []string{"r1"}
	e.Rules.Approvals = []string{"a1"}
	d := Evaluate(&e, Request{"probe", "app.example", "review"}, probeNow)
	d.Conditions[0], d.Pending[0] = "mutated", "mutated"
	if e.Rules.Restrictions[0] != "r1" || e.Rules.Approvals[0] != "a1" || d.ScopeVersion != e.Scope.Version {
		t.Fatal("decision aliases engagement")
	}
}

// Exhaustive cross product: the only non-denied result is in_scope_only, and only with
// approved+declared, inside both windows, in scope, allowed method, no conditions.
func TestVerifyProbeNeverGrantsExecution(t *testing.T) {
	statuses := []string{"draft", "approved"}
	auths := [][2]string{{"absent", ""}, {"absent", "SYN"}, {"declared", "SYN"}}
	nows := []time.Time{probeNow.Add(-2 * time.Hour), probeNow, probeNow.Add(2 * time.Hour)}
	targets := []string{"192.0.2.9", "192.0.2.8", "app.example", "x.app.example", "198.51.100.1"}
	methods := []string{"review", "scan", ""}
	conds := [][]string{{}, {"r"}}
	for _, s := range statuses {
		for _, a := range auths {
			for _, n := range nows {
				for _, tg := range targets {
					for _, m := range methods {
						for _, c := range conds {
							e := probeEngagement(t, []string{"192.0.2.0/24", "app.example"}, []string{"192.0.2.8"})
							e.Status, e.Authorization, e.Reference, e.Rules.Restrictions = s, a[0], a[1], c
							d := Evaluate(&e, Request{"probe", tg, m}, n)
							ok := s == "approved" && a[0] == "declared" && n.Equal(probeNow) && (tg == "192.0.2.9" || tg == "app.example") && m == "review" && len(c) == 0
							if ok != (d.Result == "in_scope_only") || !ok && d.Result != "denied" {
								t.Errorf("%s/%v/%v/%s/%s/%v => %+v", s, a, n, tg, m, c, d)
							}
						}
					}
				}
			}
		}
	}
}
