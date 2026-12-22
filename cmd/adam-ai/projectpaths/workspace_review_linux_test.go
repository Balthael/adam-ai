package projectpaths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNestedWorkspaceReview(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		git, sharedParent, allow bool
	}{
		{"nested-clone", true, false, true},
		{"nested-directory", false, false, true},
		{"shared-parent", false, true, false},
		{".private-config", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, err := os.MkdirTemp("/tmp", "adam-nested-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(home) })
			parent := filepath.Join(home, "src")
			dir := filepath.Join(parent, tc.name)
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if tc.git {
				if err := os.Mkdir(filepath.Join(dir, ".git"), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("[core]\n bare = false\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.sharedParent {
				if err := os.Chmod(parent, 0775); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(dir, 0775); err != nil {
				t.Fatal(err)
			}
			offered := false
			err = ReviewWorkspace(dir, home, "", "", func(s string) bool { offered = s == dir; return true })
			if offered != tc.allow || (err == nil) != tc.allow {
				t.Fatalf("prompt=%v err=%v", offered, err)
			}
			st, err := os.Stat(dir)
			if err != nil || (st.Mode().Perm() == 0755) != tc.allow {
				t.Fatal("unexpected final permissions", st, err)
			}
		})
	}
}

func TestWorkspacePermissionReview(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		mode                      os.FileMode
		answer, swap, offered, ok bool
	}{
		{"safe", 0755, false, false, false, true},
		{"private clone accepted", 0775, true, false, true, true},
		{"shared or declined", 0775, false, false, true, false},
		{"leaf replaced after prompt", 0775, true, true, true, false},
		{"setgid shared", 0775 | os.ModeSetgid, true, false, false, false},
		{"world writable", 0777, true, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, err := os.MkdirTemp("/tmp", "adam-perms-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(home) })
			dir := filepath.Join(home, "clone")
			for _, p := range []string{dir, filepath.Join(dir, ".git")} {
				if err := os.Mkdir(p, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("[core]\n\tbare = false\n"), 0600); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "keep")
			if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(file, 0664); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, tc.mode); err != nil {
				t.Fatal(err)
			}
			offered := false
			err = ReviewWorkspace(dir, home, "", "", func(path string) bool {
				if path != dir || offered {
					t.Fatalf("unexpected prompt: %q", path)
				}
				offered = true
				if tc.swap {
					if err := os.Rename(dir, dir+".original"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(dir, 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.Chmod(dir, 0775); err != nil {
						t.Fatal(err)
					}
				}
				return tc.answer
			})
			if (err == nil) != tc.ok || offered != tc.offered {
				t.Fatalf("offered=%v err=%v", offered, err)
			}
			want := tc.mode
			if tc.ok {
				want = 0755
			}
			st, e := os.Stat(dir)
			if e != nil || st.Mode()&(os.ModePerm|os.ModeSetgid) != want {
				t.Fatalf("unexpected directory mode: %v", st)
			}
			if tc.swap {
				file = filepath.Join(dir+".original", "keep")
			}
			if st, e := os.Stat(file); e != nil || st.Mode().Perm() != 0664 {
				t.Fatal("child modified")
			}
		})
	}
}
