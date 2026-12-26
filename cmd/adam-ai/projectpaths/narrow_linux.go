package projectpaths

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// NarrowGroupWrite lists existing paths under root that only need their group
// write bit removed: the common result of umask 0002. With approved, it
// removes that bit from exactly those entries. It never follows links, touches
// contents, recurses, or offers a path that another account could share.
func NarrowGroupWrite(root string, paths, approved []string) ([]string, error) {
	if !privateGroup("/etc/group", "/etc/passwd") {
		return nil, nil
	}
	tree, err := capture(policy{path: root, ownedFrom: root})
	if err != nil {
		return nil, nil // The plan reports unsafe roots with their own reason.
	}
	defer tree.Close()
	dir := tree.dirs[len(tree.dirs)-1].file
	var out []string
	for _, path := range paths {
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." || !filepath.IsLocal(rel) || inSharedRepository(root, path) {
			continue
		}
		fd, err := unix.Openat2(int(dir.Fd()), rel, &unix.OpenHow{
			Flags:   unix.O_RDONLY | unix.O_NONBLOCK | unix.O_NOFOLLOW | unix.O_CLOEXEC,
			Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV,
		})
		if err != nil {
			continue
		}
		f := os.NewFile(uintptr(fd), path)
		line, mode, ok := narrowable(f)
		if ok {
			out = append(out, line)
			if approved != nil {
				if !slices.Contains(approved, line) {
					err = ErrChanged
				} else {
					err = unix.Fchmod(fd, mode)
				}
			}
		}
		f.Close()
		if err != nil {
			return out, fmt.Errorf("permissions of %s: %w", path, err)
		}
	}
	return out, nil
}

// inSharedRepository reports a path inside a Git repository that declares
// sharing, or whose settings are not plain enough to tell.
func inSharedRepository(root, path string) bool {
	for p := path; p != root && within(p, root); p = filepath.Dir(p) {
		if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil && !PersonalProject(p) {
			return true
		}
	}
	return false
}

func narrowable(f *os.File) (string, uint32, bool) {
	var st unix.Stat_t
	if unix.Fstat(int(f.Fd()), &st) != nil || st.Uid != uint32(os.Geteuid()) || st.Gid != uint32(os.Getegid()) ||
		st.Mode&07022 != 0020 || !noDirectoryACL(f) {
		return "", 0, false
	}
	switch st.Mode & unix.S_IFMT {
	case unix.S_IFDIR:
	case unix.S_IFREG:
		if st.Nlink != 1 {
			return "", 0, false
		}
	default:
		return "", 0, false
	}
	mode := st.Mode & 0777 &^ 0020
	return fmt.Sprintf("%s  %03o → %03o", f.Name(), st.Mode&0777, mode), mode, true
}

// PersonalProject reports whether narrowing a project cannot contradict a
// declared Git sharing policy.
func PersonalProject(path string) bool {
	fd, err := unix.Open(path, DirectoryFlags, 0)
	if err != nil {
		return false
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	return personalWorkspace(f)
}

// privateGroup is true only if local accounts show the current group belongs
// to this user alone. An unknown group is treated as shared.
func privateGroup(groups, accounts string) bool {
	u, err := user.LookupId(strconv.Itoa(os.Geteuid()))
	if err != nil {
		return false
	}
	gid := strconv.Itoa(os.Getegid())
	g, err := os.ReadFile(groups)
	if err != nil {
		return false
	}
	p, err := os.ReadFile(accounts)
	if err != nil {
		return false
	}
	known := false
	for _, line := range strings.Split(string(g), "\n") {
		if v := strings.Split(line, ":"); len(v) == 4 && v[2] == gid {
			known = true
			if v[3] != "" && v[3] != u.Username {
				return false
			}
		}
	}
	for _, line := range strings.Split(string(p), "\n") {
		if v := strings.Split(line, ":"); len(v) == 7 && v[3] == gid && v[0] != u.Username {
			return false
		}
	}
	return known
}

// PrivateGroup exposes the same check to callers that explain a refusal.
func PrivateGroup() bool { return privateGroup("/etc/group", "/etc/passwd") }
