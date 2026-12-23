package engagementstore

import (
	"errors"
	"io"
	"os"
	"strconv"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

var errProjectRecordChanged = errors.New("project engagement changed")

// ProjectDirectory is a checked snapshot of the per-project registry path.
type ProjectDirectory interface {
	Check() error
	Open(func(*os.File, string) error) (*os.File, error)
	Close()
}

type projectAdapter struct {
	checkRoots    func() error
	openDirectory func() (ProjectDirectory, error)
}

// NewProject selects the existing format and Create/Get under project state.
// The trusted caller supplies a fresh directory snapshot for each operation.
func NewProject(checkRoots func() error, openDirectory func() (ProjectDirectory, error)) Store {
	return Store{project: &projectAdapter{checkRoots, openDirectory}}
}

func (s Store) createDirectory() (*os.File, func() error, func(), error) {
	if s.project == nil {
		dir, err := s.directory(true)
		return dir, func() error { return nil }, func() {}, err
	}
	project := s.project
	tree, err := project.openDirectory()
	if err != nil {
		return nil, nil, nil, err
	}
	dir, err := tree.Open(func(parent *os.File, name string) error {
		return publishPrivateDirectory(int(parent.Fd()), name, directoryFlags, true)
	})
	if err != nil {
		tree.Close()
		return nil, nil, nil, err
	}
	return dir, func() error {
		if err := project.checkRoots(); err != nil {
			return err
		}
		return tree.Check()
	}, tree.Close, nil
}

// listDirectory opens the registry for List without creating it. Project
// roots are rechecked first; an absent registry is os.ErrNotExist.
func (s Store) listDirectory() (*os.File, func(), error) {
	if s.project == nil {
		d, err := s.directory(false)
		if err != nil {
			return nil, nil, err
		}
		return d, func() { d.Close() }, nil
	}
	if err := s.project.checkRoots(); err != nil {
		return nil, nil, err
	}
	tree, err := s.project.openDirectory()
	if err != nil {
		return nil, nil, err
	}
	d, err := tree.Open(nil)
	if err != nil {
		tree.Close()
		return nil, nil, err
	}
	return d, func() { d.Close(); tree.Close() }, nil
}

// Observation pins an immutable registry entry and its ancestors for a
// pending approval. Even replacing the record with identical JSON is a change.
type Observation struct {
	checkRoots func() error
	tree       ProjectDirectory
	node       *os.File
	id         string
	stamp      unix.Stat_t
}

func (o *Observation) Close() {
	o.node.Close()
	o.tree.Close()
}

func (o *Observation) Check() error {
	if err := o.checkRoots(); err != nil {
		return err
	}
	dir, err := o.tree.Open(nil)
	if err != nil {
		return err
	}
	defer dir.Close()
	f, stamp, err := pinProjectRecord(dir, o.id)
	if err != nil {
		return err
	}
	defer f.Close()
	if !sameRecord(stamp, o.stamp) {
		return errProjectRecordChanged
	}
	return nil
}

// ObserveProject validates with the same decoder as Get and retains the exact
// checked entry for later revalidation. Release it when approval ends.
func (s Store) ObserveProject(id string) (core.Engagement, *Observation, error) {
	if s.project == nil || !core.ValidID(id) {
		return core.Engagement{}, nil, errors.New("invalid project engagement")
	}
	tree, err := s.project.openDirectory()
	if err != nil {
		return core.Engagement{}, nil, err
	}
	e, observation, err := observeRecord(s.project.checkRoots, tree, id)
	if err != nil {
		tree.Close()
	}
	return e, observation, err
}

func observeRecord(checkRoots func() error, tree ProjectDirectory, id string) (core.Engagement, *Observation, error) {
	var empty core.Engagement
	dir, err := tree.Open(nil)
	if err != nil {
		return empty, nil, err
	}
	defer dir.Close()
	node, stamp, err := pinProjectRecord(dir, id)
	if err != nil {
		return empty, nil, err
	}
	o := &Observation{checkRoots, tree, node, id, stamp}
	// Reopen our pinned regular inode, not the entry name; in particular a
	// substituted special file must never acquire a readable descriptor.
	record, err := readPinnedRecord(node, stamp, id)
	if err == nil {
		err = o.Check()
	}
	if err != nil {
		node.Close()
		return empty, nil, err
	}
	return record, o, nil
}

func readPinnedRecord(node *os.File, stamp unix.Stat_t, id string) (core.Engagement, error) {
	fd, err := unix.Open("/proc/self/fd/"+strconv.FormatUint(uint64(node.Fd()), 10), unix.O_RDONLY|unix.O_NOATIME|unix.O_CLOEXEC, 0)
	if err != nil {
		return core.Engagement{}, err
	}
	f := os.NewFile(uintptr(fd), id)
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return core.Engagement{}, err
	}
	var after unix.Stat_t
	if unix.Fstat(fd, &after) != nil || !sameRecord(after, stamp) || int64(len(b)) != stamp.Size {
		return core.Engagement{}, errProjectRecordChanged
	}
	return decodeRecord(b, id)
}

func pinProjectRecord(dir *os.File, id string) (*os.File, unix.Stat_t, error) {
	var st unix.Stat_t
	name := id + ".json"
	fd, err := unix.Openat2(int(dir.Fd()), name, &unix.OpenHow{
		Flags:   unix.O_PATH | unix.O_NOFOLLOW | unix.O_CLOEXEC,
		Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV,
	})
	if err != nil {
		return nil, st, err
	}
	f := os.NewFile(uintptr(fd), name)
	if unix.Fstat(int(f.Fd()), &st) != nil || st.Mode != unix.S_IFREG|0600 ||
		st.Uid != uint32(os.Geteuid()) || st.Nlink != 1 || st.Size < 0 || st.Size > limit {
		f.Close()
		return nil, st, errors.New("unsafe project engagement file")
	}
	return f, st, nil
}

func sameRecord(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Uid == b.Uid &&
		a.Nlink == b.Nlink && a.Size == b.Size && a.Ctim == b.Ctim && a.Mtim == b.Mtim
}
