package projectdocs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

// Kind classifies archived engagement work. Findings are stored as
// candidates; nothing in this package validates or promotes them.
type Kind string

const (
	KindEvidence Kind = "evidence"
	KindFinding  Kind = "finding"
	KindReport   Kind = "report"

	// DraftEngagementFile is the agent's engagement draft in the workspace.
	DraftEngagementFile = evidencestore.WorkDir + "/engagement.json"

	maxDraft    = 64 << 10
	maxListed   = 64
	maxRecords  = 256
	maxResumeMD = 16 << 20
)

var (
	ErrDraft       = errors.New("adam-work/engagement.json is missing, unsafe or not a valid engagement draft")
	ErrNotApproved = errors.New("engagement is not approved with a declared authorization")
	ErrSource      = errors.New("select a private regular file under adam-work/; findings and reports must be UTF-8 Markdown (.md)")
	ErrRecordLimit = errors.New("engagement already holds the maximum number of archived records")
)

// Record is a verified, byte-free view of one archived item.
type Record struct {
	Receipt
	Kind      Kind
	Name      string
	Integrity core.IntegrityState
}

// RegistrationReview is the parsed draft shown before U4 registration.
type RegistrationReview struct {
	Engagement core.Engagement
	SHA256     string
	ExpiresAt  time.Time
}

// Archive is the operator's explicit choice of engagement, kind and file.
type Archive struct {
	EngagementID string
	Kind         Kind
	Path         string
}

// ArchiveReview is the exact display value confirmed by the operator.
type ArchiveReview struct {
	Archive
	ProjectKey, EvidenceID, SHA256 string
	Size                           int64
	ExpiresAt                      time.Time
}

// ResumeReview lists what a resume export would contain.
type ResumeReview struct {
	EngagementID, Directory string
	Records                 []Record
	Copies                  int
	ExpiresAt               time.Time
}

type workPending struct {
	plan    *Plan
	session *Session
	review  any
	commit  func(any) (any, error)
	close   func()
}

// Engagements lists this project's U4 registry without creating it.
func (s *Service) Engagements() ([]engagementstore.Summary, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.roots == nil {
		return nil, ErrRoots
	}
	items, err := st.engagements.List()
	var rejected engagementstore.RejectedEntries
	if errors.As(err, &rejected) {
		err = nil // Unreadable entries are skipped, never displayed.
	}
	return items, err
}

// Candidates lists up to 64 archivable files under adam-work/ without
// reading them, and reports whether more files exist.
func (s *Service) Candidates() ([]evidencestore.WorkFile, bool, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.roots == nil {
		return nil, false, ErrRoots
	}
	return evidencestore.ListWorkFiles(st.roots, maxListed)
}

// SelectRegistration reads and validates adam-work/engagement.json. It writes
// nothing; the operator decides draft or approved at confirmation.
func (s *Service) SelectRegistration(session *Session) (*Plan, RegistrationReview, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if err := st.ready(session); err != nil {
		return nil, RegistrationReview{}, err
	}
	b, hash, err := evidencestore.ReadWorkFile(st.roots, DraftEngagementFile, maxDraft)
	if err != nil {
		return nil, RegistrationReview{}, ErrDraft
	}
	now := st.now().UTC().Truncate(time.Second)
	e, err := parseDraft(b, now)
	if err != nil {
		return nil, RegistrationReview{}, fmt.Errorf("%w: %v", ErrDraft, err)
	}
	if _, err := st.engagements.Get(e.ID); err == nil {
		return nil, RegistrationReview{}, fmt.Errorf("%w: engagement %s is already registered", ErrDraft, e.ID)
	}
	r := RegistrationReview{e, hash, st.now().Add(approvalTTL)}
	p := &Plan{}
	st.work = &workPending{p, session, r, func(v any) (any, error) {
		approve := v.(bool)
		fresh, again, err := evidencestore.ReadWorkFile(st.roots, DraftEngagementFile, maxDraft)
		if err != nil || again != hash || !bytes.Equal(fresh, b) {
			return nil, ErrDraft
		}
		if approve {
			if e.Reference == "" {
				return nil, fmt.Errorf("%w: approval needs an authorization Reference", ErrDraft)
			}
			e.Status, e.Authorization = "approved", "declared"
		}
		if err := st.engagements.Create(e); err != nil {
			return nil, ErrEngagement
		}
		return e, nil
	}, func() {}}
	return p, r, nil
}

// ConfirmRegistration consumes the plan and creates the immutable U4 record.
func (s *Service) ConfirmRegistration(session *Session, plan *Plan, review RegistrationReview, approve bool) (core.Engagement, error) {
	v, err := s.state.confirmWork(session, plan, review, approve)
	if err != nil {
		return core.Engagement{}, err
	}
	return v.(core.Engagement), nil
}

// SelectArchive previews one adam-work file for an approved engagement.
func (s *Service) SelectArchive(session *Session, a Archive) (*Plan, ArchiveReview, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if err := st.ready(session); err != nil {
		return nil, ArchiveReview{}, err
	}
	if !evidencestore.WorkSource(a.Path) || (a.Kind != KindEvidence && a.Kind != KindFinding && a.Kind != KindReport) {
		return nil, ArchiveReview{}, ErrSource
	}
	if a.Kind != KindEvidence && !strings.HasSuffix(a.Path, ".md") {
		return nil, ArchiveReview{}, ErrSource
	}
	e, observation, err := st.approved(a.EngagementID)
	if err != nil {
		return nil, ArchiveReview{}, err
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
	store, err := st.workStore(e.ID, guard)
	if err != nil {
		observation.Close()
		return nil, ArchiveReview{}, ErrRoots
	}
	// Keep every engagement within what Records and Resume can list.
	if ids, err := store.List(e.ID); err != nil || len(ids) >= maxRecords {
		observation.Close()
		store.CloseProject()
		if err != nil {
			return nil, ArchiveReview{}, ErrImport
		}
		return nil, ArchiveReview{}, ErrRecordLimit
	}
	preview, err := store.Preview(e.ID, a.Path, workDeclaration(a))
	if err != nil {
		observation.Close()
		store.CloseProject()
		return nil, ArchiveReview{}, ErrSource
	}
	if a.Kind != KindEvidence {
		// Validate the exact bytes the preview hashed; Import rechecks them.
		b, hash, err := evidencestore.ReadWorkFile(st.roots, a.Path, evidencestore.MaxArtifactSize)
		if err != nil || hash != preview.Evidence.SHA256 || !utf8.Valid(b) || len(b) == 0 {
			observation.Close()
			store.CloseProject()
			return nil, ArchiveReview{}, ErrSource
		}
	}
	deadline = st.now().Add(approvalTTL)
	r := ArchiveReview{a, st.roots.Key(), preview.Evidence.ID, preview.Evidence.SHA256, preview.Evidence.Size, deadline}
	p := &Plan{}
	st.work = &workPending{p, session, r, func(any) (any, error) {
		if observation.Check() != nil {
			return nil, ErrEngagement
		}
		saved, err := store.Import(preview)
		switch {
		case err == nil:
		case errors.Is(err, evidencestore.ErrSyncUnconfirmed):
			return record(st.roots.Key(), saved, core.IntegrityIntact), ErrDurability
		case errors.Is(err, ErrPlan):
			return nil, ErrPlan
		case errors.Is(err, ErrEngagement):
			return nil, ErrEngagement
		default:
			return nil, ErrImport
		}
		return record(st.roots.Key(), saved, core.IntegrityIntact), nil
	}, func() { observation.Close(); store.CloseProject() }}
	return p, r, nil
}

// ConfirmArchive consumes the plan and publishes the immutable U6 record.
func (s *Service) ConfirmArchive(session *Session, plan *Plan, review ArchiveReview) (Record, error) {
	v, err := s.state.confirmWork(session, plan, review, nil)
	if v == nil {
		return Record{}, err
	}
	return v.(Record), err
}

// Records lists and re-verifies every archived item of one engagement.
// It works without Engram and never creates storage.
func (s *Service) Records(engagementID string) ([]Record, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.roots == nil {
		return nil, ErrRoots
	}
	return st.records(engagementID)
}

func (st *serviceState) records(engagementID string) ([]Record, error) {
	if !core.ValidID(engagementID) || engagementID == DemoEngagement {
		return nil, ErrEngagement
	}
	_, observation, err := st.engagements.ObserveProject(engagementID)
	if err != nil {
		return nil, ErrEngagement
	}
	defer observation.Close()
	store, err := st.workStore(engagementID, nil)
	if err != nil {
		return nil, ErrRoots
	}
	defer store.CloseProject()
	ids, err := store.List(engagementID)
	if err != nil {
		return nil, ErrImport
	}
	if len(ids) > maxRecords {
		return nil, fmt.Errorf("%w: more than %d records", ErrImport, maxRecords)
	}
	out := make([]Record, 0, len(ids))
	for _, id := range ids {
		e, integrity := store.VerifyProject(id)
		if integrity != core.IntegrityIntact {
			out = append(out, Record{Receipt{Reference: Reference{st.roots.Key(), engagementID, id, ""}}, "", "", integrity})
			continue
		}
		out = append(out, record(st.roots.Key(), e, integrity))
	}
	if observation.Check() != nil {
		return nil, ErrEngagement
	}
	return out, nil
}

// SelectResume prepares a workspace export of the verified Markdown work
// of one engagement plus an index of every record. It writes nothing.
func (s *Service) SelectResume(session *Session, engagementID string) (*Plan, ResumeReview, error) {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	if err := st.ready(session); err != nil {
		return nil, ResumeReview{}, err
	}
	records, err := st.records(engagementID)
	if err != nil {
		return nil, ResumeReview{}, err
	}
	e, observation, err := st.engagements.ObserveProject(engagementID)
	if err != nil {
		return nil, ResumeReview{}, ErrEngagement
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
	store, err := st.workStore(engagementID, guard)
	if err != nil {
		observation.Close()
		return nil, ResumeReview{}, ErrRoots
	}
	copies := 0
	for _, r := range records {
		if r.Integrity == core.IntegrityIntact && r.Kind != KindEvidence {
			copies++
		}
	}
	dir := engagementID + "-" + st.now().UTC().Format("20060102T150405Z")
	deadline = st.now().Add(approvalTTL)
	review := ResumeReview{engagementID, evidencestore.ResumeDir + "/" + dir, records, copies, deadline}
	p := &Plan{}
	st.work = &workPending{p, session, review, func(any) (any, error) {
		files := []evidencestore.ExportFile{{Name: "index.md"}}
		total := int64(0)
		for _, r := range records {
			if r.Integrity != core.IntegrityIntact || r.Kind == KindEvidence {
				continue
			}
			saved, b, err := store.ReadProject(r.EvidenceID, evidencestore.MaxArtifactSize)
			if err != nil || saved.SHA256 != r.SHA256 {
				return nil, ErrImport
			}
			if total += int64(len(b)); total > maxResumeMD {
				return nil, ErrImport
			}
			files = append(files, evidencestore.ExportFile{Name: r.EvidenceID + "-" + r.Name, Data: b})
		}
		files[0].Data = resumeIndex(e, review)
		if err := store.ExportWork(dir, files); err != nil {
			if errors.Is(err, ErrPlan) || errors.Is(err, ErrEngagement) {
				return nil, err
			}
			return nil, ErrImport
		}
		return review.Directory, nil
	}, func() { observation.Close(); store.CloseProject() }}
	return p, review, nil
}

// ConfirmResume consumes the plan and writes the new resume directory.
func (s *Service) ConfirmResume(session *Session, plan *Plan, review ResumeReview) (string, error) {
	v, err := s.state.confirmWork(session, plan, review, nil)
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

// CancelWork discards a pending registration, archive or resume plan.
func (s *Service) CancelWork(session *Session, plan *Plan) error {
	st := s.state
	st.mu.Lock()
	defer st.mu.Unlock()
	w := st.work
	if w == nil || w.plan != plan {
		return ErrPlan
	}
	st.work = nil
	w.close()
	if w.session != session {
		return ErrPlan
	}
	return nil
}

func (st *serviceState) confirmWork(session *Session, plan *Plan, review, arg any) (any, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	w := st.work
	if w == nil || w.plan != plan {
		return nil, ErrPlan
	}
	st.work = nil // Consumed before validation, including on failure.
	defer w.close()
	if w.session != session || !reflect.DeepEqual(w.review, review) || !st.now().Before(expiry(review)) {
		return nil, ErrPlan
	}
	return w.commit(arg)
}

func expiry(review any) time.Time {
	switch r := review.(type) {
	case RegistrationReview:
		return r.ExpiresAt
	case ArchiveReview:
		return r.ExpiresAt
	case ResumeReview:
		return r.ExpiresAt
	}
	return time.Time{}
}

// ready rejects a second live plan of either flow and drops an expired one.
func (st *serviceState) ready(session *Session) error {
	if st.roots == nil || session == nil || !session.issued {
		return ErrPlan
	}
	if st.pending != nil {
		if st.now().Before(st.pending.review.ExpiresAt) {
			return ErrPlan
		}
		st.pending.close()
		st.pending = nil
	}
	if st.work != nil {
		if st.now().Before(expiry(st.work.review)) {
			return ErrPlan
		}
		st.work.close()
		st.work = nil
	}
	return nil
}

func (st *serviceState) approved(id string) (core.Engagement, *engagementstore.Observation, error) {
	if !core.ValidID(id) || id == DemoEngagement {
		return core.Engagement{}, nil, ErrEngagement
	}
	e, observation, err := st.engagements.ObserveProject(id)
	if err != nil {
		return core.Engagement{}, nil, ErrEngagement
	}
	if e.Status != "approved" || e.Authorization != "declared" {
		observation.Close()
		return core.Engagement{}, nil, ErrNotApproved
	}
	return e, observation, nil
}

func (st *serviceState) workStore(engagementID string, guard func() error) (*evidencestore.Store, error) {
	dest, err := st.roots.Data("engagements", engagementID, "evidence")
	if err != nil {
		return nil, err
	}
	store, err := evidencestore.NewProjectWork(st.roots, dest, engagementID, guard)
	if err != nil {
		dest.Close()
	}
	return store, err
}

func workDeclaration(a Archive) core.EvidenceDeclaration {
	provenance := "Workspace file " + a.Path + " selected by the operator in OpenCode"
	if a.Kind == KindFinding {
		provenance += "; candidate finding, not validated"
	}
	return core.EvidenceDeclaration{Kind: string(a.Kind), Provenance: provenance, Provider: "adam-orchestrator"}
}

func record(key string, e core.Evidence, integrity core.IntegrityState) Record {
	return Record{receipt(key, e), Kind(e.Declared.Kind), e.Name, integrity}
}

func resumeIndex(e core.Engagement, r ResumeReview) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# Resume · %s\n\n", e.ID)
	fmt.Fprintf(&b, "- Name: %s\n- Client: %s\n- Status: %s (authorization %s)\n- Scope version: %s\n\n", e.Name, e.Client, e.Status, e.Authorization, e.Scope.Version)
	b.WriteString("Generated from the local Adam store after the operator's approval. Copies are working\n")
	b.WriteString("material: the managed records stay authoritative. Findings remain candidates.\n\n")
	b.WriteString("| Kind | Name | Evidence ID | SHA-256 | Size | Archived (UTC) | Integrity | Copy |\n|---|---|---|---|---|---|---|---|\n")
	for _, rec := range r.Records {
		copyName := "—"
		if rec.Integrity == core.IntegrityIntact && rec.Kind != KindEvidence {
			copyName = rec.EvidenceID + "-" + rec.Name
		}
		archived := ""
		if !rec.ImportedAt.IsZero() {
			archived = rec.ImportedAt.UTC().Format(time.RFC3339)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %s | %s | %s |\n", rec.Kind, mdCell(rec.Name), rec.EvidenceID, rec.SHA256, rec.Size, archived, rec.Integrity, mdCell(copyName))
	}
	return []byte(b.String())
}

func mdCell(s string) string { return strings.NewReplacer("|", "\\|", "`", "\\`").Replace(s) }

type draftWindow struct{ Start, End string }

type draftDocument struct {
	ID, Name, Client, Objectives string
	Reference                    string
	Window                       draftWindow
	Scope                        struct{ Include, Exclude []string }
	Rules                        struct {
		Allowed, Prohibited, Restrictions, Limits, Approvals []string
		Work                                                 draftWindow
	}
}

// parseDraft accepts exactly one strict JSON object without duplicate or
// unknown keys and returns a draft engagement stamped with now.
func parseDraft(b []byte, now time.Time) (core.Engagement, error) {
	if err := rejectDuplicateKeys(b); err != nil {
		return core.Engagement{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var d draftDocument
	if err := dec.Decode(&d); err != nil {
		return core.Engagement{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return core.Engagement{}, errors.New("trailing data after the engagement object")
	}
	if d.ID == DemoEngagement {
		return core.Engagement{}, errors.New("the demo ID is reserved")
	}
	window := func(w draftWindow) (core.Window, error) {
		start, err := core.ParseTimestamp(w.Start)
		if err != nil {
			return core.Window{}, err
		}
		end, err := core.ParseTimestamp(w.End)
		return core.Window{Start: start, End: end}, err
	}
	main, err := window(d.Window)
	if err != nil {
		return core.Engagement{}, err
	}
	work, err := window(d.Rules.Work)
	if err != nil {
		return core.Engagement{}, err
	}
	scope, err := core.NewScope(d.Scope.Include, d.Scope.Exclude)
	if err != nil {
		return core.Engagement{}, err
	}
	empty := func(v []string) []string {
		if v == nil {
			return []string{}
		}
		return v
	}
	e := core.Engagement{
		ID: d.ID, Name: d.Name, Client: d.Client, Objectives: d.Objectives,
		Authorization: "absent", Reference: d.Reference, Status: "draft",
		Window: main, Scope: scope, Created: now, Updated: now,
		Rules: core.Rules{Allowed: d.Rules.Allowed, Prohibited: empty(d.Rules.Prohibited),
			Restrictions: empty(d.Rules.Restrictions), Limits: empty(d.Rules.Limits),
			Approvals: empty(d.Rules.Approvals), Work: work},
	}
	return e, e.Validate()
}

func rejectDuplicateKeys(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	var walk func() error
	walk = func() error {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		switch t {
		case json.Delim('{'):
			seen := map[string]bool{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return err
				}
				key := k.(string)
				if seen[strings.ToLower(key)] {
					return fmt.Errorf("duplicate key %q", key)
				}
				seen[strings.ToLower(key)] = true
				if err := walk(); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		case json.Delim('['):
			for dec.More() {
				if err := walk(); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		}
		return nil
	}
	return walk()
}
