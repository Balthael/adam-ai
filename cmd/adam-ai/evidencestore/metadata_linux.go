package evidencestore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

const metadataLimit = 64 << 10

var errInvalidMetadata = errors.New("invalid evidence metadata")

type envelope struct {
	Schema int
	Record core.Evidence
}

func (s *Store) writeMetadata(stage *os.File, e core.Evidence) error {
	b, err := json.Marshal(envelope{1, e})
	if err != nil {
		return err
	}
	if len(b) > metadataLimit {
		return errInvalidMetadata
	}
	if err := s.writeFile(stage, metadataName, "metadata", func(f *os.File) error {
		_, err := f.Write(b)
		return err
	}); err != nil {
		return fmt.Errorf("persist evidence metadata: %w", err)
	}
	return nil
}

func (s *Store) openRecord(engagementID, id string) (*os.File, error) {
	if !lowerHex(id, 32) {
		return nil, errors.New("invalid evidence ID")
	}
	parent, err := s.engagementDir(engagementID, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return openDirectory(parent, id, true)
}

func (s *Store) readMetadata(dir *os.File, engagementID, id string) (core.Evidence, error) {
	f, stamp, err := openRegular(dir, metadataName, true)
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, errUnsafeEntry) {
		return core.Evidence{}, errInvalidMetadata
	}
	if err != nil {
		return core.Evidence{}, err
	}
	defer f.Close()
	if stamp.size > metadataLimit {
		return core.Evidence{}, errInvalidMetadata
	}
	b, err := io.ReadAll(io.LimitReader(f, metadataLimit+1))
	if err != nil {
		return core.Evidence{}, err
	}
	if err := checkFile(f, dir, metadataName, stamp); err != nil {
		return core.Evidence{}, err
	}
	var env envelope
	if int64(len(b)) != stamp.size || json.Unmarshal(b, &env) != nil || env.Schema != 1 {
		return core.Evidence{}, errInvalidMetadata
	}
	e := env.Record
	if e.ID != id || e.EngagementID != engagementID || e.ManagedPath != s.artifactPath(engagementID, id) ||
		!validSource(e.Name) || filepath.Base(e.Name) != e.Name || !lowerHex(e.SHA256, 64) ||
		e.Size < 0 || e.Size > MaxArtifactSize || e.ImportedAt.IsZero() || !validDeclaration(e.Declared) {
		return core.Evidence{}, errInvalidMetadata
	}
	// The private format is canonical. Reject unknown, duplicate and omitted
	// keys as well as altered time encodings. No integrity state is persisted.
	e.ImportedAt = e.ImportedAt.UTC()
	env.Record = e
	canonical, err := json.Marshal(env)
	if err != nil || !bytes.Equal(canonical, b) {
		return core.Evidence{}, errInvalidMetadata
	}
	return e, nil
}

// Describe validates metadata without reading, opening, or stating the
// integrity of the artifact. Verify must be called for any integrity claim.
func (s *Store) Describe(engagementID, id string) (core.Evidence, error) {
	dir, err := s.openRecord(engagementID, id)
	if err != nil {
		return core.Evidence{}, err
	}
	defer dir.Close()
	return s.readMetadata(dir, engagementID, id)
}

// Verify reads both the metadata and the bounded managed bytes afresh.
func (s *Store) Verify(engagementID, id string) (core.Evidence, core.IntegrityState) {
	dir, err := s.openRecord(engagementID, id)
	if errors.Is(err, os.ErrNotExist) {
		return core.Evidence{}, core.IntegrityMissing
	}
	if err != nil {
		return core.Evidence{}, core.IntegrityUnverifiable
	}
	defer dir.Close()
	e, err := s.readMetadata(dir, engagementID, id)
	if errors.Is(err, errInvalidMetadata) {
		return core.Evidence{}, core.IntegrityInvalidMetadata
	}
	if err != nil {
		return core.Evidence{}, core.IntegrityUnverifiable
	}
	f, stamp, err := openRegular(dir, artifactName, true)
	if errors.Is(err, os.ErrNotExist) {
		return e, core.IntegrityMissing
	}
	if err != nil {
		return e, core.IntegrityUnverifiable
	}
	defer f.Close()
	a := artifactReader{f, dir, artifactName, stamp}
	hash, err := a.digest(io.Discard)
	if errors.Is(err, errSizeLimit) {
		// Outside the read cap, the observed size already disproves a match.
		return e, core.IntegrityModified
	}
	if err != nil {
		return e, core.IntegrityUnverifiable
	}
	if stamp.size != e.Size || hash != e.SHA256 {
		return e, core.IntegrityModified
	}
	return e, core.IntegrityIntact
}
