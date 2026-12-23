// Package projectdocs implements the local, human-approved synthetic
// document flow. It is not a model tool or an activity authorization service.
package projectdocs

import (
	"errors"
	"os"
	"reflect"
	"sync"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

var (
	ErrRoots      = errors.New("unsafe project, HOME or XDG directory")
	ErrEngagement = errors.New("synthetic engagement is missing, unsafe or changed")
	ErrSelection  = errors.New("select the exact synthetic inventory document")
	ErrPlan       = errors.New("missing, stale or mismatched document approval")
	ErrImport     = errors.New("document or destination changed, or evidence could not be published")
	ErrDurability = errors.New("evidence published; durability unconfirmed, verify the receipt before retrying")
)

type Document string

const (
	Inventory      Document = "inventory"
	DemoEngagement          = "demo"
	approvalTTL             = 2 * time.Minute
)

type Selection struct {
	Document     Document
	EngagementID string
}

// Session and Plan are process-local identities. Only the trusted adapter
// creates a Session for the human UI; neither identity can be serialized.
type Session struct{ issued bool }
type Plan struct{ marker byte }

func NewSession() *Session { return &Session{issued: true} }

// Review is the exact display value held by the adapter for confirmation,
// not a serialization format or a bearer credential.
type Review struct {
	Selection
	ProjectKey, EvidenceID, SHA256 string
	Size                           int64
	ExpiresAt                      time.Time
}

// Reference is the byte-free locator used to verify a receipt after reopening.
type Reference struct {
	ProjectKey, EngagementID, EvidenceID, SHA256 string
}

type Receipt struct {
	Reference
	Size       int64
	ImportedAt time.Time
}

type Config struct {
	Workspace, Home, Data, State string
	// Now is trusted configuration for deterministic tests. Nil uses time.Now.
	Now func() time.Time
}

type Service struct{ state *serviceState }

type serviceState struct {
	mu          sync.Mutex
	roots       *projectpaths.Roots
	engagements engagementstore.Store
	now         func() time.Time
	pending     *pending
	work        *workPending // registration, archive or resume; see work_linux.go
}

type pending struct {
	plan    *Plan
	session *Session
	review  Review
	store   *evidencestore.Store
	preview evidencestore.Preview
	record  *engagementstore.Observation
}

func (p *pending) close() {
	p.record.Close()
	p.store.CloseProject()
}

// Open is read-only. It accepts trusted adapter configuration, not model
// input. Close it when the helper ends or the UI session is dropped.
func Open(c Config) (*Service, error) {
	roots, err := projectpaths.Open(c.Workspace, c.Home, c.Data, c.State)
	if err != nil {
		return nil, ErrRoots
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	engagements := engagementstore.NewProject(roots.Check, func() (engagementstore.ProjectDirectory, error) {
		d, err := roots.State("engagements")
		if err != nil {
			return nil, err
		}
		return d, nil
	})
	return &Service{state: &serviceState{roots: roots, engagements: engagements, now: c.Now}}, nil
}

func (s *Service) Close() {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.pending != nil {
		st.pending.close()
		st.pending = nil
	}
	if st.work != nil {
		st.work.close()
		st.work = nil
	}
	if st.roots != nil {
		st.roots.Close()
		st.roots = nil
	}
}

// InitializeDemo is a separate, explicit operation for provisioning a scratch
// project. It never substitutes for Select or authorizes a method.
func (s *Service) InitializeDemo() error {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.roots == nil || st.pending != nil || st.work != nil {
		return ErrPlan
	}
	if e, err := st.engagements.Get(DemoEngagement); err == nil {
		if isDemo(e) {
			return nil
		}
		return ErrEngagement
	} else if !errors.Is(err, os.ErrNotExist) {
		return ErrEngagement
	}
	if err := st.engagements.Create(demoRecord()); err != nil {
		return ErrEngagement
	}
	return nil
}

// Select is the first operation allowed to inspect the exact fixture. It
// requires explicit operator choices and performs no filesystem writes.
func (s *Service) Select(session *Session, sel Selection) (*Plan, Review, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.roots == nil || session == nil || !session.issued {
		return nil, Review{}, ErrPlan
	}
	if err := st.ready(session); err != nil {
		return nil, Review{}, err
	}
	if sel.Document != Inventory {
		return nil, Review{}, ErrSelection
	}
	if sel.EngagementID != DemoEngagement {
		return nil, Review{}, ErrEngagement
	}
	e, observation, err := st.engagements.ObserveProject(sel.EngagementID)
	if err != nil {
		return nil, Review{}, ErrEngagement
	}
	if !isDemo(e) {
		observation.Close()
		return nil, Review{}, ErrEngagement
	}
	var deadline time.Time
	guard := func() error {
		if !st.now().Before(deadline) {
			return ErrPlan
		}
		if observation.Check() != nil {
			return ErrEngagement
		}
		return nil
	}
	store, err := st.evidenceStore(guard)
	if err != nil {
		observation.Close()
		return nil, Review{}, ErrRoots
	}
	preview, err := store.Preview(sel.EngagementID, evidencestore.ProjectInventoryFile, declaration())
	if err != nil {
		observation.Close()
		store.CloseProject()
		return nil, Review{}, ErrSelection
	}
	deadline = st.now().Add(approvalTTL)
	r := Review{sel, st.roots.Key(), preview.Evidence.ID, preview.Evidence.SHA256, preview.Evidence.Size, deadline}
	p := &Plan{}
	st.pending = &pending{p, session, r, store, preview, observation}
	return p, r, nil
}

// Confirm consumes the plan before validation, including on a failed attempt.
// The exact Review must come from Select, not back from chat or decoded JSON.
func (s *Service) Confirm(session *Session, plan *Plan, review Review) (Receipt, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	p := st.take(plan)
	if p == nil {
		return Receipt{}, ErrPlan
	}
	defer p.close()
	if p.session != session || p.review != review || !st.now().Before(review.ExpiresAt) {
		return Receipt{}, ErrPlan
	}
	if p.record.Check() != nil {
		return Receipt{}, ErrEngagement
	}
	e, err := p.store.Import(p.preview)
	switch {
	case err == nil:
		return receipt(st.roots.Key(), e), nil
	case errors.Is(err, evidencestore.ErrSyncUnconfirmed):
		return receipt(st.roots.Key(), e), ErrDurability
	case errors.Is(err, ErrPlan):
		return Receipt{}, ErrPlan
	case errors.Is(err, ErrEngagement):
		return Receipt{}, ErrEngagement
	default:
		return Receipt{}, ErrImport
	}
}

func (s *Service) Cancel(session *Session, plan *Plan) error {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	p := st.take(plan)
	if p == nil {
		return ErrPlan
	}
	p.close()
	if p.session != session {
		return ErrPlan
	}
	return nil
}

func (st *serviceState) take(plan *Plan) *pending {
	p := st.pending
	if p == nil || p.plan != plan {
		return nil
	}
	st.pending = nil
	return p
}

// Verify returns only an integrity state and, on success, receipt fields.
// It rechecks the managed copy rather than consuming UI or memory state.
func (s *Service) Verify(ref Reference) (Receipt, core.IntegrityState) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.roots == nil || ref.ProjectKey != st.roots.Key() || ref.EngagementID != DemoEngagement {
		return Receipt{}, core.IntegrityUnverifiable
	}
	engagement, observation, err := st.engagements.ObserveProject(ref.EngagementID)
	if err != nil {
		return Receipt{}, core.IntegrityUnverifiable
	}
	defer observation.Close()
	if !isDemo(engagement) {
		return Receipt{}, core.IntegrityUnverifiable
	}
	store, err := st.evidenceStore(nil)
	if err != nil {
		return Receipt{}, core.IntegrityUnverifiable
	}
	defer store.CloseProject()
	e, integrity := store.VerifyProject(ref.EvidenceID)
	if observation.Check() != nil {
		return Receipt{}, core.IntegrityUnverifiable
	}
	if integrity != core.IntegrityIntact {
		return Receipt{}, integrity
	}
	if e.SHA256 != ref.SHA256 || e.SHA256 != managedownership.Hash([]byte(evidencestore.InventoryFixtureText)) {
		return Receipt{}, core.IntegrityModified
	}
	if e.Name != evidencestore.ProjectInventoryFile || e.Declared != declaration() {
		return Receipt{}, core.IntegrityInvalidMetadata
	}
	return receipt(st.roots.Key(), e), core.IntegrityIntact
}

func (st *serviceState) evidenceStore(guard func() error) (*evidencestore.Store, error) {
	dest, err := st.roots.Data("engagements", DemoEngagement, "evidence")
	if err != nil {
		return nil, err
	}
	store, err := evidencestore.NewProject(st.roots, dest, DemoEngagement, guard)
	if err != nil {
		dest.Close()
	}
	return store, err
}

func receipt(key string, e core.Evidence) Receipt {
	return Receipt{Reference{key, e.EngagementID, e.ID, e.SHA256}, e.Size, e.ImportedAt}
}

func declaration() core.EvidenceDeclaration {
	return core.EvidenceDeclaration{Kind: "document", Provenance: "Synthetic inventory fixture selected by the operator"}
}

func demoRecord() core.Engagement {
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	window := core.Window{Start: start, End: start.Add(time.Hour)}
	scope, err := core.NewScope([]string{"inventory.example"}, nil)
	if err != nil {
		panic("invalid built-in synthetic engagement scope")
	}
	return core.Engagement{
		ID: DemoEngagement, Name: "Synthetic document demo", Client: "Example",
		Objectives: "Associate and verify a local synthetic document",
		Status:     "draft", Authorization: "absent", Scope: scope, Window: window, Created: start, Updated: start,
		Rules: core.Rules{Work: window, Allowed: []string{"review"}, Prohibited: []string{},
			Restrictions: []string{}, Limits: []string{}, Approvals: []string{}},
	}
}

func isDemo(e core.Engagement) bool { return reflect.DeepEqual(e, demoRecord()) }
