package evidencememory

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

var errStorage = errors.New("Engram is unavailable: the lab memory directory is unsafe or inaccessible")

const dirFlags = unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_RDONLY

func (b *Bridge) safeLab() bool {
	if b.lab == "" || b.root == "" {
		return false
	}
	for _, path := range []string{b.home, b.workspace} {
		f, err := b.openDir(path, false)
		if err != nil {
			return false
		}
		f.Close()
	}
	return true
}

// Like engagementstore, walk from / without following links. Only descendants
// of the already private HOME may be created; never repair existing modes.
func (b *Bridge) openDir(path string, create bool) (*os.File, error) {
	fd, err := unix.Open("/", dirFlags, 0)
	if err != nil {
		return nil, err
	}
	current := ""
	for _, part := range strings.Split(path[1:], "/") {
		current += "/" + part
		canCreate := create && strings.HasPrefix(current, b.home+"/")
		next, err := openChild(fd, part, canCreate)
		unix.Close(fd)
		if err != nil {
			if errors.Is(err, unix.ENOENT) && !strings.HasPrefix(current, b.home+"/") {
				return nil, errStorage // A missing lab ancestor is not an empty store.
			}
			return nil, err
		}
		fd = next
		if current == b.lab || strings.HasPrefix(current, b.lab+"/") {
			strict := current == b.lab || current == b.home || current == b.workspace ||
				current == b.root || strings.HasPrefix(current, b.root+"/")
			if !ownedDirectory(fd, strict) {
				unix.Close(fd)
				return nil, errStorage
			}
		}
	}
	return os.NewFile(uintptr(fd), path), nil
}

func openChild(fd int, name string, create bool) (int, error) {
	next, err := unix.Openat(fd, name, dirFlags, 0)
	if create && errors.Is(err, unix.ENOENT) {
		if err := mkdirPrivate(fd, name); err != nil {
			return -1, err
		}
		return unix.Openat(fd, name, dirFlags, 0)
	}
	return next, err
}

func mkdirPrivate(fd int, name string) error {
	err := unix.Mkdirat(fd, name, 0700)
	if errors.Is(err, unix.EEXIST) {
		return nil
	}
	return err
}

func ownedDirectory(fd int, strict bool) bool {
	var stat unix.Stat_t
	return unix.Fstat(fd, &stat) == nil && stat.Uid == uint32(os.Geteuid()) &&
		stat.Mode&07022 == 0 && (!strict || stat.Mode&0777 == 0700)
}

type scope struct {
	binary    string
	run, data *os.File
	lock      *os.File
	sandbox   *sandbox
}

func (s *scope) close() {
	s.data.Close()
	if s.sandbox != nil {
		s.sandbox.close()
	} else {
		s.run.Close()
	}
	s.lock.Close()
}

func (b *Bridge) open(owner string, create bool) (*scope, error) {
	if b != nil && b.roots != nil {
		return b.openProjectScope(owner, create)
	}
	if b == nil || !b.safeLab() {
		return nil, errLab
	}
	if err := checkExecutable(b.binary); err != nil {
		return nil, err
	}
	return b.openScope(owner, create)
}

func (b *Bridge) openScope(owner string, create bool) (*scope, error) {
	lock, err := b.openDir(filepath.Join(b.root, owner), create)
	if !create && errors.Is(err, unix.ENOENT) {
		return nil, nil
	}
	if err != nil {
		return nil, errStorage
	}
	if !lockDirectory(lock) {
		lock.Close()
		return nil, errors.New("Engram is unavailable: lab evidence memory is busy or cannot be locked")
	}
	run, err := privateChild(lock, "run", create)
	if err != nil {
		lock.Close()
		return nil, errStorage
	}
	data, err := privateChild(lock, "data", create)
	if err != nil {
		run.Close()
		lock.Close()
		return nil, errStorage
	}
	return &scope{binary: b.binary, run: run, data: data, lock: lock}, nil
}

func lockDirectory(f *os.File) bool {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) == nil
}

func privateChild(parent *os.File, name string, create bool) (*os.File, error) {
	fd, err := openChild(int(parent.Fd()), name, create)
	if err != nil {
		return nil, err
	}
	if !ownedDirectory(fd, true) {
		unix.Close(fd)
		return nil, errStorage
	}
	return os.NewFile(uintptr(fd), filepath.Join(parent.Name(), name)), nil
}

func checkExecutable(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("Engram is unavailable: the lab executable is missing")
	}
	var mount unix.Statfs_t
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 ||
		info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 ||
		unix.Statfs(path, &mount) != nil || mount.Flags&unix.ST_RDONLY == 0 || mount.Flags&unix.ST_NOEXEC != 0 {
		return errors.New("Engram is unavailable: expected a read-only lab executable")
	}
	return nil
}

// Engram opens its own files by path. Reject unfamiliar entries, links and
// special files before executing it. The lab must not admit hostile writers
// under the same UID. Nothing outside the two private directories is adopted.
func (s *scope) checkFiles() (empty bool, err error) {
	if s.run != nil {
		work, err := directoryNames(s.run, 1)
		if err != nil || len(work) != 0 {
			return false, errStorage
		}
	}
	names, err := directoryNames(s.data, 8)
	if err != nil {
		return false, errStorage
	}
	db := false
	for _, name := range names {
		switch name {
		case "engram.db":
			db = true
		case ".instance-id", ".instance-id.lock", ".migrate.lock", "engram.db-shm", "engram.db-wal", "engram.db-journal":
		default:
			return false, errStorage
		}
		var st unix.Stat_t
		if unix.Fstatat(int(s.data.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW) != nil ||
			st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&07022 != 0 ||
			st.Uid != uint32(os.Geteuid()) || st.Nlink != 1 {
			return false, errStorage
		}
		if s.sandbox != nil && !sameMount(s.data, name) {
			return false, errStorage
		}
	}
	if !db && len(names) != 0 {
		return false, errStorage
	}
	return !db, nil
}

func directoryNames(dir *os.File, limit int) ([]string, error) {
	// Use a fresh open file description so successive checks restart the scan.
	fd, err := openChild(int(dir.Fd()), ".", false)
	if err != nil {
		return nil, err
	}
	entries := os.NewFile(uintptr(fd), dir.Name())
	defer entries.Close()
	names, err := entries.Readdirnames(limit)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return names, err
}
