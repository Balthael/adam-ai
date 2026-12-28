// Package projectpaths confines the Linux document adapters to checked trees.
package projectpaths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
	"golang.org/x/sys/unix"
)

const DirectoryFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC

var ErrUnsafe = errors.New("unsafe project or storage directory")
var ErrChanged = errors.New("project or storage tree changed")

type unsafeDirectory struct {
	path        string
	owner, mode uint32
}

func (d *unsafeDirectory) Error() string {
	return fmt.Sprintf("%s: %s (owner %d, mode %04o)", ErrUnsafe, d.path, d.owner, d.mode)
}

func (*unsafeDirectory) Unwrap() error { return ErrUnsafe }

// Roots binds the canonical project and HOME until Close. It never discovers
// ambient configuration. The caller serializes use and closes it last.
type Roots struct {
	home, workspace *Tree
	data, state     string
	key             string
}

func Open(workspace, home, data, state string) (*Roots, error) {
	return open(workspace, home, data, state, false)
}

// OpenPersonal is Open for the servers of a user installation, which only read
// the workspace. With umask 0002 a new folder is writable by the account's own
// group; nobody else belongs to it, so that folder is as private as 0755.
func OpenPersonal(workspace, home, data, state string) (*Roots, error) {
	return open(workspace, home, data, state, true)
}

func open(workspace, home, data, state string, personal bool) (*Roots, error) {
	if !canonical(workspace) || !canonical(home) || within(home, workspace) {
		return nil, ErrUnsafe
	}
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	for _, xdg := range []string{data, state} {
		if !canonical(xdg) || within(home, xdg) || within(xdg, workspace) || within(workspace, xdg) {
			return nil, ErrUnsafe
		}
	}
	r := &Roots{data: data, state: state, key: managedownership.Hash([]byte(workspace))}
	var err error
	r.home, err = capture(policy{path: home, ownedFrom: home})
	if err != nil {
		return nil, fmt.Errorf("check HOME: %w", err)
	}
	r.workspace, err = capture(policy{path: workspace, ownedFrom: workspace, personalFrom: personalFrom(personal, workspace, home)})
	if err != nil {
		r.Close()
		return nil, fmt.Errorf("check workspace: %w", err)
	}
	// Validate both storage anchors without creating either of them.
	for _, xdg := range []string{data, state} {
		tree, err := capture(r.storagePolicy(xdg, xdg))
		if err != nil {
			r.Close()
			return nil, fmt.Errorf("check XDG anchor: %w", err)
		}
		tree.Close()
	}
	return r, nil
}

func (r *Roots) Close() {
	r.home.Close()
	r.workspace.Close()
}

func (r *Roots) Check() error {
	if err := r.home.Check(); err != nil {
		return err
	}
	return r.workspace.Check()
}

func (r *Roots) Workspace() (*os.File, error) {
	if err := r.home.Check(); err != nil {
		return nil, err
	}
	return r.workspace.Open(nil)
}

// OpenHomeFile opens a fixed dependency beneath the checked HOME, outside
// the workspace and Git. Owned parents may be traversable, but the direct
// parent must be private. This never creates a directory or a file.
func (r *Roots) OpenHomeFile(parts ...string) (*os.File, error) {
	if len(parts) < 2 {
		return nil, ErrUnsafe
	}
	path := r.home.p.path
	for _, part := range parts {
		if !component(part) {
			return nil, ErrUnsafe
		}
		path = filepath.Join(path, part)
	}
	if within(path, r.workspace.p.path) {
		return nil, ErrUnsafe
	}
	if err := r.workspace.Check(); err != nil {
		return nil, err
	}
	tree, err := r.home.matched()
	if err != nil {
		return nil, err
	}
	defer tree.Close()
	for _, entry := range tree.dirs {
		if err := outsideGit(entry.file); err != nil {
			return nil, err
		}
	}
	tree.p.privateFrom, tree.p.outsideGit = filepath.Dir(path), true
	for _, part := range parts[:len(parts)-1] {
		parent := tree.dirs[len(tree.dirs)-1]
		child, err := OpenAt(parent.file, part, DirectoryFlags)
		if err != nil {
			return nil, err
		}
		if err := tree.add(filepath.Join(parent.name, part), child, false); err != nil {
			return nil, err
		}
	}
	parent := tree.dirs[len(tree.dirs)-1].file
	return OpenAt(parent, filepath.Base(path), unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC)
}

func (r *Roots) Key() string { return r.key }

func (r *Roots) Data(parts ...string) (*Tree, error)  { return r.storage(r.data, parts) }
func (r *Roots) State(parts ...string) (*Tree, error) { return r.storage(r.state, parts) }

func (r *Roots) storage(xdg string, parts []string) (*Tree, error) {
	if err := r.Check(); err != nil {
		return nil, err
	}
	p := r.storagePolicy(xdg, filepath.Join(xdg, "adam-ai", "projects", r.key))
	for _, part := range parts {
		if !component(part) {
			return nil, ErrUnsafe
		}
		p.path = filepath.Join(p.path, part)
	}
	return capture(p)
}

func (r *Roots) storagePolicy(xdg, path string) policy {
	parent := filepath.Dir(xdg)
	if within(xdg, r.home.p.path) {
		parent = r.home.p.path
	}
	return policy{
		path: path, ownedFrom: xdg, privateFrom: filepath.Join(xdg, "adam-ai"),
		mayCreateUnder: parent, outsideGit: true,
	}
}

func canonical(p string) bool {
	if !filepath.IsAbs(p) || filepath.Clean(p) != p || p == "/" {
		return false
	}
	for _, part := range strings.Split(p[1:], "/") {
		if !component(part) {
			return false
		}
	}
	return true
}

func component(part string) bool {
	return part != "" && part != "." && part != ".." && part != ".git" && part != ".opencode" &&
		!strings.ContainsRune(part, '/') && utf8.ValidString(part) &&
		!strings.ContainsFunc(part, func(r rune) bool { return !unicode.IsPrint(r) })
}

func within(path, root string) bool {
	return path == root || root == "/" || strings.HasPrefix(path, root+"/")
}

// OpenAt uses the same confinement for files and directories beneath the
// descriptors in a project tree. Links and mount crossings are not supported.
func OpenAt(parent *os.File, name string, flags uint64) (*os.File, error) {
	if !component(name) {
		return nil, ErrUnsafe
	}
	fd, err := unix.Openat2(int(parent.Fd()), name, &unix.OpenHow{
		Flags: flags, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV,
	})
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

type policy struct {
	path, ownedFrom, privateFrom, mayCreateUnder string
	personalFrom                                 string // accept the account's private group below this directory
	outsideGit                                   bool
}

type identity struct {
	device, inode, homeMount uint64
	mode, owner              uint32
}

type directory struct {
	name string
	file *os.File
	id   identity
}

// Tree holds descriptors to its existing prefix, preventing inode reuse
// between review and confirmation. It also binds the absent suffix.
type Tree struct {
	p    policy
	dirs []directory
}

func (t *Tree) Path() string { return t.p.path }

func (t *Tree) Close() {
	if t != nil {
		for _, d := range t.dirs {
			d.file.Close()
		}
		t.dirs = nil
	}
}

func capture(p policy) (*Tree, error) {
	t := &Tree{p: p}
	fd, err := unix.Open("/", DirectoryFlags, 0)
	if err != nil {
		return nil, err
	}
	err = t.add("/", os.NewFile(uintptr(fd), "/"), false)
	for _, part := range strings.Split(p.path[1:], "/") {
		if err != nil {
			break
		}
		parent := t.dirs[len(t.dirs)-1]
		path := filepath.Join(parent.name, part)
		var child *os.File
		var crossedHome bool
		child, crossedHome, err = openAncestor(parent.file, part, path)
		if errors.Is(err, os.ErrNotExist) && p.mayCreateUnder != "" && within(parent.name, p.mayCreateUnder) {
			return t, nil
		}
		if err == nil {
			err = t.add(path, child, crossedHome)
		}
	}
	if err != nil {
		t.Close()
		return nil, err
	}
	return t, nil
}

// The named system scratch anchors and exactly /home may be separate mounts.
// Below those anchors, the usual no-crossing rule applies.
func openAncestor(parent *os.File, name, path string) (*os.File, bool, error) {
	if path == "/tmp" || path == "/var/tmp" {
		fd, err := unix.Openat(int(parent.Fd()), name, DirectoryFlags, 0)
		if err != nil {
			return nil, false, err
		}
		return os.NewFile(uintptr(fd), name), false, nil
	}
	file, err := OpenAt(parent, name, DirectoryFlags)
	if path != "/home" || !errors.Is(err, unix.EXDEV) {
		return file, false, err
	}
	// Only this direct child of the already checked "/" may be reopened
	// across a mount. The walk validates its owner, mode and mount identity.
	fd, err := unix.Openat2(int(parent.Fd()), name, &unix.OpenHow{
		Flags: DirectoryFlags, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS,
	})
	if err != nil {
		return nil, false, err
	}
	return os.NewFile(uintptr(fd), name), true, nil
}

func (t *Tree) add(path string, file *os.File, crossedHome bool) (err error) {
	defer func() {
		if err != nil {
			file.Close()
		}
	}()
	var st unix.Stat_t
	if err := unix.Fstat(int(file.Fd()), &st); err != nil {
		return err
	}
	owner := st.Uid == uint32(os.Geteuid())
	scratch := path == "/tmp" || path == "/var/tmp"
	sticky := scratch && st.Uid == 0 && st.Mode&unix.S_ISVTX != 0 && !within(path, t.p.ownedFrom)
	if (!owner && (st.Uid != 0 || within(path, t.p.ownedFrom))) ||
		(scratch && st.Uid != 0) ||
		(crossedHome && st.Uid != t.dirs[0].id.owner) ||
		(st.Mode&0022 != 0 && !sticky && !t.personal(path, file, st)) ||
		(t.p.privateFrom != "" && within(path, t.p.privateFrom) && st.Mode&07777 != 0700) {
		return &unsafeDirectory{path, st.Uid, st.Mode & 07777}
	}
	if t.p.outsideGit {
		if err := outsideGit(file); err != nil {
			return err
		}
	}
	id := identity{device: uint64(st.Dev), inode: st.Ino, mode: st.Mode, owner: st.Uid}
	if crossedHome {
		// A bind mount can preserve device and inode. Use the kernel mount ID
		// as well, and keep the descriptor open to pin that mount.
		var mount unix.Statx_t
		if err := unix.Statx(int(file.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_MNT_ID, &mount); err != nil {
			return err
		}
		if mount.Mask&unix.STATX_MNT_ID == 0 || mount.Mnt_id == 0 {
			return ErrUnsafe
		}
		id.homeMount = mount.Mnt_id
	}
	t.dirs = append(t.dirs, directory{path, file, id})
	return nil
}

// personalFrom limits the exception to folders inside HOME; HOME itself and
// what lies above it keep the strict rule.
func personalFrom(personal bool, workspace, home string) string {
	if !personal || workspace == home || !within(workspace, home) {
		return ""
	}
	return home
}

func (t *Tree) personal(path string, dir *os.File, st unix.Stat_t) bool {
	from := t.p.personalFrom
	return from != "" && path != from && within(path, from) && st.Mode&07022 == 0020 &&
		st.Uid == uint32(os.Geteuid()) && st.Gid == uint32(os.Getegid()) && noDirectoryACL(dir) && accountGroup()
}

// accountGroup is replaced by tests: the group of the account running them
// may have other members.
var accountGroup = PrivateGroup

func outsideGit(dir *os.File) error {
	if err := unix.Fstatat(int(dir.Fd()), ".git", &unix.Stat_t{}, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, os.ErrNotExist) {
		return ErrUnsafe
	}
	return nil
}

func (t *Tree) matched() (*Tree, error) {
	if len(t.dirs) == 0 {
		return nil, ErrChanged
	}
	fresh, err := capture(t.p)
	if err != nil {
		return nil, err
	}
	if len(fresh.dirs) == len(t.dirs) {
		for i, d := range fresh.dirs {
			if d.id != t.dirs[i].id {
				fresh.Close()
				return nil, ErrChanged
			}
		}
		return fresh, nil
	}
	fresh.Close()
	return nil, ErrChanged
}

func (t *Tree) Check() error {
	fresh, err := t.matched()
	fresh.Close()
	return err
}

// Open returns a freshly checked leaf descriptor. A writer can initialize
// only the approved missing suffix with its own no-replacement publisher.
func (t *Tree) Open(publish func(*os.File, string) error) (*os.File, error) {
	fresh, err := t.matched()
	if err != nil {
		return nil, err
	}
	defer func() { fresh.Close() }()
	for {
		i := len(fresh.dirs) - 1
		parent := fresh.dirs[i]
		if parent.name == t.p.path {
			fresh.dirs = fresh.dirs[:i]
			return parent.file, nil
		}
		if publish == nil {
			return nil, os.ErrNotExist
		}
		name := strings.SplitN(strings.TrimPrefix(t.p.path, strings.TrimSuffix(parent.name, "/")+"/"), "/", 2)[0]
		if err := publish(parent.file, name); err != nil {
			return nil, err
		}
		child, err := OpenAt(parent.file, name, DirectoryFlags)
		if err != nil {
			return nil, err
		}
		if err := t.add(filepath.Join(parent.name, name), child, false); err != nil {
			return nil, err
		}
		fresh.Close()
		fresh, err = t.matched()
		if err != nil {
			return nil, err
		}
	}
}
