package evidencestore

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

const directoryFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC

var errUnsafeEntry = errors.New("unsafe file type, ownership or permissions")

// Walk each lab ancestor without following links. The lab itself may be a
// mount (as in the launcher); its descendants must not cross a mount.
func (s *Store) openLab() (*os.File, error) {
	if s == nil || s.lab == "" {
		return nil, errors.New("no evidence lab configured")
	}
	fd, err := unix.Open("/", directoryFlags, 0)
	if err != nil {
		return nil, err
	}
	for _, name := range strings.Split(s.lab[1:], "/") {
		next, err := unix.Openat(fd, name, directoryFlags, 0)
		unix.Close(fd)
		if err != nil {
			return nil, fmt.Errorf("open private lab: %w", err)
		}
		fd = next
	}
	d := os.NewFile(uintptr(fd), s.lab)
	if err := checkDirectory(d, true); err != nil {
		d.Close()
		return nil, fmt.Errorf("invalid private lab: %w", err)
	}
	return d, nil
}

func openChild(parent *os.File, name string, flags uint64) (*os.File, error) {
	fd, err := unix.Openat2(int(parent.Fd()), name, &unix.OpenHow{
		Flags:   flags,
		Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV,
	})
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func checkDirectory(d *os.File, private bool) error {
	var st unix.Stat_t
	if err := unix.Fstat(int(d.Fd()), &st); err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != uint32(os.Geteuid()) ||
		st.Mode&0022 != 0 || private && st.Mode&07777 != 0700 {
		return errUnsafeEntry
	}
	return nil
}

func openDirectory(parent *os.File, name string, private bool) (*os.File, error) {
	d, err := openChild(parent, name, directoryFlags)
	if err != nil {
		return nil, err
	}
	if err := checkDirectory(d, private); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (s *Store) engagementDir(id string, create bool) (*os.File, error) {
	if !core.ValidID(id) {
		return nil, errors.New("invalid engagement ID")
	}
	if s.project != nil {
		return s.projectEngagementDir(id, create)
	}
	d, err := s.openLab()
	if err != nil {
		return nil, err
	}
	for i, part := range [...]string{"home", ".local", "share", "adam-ai", "evidence", id} {
		private := i == 0 || i >= 4
		next, err := openDirectory(d, part, private)
		created := false
		if i > 0 && create && errors.Is(err, os.ErrNotExist) {
			created, err = s.publishDirectory(d, part, "storage", nil, nil, nil)
			if err == nil || err == unix.EEXIST {
				next, err = openDirectory(d, part, private)
			}
		}
		if i > 0 && create && !created && err == nil {
			// Another import might have created this directory but not yet
			// synced its parent. Establish durability before writing below it.
			err = s.sync("storage-parent", d)
			if err != nil {
				next.Close()
			}
		}
		d.Close()
		if err != nil {
			return nil, fmt.Errorf("open evidence storage component %q: %w", part, err)
		}
		d = next
	}
	return d, nil
}
