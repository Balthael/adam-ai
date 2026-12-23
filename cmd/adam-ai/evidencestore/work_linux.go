package evidencestore

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

// WorkDir is the only workspace directory whose files the operator may
// archive. Adam-Orchestrator drafts there with OpenCode's own approvals.
const (
	WorkDir   = "adam-work"
	ResumeDir = WorkDir + "/resume"
)

var errNotWorkSource = errors.New("select a canonical file under adam-work/, outside adam-work/resume/")

// WorkSource reports whether path is an archivable workspace-relative file.
func WorkSource(p string) bool {
	return validSource(p) && strings.HasPrefix(p, WorkDir+"/") && p != ResumeDir &&
		!strings.HasPrefix(p, ResumeDir+"/") && strings.Count(p, "/") <= 4
}

// NewProjectWork binds one engagement for archiving operator-selected files
// under adam-work/. The guard contract is the same as NewProject's.
func NewProjectWork(roots ProjectWorkspace, dest ProjectDirectory, engagementID string, guard func() error) (*Store, error) {
	s, err := NewProject(roots, dest, engagementID, guard)
	if err == nil {
		s.project.work = true
	}
	return s, err
}

func (s *Store) openWorkSource(roots ProjectWorkspace, p string) (artifactReader, error) {
	if !WorkSource(p) {
		return artifactReader{}, errNotWorkSource
	}
	return openWorkspaceFile(roots, p)
}

// openWorkspaceFile walks each component without links, mounts or
// group/other-writable entries, then pins the final regular file.
func openWorkspaceFile(roots ProjectWorkspace, p string) (artifactReader, error) {
	d, err := roots.Workspace()
	if err != nil {
		return artifactReader{}, err
	}
	parts := strings.Split(p, "/")
	for _, name := range parts[:len(parts)-1] {
		next, err := openDirectory(d, name, false)
		d.Close()
		if err != nil {
			return artifactReader{}, err
		}
		d = next
	}
	name := parts[len(parts)-1]
	f, stamp, err := openRegular(d, name, false)
	if err != nil {
		d.Close()
		return artifactReader{}, err
	}
	return artifactReader{f, d, name, stamp}, nil
}

// ReadWorkFile returns the bytes and SHA-256 of one bounded adam-work file.
func ReadWorkFile(roots ProjectWorkspace, p string, limit int64) ([]byte, string, error) {
	if !WorkSource(p) && p != WorkDir+"/engagement.json" {
		return nil, "", errNotWorkSource
	}
	in, err := openWorkspaceFile(roots, p)
	if err != nil {
		return nil, "", err
	}
	defer in.close()
	if in.stamp.size > limit {
		return nil, "", errSizeLimit
	}
	var b bytes.Buffer
	hash, err := in.digest(&b)
	if err != nil {
		return nil, "", err
	}
	return b.Bytes(), hash, nil
}

// WorkFile is one listed candidate; Safe is false when Adam would refuse it.
type WorkFile struct {
	Path string
	Size int64
	Safe bool
}

// ListWorkFiles lists at most limit regular files under adam-work/ in sorted
// walk order, excluding adam-work/resume/, and reports whether more exist.
// It never creates directories or reads bytes.
func ListWorkFiles(roots ProjectWorkspace, limit int) ([]WorkFile, bool, error) {
	ws, err := roots.Workspace()
	if err != nil {
		return nil, false, err
	}
	defer ws.Close()
	root, err := openDirectory(ws, WorkDir, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var out []WorkFile
	truncated := false
	errFull := errors.New("listing limit reached")
	var walk func(d *os.File, prefix string) error
	walk = func(d *os.File, prefix string) error {
		names, err := d.Readdirnames(-1)
		if err != nil {
			return err
		}
		slices.Sort(names)
		for _, name := range names {
			p := prefix + "/" + name
			if p == ResumeDir || strings.HasPrefix(name, ".") {
				continue
			}
			var st unix.Stat_t
			if unix.Fstatat(int(d.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW) != nil {
				continue
			}
			switch st.Mode & unix.S_IFMT {
			case unix.S_IFDIR:
				if strings.Count(p, "/") >= 4 {
					continue
				}
				child, err := openDirectory(d, name, false)
				if err != nil {
					continue
				}
				err = walk(child, p)
				child.Close()
				if err != nil {
					return err
				}
			case unix.S_IFREG:
				if !WorkSource(p) {
					continue
				}
				if len(out) == limit {
					truncated = true
					return errFull
				}
				safe := st.Nlink == 1 && st.Uid == uint32(os.Geteuid()) && st.Mode&0022 == 0 && st.Size <= MaxArtifactSize
				out = append(out, WorkFile{p, st.Size, safe})
			}
		}
		return nil
	}
	err = walk(root, WorkDir)
	root.Close()
	if errors.Is(err, errFull) {
		err = nil
	}
	return out, truncated, err
}

// ReadProject returns the managed bytes of one intact record of this
// project's engagement, re-verified against its metadata while reading.
func (s *Store) ReadProject(id string, limit int64) (core.Evidence, []byte, error) {
	before, err := s.openRecord(s.project.engagement, id)
	if err != nil {
		return core.Evidence{}, nil, err
	}
	defer before.Close()
	e, err := s.readMetadata(before, s.project.engagement, id)
	if err != nil {
		return core.Evidence{}, nil, err
	}
	if e.Size > limit {
		return core.Evidence{}, nil, errSizeLimit
	}
	f, stamp, err := openRegular(before, artifactName, true)
	if err != nil {
		return core.Evidence{}, nil, err
	}
	defer f.Close()
	var b bytes.Buffer
	hash, err := artifactReader{f, before, artifactName, stamp}.digest(&b)
	if err != nil {
		return core.Evidence{}, nil, err
	}
	if stamp.size != e.Size || hash != e.SHA256 {
		return core.Evidence{}, nil, errors.New("managed artifact does not match its metadata")
	}
	after, err := s.openRecord(s.project.engagement, id)
	if err != nil {
		return core.Evidence{}, nil, err
	}
	defer after.Close()
	a, e1 := before.Stat()
	c, e2 := after.Stat()
	if e1 != nil || e2 != nil || !os.SameFile(a, c) {
		return core.Evidence{}, nil, errors.New("managed record moved while reading")
	}
	return e, b.Bytes(), nil
}

// ExportFile is one file written by ExportWork.
type ExportFile struct {
	Name string
	Data []byte
}

// ExportWork publishes adam-work/resume/<name>/ as a new private directory
// with the given files. It creates only missing private parents, never
// replaces an entry, and runs the approval guard before publication.
func (s *Store) ExportWork(name string, files []ExportFile) error {
	p := s.project
	if p == nil || !p.work || p.guard == nil {
		return errors.New("resume export requires a guarded project work store")
	}
	if !core.ValidID(name) && !exportName(name) {
		return errors.New("invalid resume directory name")
	}
	entries := make([]string, 0, len(files))
	for _, f := range files {
		if !validSource(f.Name) || path.Base(f.Name) != f.Name || strings.HasPrefix(f.Name, ".") || slices.Contains(entries, f.Name) {
			return errors.New("invalid resume file name")
		}
		entries = append(entries, f.Name)
	}
	if err := s.checkProjectPublication(); err != nil {
		return err
	}
	ws, err := p.roots.Workspace()
	if err != nil {
		return err
	}
	parent := ws
	for _, part := range []string{WorkDir, "resume"} {
		next, err := openDirectory(parent, part, false)
		if errors.Is(err, os.ErrNotExist) {
			err = unix.Mkdirat(int(parent.Fd()), part, 0700)
			if err == nil || err == unix.EEXIST {
				next, err = openDirectory(parent, part, false)
			}
		}
		parent.Close()
		if err != nil {
			return err
		}
		parent = next
	}
	defer parent.Close()
	populate := func(stage *os.File) error {
		for _, f := range files {
			if err := s.writeFile(stage, f.Name, "resume", func(out *os.File) error {
				_, err := io.Copy(out, bytes.NewReader(f.Data))
				return err
			}); err != nil {
				return err
			}
		}
		return nil
	}
	_, err = s.publishDirectory(parent, name, "resume", entries, populate, s.checkProjectPublication)
	return err
}

func exportName(n string) bool {
	return len(n) <= 96 && n != "" && strings.IndexFunc(n, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == 'T' || r == 'Z')
	}) < 0
}
