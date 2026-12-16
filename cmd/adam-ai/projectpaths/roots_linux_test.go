package projectpaths_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

func require(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpenHomeFileConfinesProvisionedDependency(t *testing.T) {
	for _, kind := range []string{"checked file", "group-writable parent", "non-private leaf directory",
		"linked parent", "linked file", "Git tree", "inside project", "replaced HOME"} {
		t.Run(kind, func(t *testing.T) {
			base := t.TempDir()
			home, project := base+"/home", base+"/project"
			dir := home + "/.local/lib/adam-ai"
			if kind == "inside project" {
				project = home + "/.local/lib"
			}
			require(t, os.MkdirAll(project, 0700))
			require(t, os.MkdirAll(dir, 0700))
			path := dir + "/engram"
			switch kind {
			case "group-writable parent":
				require(t, os.Chmod(home+"/.local/lib", 0770))
			case "non-private leaf directory":
				require(t, os.Chmod(dir, 0755))
			case "linked parent":
				require(t, os.Rename(dir, dir+"-elsewhere"))
				require(t, os.Symlink(dir+"-elsewhere", dir))
			case "linked file":
				path += "-elsewhere"
				require(t, os.Symlink(path, dir+"/engram"))
			case "Git tree":
				require(t, os.Mkdir(home+"/.local/.git", 0700))
			}
			require(t, os.WriteFile(path, []byte("distribution fixture"), 0500))
			roots, err := projectpaths.Open(project, home, base+"/data", base+"/state")
			require(t, err)
			defer roots.Close()
			if kind == "replaced HOME" {
				require(t, os.Rename(home, home+"-earlier"))
				require(t, os.MkdirAll(dir, 0700))
				require(t, os.WriteFile(path, []byte("replacement fixture"), 0500))
			}
			f, err := roots.OpenHomeFile(".local", "lib", "adam-ai", "engram")
			if kind != "checked file" {
				if err == nil {
					f.Close()
					t.Fatal("unsafe provision was accepted")
				}
				return
			}
			require(t, err)
			defer f.Close()
			raw, err := io.ReadAll(f)
			if err != nil || string(raw) != "distribution fixture" {
				t.Fatalf("provisioned file could not be opened: %v", err)
			}
		})
	}
}

func TestProjectRootsOutsideWorkspace(t *testing.T) {
	base := t.TempDir()
	require(t, os.Chmod(base, 0700))
	home := filepath.Join(base, "home")
	workspace := filepath.Join(home, "projects", "sample")
	require(t, os.MkdirAll(workspace, 0700))
	for _, tt := range []struct {
		name, data, state string
	}{
		{"XDG defaults", "", ""},
		{"custom absent leaves", filepath.Join(base, "data"), filepath.Join(base, "state")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := projectpaths.Open(workspace, home, tt.data, tt.state)
			require(t, err)
			defer r.Close()
			d, err := r.Workspace()
			require(t, err)
			d.Close()
			tree, err := r.Data("engagements", "demo", "evidence")
			require(t, err)
			defer tree.Close()
			if _, err := tree.Open(nil); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("a read-only open of the missing suffix returned %v", err)
			}
		})
	}
}

func TestUnsafeProjectRootsDoNotCreateOrAdopt(t *testing.T) {
	base := t.TempDir()
	require(t, os.Chmod(base, 0700))
	home := filepath.Join(base, "home")
	workspace := filepath.Join(home, "projects", "sample")
	public := filepath.Join(base, "public")
	git := filepath.Join(base, "other-repo")
	link := filepath.Join(base, "link")
	require(t, os.MkdirAll(workspace, 0700))
	require(t, os.Mkdir(public, 0700))
	require(t, os.Chmod(public, 0770))
	require(t, os.MkdirAll(filepath.Join(git, ".git"), 0700))
	require(t, os.Symlink(workspace, link))

	for _, tt := range []struct {
		name, workspace, data string
	}{
		{"HOME itself", home, ""},
		{"HOME ancestor", base, ""},
		{"workspace link", link, ""},
		{"XDG link", workspace, link},
		{"XDG in workspace", workspace, filepath.Join(workspace, "data")},
		{"XDG above workspace", workspace, filepath.Dir(workspace)},
		{"group-writable XDG ancestor", workspace, filepath.Join(public, "data")},
		{"XDG in Git tree", workspace, filepath.Join(git, "data")},
		{"missing parent outside HOME", workspace, filepath.Join(base, "absent", "data")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := projectpaths.Open(tt.workspace, home, tt.data, "")
			if err == nil {
				r.Close()
				t.Fatal("unsafe root accepted")
			}
			for _, absent := range []string{filepath.Join(home, ".local"), filepath.Join(base, "absent"), filepath.Join(workspace, "data"), filepath.Join(public, "data"), filepath.Join(git, "data")} {
				if _, err := os.Lstat(absent); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("root validation wrote %s: %v", absent, err)
				}
			}
			info, err := os.Stat(public)
			require(t, err)
			if info.Mode().Perm() != 0770 {
				t.Fatal("changed mode of unsafe existing ancestor")
			}
		})
	}
}
