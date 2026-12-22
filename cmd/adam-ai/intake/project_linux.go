package intake

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
	"golang.org/x/sys/unix"
)

// NewProjectSite targets an existing project, with receipts kept outside the
// project and isolated by its canonical (absolute, no-link) path.
func NewProjectSite(workspace, home, xdg string) (Site, error) {
	if !projectPath(home) || !projectPath(workspace) || within(home, workspace) {
		return Site{}, errors.New("choose an existing project directory, not HOME or an ancestor of HOME")
	}
	if xdg == "" {
		xdg = filepath.Join(home, ".local", "state")
	}
	if !projectPath(xdg) || within(xdg, workspace) || within(workspace, xdg) {
		return Site{}, errors.New("XDG_STATE_HOME must be an absolute directory separate from the project")
	}
	namespace := filepath.Join(xdg, "adam-ai", "projects")
	state := filepath.Join(namespace, managedownership.Hash([]byte(workspace)))
	return Site{workspace: workspace, home: home, state: state, project: true, resource: engagementIntake()}, nil
}

// NewUserSite uses the existing HOME as the lock anchor; no project path or
// document storage is needed to install declarative user resources.
func NewUserSite(home, config, state string) (Site, error) {
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	if !projectPath(home) || !projectPath(config) || !projectPath(state) {
		return Site{}, errors.New("HOME and XDG locations must be clean absolute paths")
	}
	root := filepath.Join(config, "opencode")
	namespace := filepath.Join(state, "adam-ai")
	if within(root, namespace) || within(namespace, root) || within(home, root) || within(home, namespace) {
		return Site{}, errors.New("OpenCode config and Adam state require distinct roots")
	}
	return Site{home: home, workspace: home, userRoot: root, resource: engagementIntake(),
		state: filepath.Join(namespace, "user", managedownership.Hash([]byte(root)))}, nil
}

func (s Site) production() bool { return s.project || s.userRoot != "" }

func (s Site) UserConfigRoot() string { return s.userRoot }

// WithDocumentData binds document storage to the configurator's own XDG
// configuration. Only the project installation can use this option.
func (s Site) WithDocumentData(data string) Site {
	s.documentData = data
	return s
}

// newDocumentInstall creates the per-plan signing key once, not on each
// preview/revalidation. No directory or file is written.
func (s Site) newDocumentInstall() (Site, error) {
	if s.project && s.documentKey == "" {
		var key [32]byte
		_, err := rand.Read(key[:])
		if err != nil {
			return Site{}, err
		}
		s.documentKey = hex.EncodeToString(key[:])
	}
	return s, nil
}

func within(path, root string) bool {
	return path == root || strings.HasPrefix(path, root+"/")
}

func projectPath(path string) bool {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" ||
		!utf8.ValidString(path) || strings.ContainsFunc(path, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if part == ".git" || part == ".opencode" {
			return false
		}
	}
	return true
}

func (s Site) projectDirectories() []string {
	dirs := []string{"/"}
	for _, leaf := range []string{s.home, filepath.Dir(s.target()), s.state} {
		for _, path := range directoryChain("/", leaf) {
			if !slices.Contains(dirs, path) {
				dirs = append(dirs, path)
			}
		}
	}
	// For a state-only resource there is no project-side destination.
	for _, path := range directoryChain("/", s.workspace) {
		if !slices.Contains(dirs, path) {
			dirs = append(dirs, path)
		}
	}
	return dirs
}

func (s Site) claimableDirectory(path string) bool {
	if s.userRoot != "" {
		// Never withdraw host directories shared with other agents or skills.
		return within(path, s.state)
	}
	return !s.project || within(path, s.state) || within(path, s.workspace+"/.opencode")
}

func directoryNode(st unix.Stat_t) node {
	return node{ID: identity{uint64(st.Dev), st.Ino}, Mode: st.Mode, owner: st.Uid}
}

// ProjectDirectoryError identifies which tree fixes must address. It does not
// authorize a permission change, even when the directory is owned by the user.
type ProjectDirectoryError struct {
	Area, Path, Reason string
	ReviewPermissions  bool
}

func (e *ProjectDirectoryError) Error() string {
	return fmt.Sprintf("Unsafe %s path: %s (%s)", e.Area, e.Path, e.Reason)
}

func (s Site) directoryProblem(path, reason string, reviewPermissions bool) error {
	area := "workspace"
	switch {
	case within(s.home, path):
		area = "HOME"
	case within(s.state, path) && within(s.workspace, path):
		area = "workspace and state"
	case within(s.state, path):
		area = "state"
	case s.userRoot != "" && (within(s.userRoot, path) || within(path, s.userRoot)):
		area = "user configuration"
	}
	return &ProjectDirectoryError{Area: area, Path: path, Reason: reason, ReviewPermissions: reviewPermissions}
}

func (s Site) inspectProjectDirectory(path string, dirs map[string]node) (node, error) {
	var st unix.Stat_t
	if path == "/" {
		fd, err := dirFD("/")
		if err != nil {
			return node{}, err
		}
		defer unix.Close(fd)
		if err := unix.Fstat(fd, &st); err != nil {
			return node{}, err
		}
	} else if dirs[filepath.Dir(path)].exists() {
		fd, err := parentFD(path, dirs)
		if err != nil {
			return node{}, s.directoryProblem(filepath.Dir(path), "cannot safely open the checked parent: "+err.Error(), false)
		}
		defer unix.Close(fd)
		err = unix.Fstatat(fd, filepath.Base(path), &st, unix.AT_SYMLINK_NOFOLLOW)
		if err != nil && !errors.Is(err, unix.ENOENT) {
			return node{}, s.directoryProblem(path, "cannot inspect the directory: "+err.Error(), false)
		}
	}
	if st.Mode == 0 {
		if within(s.workspace, path) || within(s.home, path) {
			return node{}, s.directoryProblem(path, "required directory does not exist", false)
		}
		return node{}, nil
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR {
		return node{}, s.directoryProblem(path, "not a directory or is a symlink", false)
	}
	owner := uint32(os.Geteuid())
	adamState := within(path, filepath.Dir(filepath.Dir(s.state)))
	strictOwner := path == s.home || within(path, s.workspace) || adamState || s.userRoot != "" && within(path, s.userRoot)
	trustedOwner := st.Uid == owner || !strictOwner && st.Uid == 0
	// The trusted sticky system scratch roots cannot be used to replace
	// another user's entry; every subsequent directory must also pass.
	stickyScratch := (path == "/tmp" || path == "/var/tmp") && st.Uid == 0 && st.Mode&unix.S_ISVTX != 0
	if !trustedOwner {
		return node{}, s.directoryProblem(path, "directory owner is not trusted for this location", false)
	}
	if st.Mode&0022 != 0 && !stickyScratch {
		return node{}, s.directoryProblem(path, "directory is writable by group or others", st.Uid == owner)
	}
	if adamState && st.Mode&0777 != 0700 {
		return node{}, s.directoryProblem(path, "Adam project state directory is not private (requires 0700)", true)
	}
	return directoryNode(st), nil
}

// openApprovedProjectDir verifies each ancestor via directory descriptors.
// A successful return pins the verified leaf for the caller's operation.
func openApprovedProjectDir(path string, dirs map[string]node) (int, error) {
	fd, err := dirFD("/")
	if err != nil {
		return -1, err
	}
	chain := append([]string{"/"}, directoryChain("/", path)...)
	for _, part := range chain {
		if part != "/" {
			next, err := unix.Openat(fd, filepath.Base(part), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
			unix.Close(fd)
			if err != nil {
				return -1, err
			}
			fd = next
		}
		var st unix.Stat_t
		if err := unix.Fstat(fd, &st); err != nil || directoryNode(st) != dirs[part] {
			unix.Close(fd)
			return -1, errors.New("parent changed; review a new plan")
		}
	}
	return fd, nil
}

func (s Site) receiptParents(dirs map[string]node) map[string]identity {
	if !s.production() {
		return nil
	}
	parents := map[string]identity{"/": dirs["/"].ID}
	for _, leaf := range []string{s.target(), s.receipt()} {
		for _, path := range directoryChain("/", filepath.Dir(leaf)) {
			parents[path] = dirs[path].ID
		}
	}
	return parents
}

func inspectPlanned(path string, read bool, dirs map[string]node) (node, []byte, error) {
	if !dirs["/"].exists() {
		return inspect(path, false, read)
	}
	if !dirs[filepath.Dir(path)].exists() {
		return node{}, nil, nil
	}
	fd, err := parentFD(path, dirs)
	if err != nil {
		return node{}, nil, err
	}
	defer unix.Close(fd)
	return inspectAt(fd, path, false, read)
}
