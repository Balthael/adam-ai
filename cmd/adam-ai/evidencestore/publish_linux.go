package evidencestore

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func (s *Store) sync(step string, f *os.File) error {
	if s.syncFile != nil {
		return s.syncFile(step, f)
	}
	return f.Sync()
}

// Both namespace directories and complete records use private staging and
// no-replacement publication. Cleanup only removes unpublished staging data.
func (s *Store) publishDirectory(parent *os.File, name, step string, entries []string, populate func(*os.File) error, check func() error) (published bool, err error) {
	pfd := int(parent.Fd())
	temp := ".pending-" + rand.Text()
	if err := unix.Mkdirat(pfd, temp, 0700); err != nil {
		return false, err
	}
	var node, stage *os.File
	var st unix.Stat_t
	identified := false
	defer func() {
		if stage != nil {
			defer stage.Close()
		}
		if node != nil {
			defer node.Close()
		}
		if !published {
			cleanup := errors.New("cannot identify unpublished staging directory")
			if identified {
				cleanup = clearStaging(parent, temp, stage, st, entries)
			}
			if cleanup == nil {
				return
			}
			err = errors.Join(err, fmt.Errorf("staging cleanup incomplete for %s: %w", temp, cleanup))
		}
	}()
	node, err = openChild(parent, temp, unix.O_PATH|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC)
	if err != nil {
		return false, err
	}
	if err := unix.Fstat(int(node.Fd()), &st); err != nil {
		return false, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != uint32(os.Geteuid()) || st.Mode&0077 != 0 {
		return false, errUnsafeEntry
	}
	identified = true
	// Chmod our own pinned stage, without relaxing the process umask or
	// modifying an existing destination if another publisher wins.
	if err := unix.Chmod(fdPath(node), 0700); err != nil {
		return false, err
	}
	stage, err = openDirectory(parent, temp, true)
	if err != nil {
		return false, err
	}
	var opened unix.Stat_t
	if err := unix.Fstat(int(stage.Fd()), &opened); err != nil || !sameInode(opened, st) {
		stage.Close()
		stage = nil
		return false, errors.New("staging directory changed before opening")
	}
	if populate != nil {
		if err := populate(stage); err != nil {
			return false, err
		}
	}
	if err := s.sync(step, stage); err != nil {
		return false, fmt.Errorf("sync staged directory: %w", err)
	}
	if check != nil {
		if err := check(); err != nil {
			return false, err
		}
	}
	var named unix.Stat_t
	if err := unix.Fstatat(pfd, temp, &named, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return false, err
	}
	if !sameInode(named, st) {
		return false, errors.New("staging directory changed before publication")
	}
	if err := unix.Renameat2(pfd, temp, pfd, name, unix.RENAME_NOREPLACE); err != nil {
		return false, err
	}
	parentStep := "storage-parent"
	if step == "record" {
		parentStep = "parent"
	}
	if err := s.sync(parentStep, parent); err != nil {
		return true, fmt.Errorf("sync publication parent: %w", err)
	}
	return true, nil
}

func sameInode(a, b unix.Stat_t) bool { return a.Dev == b.Dev && a.Ino == b.Ino }

func clearStaging(parent *os.File, temp string, contents *os.File, own unix.Stat_t, entries []string) error {
	pfd := int(parent.Fd())
	var named unix.Stat_t
	if unix.Fstatat(pfd, temp, &named, unix.AT_SYMLINK_NOFOLLOW) != nil || !sameInode(named, own) {
		return errors.New("cannot identify unpublished staging directory")
	}
	var result error
	if contents != nil {
		fd := int(contents.Fd())
		for _, name := range entries {
			if err := unix.Unlinkat(fd, name, 0); err != nil && !errors.Is(err, os.ErrNotExist) {
				result = errors.Join(result, err)
			}
		}
	}
	return errors.Join(result, unix.Unlinkat(pfd, temp, unix.AT_REMOVEDIR))
}

func (s *Store) writeFile(dir *os.File, name, step string, write func(*os.File) error) error {
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), name)
	err = f.Chmod(0600)
	if err == nil {
		err = write(f)
	}
	if err == nil {
		err = s.sync(step, f)
	}
	return errors.Join(err, f.Close())
}
