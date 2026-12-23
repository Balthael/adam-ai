package evidencestore

import (
	"errors"
	"os"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

// ProjectInventoryFile is the only source accepted by the project adapter.
const ProjectInventoryFile = "inventory.txt"

var errNotProjectInventory = errors.New("selection is not the exact synthetic inventory fixture")
var projectInventoryHash = managedownership.Hash([]byte(InventoryFixtureText))

type projectAdapter struct {
	roots      ProjectWorkspace
	dest       ProjectDirectory
	engagement string
	guard      func() error
	work       bool // adam-work sources instead of the synthetic inventory
}

// ProjectWorkspace supplies the trusted, identity-bound source directory.
type ProjectWorkspace interface {
	Check() error
	Workspace() (*os.File, error)
}

// ProjectDirectory is the identity-bound evidence destination, including
// the absence of any directories not yet initialized by the publisher.
type ProjectDirectory interface {
	Path() string
	Check() error
	Open(func(*os.File, string) error) (*os.File, error)
	Close()
}

// NewProject binds a project and single engagement without creating storage.
// A nil guard is read-only. A writer's guard runs before storage initialization
// and immediately before each publication; it must revalidate human approval.
// The caller supplies the checked destination and must CloseProject when done.
func NewProject(roots ProjectWorkspace, dest ProjectDirectory, engagementID string, guard func() error) (*Store, error) {
	if !core.ValidID(engagementID) {
		return nil, errors.New("invalid engagement ID")
	}
	return &Store{project: &projectAdapter{roots, dest, engagementID, guard, false}}, nil
}

func (s *Store) CloseProject() {
	s.project.dest.Close()
}

func (s *Store) checkProjectPublication() error {
	project := s.project
	if project.guard == nil {
		return errors.New("project evidence import requires an approval guard")
	}
	if err := project.roots.Check(); err != nil {
		return err
	}
	if err := project.dest.Check(); err != nil {
		return err
	}
	return project.guard()
}

func (s *Store) projectEngagementDir(id string, create bool) (*os.File, error) {
	p := s.project
	if id != p.engagement {
		return nil, errors.New("evidence belongs to another engagement")
	}
	if err := p.roots.Check(); err != nil {
		return nil, err
	}
	if !create {
		return p.dest.Open(nil)
	}
	return p.dest.Open(func(parent *os.File, name string) error {
		_, err := s.publishDirectory(parent, name, "storage", nil, nil, s.checkProjectPublication)
		return err
	})
}

func (s *Store) openProjectSource(path string) (artifactReader, error) {
	if s.project.work {
		return s.openWorkSource(s.project.roots, path)
	}
	if path != ProjectInventoryFile {
		return artifactReader{}, errNotProjectInventory
	}
	d, err := s.project.roots.Workspace()
	if err != nil {
		return artifactReader{}, err
	}
	file, stamp, err := openRegular(d, path, false)
	if err != nil {
		d.Close()
		return artifactReader{}, err
	}
	return artifactReader{file, d, path, stamp}, nil
}

// VerifyProject reuses Verify and checks that the managed directory remained
// attached to the same project path; the caller projects only safe fields.
func (s *Store) VerifyProject(id string) (core.Evidence, core.IntegrityState) {
	engagement := s.project.engagement
	before, err := s.openRecord(engagement, id)
	if errors.Is(err, os.ErrNotExist) {
		return core.Evidence{}, core.IntegrityMissing
	}
	if err != nil {
		return core.Evidence{}, core.IntegrityUnverifiable
	}
	defer before.Close()
	e, state := s.Verify(engagement, id)
	after, err := s.openRecord(engagement, id)
	if err != nil {
		return core.Evidence{}, core.IntegrityUnverifiable
	}
	defer after.Close()
	a, e1 := before.Stat()
	b, e2 := after.Stat()
	if e1 != nil || e2 != nil || !os.SameFile(a, b) {
		return core.Evidence{}, core.IntegrityUnverifiable
	}
	return e, state
}
