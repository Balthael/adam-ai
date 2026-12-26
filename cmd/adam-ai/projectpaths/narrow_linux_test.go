package projectpaths

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"testing"
)

func TestNarrowGroupWriteIsExact(t *testing.T) {
	if !PrivateGroup() {
		t.Skip("this account shares its group")
	}
	root, err := os.MkdirTemp("/tmp", "adam-narrow-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	path := func(name string) string { return filepath.Join(root, name) }
	for name, mode := range map[string]os.FileMode{"group": 0775, "group/inner": 0775, "world": 0777, "private": 0700, "setgid": 0775 | os.ModeSetgid} {
		if err := os.MkdirAll(path(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path(name), mode); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"file", "linked"} {
		if err := os.WriteFile(path(name), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path(name), 0664); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(path("linked"), path("second-name")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("group", path("link")); err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, name := range []string{"group", "world", "private", "setgid", "file", "linked", "link", "absent", "../escape"} {
		all = append(all, root+"/"+name)
	}
	list, err := NarrowGroupWrite(root, all, nil)
	if err != nil || len(list) != 2 || list[0] != path("group")+"  775 → 755" || list[1] != path("file")+"  664 → 644" {
		t.Fatal(list, err)
	}
	mode := func(name string) os.FileMode {
		st, err := os.Stat(path(name))
		if err != nil {
			t.Fatal(err)
		}
		return st.Mode().Perm()
	}
	if mode("group") != 0775 {
		t.Fatal("listing changed permissions")
	}
	if _, err := NarrowGroupWrite(root, all, list[1:]); err == nil || mode("group") != 0775 {
		t.Fatal("changed a path that was not approved")
	}
	if _, err := NarrowGroupWrite(root, all, list); err != nil {
		t.Fatal(err)
	}
	if mode("group") != 0755 || mode("file") != 0644 || mode("group/inner") != 0775 || mode("world") != 0777 || mode("linked") != 0664 {
		t.Fatal("unexpected permissions after the repair")
	}
}

func TestSharedRepositoryIsNeverNarrowed(t *testing.T) {
	root, err := os.MkdirTemp("/tmp", "adam-narrow-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	inner := filepath.Join(root, "repo", "inner")
	for _, dir := range []string{inner, filepath.Join(root, "repo", ".git")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "repo", ".git", "config"), []byte("[core]\n\tsharedRepository = group\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(inner, 0775); err != nil {
		t.Fatal(err)
	}
	if list, err := NarrowGroupWrite(root, []string{inner}, nil); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
}

func TestSharedGroupIsNeverNarrowed(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	gid := strconv.Itoa(os.Getegid())
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	mine := u.Username + ":x:1:" + gid + "::/h:/bin/sh\n"
	for _, tt := range []struct {
		name, group, passwd string
		want                bool
	}{
		{"own group", "g:x:" + gid + ":\n", mine, true},
		{"listed alone", "g:x:" + gid + ":" + u.Username + "\n", mine, true},
		{"another member", "g:x:" + gid + ":" + u.Username + ",other\n", mine, false},
		{"another primary", "g:x:" + gid + ":\n", mine + "other:x:2:" + gid + "::/h:/bin/sh\n", false},
		{"unknown group", "g:x:0" + gid + "9:\n", mine, false},
	} {
		if got := privateGroup(write("group", tt.group), write("passwd", tt.passwd)); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}
