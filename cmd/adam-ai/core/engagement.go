package core

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Window struct{ Start, End time.Time }

func (w Window) valid() bool                 { return !w.Start.IsZero() && !w.End.IsZero() && w.Start.Before(w.End) }
func (w Window) contains(now time.Time) bool { return !now.Before(w.Start) && now.Before(w.End) }

type Rules struct {
	Allowed, Prohibited             []string
	Restrictions, Limits, Approvals []string
	Work                            Window
}
type Engagement struct {
	ID, Name, Client, Objectives     string
	Authorization, Reference, Status string
	Window                           Window
	Scope                            Scope
	Rules                            Rules
	Created, Updated                 time.Time
}

type Summary struct{ ID, Name, Client, Status string }

var token = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

func ValidID(s string) bool { return token.MatchString(s) }
func plain(s string) bool {
	return strings.TrimSpace(s) == s && s != "" && len(s) <= 1024 && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func (e Engagement) Validate() error {
	if !ValidID(e.ID) || !plain(e.Name) || !plain(e.Client) || !plain(e.Objectives) {
		return errors.New("provide a valid ID, name, client and objective")
	}
	if e.Status != "draft" && e.Status != "approved" {
		return errors.New("unknown engagement status")
	}
	if e.Authorization != "absent" && e.Authorization != "declared" || e.Authorization == "declared" && e.Reference == "" || e.Reference != "" && !plain(e.Reference) {
		return errors.New("invalid authorization declaration or reference")
	}
	if !e.Window.valid() || !e.Rules.Work.valid() {
		return errors.New("each time window needs a start before its end")
	}
	if e.Created.IsZero() || e.Updated.Before(e.Created) {
		return errors.New("invalid record timestamps")
	}
	if !e.Scope.valid() {
		return errors.New("invalid scope or stale scope version")
	}
	if len(e.Rules.Allowed) == 0 {
		return errors.New("declare at least one method")
	}
	for i, list := range [][]string{e.Rules.Allowed, e.Rules.Prohibited, e.Rules.Restrictions, e.Rules.Limits, e.Rules.Approvals} {
		if list == nil || len(list) > 64 {
			return errors.New("missing or oversized rules list")
		}
		for _, v := range list {
			if !plain(v) || i < 2 && !token.MatchString(v) {
				return errors.New("invalid rule or method identifier")
			}
		}
	}
	return nil
}

type Request struct{ EngagementID, Target, Method string }
type Decision struct {
	Result, Reason, Target, ScopeVersion string
	Conditions, Pending                  []string
}

// Evaluate never grants execution authority. now is supplied by the caller.
func Evaluate(e *Engagement, r Request, now time.Time) Decision {
	d := Decision{Result: "denied", Target: r.Target}
	deny := func(reason string) Decision { d.Reason = reason; return d }
	if e == nil || e.ID != r.EngagementID {
		return deny("missing_engagement")
	}
	d.ScopeVersion = e.Scope.Version
	if e.Validate() != nil {
		return deny("invalid_engagement")
	}
	d.Conditions = append(slices.Clone(e.Rules.Restrictions), e.Rules.Limits...)
	d.Pending = slices.Clone(e.Rules.Approvals)
	if e.Status != "approved" {
		return deny("draft")
	}
	if e.Authorization != "declared" {
		return deny("authorization_missing")
	}
	if now.IsZero() || !e.Window.contains(now) {
		return deny("outside_window")
	}
	if !e.Rules.Work.contains(now) {
		return deny("outside_work_window")
	}
	t, err := ParseTarget(r.Target)
	if err != nil || t.Kind == "cidr" {
		return deny("invalid_target")
	}
	d.Target = t.Value
	if matches(e.Scope.Exclude, t) {
		return deny("excluded")
	}
	if !matches(e.Scope.Include, t) {
		return deny("outside_scope")
	}
	if !token.MatchString(r.Method) {
		return deny("invalid_method")
	}
	if slices.Contains(e.Rules.Prohibited, r.Method) {
		return deny("method_prohibited")
	}
	if !slices.Contains(e.Rules.Allowed, r.Method) {
		return deny("method_unknown")
	}
	if len(d.Conditions) > 0 {
		return deny("unresolved_conditions")
	}
	if len(d.Pending) > 0 {
		return deny("pending_approval")
	}
	d.Result = "in_scope_only"
	d.Reason = "scope_match"
	return d
}
