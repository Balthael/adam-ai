package core

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

// CardRequest describes a fictional inventory card. Agent and Provider are
// labels, not authenticated principals or handles to installed software.
type CardRequest struct {
	ID, Task, Engagement, Agent, Target, Method, Action, Capability, Provider string
	Limit                                                                     int
	ScopeID, ScopeVersion, PolicyID, PolicyVersion                            string
}

const CardPolicyID = "synthetic-card-review"

// Only this closed, non-operational example can satisfy the lab policy.
// There is no registry of tools, callback, model selection or token import.
type CardPolicy struct{ Edition, MaxCards int }

const (
	cardAgent    = "fixture-reviewer"
	cardMethod   = "review"
	cardAction   = "inspect-card"
	cardCap      = "inventory-card"
	cardProvider = "local-fixture"
	cardLifetime = 5 * time.Minute
)

func digest(value any) string {
	b, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("v1:%x", sha256.Sum256(b))
}

func (p CardPolicy) Version() string {
	return digest(struct {
		ID, Agent, Method, Action, Capability, Provider string
		Targets                                         [2]string
		Policy                                          CardPolicy
		Lifetime                                        time.Duration
	}{CardPolicyID, cardAgent, cardMethod, cardAction, cardCap, cardProvider, cardTargets(), p, cardLifetime})
}

func cardTargets() [2]string { return [2]string{"app.example", "192.0.2.9"} }

type CardDecision struct {
	State, Reason, ScopeReason, SubjectDigest, ApprovalDigest string
	PolicyMatched                                             bool
	ApprovedAt, Expires                                       time.Time
}

// CardReview is private session state, not a bearer credential. Only its
// descriptive decision can leave the session. The zero value fails closed.
// The caller owns it on one event loop; it is not a concurrent service.
type CardReview struct {
	subject, state, reason, approval string
	last, approvedAt, expires        time.Time
}

func cardSubject(e *Engagement, r CardRequest, p CardPolicy, now time.Time) (CardDecision, string) {
	scope := Evaluate(e, Request{r.Engagement, r.Target, r.Method}, now)
	d := CardDecision{State: "denied", ScopeReason: scope.Reason, Reason: scope.Reason}
	if scope.Result != "in_scope_only" {
		return d, ""
	}
	targets := cardTargets()
	switch {
	case !ValidID(r.ID) || !ValidID(r.Task) || !ValidID(r.Agent) || !ValidID(r.Action) ||
		!ValidID(r.Capability) || !ValidID(r.Provider) || r.Target != scope.Target:
		d.Reason = "invalid_request"
	case r.ScopeID != e.ID || r.ScopeVersion != e.Scope.Version:
		d.Reason = "stale_scope"
	case p.Edition < 1 || p.MaxCards < 1 || p.MaxCards > 3 || r.PolicyID != CardPolicyID || r.PolicyVersion != p.Version():
		d.Reason = "stale_policy"
	case r.Agent != cardAgent:
		d.Reason = "unknown_agent"
	case r.Capability != cardCap:
		d.Reason = "unknown_capability"
	case r.Action != cardAction || r.Method != cardMethod || r.Provider != cardProvider ||
		r.Target != targets[0] && r.Target != targets[1]:
		d.Reason = "permission_denied"
	case r.Limit < 1 || r.Limit > p.MaxCards:
		d.Reason = "limit_denied"
	default:
		// Fixed, versioned JSON structures, not delimiter-concatenated fields.
		// Binding the complete engagement also invalidates changed RoE,
		// authorization references and windows even when Scope stays equal.
		subject := digest(struct {
			Schema     string
			Request    CardRequest
			Engagement *Engagement
		}{"card-subject/v1", r, e})
		if subject == "" {
			d.Reason = "invalid_request"
			return d, ""
		}
		d.PolicyMatched, d.SubjectDigest = true, subject
		return d, subject
	}
	return d, ""
}

func OpenCardReview(e *Engagement, r CardRequest, p CardPolicy, now time.Time) *CardReview {
	d, subject := cardSubject(e, r, p, now)
	g := &CardReview{state: "denied", reason: d.Reason, last: now.UTC(), subject: subject}
	if subject != "" {
		g.state, g.reason = "pending", "human_review_required"
		g.expires = now.UTC().Add(cardLifetime)
		for _, end := range []time.Time{e.Window.End, e.Rules.Work.End} {
			if end.Before(g.expires) {
				g.expires = end.UTC()
			}
		}
	}
	return g
}

// Decide rechecks the current inputs even for a read. A previously observed
// mismatch or expiry cannot be repaired by restoring an old request or clock.
func (g *CardReview) Decide(choice string, e *Engagement, r CardRequest, p CardPolicy, now time.Time) CardDecision {
	d, subject := cardSubject(e, r, p, now)
	if g == nil || g.state == "" {
		d.Reason = "missing_request"
		return d
	}
	if g.state == "pending" || g.state == "valid" {
		switch {
		case now.IsZero() || now.Before(g.last):
			g.state, g.reason = "invalidated", "clock_changed"
		case !now.Before(g.expires):
			g.state, g.reason = "expired", "approval_expired"
		case subject == "":
			g.state, g.reason = "invalidated", d.Reason
		case subject != g.subject:
			g.state, g.reason = "invalidated", "binding_changed"
		case choice == "deny" && g.state == "pending":
			g.state, g.reason = "denied", "human_denied"
		case choice == "revoke" && g.state == "valid":
			g.state, g.reason = "revoked", "human_revoked"
		case choice == "approve" && g.state == "pending":
			at := now.UTC()
			id := digest(struct {
				Schema, Subject     string
				ApprovedAt, Expires time.Time
			}{"card-approval/v1", subject, at, g.expires})
			if id == "" {
				g.state, g.reason = "denied", "invalid_approval_time"
			} else {
				g.state, g.reason, g.approvedAt, g.approval = "valid", "policy_satisfied", at, id
			}
		}
		g.last = now.UTC()
	}
	d.State, d.Reason, d.Expires = g.state, g.reason, g.expires
	if g.state == "valid" {
		d.ApprovedAt, d.ApprovalDigest = g.approvedAt, g.approval
	}
	return d
}
