package intake

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/gentleman-programming/gentle-ai/v5/internal/pipeline"
	"golang.org/x/sys/unix"
)

type operation struct {
	name      string
	run, undo func() error
}

func (o operation) ID() string { return o.name }
func (o operation) Run() error { return o.run() }
func (o operation) Rollback() error {
	if o.undo != nil {
		return o.undo()
	}
	return nil
}

func parentFD(path string, dirs map[string]node) (int, error) {
	parent := filepath.Dir(path)
	fd, e := dirFD(parent)
	if e != nil {
		return -1, e
	}
	var st unix.Stat_t
	if e = unix.Fstat(fd, &st); e != nil || dirs[parent].ID != (identity{uint64(st.Dev), st.Ino}) {
		unix.Close(fd)
		return -1, errors.New("parent replaced; review a new plan")
	}
	return fd, nil
}

// Cooperating installs lock the existing lab directory, without a lock file.
// Plan equality includes parent identities, absence, file identity, mode and hashes.
func (s Site) Apply(p Plan, approved bool) error {
	if !approved {
		return errors.New("cancelled; no changes")
	}
	fd, err := dirFD(s.lab)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("lab busy; review a new plan")
	}
	now, err := s.Preview(p.remove)
	if err != nil {
		return err
	}
	if !p.matches(now) {
		return errors.New("plan changed; approval expired. Review a new plan")
	}
	if p.Conflict != "" {
		return errors.New(p.Conflict)
	}
	if p.remove {
		if p.managed == nil {
			return nil
		}
		return s.remove(p)
	}
	if p.managed != nil {
		return nil
	}
	return s.install(p)
}

func (s Site) install(p Plan) error {
	dirs := make(map[string]node, len(p.nodes))
	for path, n := range p.nodes {
		dirs[path] = n
	}
	r := record{Host: "OpenCode", Component: id, Workspace: s.workspace, Path: s.target(), Version: version, Prior: "absent", Verification: "SHA-256 verified", Directories: map[string]identity{}}
	var steps []pipeline.Step
	for _, path := range p.dirs {
		if dirs[path].exists() {
			continue
		}
		steps = append(steps, operation{"mkdir " + path, func() error {
			fd, e := parentFD(path, dirs)
			if e != nil {
				return e
			}
			defer unix.Close(fd)
			if e = unix.Mkdirat(fd, filepath.Base(path), 0700); e != nil {
				return e
			}
			n, _, e := inspect(path, true, false)
			if e != nil || !n.exists() {
				return fmt.Errorf("partial: cannot identify new directory %s", path)
			}
			dirs[path] = n
			r.Directories[path] = n.ID
			return nil
		}, func() error { return discard(path, dirs[path], true, dirs) }})
	}
	var installed node
	steps = append(steps, operation{"create skill", func() error {
		var e error
		installed, e = s.create(s.target(), []byte(skill), dirs)
		return e
	}, func() error { return discard(s.target(), installed, false, dirs) }},
		operation{"verify content", func() error {
			n, b, e := inspect(s.target(), false, true)
			if e != nil || n != installed || string(b) != skill {
				return errors.New("installed content did not verify")
			}
			r.File = n
			r.Hash = n.Hash
			return nil
		}, nil}, operation{"record ownership", func() error {
			b, e := json.MarshalIndent(r, "", "  ")
			if e != nil {
				return e
			}
			_, e = s.create(s.receipt(), append(b, '\n'), dirs)
			return e
		}, nil})
	o := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy())
	defer o.Finish()
	return o.Execute(pipeline.StagePlan{Apply: steps}).Err
}

func (s Site) create(path string, b []byte, dirs map[string]node) (node, error) {
	parent, e := parentFD(path, dirs)
	if e != nil {
		return node{}, e
	}
	defer unix.Close(parent)
	fd, e := unix.Openat(parent, filepath.Base(path), unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if e != nil {
		return node{}, e
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	if s.writeBytes != nil {
		e = s.writeBytes(path, f, b)
	} else {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	var st unix.Stat_t
	if statErr := unix.Fstat(fd, &st); statErr != nil {
		return node{}, fmt.Errorf("partial: cannot identify %s: %w", path, statErr)
	}
	n, got, readErr := inspect(path, false, true)
	if readErr != nil || n.ID != (identity{uint64(st.Dev), st.Ino}) || st.Ctim != n.Ctime {
		return node{}, fmt.Errorf("partial: new file identity changed at %s; not removing it", path)
	}
	if e == nil && string(got) != string(b) {
		e = errors.New("write readback mismatch")
	}
	if e != nil {
		return node{}, errors.Join(e, discard(path, n, false, dirs))
	}
	return n, nil
}

// Withdraw by no-replace rename in the pinned parent before discarding.
// Recheck the moved object; restore without replacing a new occupant on conflict.
// Shared nonempty directories remain untouched after the attempted rmdir.
func discard(path string, want node, directory bool, dirs map[string]node) error {
	if !want.exists() {
		return errors.New("no identity for rollback")
	}
	fd, e := parentFD(path, dirs)
	if e != nil {
		return e
	}
	defer unix.Close(fd)
	n, _, e := inspect(path, directory, !directory)
	if e != nil {
		return e
	}
	if !n.exists() {
		return nil
	}
	if n != want {
		return fmt.Errorf("preserved changed resource: %s", path)
	}
	name := filepath.Base(path)
	hold := name + ".adam-withdraw"
	if directory {
		check, e := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		if e != nil {
			return e
		}
		dir := os.NewFile(uintptr(check), path)
		names, scanErr := dir.Readdirnames(1)
		dir.Close()
		if len(names) != 0 {
			return nil
		} // Shared now: do not even move it temporarily.
		if scanErr != io.EOF {
			return fmt.Errorf("cannot confirm empty directory %s: %v", path, scanErr)
		}
	}
	if e = unix.Renameat2(fd, name, fd, hold, unix.RENAME_NOREPLACE); e != nil {
		return e
	}
	restore := func(cause error) error {
		if re := unix.Renameat2(fd, hold, fd, name, unix.RENAME_NOREPLACE); re != nil {
			return errors.Join(cause, fmt.Errorf("partial: preserved %s beside %s: %w", hold, path, re))
		}
		return cause
	}
	moved, _, e := inspect(filepath.Join(filepath.Dir(path), hold), directory, !directory)
	if e != nil || moved.ID != want.ID || moved.Mode != want.Mode || moved.Hash != want.Hash {
		return restore(fmt.Errorf("identity changed while withdrawing %s", path))
	}
	flags := 0
	if directory {
		flags = unix.AT_REMOVEDIR
	}
	if e = unix.Unlinkat(fd, hold, flags); e != nil {
		if directory && errors.Is(e, unix.ENOTEMPTY) {
			return restore(nil)
		}
		return restore(e)
	}
	return nil
}
func (s Site) remove(p Plan) error {
	if n := p.nodes[s.target()]; n.exists() {
		if err := discard(s.target(), n, false, p.nodes); err != nil {
			return err
		}
	}
	if err := discard(s.receipt(), p.nodes[s.receipt()], false, p.nodes); err != nil {
		return fmt.Errorf("partial removal: review remaining ownership record: %w", err)
	}
	var problems []error
	for _, path := range slices.Backward(p.dirs) {
		if id, owned := p.managed.Directories[path]; owned && p.nodes[path].exists() && p.nodes[path].ID == id {
			if err := discard(path, p.nodes[path], true, p.nodes); err != nil {
				problems = append(problems, fmt.Errorf("partial directory cleanup: %s: %w", path, err))
			}
		}
	}
	return errors.Join(problems...)
}
