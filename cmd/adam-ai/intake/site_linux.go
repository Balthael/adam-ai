// Package intake manages embedded project resources on Linux.
package intake

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
	"golang.org/x/sys/unix"
)

const id = core.EngagementIntakeID
const rel = ".opencode/skills/" + id + "/SKILL.md"
const version = "1.0"

//go:embed skills/adam-engagement-intake/SKILL.md
var skill string

type Site struct {
	lab, home, workspace, state string
	userRoot                    string // OpenCode's per-user resource directory; empty for project and lab
	documentData, documentKey   string
	project                     bool
	writeBytes                  func(string, *os.File, []byte) error
	beforeCoreWithdraw          func(string) error
	resource                    resource
	model                       string
	config                      CoreConfig
}

// NewSite accepts only the fixed pair of siblings in a private test lab.
// It does not consult user databases, global configuration, or the filesystem.
func NewSite(lab, home, workspace, xdg string) (Site, error) {
	if !strings.HasPrefix(lab, "/tmp/") || filepath.Clean(lab) != lab ||
		strings.IndexFunc(lab, func(r rune) bool { return r < 32 || r == 127 }) >= 0 ||
		home != lab+"/home" || workspace != lab+"/workspace" {
		return Site{}, errors.New("requires a private lab under /tmp with an isolated home and workspace")
	}
	if xdg == "" {
		xdg = home + "/.local/state"
	}
	if !strings.HasPrefix(xdg, home+"/") || filepath.Clean(xdg) != xdg || strings.IndexFunc(xdg, func(r rune) bool { return r < 32 || r == 127 }) >= 0 {
		return Site{}, errors.New("XDG_STATE_HOME must be inside the isolated HOME")
	}
	return Site{lab: lab, home: home, workspace: workspace, state: xdg + "/adam-ai", resource: engagementIntake()}, nil
}
func engagementIntake() resource {
	return resource{id: id, name: "Engagement Intake", path: rel, body: skill}
}
func (s Site) target() string {
	if s.resource.localConfig || s.resource.privateRole || s.resource.documentBinding {
		return s.state + "/" + s.resource.path
	}
	if s.userRoot != "" {
		return filepath.Join(s.userRoot, strings.TrimPrefix(s.resource.path, ".opencode/"))
	}
	return s.workspace + "/" + s.resource.path
}
func (s Site) receipt() string {
	if s.resource.privateRole {
		return s.state + "/" + s.resource.id + ".private.json"
	}
	return s.state + "/" + s.resource.id + ".json"
}

// Open each directory separately: O_NOFOLLOW on only the leaf would still
// allow a symlink in an ancestor. Keep the parent fd through each mutation.
func dirFD(path string) (int, error) {
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	for _, part := range strings.FieldsFunc(path, func(r rune) bool { return r == '/' }) {
		n, e := unix.Openat(fd, part, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if e != nil {
			return -1, e
		}
		fd = n
	}
	return fd, nil
}

type identity struct {
	Dev uint64
	Ino uint64
}
type node struct {
	ID    identity
	Mode  uint32
	Ctime unix.Timespec
	Hash  string
	owner uint32 // only for directory snapshots; not a receipt file field
}

func (n node) exists() bool { return n.Mode != 0 }

// An absent leaf is different from a refused link, device, FIFO or hard link.
func inspect(path string, directory, read bool) (node, []byte, error) {
	fd, err := dirFD(filepath.Dir(path))
	if errors.Is(err, unix.ENOENT) {
		return node{}, nil, nil
	}
	if err != nil {
		return node{}, nil, err
	}
	defer unix.Close(fd)
	return inspectAt(fd, path, directory, read)
}

func inspectAt(fd int, path string, directory, read bool) (node, []byte, error) {
	var st unix.Stat_t
	err := unix.Fstatat(fd, filepath.Base(path), &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return node{}, nil, nil
	}
	if err != nil {
		return node{}, nil, err
	}
	n := node{ID: identity{uint64(st.Dev), st.Ino}, Mode: st.Mode}
	if st.Uid != uint32(os.Geteuid()) || st.Mode&0022 != 0 {
		return n, nil, fmt.Errorf("unsafe owner or writable permissions: %s", path)
	}
	if directory {
		if st.Mode&unix.S_IFMT != unix.S_IFDIR {
			return n, nil, fmt.Errorf("not a directory: %s", path)
		}
		return directoryNode(st), nil, nil
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 {
		return n, nil, fmt.Errorf("expected a regular single-link file: %s", path)
	}
	n.Ctime = st.Ctim
	if !read {
		return n, nil, nil
	}
	f, err := unix.Openat(fd, filepath.Base(path), unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return n, nil, err
	}
	file := os.NewFile(uintptr(f), path)
	defer file.Close()
	var after unix.Stat_t
	if err = unix.Fstat(f, &after); err != nil || st.Ino != after.Ino || st.Dev != after.Dev || st.Ctim != after.Ctim {
		return n, nil, errors.New("file changed before reading")
	}
	data, err := io.ReadAll(io.LimitReader(file, 65537))
	if err != nil || len(data) > 65536 {
		return n, nil, errors.New("cannot verify bounded document")
	}
	if err = unix.Fstat(f, &after); err != nil || st.Ctim != after.Ctim {
		return n, nil, errors.New("file changed while reading")
	}
	n.Hash = managedownership.Hash(data)
	return n, data, nil
}

type record struct {
	Host, Component, Workspace, Path, Version, Hash, Prior, Verification string
	File                                                                 node
	Directories                                                          map[string]identity
	Parents                                                              map[string]identity `json:",omitempty"`
	Model                                                                string              `json:",omitempty"`
	Config                                                               *CoreConfig         `json:",omitempty"`
}

var errUnrecognizedReceipt = errors.New("unrecognized ownership record; nothing may be changed")

func (s Site) recordedContent(r record) (string, bool) {
	if !s.resource.validModel(r.Model) {
		return "", false
	}
	if s.resource.documentBinding {
		if r.Config == nil || r.Config.Document == nil || r.Config.Common != "" || len(r.Config.Overrides) != 0 ||
			!s.validDocumentBinding(*r.Config.Document) {
			return "", false
		}
		return r.Config.Document.content(), true
	}
	if !s.resource.localConfig {
		return s.resource.content(r.Model), r.Config == nil
	}
	if r.Config == nil || r.Config.Document != nil {
		return "", false
	}
	b, err := r.Config.document()
	return b, err == nil
}

type Plan struct {
	sitePaths          [3]string
	remove             bool
	resource           resource
	model, content     string
	dirs               []string
	nodes              map[string]node
	managed            *record
	document           *DocumentBinding
	withdrawal         bool
	migrating          bool
	preferenceMismatch bool
	Conflict, Status   string
}

func directoryChain(base, leaf string) []string {
	var dirs []string
	for p := leaf; p != base; p = filepath.Dir(p) {
		dirs = append(dirs, p)
	}
	slices.Reverse(dirs)
	return dirs
}

func (s Site) directories() []string {
	if s.production() {
		return s.projectDirectories()
	}
	dirs := []string{s.lab, s.workspace, s.home}
	if !s.resource.localConfig && !s.resource.privateRole {
		dirs = append(dirs, directoryChain(s.workspace, filepath.Dir(s.target()))...)
	}
	return append(dirs, directoryChain(s.home, s.state)...)
}
func (s Site) Preview(remove bool) (Plan, error) {
	// Site must come from a constructor; avoid deriving paths from an empty root.
	if s.workspace == "" {
		return Plan{}, errors.New("requires a private lab under /tmp with an isolated home and workspace")
	}
	p := Plan{sitePaths: [3]string{s.workspace, s.target(), s.receipt()}, remove: remove,
		resource: s.resource, model: s.model, content: s.resource.content(s.model),
		dirs: s.directories(), nodes: map[string]node{}}
	for i, d := range p.dirs {
		if s.production() {
			n, err := s.inspectProjectDirectory(d, p.nodes)
			if err != nil {
				return p, err
			}
			p.nodes[d] = n
			continue
		}
		n, _, err := inspect(d, true, false)
		if err != nil {
			return p, err
		}
		p.nodes[d] = n
		if i < 3 && (!n.exists() || (i == 0 && n.Mode&0777 != 0700)) {
			return p, errors.New("lab (0700), home and workspace must already exist")
		}
		if d == s.state && n.exists() && n.Mode&0777 != 0700 {
			return p, errors.New("Adam state directory is not private")
		}
	}
	sn, b, err := inspectPlanned(s.receipt(), true, p.nodes)
	if err != nil {
		return p, err
	}
	p.nodes[s.receipt()] = sn
	if sn.exists() {
		var r record
		if sn.Mode&0777 != 0600 || json.Unmarshal(b, &r) != nil {
			return p, errUnrecognizedReceipt
		}
		expected, valid := s.recordedContent(r)
		if !valid ||
			r.Host != "OpenCode" || r.Component != s.resource.id || r.Workspace != s.workspace || r.Path != s.target() ||
			r.Version != version || r.Prior != "absent" || r.Verification != "SHA-256 verified" ||
			r.Hash != managedownership.Hash([]byte(expected)) ||
			r.File.Hash != r.Hash || !r.File.exists() {
			return p, errUnrecognizedReceipt
		}
		if !reflect.DeepEqual(r.Parents, s.receiptParents(p.nodes)) {
			p.Conflict, p.Status = "recorded parent changed; preserved", "Ownership not verified"
			return p, nil
		}
		if s.resource.privateRole && !s.project {
			// A migrated role can retain directory ownership from the same
			// public path so a later removal still cleans up empty Adam dirs.
			// Fresh private installs neither create nor claim these directories.
			for _, d := range directoryChain(s.workspace, filepath.Dir(s.publicRole().target())) {
				if _, owned := r.Directories[d]; owned {
					n, _, err := inspect(d, true, false)
					if err != nil {
						return p, err
					}
					p.dirs, p.nodes[d] = append(p.dirs, d), n
				}
			}
		}
		for dir := range r.Directories {
			if !s.scheduledDirectory(p, dir) {
				return p, errors.New("ownership record names a foreign directory")
			}
		}
		p.managed = &r
		if remove {
			// Withdrawal does not depend on remembering the selected preferences.
			p.content = expected
		}
	}
	n, _, err := inspectPlanned(s.target(), p.managed != nil, p.nodes)
	if err != nil {
		return p, err
	}
	p.nodes[s.target()] = n
	switch {
	case p.managed == nil && n.exists():
		p.Status = "Present, not owned"
		p.Conflict = "existing file; never adopted"
	case p.managed == nil:
		p.Status = "Absent, not owned"
	case !n.exists():
		p.Status = "Partial: managed file missing"
		if !remove {
			p.Conflict = "review removal of stale ownership first"
		}
	case n != p.managed.File:
		p.Status = "Managed path, verification failed"
		p.Conflict = "file changed or replaced; preserved"
	default:
		p.Status = "Managed and verified (SHA-256)"
		if !remove && p.model != p.managed.Model {
			p.preferenceMismatch = true
			p.Conflict = "model differs; review removal before installing"
		}
		if !remove && s.resource.localConfig && !s.resource.documentBinding && p.managed.Hash != managedownership.Hash([]byte(p.content)) {
			p.preferenceMismatch = true
			p.Conflict = "Core preferences differ; review removal before installing"
		}
	}
	// Never clear a withdrawal from a previous incomplete operation.
	var holdPaths []string
	for _, path := range p.dirs {
		if s.scheduledDirectory(p, path) {
			holdPaths = append(holdPaths, path)
		}
	}
	for _, path := range append(holdPaths, s.target(), s.receipt()) {
		var st unix.Stat_t
		if s.production() && !p.nodes[filepath.Dir(path)].exists() {
			continue
		}
		open := func() (int, error) { return dirFD(filepath.Dir(path)) }
		if s.production() {
			open = func() (int, error) { return parentFD(path, p.nodes) }
		}
		fd, e := open()
		if errors.Is(e, unix.ENOENT) {
			continue
		}
		if e != nil {
			return p, e
		}
		e = unix.Fstatat(fd, filepath.Base(path)+".adam-withdraw", &st, unix.AT_SYMLINK_NOFOLLOW)
		unix.Close(fd)
		if e == nil {
			p.withdrawal = true
			p.Conflict = "preserved withdrawal resource: " + path + ".adam-withdraw"
			break
		}
		if !errors.Is(e, unix.ENOENT) {
			return p, e
		}
	}
	return p, nil
}

func (s Site) scheduledDirectory(p Plan, path string) bool {
	if s.production() {
		return slices.Contains(p.dirs, path) && s.claimableDirectory(path)
	}
	return slices.Contains(p.dirs[3:], path)
}

// Changes reports whether there are actual, conflict-free mutations to approve.
func (p Plan) Changes() bool {
	return p.Conflict == "" && (p.migrating || p.remove == (p.managed != nil))
}

func (p Plan) Lines() []string {
	verb := "Installation Plan"
	if p.remove {
		verb = "Removal Plan"
	}
	lines := []string{verb, "Host: OpenCode | Component: " + p.resource.name + " (" + p.resource.kind() + " " + version + ")"}
	lines = append(lines, p.resourceLines()...)
	lines = append(lines, "Workspace: "+p.sitePaths[0], "Destination: "+p.sitePaths[1], "Ownership record: "+p.sitePaths[2], p.Status)
	lines = append(lines, "Expected content SHA-256: "+managedownership.Hash([]byte(p.content)))
	if p.Conflict != "" {
		return append(lines, "Conflict: "+p.Conflict, "No changes allowed.")
	}
	lines = append(lines, "Conflict: none", "Verify: identity and SHA-256 readback; host loading not verified.", "Removal/rollback: each withdrawn path temporarily uses its .adam-withdraw sibling.")
	if p.remove {
		if p.managed == nil {
			return append(lines, "No owned resources to remove.")
		}
		lines = append(lines, "Remove unchanged owned file if present, then its ownership record.")
		for _, d := range p.dirs {
			if _, ok := p.managed.Directories[d]; ok {
				lines = append(lines, "Remove only if same and empty: "+d)
			}
		}
		return append(lines, "Backup: none; prior resource was absent.")
	}
	if p.managed != nil {
		return append(lines, "No changes: already installed.")
	}
	for _, d := range p.dirs {
		if !p.nodes[d].exists() {
			lines = append(lines, "Create directory (0700): "+d)
		}
	}
	return append(lines, "Create destination and ownership record (0600); no existing files modified.", "Backup: none; record prior state as absent.", "Rollback: remove only unchanged created resources.")
}

// Inspection describes what exists now, not the effects of a future plan.
func (p Plan) Inspection() []string {
	file, ownership, verified := "absent", "no ownership record", "not verified"
	n := p.nodes[p.sitePaths[1]]
	if n.exists() {
		file = "present"
	}
	if p.managed != nil {
		ownership = "recorded for this workspace"
		if n == p.managed.File {
			verified = "SHA-256 verified: " + n.Hash
		}
	}
	lines := []string{"Destination: " + p.sitePaths[1], "Existence: " + file, "Ownership: " + ownership, "Content: " + verified, "OpenCode loading: not verified"}
	lines = append(lines, p.resourceLines()...)
	if p.Conflict != "" {
		lines = append(lines, "Conflict: "+p.Conflict)
	}
	return lines
}
func (p Plan) matches(other Plan) bool { return reflect.DeepEqual(p, other) }
