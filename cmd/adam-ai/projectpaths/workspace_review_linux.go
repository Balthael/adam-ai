package projectpaths

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// ReviewWorkspace uses the launcher's read-only check. Its sole optional
// repair targets an owned 0775 workspace under trusted personal parents.
// No launcher or project code runs here, including Git and its config.
func ReviewWorkspace(workspace, home, data, state string, approve func(string) bool) error {
	check := func() error {
		r, err := Open(workspace, home, data, state)
		if err == nil {
			r.Close()
		}
		return err
	}
	err := check()
	var unsafe *unsafeDirectory
	if !errors.As(err, &unsafe) || unsafe.path != workspace || unsafe.mode != 0775 || approve == nil || !canonical(workspace) ||
		!canonical(home) || workspace == home || !within(workspace, home) ||
		strings.Contains(strings.TrimPrefix(workspace, home), "/.") {
		return err
	}
	parent, e := capture(policy{path: filepath.Dir(workspace), ownedFrom: home})
	if e != nil {
		return err
	}
	defer parent.Close()
	dir := parent.dirs[len(parent.dirs)-1].file
	leaf := filepath.Base(workspace)
	pinned, e := OpenAt(dir, leaf, DirectoryFlags)
	if e != nil {
		return err
	}
	defer pinned.Close()
	fd := int(pinned.Fd())
	eligible := func() bool {
		for _, d := range parent.dirs {
			if within(d.name, home) && (outsideGit(d.file) != nil || d.id.mode&07000 != 0 || !noDirectoryACL(d.file)) {
				return false
			}
		}
		var st, named unix.Stat_t
		if parent.Check() != nil || unix.Fstat(fd, &st) != nil ||
			unix.Fstatat(int(dir.Fd()), leaf, &named, unix.AT_SYMLINK_NOFOLLOW) != nil ||
			named.Dev != st.Dev || named.Ino != st.Ino || st.Mode&07777 != 0775 ||
			st.Uid != uint32(os.Geteuid()) || st.Gid != uint32(os.Getegid()) || !personalWorkspace(pinned) {
			return false
		}
		return noDirectoryACL(pinned)
	}
	if !eligible() || !approve(workspace) {
		return err
	}
	if !eligible() {
		return ErrChanged
	}
	if e := unix.Fchmod(fd, 0755); e != nil {
		return e
	}
	return check()
}

func noDirectoryACL(dir *os.File) bool {
	for _, acl := range []string{"system.posix_acl_access", "system.posix_acl_default"} {
		if _, e := unix.Fgetxattr(int(dir.Fd()), acl, nil); !errors.Is(e, unix.ENODATA) && !errors.Is(e, unix.ENOTSUP) {
			return false
		}
	}
	return true
}

// Do not offer to narrow a Git repository that declares sharing, depends
// on included local settings, or is a linked worktree. Ambiguity is a veto,
// not a reason to parse Git config, run Git or follow configuration paths.
func personalWorkspace(dir *os.File) bool {
	// A directory need not use Git. A bare repository is not an ordinary
	// non-Git workspace: never change it without a separate sharing review.
	if outsideGit(dir) == nil {
		var st unix.Stat_t
		for _, name := range []string{"HEAD", "commondir"} {
			if err := unix.Fstatat(int(dir.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, unix.ENOENT) {
				return false
			}
		}
		return true
	}
	fd, err := unix.Openat2(int(dir.Fd()), ".git", &unix.OpenHow{
		Flags: DirectoryFlags, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV,
	})
	if err != nil {
		return false
	}
	git := os.NewFile(uintptr(fd), ".git")
	defer git.Close()
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Uid != uint32(os.Geteuid()) || st.Mode&07002 != 0 {
		return false
	}
	f, err := OpenAt(git, "config", unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK)
	if err != nil {
		return false
	}
	defer f.Close()
	if unix.Fstat(int(f.Fd()), &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != uint32(os.Geteuid()) || st.Mode&07002 != 0 {
		return false
	}
	const max = 64 << 10
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || len(b) == 0 || len(b) > max || bytes.ContainsAny(b, "\\\x00") {
		return false
	}
	b = bytes.ToLower(b)
	for _, marker := range []string{"sharedrepository", "[include", "worktreeconfig"} {
		if bytes.Contains(b, []byte(marker)) {
			return false
		}
	}
	return true
}
