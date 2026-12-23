// Package evidencestore handles manually imported artifacts on Linux.
package evidencestore

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

// MaxArtifactSize is the inclusive import limit in bytes.
const MaxArtifactSize = 4 << 20

const (
	artifactName = "artifact"
	metadataName = "metadata.json"
)

// ErrSyncUnconfirmed means the record was published, but its parent could not
// be synced. Inspect the returned Evidence ID before attempting another import.
var ErrSyncUnconfirmed = errors.New("evidence publication durability unconfirmed")

var errSourceChanged = errors.New("source changed; review a new preview before importing")

type Store struct {
	lab, root string
	syncFile  func(string, *os.File) error
	project   *projectAdapter
}

// Preview describes a proposed import without writing to the artifact store.
// ImportedAt is zero until import. Only an unmodified preview from this Store
// is accepted, and its source must still match at import.
type Preview struct {
	Evidence core.Evidence
	Source   string
	review   *reviewedImport
}

type reviewedImport struct {
	store    *Store
	evidence core.Evidence
	source   string
	stamp    fileStamp
}

// New accepts the fixed layout of an isolated lab; it neither reads the
// environment nor creates directories.
func New(lab, home, workspace, xdgData string) (*Store, error) {
	if !strings.HasPrefix(lab, "/tmp/") || filepath.Clean(lab) != lab || !displayText(lab, 1024) ||
		home != lab+"/home" || workspace != lab+"/workspace" || xdgData != home+"/.local/share" {
		return nil, errors.New("evidence requires a private /tmp lab with isolated HOME, workspace and XDG data directory")
	}
	return &Store{lab: lab, root: xdgData + "/adam-ai/evidence"}, nil
}

// Preview inspects one bounded regular file named relative to the workspace.
func (s *Store) Preview(engagementID, source string, decl core.EvidenceDeclaration) (Preview, error) {
	if !core.ValidID(engagementID) {
		return Preview{}, errors.New("invalid engagement ID")
	}
	if !validSource(source) {
		return Preview{}, errors.New("source must be a printable, canonical workspace-relative file path")
	}
	if !validDeclaration(decl) {
		return Preview{}, errors.New("declare a kind and provenance; all declaration fields must be printable and at most 1024 bytes")
	}
	if s.project != nil && s.project.work && (engagementID != s.project.engagement || !WorkSource(source)) {
		return Preview{}, errNotWorkSource
	}
	inventory := s.project != nil && !s.project.work
	if inventory && (engagementID != s.project.engagement || source != ProjectInventoryFile) {
		return Preview{}, errNotProjectInventory
	}
	in, err := s.openSource(source)
	if err != nil {
		return Preview{}, fmt.Errorf("open workspace artifact: %w", err)
	}
	defer in.close()
	if inventory && in.stamp.size != int64(len(InventoryFixtureText)) {
		return Preview{}, errNotProjectInventory
	}
	hash, err := in.digest(io.Discard)
	if err != nil {
		return Preview{}, fmt.Errorf("read workspace artifact: %w", err)
	}
	if inventory && hash != projectInventoryHash {
		return Preview{}, errNotProjectInventory
	}
	if err := s.checkSource(source, in.stamp); err != nil {
		return Preview{}, err
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return Preview{}, fmt.Errorf("generate evidence ID: %w", err)
	}
	id := hex.EncodeToString(random[:])
	e := core.Evidence{
		ID: id, EngagementID: engagementID, Name: filepath.Base(source),
		ManagedPath: s.artifactPath(engagementID, id), Size: in.stamp.size, SHA256: hash, Declared: decl,
	}
	return Preview{Evidence: e, Source: source, review: &reviewedImport{s, e, source, in.stamp}}, nil
}

// Import publishes a private directory containing the metadata and independent
// artifact copy. An error with ErrSyncUnconfirmed also returns the record.
func (s *Store) Import(p Preview) (core.Evidence, error) {
	r := p.review
	if r == nil || r.store != s || p.Source != r.source || p.Evidence != r.evidence {
		return core.Evidence{}, errors.New("missing or altered evidence preview; review a new preview")
	}
	if s.project != nil {
		if err := s.checkProjectPublication(); err != nil {
			return core.Evidence{}, err
		}
	}
	in, err := s.openSource(r.source)
	if err != nil || in.stamp != r.stamp {
		if err == nil {
			in.close()
		}
		return core.Evidence{}, errSourceChanged
	}
	defer in.close()
	e := r.evidence
	parent, err := s.engagementDir(e.EngagementID, true)
	if err != nil {
		return core.Evidence{}, fmt.Errorf("prepare evidence storage: %w", err)
	}
	defer parent.Close()
	populate := func(stage *os.File) error {
		if err := s.writeFile(stage, artifactName, "artifact", func(out *os.File) error {
			hash, err := in.digest(out)
			if err != nil {
				return err
			}
			if hash != e.SHA256 {
				return errSourceChanged
			}
			return nil
		}); err != nil {
			return fmt.Errorf("copy artifact: %w", err)
		}
		e.ImportedAt = time.Now().UTC()
		return s.writeMetadata(stage, e)
	}
	published, err := s.publishDirectory(parent, e.ID, "record", []string{artifactName, metadataName}, populate,
		func() error {
			if err := s.checkSource(r.source, r.stamp); err != nil {
				return err
			}
			if s.project != nil {
				return s.checkProjectPublication()
			}
			return nil
		})
	if err == nil {
		return e, nil
	}
	if published {
		return e, fmt.Errorf("%w for ID %s: %w", ErrSyncUnconfirmed, e.ID, err)
	}
	return core.Evidence{}, fmt.Errorf("import not published: %w", err)
}

// List returns sorted IDs by directory entry name, independent of metadata.
// It never creates storage or reads artifacts.
func (s *Store) List(engagementID string) ([]string, error) {
	d, err := s.engagementDir(engagementID, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer d.Close()
	var ids []string
	for {
		names, err := d.Readdirnames(64)
		for _, name := range names {
			if lowerHex(name, 32) {
				ids = append(ids, name)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(ids)
	return ids, nil
}

func (s *Store) artifactPath(engagementID, id string) string {
	if s.project != nil {
		return filepath.Join(s.project.dest.Path(), id, artifactName)
	}
	return filepath.Join(s.root, engagementID, id, artifactName)
}

func lowerHex(s string, length int) bool {
	if len(s) != length {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

func displayText(s string, limit int) bool {
	return len(s) <= limit && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func validDeclaration(d core.EvidenceDeclaration) bool {
	if strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Provenance) == "" {
		return false
	}
	for _, s := range [...]string{d.Kind, d.Provenance, d.Target, d.Task, d.Provider} {
		if !displayText(s, 1024) {
			return false
		}
	}
	return true
}

func validSource(source string) bool {
	return source != "" && source != "." && source != ".." && !filepath.IsAbs(source) &&
		!strings.HasPrefix(source, "../") && filepath.Clean(source) == source && displayText(source, 1024)
}
