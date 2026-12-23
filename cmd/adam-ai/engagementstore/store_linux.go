// Package engagementstore publishes immutable engagement snapshots on Linux.
package engagementstore

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

type Store struct {
	lab, home, dir string
	project        *projectAdapter
}
type envelope struct {
	Schema int
	Record core.Engagement
}
type Summary = core.Summary

const (
	limit          = 1 << 20
	directoryFlags = unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_RDONLY
)

func New(lab, home, workspace, xdg string) (Store, error) {
	if xdg == "" {
		xdg = home + "/.local/state"
	}
	if !strings.HasPrefix(lab, "/tmp/") || lab != filepath.Clean(lab) || home != lab+"/home" || workspace != lab+"/workspace" || xdg != filepath.Clean(xdg) || !strings.HasPrefix(xdg, home+"/") || strings.IndexFunc(xdg, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return Store{}, errors.New("engagements require an isolated lab HOME, workspace and XDG state directory")
	}
	return Store{lab: lab, home: home, dir: xdg + "/adam-ai/engagements"}, nil
}

// Walk from / using directory descriptors. Only missing descendants of HOME
// are created; an absent lab or HOME is never initialized by this adapter.
func (s Store) directory(create bool) (*os.File, error) {
	if s.dir == "" {
		return nil, errors.New("no engagement store configured")
	}
	flags := directoryFlags
	fd, err := unix.Open("/", flags, 0)
	if err != nil {
		return nil, err
	}
	path := ""
	for _, part := range strings.Split(s.dir[1:], "/") {
		path += "/" + part
		next, e := unix.Openat(fd, part, flags, 0)
		if errors.Is(e, unix.ENOENT) && create && strings.HasPrefix(path, s.home+"/") {
			if e = publishPrivateDirectory(fd, part, flags, false); e == nil {
				next, e = unix.Openat(fd, part, flags, 0)
			} else {
				e = fmt.Errorf("create %s: %w", path, e)
			}
		}
		unix.Close(fd)
		if e != nil {
			return nil, e
		}
		fd = next
		if path == s.lab || strings.HasPrefix(path, s.lab+"/") {
			var st unix.Stat_t
			e = unix.Fstat(fd, &st)
			if e != nil || st.Uid != uint32(os.Geteuid()) || st.Mode&0022 != 0 || (path == s.lab || path == s.home || path == s.dir) && st.Mode&0777 != 0700 {
				unix.Close(fd)
				return nil, errors.New("state directory has unsafe ownership or permissions")
			}
		}
	}
	return os.NewFile(uintptr(fd), "engagements"), nil
}

// Prepare under a fresh exclusive name: another creator may win the final
// name. Never chmod that winner, or leave a masked mode at the final name.
func publishPrivateDirectory(parent int, name string, flags int, exclusive bool) (err error) {
	tmp := ".pending-dir-" + rand.Text()
	if err = unix.Mkdirat(parent, tmp, 0700); err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			if cleanup := unix.Unlinkat(parent, tmp, unix.AT_REMOVEDIR); cleanup != nil {
				err = errors.Join(err, fmt.Errorf("%w: inspect temporary directory %s: %w", ErrCleanupPending, tmp, cleanup))
			}
		}
	}()
	fd, err := unix.Openat(parent, tmp, flags, 0)
	if err != nil {
		return fmt.Errorf("open new private directory: %w", err)
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err = unix.Fstat(fd, &st); err != nil {
		return err
	}
	if st.Uid != uint32(os.Geteuid()) || st.Mode&0077 != 0 {
		return errors.New("unexpected owner or permissions on new directory")
	}
	if err = unix.Fchmod(fd, 0700); err != nil {
		return fmt.Errorf("set new directory permissions: %w", err)
	}
	if err = unix.Fsync(fd); err != nil {
		return err
	}
	if err = unix.Renameat2(parent, tmp, parent, name, unix.RENAME_NOREPLACE); err != nil {
		if !exclusive && errors.Is(err, unix.EEXIST) {
			return nil
		}
		return err
	}
	published = true
	if err = unix.Fsync(parent); err != nil {
		return fmt.Errorf("%w: private directory created, parent sync failed: %w", ErrSyncUnconfirmed, err)
	}
	return nil
}

func (s Store) Create(e core.Engagement) (err error) {
	if err := e.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(envelope{1, e})
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("engagement exceeds size limit")
	}
	times := [6]time.Time{e.Created, e.Updated, e.Window.Start, e.Window.End, e.Rules.Work.Start, e.Rules.Work.End}
	if !validWireTimes(data, &times) {
		return errors.New("record contains an unrepresentable timestamp")
	}
	dir, check, cleanup, err := s.createDirectory()
	if err != nil {
		return err
	}
	defer dir.Close()
	defer cleanup()
	d := int(dir.Fd())
	tmp := ".pending-" + rand.Text()
	fd, err := unix.Openat(d, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), tmp)
	published := false
	defer func() {
		if !published {
			if cleanup := unix.Unlinkat(d, tmp, 0); cleanup != nil {
				err = errors.Join(err, fmt.Errorf("%w: inspect %s: %w", ErrCleanupPending, filepath.Join(s.dir, tmp), cleanup))
			}
		}
	}()
	// O_EXCL returned the descriptor for our new file. Never adjust a
	// pre-existing record or change the process-wide umask.
	if err = f.Chmod(0600); err != nil {
		_ = f.Close()
		return fmt.Errorf("set new file permissions: %w", err)
	}
	info, err := f.Stat()
	if err != nil || info.Mode().Perm() != 0600 {
		_ = f.Close()
		return errors.New("cannot create a private 0600 engagement file")
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = check(); err != nil {
		return err
	}
	if err = unix.Renameat2(d, tmp, d, e.ID+".json", unix.RENAME_NOREPLACE); err != nil {
		return fmt.Errorf("could not publish new engagement without replacement: %w", err)
	}
	published = true
	if err = dir.Sync(); err != nil {
		return fmt.Errorf("%w: record %s published; directory sync failed: %w", ErrSyncUnconfirmed, e.ID, err)
	}
	return nil
}

func readRecord(dir *os.File, id string) (core.Engagement, error) {
	var empty core.Engagement
	name := id + ".json"
	var st unix.Stat_t
	safe := func() bool {
		return st.Mode&unix.S_IFMT == unix.S_IFREG && st.Mode&07777 == 0600 && st.Uid == uint32(os.Geteuid()) && st.Nlink == 1 && st.Size <= limit
	}
	if err := unix.Fstatat(int(dir.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return empty, err
	}
	if !safe() {
		return empty, errors.New("unsafe engagement file")
	}
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return empty, err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	if err = unix.Fstat(fd, &st); err != nil || !safe() {
		return empty, errors.New("unsafe opened engagement")
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return empty, err
	}
	return decodeRecord(b, id)
}

func decodeRecord(b []byte, id string) (core.Engagement, error) {
	var empty core.Engagement
	var env envelope
	if len(b) > limit || !validWireTimes(b, nil) || json.Unmarshal(b, &env) != nil || env.Schema != 1 || env.Record.ID != id || env.Record.Validate() != nil {
		return empty, errors.New("invalid or incomplete engagement record")
	}
	// This is a private, versioned format, not a JSON import API. Exact
	// encoding also rejects omitted, duplicated, unknown and case-folded keys.
	canonical, err := json.Marshal(env)
	if err != nil || !bytes.Equal(canonical, b) {
		return empty, errors.New("noncanonical engagement record")
	}
	return env.Record, nil
}

// Validate the original strings, before time.Time's JSON decoder can normalize
// them. On create, also prove that the encoded values preserve the input
// instants (for example a timezone with a sub-minute offset would lose data).
func validWireTimes(b []byte, expected *[6]time.Time) bool {
	type window struct{ Start, End string }
	var wire struct {
		Record struct {
			Created, Updated string
			Window           window
			Rules            struct{ Work window }
		}
	}
	if json.Unmarshal(b, &wire) != nil {
		return false
	}
	r := wire.Record
	for i, value := range [...]string{r.Created, r.Updated, r.Window.Start, r.Window.End, r.Rules.Work.Start, r.Rules.Work.End} {
		if t, err := core.ParseTimestamp(value); err != nil || expected != nil && !t.Equal(expected[i]) {
			return false
		}
	}
	return true
}

func (s Store) Get(id string) (core.Engagement, error) {
	if !core.ValidID(id) {
		return core.Engagement{}, errors.New("invalid engagement ID")
	}
	if s.project != nil {
		record, observed, err := s.ObserveProject(id)
		if observed != nil {
			observed.Close()
		}
		return record, err
	}
	d, err := s.directory(false)
	if err != nil {
		return core.Engagement{}, err
	}
	defer d.Close()
	return readRecord(d, id)
}
func (s Store) List() ([]Summary, error) {
	d, done, err := s.listDirectory()
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer done()
	var items []Summary
	var rejected RejectedEntries
	for {
		names, err := d.Readdirnames(32)
		for _, name := range names {
			id, ok := strings.CutSuffix(name, ".json")
			if !ok || !core.ValidID(id) {
				rejected++
				continue
			}
			e, err := readRecord(d, id)
			if err != nil {
				rejected++
				continue
			}
			items = append(items, Summary{ID: id, Name: e.Name, Client: e.Client, Status: e.Status})
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	slices.SortFunc(items, func(a, b Summary) int { return strings.Compare(a.ID, b.ID) })
	if rejected != 0 {
		return items, rejected
	}
	return items, nil
}
