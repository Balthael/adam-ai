package main

import (
	"errors"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/agentcontext"
)

type hostCheck func(string, *agentcontext.Package) (string, error)

type roleLab struct {
	service  *agentcontext.Service
	probe    hostCheck
	role     agentcontext.Role
	plan     *agentcontext.Plan
	quote    func(agentcontext.Role) (routeQuote, error)
	reviewed routeQuote
	// Live only during the synchronous delivery of this exact confirmed packet.
	approved func(string, *agentcontext.Package) (string, error)
}

type routeQuote struct {
	role       agentcontext.Role
	phase, ref string
}

func (r *roleLab) resolve(role string, packet *agentcontext.Package) (string, error) {
	if r.approved == nil {
		return "", agentcontext.ErrStale
	}
	return r.approved(role, packet)
}

func (f *engagementFlow) roleSelection() agentcontext.Selection {
	a := f.evidence
	return agentcontext.Selection{EngagementID: f.record.ID, EvidenceID: a.id, SHA256: a.row.SHA256, Role: a.roles.role}
}

func (f *engagementFlow) roleKey(key string, w, h int) bool {
	a := f.evidence
	r := a.roles
	switch f.screen {
	case "ev-status":
		if key != "a" && key != "r" {
			return false
		}
		r.role = agentcontext.Analyst
		if key == "r" {
			r.role = agentcontext.Reviewer
		}
		if r.probe == nil || r.quote == nil {
			f.show("ev-role-result")
			a.message = "No private host verifier. No input was sent."
			return true
		}
		p, err := r.service.Preview(f.roleSelection(), f.now())
		if err != nil {
			f.show("ev-role-result")
			a.message = "No input prepared. Check active Scope, RoE and exact synthetic fixture."
			return true
		}
		q, err := r.quote(r.role)
		if err != nil {
			p.Cancel()
			f.show("ev-role-result")
			a.message = "No input prepared. " + err.Error()
			return true
		}
		r.reviewed = q
		r.plan = p
		f.show("ev-role-review")
		return true
	case "ev-role-review":
		switch key {
		case "esc":
			r.plan.Cancel()
			f.show("ev-status")
		case "y":
			if f.reviewPresented(w, h) {
				d, err := r.service.Confirm(r.plan, f.roleSelection(), f.now())
				f.show("ev-role-result")
				a.message = "Selection expired or changed. No input was sent."
				if err == nil {
					r.approved = func(role string, packet *agentcontext.Package) (string, error) {
						if packet != &d.Context || agentcontext.Role(role) != r.reviewed.role {
							return "", agentcontext.ErrStale
						}
						q, err := r.quote(agentcontext.Role(role))
						if err != nil {
							return "", err
						}
						if q != r.reviewed {
							return "", errors.New("reviewed phase or model changed; confirm a new selection")
						}
						return q.ref, d.Revalidate(f.roleSelection(), f.now())
					}
					defer func() { r.approved = nil }()
					status, err := r.probe(string(r.role), &d.Context)
					if err != nil {
						a.message = "Delivery unconfirmed. Check the installed role and host before a fresh review."
					} else {
						a.message = "Selected evidence verified in the native inbox. " + status
					}
				}
			}
		default:
			return false
		}
		return true
	case "ev-role-result":
		if key == "esc" {
			f.show("ev-status")
			return true
		}
	}
	return false
}
