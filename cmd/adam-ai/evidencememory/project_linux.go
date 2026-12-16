package evidencememory

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

const projectEngram = "/adam-engram"

var errSandbox = errors.New("Engram is unavailable: trusted executable or local sandbox unavailable")

// ForProject uses the caller's pinned project roots. The caller keeps them
// open. Neither construction nor discovery initializes an empty store.
func ForProject(roots *projectpaths.Roots) *Bridge { return &Bridge{roots: roots} }

type Reference struct {
	EngagementID, EvidenceID, SHA256 string
}

// List discovers canonical references, not evidence or authorization. The
// operator must independently verify every tuple against the local copy.
func (b *Bridge) List(owner string) ([]Reference, error) {
	if !core.ValidID(owner) {
		return nil, errors.New("invalid engagement ID")
	}
	if b == nil || b.roots == nil {
		return nil, errSandbox
	}
	s, err := b.open(owner, false)
	if err != nil || s == nil {
		return nil, err
	}
	defer s.close()
	refs, err := s.references(owner)
	if err != nil {
		return nil, err
	}
	out := make([]Reference, 0, len(refs))
	for ref := range refs {
		out = append(out, Reference{ref.Engagement, ref.Evidence, ref.SHA256})
	}
	slices.SortFunc(out, func(a, b Reference) int {
		if n := strings.Compare(a.EvidenceID, b.EvidenceID); n != 0 {
			return n
		}
		return strings.Compare(a.SHA256, b.SHA256)
	})
	return out, nil
}

func (b *Bridge) openProjectScope(owner string, create bool) (*scope, error) {
	sandbox, err := openSandbox(b.roots)
	if err != nil {
		return nil, err
	}
	var lock, data *os.File
	defer func() {
		if data == nil {
			if lock != nil {
				lock.Close()
			}
			sandbox.close()
		}
	}()
	var publish func(*os.File, string) error
	if create {
		publish = func(parent *os.File, name string) error {
			return mkdirPrivate(int(parent.Fd()), name)
		}
	}
	tree, err := b.roots.Data(namespace, owner)
	if err != nil {
		return nil, errStorage
	}
	defer tree.Close()
	lock, err = tree.Open(publish)
	if !create && errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !lockDirectory(lock) {
		return nil, errStorage
	}
	dataTree, err := b.roots.Data(namespace, owner, "data")
	if err != nil {
		return nil, errStorage
	}
	defer dataTree.Close()
	data, err = dataTree.Open(publish)
	if err != nil {
		return nil, errStorage
	}
	if tree.Check() != nil || b.roots.Check() != nil {
		data.Close()
		data = nil
		return nil, errStorage
	}
	return &scope{lock: lock, data: data, sandbox: sandbox}, nil
}

type sandbox struct {
	bwrap, engram *os.File
}

func openSandbox(roots *projectpaths.Roots) (*sandbox, error) {
	if err := roots.Check(); err != nil {
		return nil, errSandbox
	}
	bwrap, err := openExecutable("usr/bin/bwrap", false)
	if err != nil {
		return nil, err
	}
	engram, err := openEngram(roots)
	if err != nil {
		bwrap.Close()
		return nil, err
	}
	s := &sandbox{bwrap, engram}
	// Verify that this sandbox can actually launch the provisioned binary
	// before distinguishing an empty store from an unavailable backend.
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	probe, err := s.command(ctx, nil, privateEnvironment("/run", "/run"), "version")
	if err != nil || probe.Run() != nil {
		s.close()
		return nil, errSandbox
	}
	return s, nil
}

func openEngram(roots *projectpaths.Roots) (*os.File, error) {
	source, err := openExecutable(projectEngram[1:], true)
	private := errors.Is(err, os.ErrNotExist)
	if private {
		source, err = roots.OpenHomeFile(".local", "lib", "adam-ai", "engram")
	}
	if err != nil {
		return nil, errSandbox
	}
	defer source.Close()
	return sealEngram(source, private)
}

// All invocations in a scope use the same stable, sealed distribution bytes.
// Do not expose the HOME file or the system mount to the child.
func sealEngram(source *os.File, private bool) (*os.File, error) {
	const limit = 128 << 20
	fd := int(source.Fd())
	var before, after unix.Stat_t
	var mount unix.Statfs_t
	if unix.Fstat(fd, &before) != nil || before.Nlink != 1 || before.Size < 4 || before.Size > limit ||
		unix.Fstatfs(fd, &mount) != nil || mount.Flags&unix.ST_NOEXEC != 0 {
		return nil, errSandbox
	}
	if private && (before.Uid != uint32(os.Geteuid()) || before.Mode != unix.S_IFREG|0500 && before.Mode != unix.S_IFREG|0555) {
		return nil, errSandbox
	}
	if !private && mount.Flags&unix.ST_RDONLY == 0 {
		return nil, errSandbox
	}
	var header [4]byte
	if _, err := source.ReadAt(header[:], 0); err != nil || string(header[:]) != "\x7fELF" {
		return nil, errSandbox
	}
	n, err := unix.MemfdCreate("adam-engram", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	if err != nil {
		return nil, errSandbox
	}
	image := os.NewFile(uintptr(n), "adam-engram")
	size, copyErr := io.Copy(image, io.LimitReader(source, limit+1))
	statErr := unix.Fstat(fd, &after)
	after.Atim = before.Atim // Reading can update access time, not file identity.
	const seals = unix.F_SEAL_WRITE | unix.F_SEAL_GROW | unix.F_SEAL_SHRINK | unix.F_SEAL_SEAL
	if copyErr != nil || size != before.Size || statErr != nil || after != before ||
		unix.Fchmod(n, 0500) != nil {
		image.Close()
		return nil, errSandbox
	}
	if _, err := unix.FcntlInt(image.Fd(), unix.F_ADD_SEALS, seals); err != nil {
		image.Close()
		return nil, errSandbox
	}
	return image, nil
}

// The optional system Engram path must be a read-only executable mount.
// Only absence allows the fixed HOME provision to be considered instead.
func openExecutable(path string, readOnly bool) (*os.File, error) {
	parts := strings.Split(path, "/")
	fd, err := unix.Open("/", dirFlags, 0)
	if err != nil {
		return nil, errSandbox
	}
	defer func() { unix.Close(fd) }()
	for _, part := range parts[:len(parts)-1] {
		next, err := openChild(fd, part, false)
		if err != nil {
			return nil, errSandbox
		}
		unix.Close(fd)
		fd = next
		var st unix.Stat_t
		if unix.Fstat(fd, &st) != nil || !trustedSystemOwner(fd, st.Uid) || st.Mode&0022 != 0 {
			return nil, errSandbox
		}
	}
	n, err := unix.Openat(fd, parts[len(parts)-1], unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		if readOnly && errors.Is(err, unix.ENOENT) {
			return nil, os.ErrNotExist
		}
		return nil, errSandbox
	}
	var st unix.Stat_t
	var mount unix.Statfs_t
	ownerOK := func() bool {
		if readOnly {
			return st.Uid == 0 || st.Uid == uint32(os.Geteuid())
		}
		return trustedSystemOwner(n, st.Uid)
	}
	if unix.Fstat(n, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&07022 != 0 ||
		st.Mode&0111 == 0 || st.Nlink != 1 || !ownerOK() ||
		unix.Fstatfs(n, &mount) != nil || mount.Flags&unix.ST_NOEXEC != 0 ||
		(readOnly && mount.Flags&unix.ST_RDONLY == 0) {
		unix.Close(n)
		return nil, errSandbox
	}
	return os.NewFile(uintptr(n), path), nil
}

func trustedSystemOwner(fd int, owner uint32) bool {
	if owner == 0 {
		return true
	}
	// In a fixture namespace the administrator-supplied /usr mount can
	// present unmapped host owners. Do not allow that on writable mounts.
	var fs unix.Statfs_t
	return owner == 65534 && uint32(os.Geteuid()) != owner &&
		unix.Fstatfs(fd, &fs) == nil && fs.Flags&unix.ST_RDONLY != 0
}

func sameMount(parent *os.File, name string) bool {
	var dir, child unix.Statx_t
	const mask = unix.STATX_MNT_ID
	return unix.Statx(int(parent.Fd()), "", unix.AT_EMPTY_PATH, mask, &dir) == nil &&
		unix.Statx(int(parent.Fd()), name, unix.AT_SYMLINK_NOFOLLOW, mask, &child) == nil &&
		dir.Mask&child.Mask&mask != 0 && dir.Mnt_id == child.Mnt_id
}

func (s *sandbox) close() {
	s.engram.Close()
	s.bwrap.Close()
}

func (s *sandbox) command(ctx context.Context, data *os.File, env []string, args ...string) (*exec.Cmd, error) {
	if _, err := s.engram.Seek(0, io.SeekStart); err != nil {
		return nil, errSandbox
	}
	// The namespace builder cannot reopen the parent's /proc/PID/fd.
	// Hand it the already checked descriptors. The executable data is
	// copied into an executable read-only file inside the sandbox.
	options := []string{"--unshare-all", "--die-with-parent", "--new-session", "--clearenv", "--cap-drop", "ALL",
		"--proc", "/proc", "--dev", "/dev", "--perms", "0700", "--dir", "/run",
		"--perms", "0500", "--ro-bind-data", "3", projectEngram, "--chdir", "/run"}
	files := []*os.File{s.engram}
	if data != nil {
		options = append(options, "--bind-fd", "4", "/data")
		files = append(files, data)
	}
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		options = append(options, "--setenv", name, value)
	}
	bwrap := fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), s.bwrap.Fd())
	cmd := exec.CommandContext(ctx, bwrap, append(append(options, "--", projectEngram), args...)...)
	cmd.Dir, cmd.Env = "/", []string{}
	cmd.ExtraFiles = files
	return cmd, nil
}
