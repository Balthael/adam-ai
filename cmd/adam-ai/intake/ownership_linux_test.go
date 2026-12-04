package intake

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// Measure the complete fixture, independently of the installer's receipt.
func image(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, e := entry.Info()
		if e != nil {
			return e
		}
		value := fmt.Sprintf("%d/%v", fi.Sys().(*syscall.Stat_t).Ino, fi.Mode())
		if fi.Mode().IsRegular() {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			value += fmt.Sprintf("/%x", sha256.Sum256(b))
		}
		files[p] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
func TestApprovedPlanMatchesExactDiskChanges(t *testing.T) {
	s := labSite(t)
	write(t, s.workspace+"/.opencode/opencode.json", "{}")
	before := image(t, s.lab)
	p := preview(t, s, false)
	if !p.Changes() || preview(t, s, true).Changes() || !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("incorrect initial plans")
	}
	expected := []string{s.target(), s.receipt()}
	for _, line := range p.Lines() {
		if path, ok := strings.CutPrefix(line, "Create directory (0700): "); ok {
			expected = append(expected, path)
		}
	}
	if e := s.Apply(p, true); e != nil {
		t.Fatal(e)
	}
	installed := image(t, s.lab)
	for k, v := range before {
		if installed[k] != v {
			t.Fatalf("changed existing entry %s", k)
		}
	}
	added := maps.Clone(installed)
	for k := range before {
		delete(added, k)
	}
	slices.Sort(expected)
	if !slices.Equal(slices.Sorted(maps.Keys(added)), expected) {
		t.Fatal("delta differs from preview")
	}
	if preview(t, s, false).Changes() || !preview(t, s, true).Changes() {
		t.Fatal("incorrect repeat plans")
	}
	mustApply(t, s, false)
	if !maps.Equal(installed, image(t, s.lab)) {
		t.Fatal("repeat changed fixture")
	}
	mustApply(t, s, true)
	if !maps.Equal(before, image(t, s.lab)) {
		t.Fatal("removal did not preserve initial fixture")
	}
}

func TestRefusalsPreserveTheWholeLab(t *testing.T) {
	for _, kind := range []string{"hard link", "permissive state", "foreign directory in receipt", "stale mode"} {
		t.Run(kind, func(t *testing.T) {
			s := labSite(t)
			mustApply(t, s, false)
			p := preview(t, s, true)
			switch kind {
			case "hard link":
				if e := os.Link(s.target(), s.workspace+"/other"); e != nil {
					t.Fatal(e)
				}
			case "permissive state":
				if e := os.Chmod(s.state, 0755); e != nil {
					t.Fatal(e)
				}
			case "foreign directory in receipt":
				b, e := os.ReadFile(s.receipt())
				if e != nil {
					t.Fatal(e)
				}
				write(t, s.receipt(), strings.Replace(string(b), `"Directories": {`, `"Directories": {"/tmp": {"Dev":1,"Ino":1},`, 1))
			case "stale mode":
				if e := os.Chmod(s.target(), 0644); e != nil {
					t.Fatal(e)
				}
			}
			before := image(t, s.lab)
			if e := s.Apply(p, true); e == nil {
				t.Fatal("accepted unsafe removal")
			}
			if !maps.Equal(before, image(t, s.lab)) {
				t.Fatal("refusal changed the fixture")
			}
		})
	}
}

func TestRollbackPreservesInterveningEdit(t *testing.T) {
	s := labSite(t)
	write(t, s.workspace+"/.opencode/skills/other/SKILL.md", "untouched")
	s.writeBytes = func(path string, f *os.File, b []byte) error {
		if path == s.receipt() {
			write(t, s.target(), "operator")
			return errors.New("injected state failure")
		}
		_, e := f.Write(b)
		return e
	}
	if e := s.Apply(preview(t, s, false), true); e == nil || !strings.Contains(e.Error(), "preserved") {
		t.Fatalf("expected incomplete rollback: %v", e)
	}
	if b, e := os.ReadFile(s.target()); e != nil || string(b) != "operator" {
		t.Fatal("edit lost")
	}
	p := preview(t, s, false)
	if p.Conflict == "" || p.Changes() || p.Status != "Present, not owned" {
		t.Fatal(p.Lines())
	}
}

func TestRefuseRootsOutsideLab(t *testing.T) {
	for _, paths := range [][4]string{
		{"/home/x", "/home/x/home", "/home/x/workspace", ""},
		{"/tmp/a/../b", "/tmp/a/../b/home", "/tmp/a/../b/workspace", ""},
		{"/tmp/a", "/tmp/a/home", "/tmp/a/other", ""},
		{"/tmp/a", "/tmp/a/home", "/tmp/a/workspace", "/tmp/a/home/../x"},
		{"/tmp/a", "/tmp/a/home", "/tmp/a/workspace", "/tmp/a/homeX"},
		{"tmp/a", "tmp/a/home", "tmp/a/workspace", ""},
	} {
		if _, e := NewSite(paths[0], paths[1], paths[2], paths[3]); e == nil {
			t.Errorf("accepted %q", paths)
		}
	}
}
