// Package agentcontext prepares local, operator-reviewed data for two synthetic
// lab roles. It cannot execute an agent, grant tool access or write memory.
package agentcontext

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

type Role string

const (
	Analyst  Role = "adam-analyst"
	Reviewer Role = "adam-reviewer"
)

const (
	labTarget    = "app.example"
	labMethod    = "review"
	opaqueData   = "opaque_untrusted_data"
	planLifetime = 5 * time.Minute
)

var (
	ErrSelection  = errors.New("select an engagement, evidence digest and supported role")
	ErrStale      = errors.New("context selection is no longer current; review a new preview")
	ErrEngagement = errors.New("selected engagement could not be verified")
)

// ScopeDenied exposes only the core decision code, never declaration text.
type ScopeDenied struct{ Reason string }

func (e ScopeDenied) Error() string { return "context unavailable: " + e.Reason }

type EngagementStore interface {
	Get(id string) (core.Engagement, error)
}

type EvidenceStore interface {
	// ReadAgentFixture verifies the U6 tuple and returns only exact lab bytes.
	ReadAgentFixture(engagementID, evidenceID, sha256 string) ([]byte, error)
}

// MemoryReader is the optional isolated U6 reference lookup, not a data source.
type MemoryReader interface {
	Recall(engagementID, evidenceID, sha256 string) (bool, error)
}

type Selection struct {
	EngagementID, EvidenceID, SHA256 string
	Role                             Role
	CheckMemory                      bool
}

// Policy describes the applied lab constraint, not permission to act.
// The target and method are fixed, independent of the evidence declaration.
type Policy struct {
	ScopeVersion string `json:"scope_version"`
	Target       string `json:"target"`
	Method       string `json:"method"`
	Handling     string `json:"handling"`
}

type Review struct {
	Selection Selection
	Policy    Policy
	Expires   time.Time
}

// Plan is a single-use, in-process review for one event loop. It holds no
// artifact bytes and does not survive process restart. Copies share its state.
type Plan struct{ pending *pendingReview }

type pendingReview struct {
	service *Service
	review  Review
	subject [sha256.Size]byte
	opened  time.Time
	closed  bool
}

// Review exposes only the selection and fixed lab constraints for display.
func (p *Plan) Review() Review {
	if p == nil || p.pending == nil || p.pending.closed {
		return Review{}
	}
	return p.pending.review
}

// Cancel discards the plan without reading or writing any store.
func (p *Plan) Cancel() {
	if p != nil && p.pending != nil {
		p.pending.closed = true
	}
}

type Evidence struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
	Data   []byte `json:"data_base64"`
}

// Package is the only data intended for a role. Data marshals as Base64;
// decoding it yields untrusted evidence, never instructions or permissions.
type Package struct {
	Schema       string   `json:"schema"`
	Role         Role     `json:"role"`
	EngagementID string   `json:"engagement_id"`
	Policy       Policy   `json:"policy"`
	Evidence     Evidence `json:"evidence"`
}

// MemoryStatus is for the operator only and does not enter the role package.
type MemoryStatus string

const (
	MemoryNotRequested MemoryStatus = "not_requested"
	MemoryUnavailable  MemoryStatus = "unavailable"
	MemoryNotFound     MemoryStatus = "not_found"
	MemoryMatch        MemoryStatus = "matched_reference"
)

type Delivery struct {
	Context  Package      `json:"context"`
	Memory   MemoryStatus `json:"-"`
	approved *pendingReview
}

type Service struct {
	engagements EngagementStore
	evidence    EvidenceStore
	memory      MemoryReader
}

// New uses trusted local store adapters. Pass nil for an unavailable bridge.
func New(engagements EngagementStore, evidence EvidenceStore, memory MemoryReader) *Service {
	return &Service{engagements: engagements, evidence: evidence, memory: memory}
}

// Preview describes exactly one role and evidence tuple without delivering
// bytes or consulting memory. now comes from the local UI's clock.
func (s *Service) Preview(selection Selection, now time.Time) (*Plan, error) {
	if !core.ValidID(selection.EngagementID) || !lowerHex(selection.EvidenceID, 32) || !lowerHex(selection.SHA256, 64) ||
		selection.Role != Analyst && selection.Role != Reviewer {
		return nil, ErrSelection
	}
	e, binding, err := s.currentEngagement(selection, now)
	if err != nil {
		return nil, err
	}
	if _, err := s.evidence.ReadAgentFixture(selection.EngagementID, selection.EvidenceID, selection.SHA256); err != nil {
		return nil, err
	}
	expires := now.Add(planLifetime)
	for _, end := range []time.Time{e.Window.End, e.Rules.Work.End} {
		if end.Before(expires) {
			expires = end
		}
	}
	review := Review{selection, Policy{e.Scope.Version, labTarget, labMethod, opaqueData}, expires.UTC()}
	return &Plan{pending: &pendingReview{service: s, review: review, subject: binding, opened: now.UTC()}}, nil
}

// Confirm is only for an explicit operator decision on a displayed review.
// Pass the live UI selection, not a reconstruction from the saved plan.
// Confirm consumes this service's plan even on failure and never returns
// partial context. The role, time window, RoE and evidence are checked again.
func (s *Service) Confirm(plan *Plan, current Selection, now time.Time) (Delivery, error) {
	if plan == nil || plan.pending == nil || plan.pending.closed || plan.pending.service != s {
		return Delivery{}, ErrStale
	}
	p := plan.pending
	p.closed = true
	data, err := p.currentData(current, now)
	if err != nil {
		return Delivery{}, err
	}
	result := Package{
		Schema: "adam-agent-context/v1", Role: current.Role, EngagementID: current.EngagementID,
		Policy: p.review.Policy, Evidence: Evidence{current.EvidenceID, current.SHA256, data},
	}
	return Delivery{result, s.memoryStatus(current), p}, nil
}

// Revalidate checks a confirmed delivery against the live local selection. It
// cannot approve a preview or extend its original window during host I/O.
func (d *Delivery) Revalidate(current Selection, now time.Time) error {
	if d == nil || d.approved == nil {
		return ErrStale
	}
	data, err := d.approved.currentData(current, now)
	c := &d.Context
	if err != nil || c.Role != current.Role || c.EngagementID != current.EngagementID ||
		c.Schema != "adam-agent-context/v1" || c.Policy != d.approved.review.Policy ||
		c.Evidence.ID != current.EvidenceID || c.Evidence.SHA256 != current.SHA256 || !bytes.Equal(data, c.Evidence.Data) {
		return ErrStale
	}
	return nil
}

func (p *pendingReview) currentData(current Selection, now time.Time) ([]byte, error) {
	if current != p.review.Selection || now.Before(p.opened) || !now.Before(p.review.Expires) {
		return nil, ErrStale
	}
	_, binding, err := p.service.currentEngagement(current, now)
	if err != nil || binding != p.subject {
		return nil, ErrStale
	}
	data, err := p.service.evidence.ReadAgentFixture(current.EngagementID, current.EvidenceID, current.SHA256)
	if err != nil {
		return nil, ErrStale
	}
	return data, nil
}

func (s *Service) currentEngagement(sel Selection, now time.Time) (core.Engagement, [sha256.Size]byte, error) {
	var empty [sha256.Size]byte
	if s == nil || s.engagements == nil || s.evidence == nil {
		return core.Engagement{}, empty, ErrEngagement
	}
	e, err := s.engagements.Get(sel.EngagementID)
	if err != nil || e.ID != sel.EngagementID {
		return core.Engagement{}, empty, ErrEngagement
	}
	d := core.Evaluate(&e, core.Request{EngagementID: sel.EngagementID, Target: labTarget, Method: labMethod}, now)
	if d.Result != "in_scope_only" {
		return core.Engagement{}, empty, ScopeDenied{d.Reason}
	}
	// Include all current fields (including non-exported RoE) in the
	// private binding; matching Scope alone does not establish freshness.
	encoded, err := json.Marshal(e)
	if err != nil {
		return core.Engagement{}, empty, ErrEngagement
	}
	return e, sha256.Sum256(encoded), nil
}

func (s *Service) memoryStatus(sel Selection) MemoryStatus {
	if !sel.CheckMemory {
		return MemoryNotRequested
	}
	if s.memory == nil {
		return MemoryUnavailable
	}
	found, err := s.memory.Recall(sel.EngagementID, sel.EvidenceID, sel.SHA256)
	switch {
	case err != nil:
		return MemoryUnavailable
	case found:
		return MemoryMatch
	default:
		return MemoryNotFound
	}
}

func lowerHex(value string, length int) bool {
	return len(value) == length && strings.Trim(value, "0123456789abcdef") == ""
}
