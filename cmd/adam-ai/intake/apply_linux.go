package intake

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
	if dirs["/"].exists() {
		return openApprovedProjectDir(parent, dirs)
	}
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
func (s Site) withLabLock(apply func() error) error {
	fd, err := dirFD(s.lab)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("lab busy; review a new plan")
	}
	return apply()
}

// Plan equality includes parent identities, absence, file identity, mode and hashes.
func (s Site) Apply(p Plan, approved bool) error {
	if !approved {
		return errors.New("cancelled; no changes")
	}
	if s.production() {
		return errors.New("project changes require an approved Core plan")
	}
	return s.withLabLock(func() error {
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
	})
}

func (s Site) withSiteLock(dirs map[string]node, apply func() error) error {
	if !s.production() {
		return s.withLabLock(apply)
	}
	fd, err := openApprovedProjectDir(s.workspace, dirs)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("project busy; review a new plan")
	}
	return apply()
}

func (s Site) install(p Plan) error {
	dirs := make(map[string]node, len(p.nodes))
	for path, n := range p.nodes {
		dirs[path] = n
	}
	o := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy())
	defer o.Finish()
	return o.Execute(pipeline.StagePlan{Apply: s.installSteps(p, dirs, map[string]bool{}, "", nil)}).Err
}

// installSteps is the single creation path for U3 and the Core bundle.
// prior supplies directory claims only from a receipt verified for migration.
func (s Site) installSteps(p Plan, dirs map[string]node, scheduled map[string]bool, prefix string, prior *record) []pipeline.Step {
	r := record{Host: "OpenCode", Component: p.resource.id, Workspace: s.workspace, Path: s.target(), Version: version, Prior: "absent", Verification: "SHA-256 verified", Directories: map[string]identity{}, Model: p.model}
	if s.resource.localConfig {
		r.Config = &s.config
	}
	if prior != nil {
		for path, id := range prior.Directories {
			if n := dirs[path]; n.exists() && n.ID == id {
				r.Directories[path] = id
			}
		}
	}
	var steps []pipeline.Step
	for _, path := range p.dirs {
		if dirs[path].exists() || scheduled[path] {
			continue
		}
		scheduled[path] = true
		steps = append(steps, operation{"mkdir " + path, func() error {
			fd, e := parentFD(path, dirs)
			if e != nil {
				return e
			}
			defer unix.Close(fd)
			if e = unix.Mkdirat(fd, filepath.Base(path), 0700); e != nil {
				return e
			}
			n, _, e := inspectAt(fd, path, true, false)
			if e != nil || !n.exists() {
				return fmt.Errorf("partial: cannot identify new directory %s", path)
			}
			dirs[path] = n
			if s.claimableDirectory(path) {
				r.Directories[path] = n.ID
			}
			return nil
		}, func() error {
			// Shared state infrastructure is never a project resource.
			if s.claimableDirectory(path) {
				return discard(path, dirs[path], true, dirs)
			}
			return nil
		}})
	}
	var installed, received node
	steps = append(steps, operation{prefix + "create " + strings.ToLower(p.resource.kind()), func() error {
		var e error
		installed, e = s.create(s.target(), []byte(p.content), dirs)
		return e
	}, func() error { return discard(s.target(), installed, false, dirs) }},
		operation{prefix + "verify content", func() error {
			n, b, e := inspectPlanned(s.target(), true, dirs)
			if e != nil || n != installed || string(b) != p.content {
				return errors.New("installed content did not verify")
			}
			r.File = n
			r.Hash = n.Hash
			return nil
		}, nil}, operation{prefix + "record ownership", func() error {
			var e error
			r.Parents = s.receiptParents(dirs)
			received, e = s.writeRecord(r, dirs)
			return e
		}, func() error { return discard(s.receipt(), received, false, dirs) }})
	return steps
}

func (s Site) writeRecord(r record, dirs map[string]node) (node, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return node{}, err
	}
	return s.create(s.receipt(), append(b, '\n'), dirs)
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
	n, got, readErr := inspectAt(parent, path, false, true)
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
	n, _, e := inspectAt(fd, path, directory, !directory)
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
	moved, _, e := inspectAt(fd, filepath.Join(filepath.Dir(path), hold), directory, !directory)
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
	return cleanupDirectories(p.dirs, p.nodes, p.managed.Directories)
}

func cleanupDirectories(paths []string, dirs map[string]node, owned map[string]identity) error {
	var problems []error
	for _, path := range slices.Backward(paths) {
		if id, ok := owned[path]; ok && dirs[path].exists() && dirs[path].ID == id {
			if err := discard(path, dirs[path], true, dirs); err != nil {
				problems = append(problems, fmt.Errorf("partial directory cleanup: %s: %w", path, err))
			}
		}
	}
	return errors.Join(problems...)
}
